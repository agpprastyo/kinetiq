package kinetiq

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestNewClient_Validation(t *testing.T) {
	if _, err := NewClient(Config{}); !errors.Is(err, ErrInvalidConfig) {
		t.Fatalf("expected ErrInvalidConfig, got %v", err)
	}

	c, err := NewClient(Config{APIKey: "kq_test_123"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer c.Close(context.Background())
}

func TestClient_BatchSizeFlush(t *testing.T) {
	var mu sync.Mutex
	var received [][]Event

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/ingest" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer kq_test_key" {
			t.Errorf("unexpected auth header: %s", got)
		}
		var payload batchPayload
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Errorf("decode error: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		mu.Lock()
		received = append(received, payload.Events)
		mu.Unlock()
		w.WriteHeader(http.StatusAccepted)
	}))
	defer srv.Close()

	c, err := NewClient(Config{
		APIKey:        "kq_test_key",
		Endpoint:      srv.URL,
		BatchSize:     3,
		FlushInterval: time.Minute,
	})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	ctx := context.Background()
	for i := 0; i < 3; i++ {
		if err := c.Track(ctx, Event{EventName: "page_view", DistinctID: "u1"}); err != nil {
			t.Fatalf("Track %d: %v", i, err)
		}
	}

	if err := c.Close(ctx); err != nil {
		t.Fatalf("Close: %v", err)
	}

	mu.Lock()
	defer mu.Unlock()
	if len(received) != 1 || len(received[0]) != 3 {
		t.Fatalf("expected 1 batch of 3 events, got %+v", received)
	}
	for i, ev := range received[0] {
		if ev.EventID == "" {
			t.Errorf("event %d missing auto-generated EventID", i)
		}
		if ev.OccurredAt == nil || ev.OccurredAt.IsZero() {
			t.Errorf("event %d missing OccurredAt", i)
		}
	}
}

func TestClient_FlushInterval(t *testing.T) {
	var count atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload batchPayload
		_ = json.NewDecoder(r.Body).Decode(&payload)
		count.Add(int32(len(payload.Events)))
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	c, err := NewClient(Config{
		APIKey:        "kq_test_key",
		Endpoint:      srv.URL,
		BatchSize:     100,
		FlushInterval: 30 * time.Millisecond,
	})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	defer c.Close(context.Background())

	if err := c.Track(context.Background(), Event{EventName: "signup"}); err != nil {
		t.Fatalf("Track: %v", err)
	}

	deadline := time.Now().Add(500 * time.Millisecond)
	for time.Now().Before(deadline) {
		if count.Load() == 1 {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("expected 1 event flushed by interval, got %d", count.Load())
}

func TestClient_RetryOnTransientErrors(t *testing.T) {
	var attempts atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := attempts.Add(1)
		if n == 1 {
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		if n == 2 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	c, err := NewClient(Config{
		APIKey:        "kq_test_key",
		Endpoint:      srv.URL,
		BatchSize:     1,
		FlushInterval: time.Minute,
		MaxRetries:    3,
		BaseBackoff:   5 * time.Millisecond,
		MaxBackoff:    20 * time.Millisecond,
	})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	ctx := context.Background()
	if err := c.Track(ctx, Event{EventName: "purchase"}); err != nil {
		t.Fatalf("Track: %v", err)
	}
	if err := c.Flush(ctx); err != nil {
		t.Fatalf("Flush: %v", err)
	}
	if err := c.Close(ctx); err != nil {
		t.Fatalf("Close: %v", err)
	}

	if got := attempts.Load(); got != 3 {
		t.Fatalf("expected 3 attempts, got %d", got)
	}
}

func TestClient_NoRetryOn400(t *testing.T) {
	var attempts atomic.Int32
	var onErrCalled atomic.Bool

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts.Add(1)
		w.WriteHeader(http.StatusBadRequest)
	}))
	defer srv.Close()

	c, err := NewClient(Config{
		APIKey:        "kq_test_key",
		Endpoint:      srv.URL,
		BatchSize:     10,
		FlushInterval: time.Minute,
		MaxRetries:    3,
		BaseBackoff:   5 * time.Millisecond,
		OnError: func(events []Event, err error) {
			onErrCalled.Store(true)
		},
	})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	defer c.Close(context.Background())

	ctx := context.Background()
	_ = c.Track(ctx, Event{EventName: "bad_event"})
	if err := c.Flush(ctx); err == nil {
		t.Fatalf("expected error on 400 response, got nil")
	}
	if got := attempts.Load(); got != 1 {
		t.Fatalf("expected 1 attempt for 400, got %d", got)
	}
	if !onErrCalled.Load() {
		t.Fatalf("expected OnError callback to be called")
	}
}

func TestClient_QueueOverflow(t *testing.T) {
	blockCh := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-blockCh
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	var dropped atomic.Int32
	c, err := NewClient(Config{
		APIKey:        "kq_test_key",
		Endpoint:      srv.URL,
		BatchSize:     1,
		MaxQueueSize:  1,
		FlushInterval: time.Minute,
		OnDrop: func(event Event, err error) {
			dropped.Add(1)
		},
	})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	defer c.Close(context.Background())
	defer close(blockCh)

	ctx := context.Background()
	var errFullCount int
	for i := 0; i < 10; i++ {
		if err := c.Track(ctx, Event{EventName: "flood"}); errors.Is(err, ErrQueueFull) {
			errFullCount++
		}
	}
	if errFullCount == 0 || dropped.Load() == 0 {
		t.Fatalf("expected queue overflow drops, got errFullCount=%d dropped=%d", errFullCount, dropped.Load())
	}
}

func TestClient_CloseRejectsNewEvents(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	c, err := NewClient(Config{
		APIKey:   "kq_test_key",
		Endpoint: srv.URL,
	})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	ctx := context.Background()
	if err := c.Close(ctx); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if err := c.Track(ctx, Event{EventName: "after_close"}); !errors.Is(err, ErrClientClosed) {
		t.Fatalf("expected ErrClientClosed, got %v", err)
	}
	if err := c.Flush(ctx); !errors.Is(err, ErrClientClosed) {
		t.Fatalf("expected ErrClientClosed on Flush, got %v", err)
	}
}

func TestClient_ConcurrentTrack(t *testing.T) {
	var total atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload batchPayload
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		total.Add(int32(len(payload.Events)))
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	c, err := NewClient(Config{
		APIKey:        "kq_test_key",
		Endpoint:      srv.URL,
		BatchSize:     25,
		FlushInterval: 20 * time.Millisecond,
		MaxQueueSize:  2000,
	})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	const goroutines = 20
	const eventsPerGoroutine = 50
	var wg sync.WaitGroup
	wg.Add(goroutines)
	for g := 0; g < goroutines; g++ {
		go func() {
			defer wg.Done()
			for i := 0; i < eventsPerGoroutine; i++ {
				if err := c.Track(context.Background(), Event{EventName: "concurrent_event"}); err != nil {
					t.Errorf("Track: %v", err)
				}
			}
		}()
	}
	wg.Wait()

	if err := c.Close(context.Background()); err != nil {
		t.Fatalf("Close: %v", err)
	}

	if got := total.Load(); got != goroutines*eventsPerGoroutine {
		t.Fatalf("expected %d events, got %d", goroutines*eventsPerGoroutine, got)
	}
}
