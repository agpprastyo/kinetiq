package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/google/uuid"
)

type tailOpts struct {
	ProjectID string
	Endpoint  string
	Token     string
	Limit     int
}

func parseTailArgs(args []string) (tailOpts, error) {
	defaultEndpoint := strings.TrimSpace(os.Getenv("KINETIQ_API_URL"))
	if defaultEndpoint == "" {
		defaultEndpoint = "http://localhost:8080"
	}
	defaultToken := strings.TrimSpace(os.Getenv("KINETIQ_API_TOKEN"))
	if defaultToken == "" {
		defaultToken = strings.TrimSpace(os.Getenv("KINETIQ_SESSION_COOKIE"))
	}

	fs := flag.NewFlagSet("tail", flag.ContinueOnError)
	var o tailOpts
	fs.StringVar(&o.ProjectID, "project-id", "", "Project UUID to stream events from")
	fs.StringVar(&o.Endpoint, "endpoint", defaultEndpoint, "Kinetiq API base URL")
	fs.StringVar(&o.Token, "token", defaultToken, "Session cookie or Bearer token for authentication")
	fs.IntVar(&o.Limit, "limit", 0, "Stop after printing N events (0 = unlimited)")
	if err := fs.Parse(args); err != nil {
		return tailOpts{}, err
	}
	if _, err := uuid.Parse(strings.TrimSpace(o.ProjectID)); err != nil {
		return tailOpts{}, fmt.Errorf("valid --project-id UUID is required")
	}
	o.ProjectID = strings.TrimSpace(o.ProjectID)
	o.Endpoint = strings.TrimRight(strings.TrimSpace(o.Endpoint), "/")
	if o.Endpoint == "" {
		return tailOpts{}, errors.New("--endpoint cannot be empty")
	}
	return o, nil
}

func buildTailURL(o tailOpts) string {
	u := fmt.Sprintf("%s/api/v1/projects/%s/live", o.Endpoint, o.ProjectID)
	if o.Limit > 0 {
		u = fmt.Sprintf("%s?limit=%d", u, o.Limit)
	}
	return u
}

func applyTailAuth(req *http.Request, token string) {
	token = strings.TrimSpace(token)
	if token == "" {
		return
	}
	if strings.Contains(token, "=") && !strings.HasPrefix(token, "Bearer ") {
		req.Header.Set("Cookie", token)
		return
	}
	if !strings.HasPrefix(token, "Bearer ") {
		token = "Bearer " + token
	}
	req.Header.Set("Authorization", token)
}

func formatTailEvent(payload string) string {
	var raw map[string]any
	if err := json.Unmarshal([]byte(payload), &raw); err != nil {
		return payload
	}

	ts := firstStringField(raw, "occurred_at", "timestamp", "created_at")
	if ts == "" {
		ts = time.Now().UTC().Format(time.RFC3339)
	}
	name := firstStringField(raw, "event_name", "event", "error", "type")
	if name == "" {
		return payload
	}
	distinctID := firstStringField(raw, "distinct_id", "user_id")

	var b strings.Builder
	fmt.Fprintf(&b, "[%s] %s", ts, name)
	if distinctID != "" {
		fmt.Fprintf(&b, " distinct_id=%s", distinctID)
	}
	if errMsg := firstStringField(raw, "error_message", "message"); errMsg != "" {
		fmt.Fprintf(&b, " error=%q", errMsg)
	}
	if props, ok := raw["properties"].(map[string]any); ok && len(props) > 0 {
		if rawProps, err := json.Marshal(props); err == nil {
			fmt.Fprintf(&b, " %s", string(rawProps))
		}
	}
	return b.String()
}

func firstStringField(m map[string]any, keys ...string) string {
	for _, k := range keys {
		if v, ok := m[k].(string); ok && strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

func streamSSE(ctx context.Context, r io.Reader, w io.Writer, limit int) error {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 64*1024), 1024*1024)

	printed := 0
	for scanner.Scan() {
		if ctx.Err() != nil {
			return nil
		}
		line := scanner.Text()
		if !strings.HasPrefix(line, "data:") {
			continue
		}
		payload := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if payload == "" {
			continue
		}
		_, _ = fmt.Fprintln(w, formatTailEvent(payload))
		printed++
		if limit > 0 && printed >= limit {
			return nil
		}
	}
	if ctx.Err() != nil {
		return nil
	}
	return scanner.Err()
}

func execTail(ctx context.Context, client *http.Client, o tailOpts, w io.Writer) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, buildTailURL(o), nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "text/event-stream")
	applyTailAuth(req, o.Token)

	resp, err := client.Do(req) //nolint:gosec // endpoint is explicitly configured by CLI user
	if err != nil {
		if errors.Is(err, context.Canceled) {
			return nil
		}
		return fmt.Errorf("connect live stream: %w", err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return fmt.Errorf("live stream returned HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}

	_, _ = fmt.Fprintf(w, "Tailing live events for project %s from %s (Ctrl+C to stop)...\n", o.ProjectID, o.Endpoint)
	return streamSSE(ctx, resp.Body, w, o.Limit)
}

func runTail(args []string) {
	o, err := parseTailArgs(args)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err = execTail(ctx, &http.Client{}, o, os.Stdout)
	stop()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
