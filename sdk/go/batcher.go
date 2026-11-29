package kinetiq

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"sync"
	"time"
)

type flushReq struct {
	ctx  context.Context
	done chan error
}

type batchPayload struct {
	Events []Event `json:"events"`
}

type batcher struct {
	cfg Config

	mu     sync.RWMutex
	closed bool

	events  chan Event
	flushCh chan flushReq
	doneCh  chan struct{}
}

func newBatcher(cfg Config) *batcher {
	b := &batcher{
		cfg:     cfg,
		events:  make(chan Event, cfg.MaxQueueSize),
		flushCh: make(chan flushReq),
		doneCh:  make(chan struct{}),
	}
	go b.run()
	return b
}

func (b *batcher) enqueue(event Event) error {
	b.mu.RLock()
	defer b.mu.RUnlock()

	if b.closed {
		return ErrClientClosed
	}

	select {
	case b.events <- event:
		return nil
	default:
		if b.cfg.OnDrop != nil {
			b.cfg.OnDrop(event, ErrQueueFull)
		}
		return ErrQueueFull
	}
}

func (b *batcher) flush(ctx context.Context) error {
	b.mu.RLock()
	if b.closed {
		b.mu.RUnlock()
		return ErrClientClosed
	}
	b.mu.RUnlock()

	req := flushReq{
		ctx:  ctx,
		done: make(chan error, 1),
	}

	select {
	case b.flushCh <- req:
	case <-b.doneCh:
		return ErrClientClosed
	case <-ctx.Done():
		return ctx.Err()
	}

	select {
	case err := <-req.done:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (b *batcher) close(ctx context.Context) error {
	b.mu.Lock()
	if b.closed {
		b.mu.Unlock()
		select {
		case <-b.doneCh:
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	b.closed = true
	close(b.events)
	b.mu.Unlock()

	select {
	case <-b.doneCh:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (b *batcher) run() {
	defer close(b.doneCh)

	ticker := time.NewTicker(b.cfg.FlushInterval)
	defer ticker.Stop()

	batch := make([]Event, 0, b.cfg.BatchSize)

	flushBatch := func(ctx context.Context) error {
		if len(batch) == 0 {
			return nil
		}
		toSend := batch
		batch = make([]Event, 0, b.cfg.BatchSize)
		return b.sendWithRetry(ctx, toSend)
	}

	for {
		select {
		case ev, ok := <-b.events:
			if !ok {
				// Channel closed: drain any remaining events already in batch and exit.
				_ = flushBatch(context.Background())
				return
			}
			batch = append(batch, ev)
			if len(batch) >= b.cfg.BatchSize {
				_ = flushBatch(context.Background())
				ticker.Reset(b.cfg.FlushInterval)
			}

		case <-ticker.C:
			_ = flushBatch(context.Background())

		case req := <-b.flushCh:
			// Drain all currently buffered events before flushing.
			var flushErr error
		drainLoop:
			for {
				select {
				case ev, ok := <-b.events:
					if !ok {
						break drainLoop
					}
					batch = append(batch, ev)
					if len(batch) >= b.cfg.BatchSize {
						if err := flushBatch(req.ctx); err != nil {
							flushErr = err
							break drainLoop
						}
					}
				default:
					break drainLoop
				}
			}
			if flushErr == nil {
				flushErr = flushBatch(req.ctx)
			}
			req.done <- flushErr
			ticker.Reset(b.cfg.FlushInterval)
		}
	}
}

func (b *batcher) sendWithRetry(ctx context.Context, events []Event) error {
	body, err := json.Marshal(batchPayload{Events: events})
	if err != nil {
		if b.cfg.OnError != nil {
			b.cfg.OnError(events, err)
		}
		return err
	}

	url := b.cfg.Endpoint + defaultBatchPath
	var lastErr error

	for attempt := 0; attempt <= b.cfg.MaxRetries; attempt++ {
		if attempt > 0 {
			backoff := b.computeBackoff(attempt)
			timer := time.NewTimer(backoff)
			select {
			case <-timer.C:
			case <-ctx.Done():
				timer.Stop()
				return ctx.Err()
			}
		}

		req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
		if err != nil {
			lastErr = err
			break
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+b.cfg.APIKey)

		resp, err := b.cfg.HTTPClient.Do(req)
		if err != nil {
			lastErr = err
			continue
		}

		_, _ = io.Copy(io.Discard, resp.Body)
		resp.Body.Close()

		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			return nil
		}

		lastErr = fmt.Errorf("kinetiq: unexpected status code %d", resp.StatusCode)
		if resp.StatusCode != http.StatusTooManyRequests && resp.StatusCode < 500 {
			// Non-retryable 4xx error.
			break
		}
	}

	if b.cfg.OnError != nil {
		b.cfg.OnError(events, lastErr)
	}
	return lastErr
}

func (b *batcher) computeBackoff(attempt int) time.Duration {
	shift := attempt - 1
	if shift > 30 {
		shift = 30
	}
	backoff := b.cfg.BaseBackoff << shift
	if backoff > b.cfg.MaxBackoff || backoff <= 0 {
		backoff = b.cfg.MaxBackoff
	}
	// Add +/- 25% jitter.
	jitterRange := int64(backoff) / 2
	if jitterRange > 0 {
		jitter := rand.Int64N(jitterRange) - (jitterRange / 2)
		backoff += time.Duration(jitter)
	}
	if backoff < 0 {
		backoff = 0
	}
	return backoff
}
