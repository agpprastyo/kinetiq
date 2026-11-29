package kinetiq

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"net/http"
	"strings"
	"time"
)

const (
	defaultEndpoint      = "https://ingest.kinetiq.dev"
	defaultBatchPath     = "/api/v1/ingest"
	defaultBatchSize     = 100
	defaultFlushInterval = 5 * time.Second
	defaultMaxQueueSize  = 10000
	defaultMaxRetries    = 3
	defaultBaseBackoff   = 100 * time.Millisecond
	defaultMaxBackoff    = 5 * time.Second
	defaultHTTPTimeout   = 10 * time.Second
)

var (
	// ErrInvalidConfig is returned when required client configuration is missing or invalid.
	ErrInvalidConfig = errors.New("kinetiq: invalid client configuration")
	// ErrClientClosed is returned when Track or Flush is called after Close.
	ErrClientClosed = errors.New("kinetiq: client is closed")
	// ErrQueueFull is returned when the internal event queue is full and an event is dropped.
	ErrQueueFull = errors.New("kinetiq: event queue is full")
)

// Config configures the Kinetiq Go SDK client.
type Config struct {
	// APIKey is the project ingestion API key (required).
	APIKey string
	// Endpoint is the base URL of the Kinetiq ingestion API (defaults to https://ingest.kinetiq.dev).
	Endpoint string
	// BatchSize is the maximum number of events per batch (defaults to 100).
	BatchSize int
	// FlushInterval is the maximum time to wait before flushing a partial batch (defaults to 5s).
	FlushInterval time.Duration
	// MaxQueueSize is the maximum number of queued events before dropping (defaults to 10000).
	MaxQueueSize int
	// MaxRetries is the maximum number of retry attempts for transient failures (defaults to 3).
	MaxRetries int
	// BaseBackoff is the initial retry backoff duration (defaults to 100ms).
	BaseBackoff time.Duration
	// MaxBackoff is the maximum retry backoff duration (defaults to 5s).
	MaxBackoff time.Duration
	// HTTPClient is an optional custom HTTP client.
	HTTPClient *http.Client
	// OnDrop is an optional callback invoked when an event is dropped due to a full queue.
	OnDrop func(event Event, err error)
	// OnError is an optional callback invoked when a batch fails to send after retries.
	OnError func(events []Event, err error)
}

// Event represents a single backend analytics/telemetry event.
type Event struct {
	EventID    string         `json:"event_id"`
	EventName  string         `json:"event_name"`
	OccurredAt *time.Time     `json:"occurred_at,omitempty"`
	DistinctID string         `json:"distinct_id,omitempty"`
	Properties map[string]any `json:"properties,omitempty"`
}

// Client is a thread-safe, batching Kinetiq ingestion client.
type Client struct {
	batcher *batcher
}

// NewClient creates and starts a new Kinetiq SDK client.
func NewClient(cfg Config) (*Client, error) {
	if strings.TrimSpace(cfg.APIKey) == "" {
		return nil, ErrInvalidConfig
	}
	if cfg.Endpoint == "" {
		cfg.Endpoint = defaultEndpoint
	}
	cfg.Endpoint = strings.TrimRight(cfg.Endpoint, "/")
	if cfg.BatchSize <= 0 {
		cfg.BatchSize = defaultBatchSize
	}
	if cfg.FlushInterval <= 0 {
		cfg.FlushInterval = defaultFlushInterval
	}
	if cfg.MaxQueueSize <= 0 {
		cfg.MaxQueueSize = defaultMaxQueueSize
	}
	if cfg.MaxRetries < 0 {
		cfg.MaxRetries = defaultMaxRetries
	}
	if cfg.BaseBackoff <= 0 {
		cfg.BaseBackoff = defaultBaseBackoff
	}
	if cfg.MaxBackoff <= 0 {
		cfg.MaxBackoff = defaultMaxBackoff
	}
	if cfg.HTTPClient == nil {
		cfg.HTTPClient = &http.Client{Timeout: defaultHTTPTimeout}
	}

	b := newBatcher(cfg)
	return &Client{batcher: b}, nil
}

// Track enqueues an event for batched delivery. It is non-blocking and returns
// ErrQueueFull if the internal queue is at capacity, or ErrClientClosed if closed.
func (c *Client) Track(ctx context.Context, event Event) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if strings.TrimSpace(event.EventID) == "" {
		event.EventID = newEventID()
	}
	if event.OccurredAt == nil || event.OccurredAt.IsZero() {
		now := time.Now().UTC()
		event.OccurredAt = &now
	}
	return c.batcher.enqueue(event)
}

func newEventID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

// Flush synchronously flushes all currently queued events and waits for delivery
// or context cancellation.
func (c *Client) Flush(ctx context.Context) error {
	return c.batcher.flush(ctx)
}

// Close stops accepting new events, flushes all remaining queued events, and
// shuts down the background worker.
func (c *Client) Close(ctx context.Context) error {
	return c.batcher.close(ctx)
}
