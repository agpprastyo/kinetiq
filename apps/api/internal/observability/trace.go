package observability

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type contextKey string

const (
	RequestIDKey contextKey = "request_id"
	TraceIDKey   contextKey = "trace_id"
)

var Logger *slog.Logger

func InitLogger() {
	Logger = NewLogger()
	slog.SetDefault(Logger)
}

// GenerateTraceID generates a 16-byte random hex string (W3C standard trace-id)
func GenerateTraceID() string {
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		return uuid.New().String()
	}
	return hex.EncodeToString(bytes)
}

// TraceMiddleware extracts or generates RequestID & TraceID (W3C traceparent compatible)
func TraceMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		// 1. Check for incoming X-Request-ID or generate new UUID
		reqID := c.Get("X-Request-ID")
		if strings.TrimSpace(reqID) == "" {
			reqID = uuid.New().String()
		}

		// 2. Check for W3C traceparent: version-trace_id-parent_id-flags
		// Format: 00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01
		traceParent := c.Get("traceparent")
		var traceID string
		if traceParent != "" {
			parts := strings.Split(traceParent, "-")
			if len(parts) >= 2 && len(parts[1]) == 32 {
				traceID = parts[1]
			}
		}
		if traceID == "" {
			traceID = GenerateTraceID()
		}

		// Set header in response so Frontend can track it
		c.Set("X-Request-ID", reqID)
		c.Set("traceparent", fmt.Sprintf("00-%s-0000000000000000-01", traceID))

		// Set to Fiber locals
		c.Locals("requestID", reqID)
		c.Locals("traceID", traceID)

		// Set to context.Context
		ctx := context.WithValue(c.UserContext(), RequestIDKey, reqID)
		ctx = context.WithValue(ctx, TraceIDKey, traceID)
		c.SetUserContext(ctx)

		// Log incoming request
		Logger.InfoContext(ctx, "HTTP request started",
			slog.String("request_id", reqID),
			slog.String("trace_id", traceID),
			slog.String("method", c.Method()),
			slog.String("path", c.Path()),
			slog.String("ip", c.IP()),
		)

		start := time.Now()
		err := c.Next()
		duration := time.Since(start)

		routePath := c.Route().Path
		if routePath == "" {
			routePath = c.Path()
		}
		status := c.Response().StatusCode()
		DefaultMetrics.RecordHTTPRequest(c.Method(), routePath, status, duration)

		// Log completed request
		Logger.InfoContext(ctx, "HTTP request completed",
			slog.String("request_id", reqID),
			slog.String("trace_id", traceID),
			slog.Int("status", status),
			slog.String("method", c.Method()),
			slog.String("route", routePath),
			slog.Duration("duration", duration),
		)

		return err
	}
}
