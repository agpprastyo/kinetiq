package main

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestParseTailArgs(t *testing.T) {
	pid := uuid.NewString()
	opts, err := parseTailArgs([]string{"--project-id", pid, "--endpoint", "http://localhost:8080/", "--limit", "5"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if opts.ProjectID != pid || opts.Endpoint != "http://localhost:8080" || opts.Limit != 5 {
		t.Fatalf("unexpected opts: %+v", opts)
	}

	if _, err := parseTailArgs([]string{"--project-id", "not-a-uuid"}); err == nil {
		t.Fatal("expected error for invalid project-id")
	}
}

func TestFormatTailEvent(t *testing.T) {
	line := formatTailEvent(`{"event_name":"signup","distinct_id":"usr_42","occurred_at":"2026-06-01T10:00:00Z","properties":{"plan":"pro"}}`)
	if !strings.Contains(line, "[2026-06-01T10:00:00Z] signup") || !strings.Contains(line, "distinct_id=usr_42") || !strings.Contains(line, `"plan":"pro"`) {
		t.Fatalf("unexpected formatted line: %q", line)
	}

	if got := formatTailEvent("raw-non-json"); got != "raw-non-json" {
		t.Fatalf("expected raw fallback, got %q", got)
	}
}

func TestExecTailStreamsAndHandlesLimitAndCancel(t *testing.T) {
	pid := uuid.NewString()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/projects/"+pid+"/live" {
			http.Error(w, "bad path", http.StatusNotFound)
			return
		}
		if r.Header.Get("Authorization") != "Bearer secret-tok" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = fmt.Fprint(w, ": connected\n\n")
		_, _ = fmt.Fprint(w, "data: {\"event_name\":\"page_view\",\"distinct_id\":\"u1\",\"occurred_at\":\"2026-06-01T10:00:00Z\"}\n\n")
		_, _ = fmt.Fprint(w, ": ping\n\n")
		_, _ = fmt.Fprint(w, "data: {\"event_name\":\"purchase\",\"distinct_id\":\"u2\",\"occurred_at\":\"2026-06-01T10:00:01Z\"}\n\n")
	}))
	defer srv.Close()

	var buf bytes.Buffer
	err := execTail(context.Background(), srv.Client(), tailOpts{
		ProjectID: pid,
		Endpoint:  srv.URL,
		Token:     "secret-tok",
		Limit:     1,
	}, &buf)
	if err != nil {
		t.Fatalf("execTail failed: %v", err)
	}

	out := buf.String()
	if !strings.Contains(out, "page_view") || strings.Contains(out, "purchase") {
		t.Fatalf("expected limit=1 to print page_view only, got:\n%s", out)
	}
}

func TestStreamSSEGracefulCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	var buf bytes.Buffer
	err := streamSSE(ctx, strings.NewReader("data: {\"event_name\":\"x\"}\n\n"), &buf, 0)
	if err != nil {
		t.Fatalf("expected nil on canceled context, got %v", err)
	}
	if buf.Len() != 0 {
		t.Fatalf("expected no output after cancel, got %q", buf.String())
	}
}
