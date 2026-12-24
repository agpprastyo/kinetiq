package memstore

import (
	"context"
	"sync"
)

// Broker is an in-memory fan-out pub/sub broker for live SSE streams when Redis is disabled.
type Broker struct {
	mu   sync.RWMutex
	subs map[string]map[chan string]struct{}
}

// NewBroker creates an empty in-memory Broker.
func NewBroker() *Broker {
	return &Broker{
		subs: make(map[string]map[chan string]struct{}),
	}
}

// Publish broadcasts payload to all active subscribers of topic without blocking.
func (b *Broker) Publish(topic, payload string) {
	b.mu.RLock()
	defer b.mu.RUnlock()

	for ch := range b.subs[topic] {
		select {
		case ch <- payload:
		default:
			// Drop if subscriber buffer is full to avoid stalling ingestion worker
		}
	}
}

// Subscribe returns a channel that receives messages on topic until ctx is canceled.
func (b *Broker) Subscribe(ctx context.Context, topic string) <-chan string {
	ch := make(chan string, 64)

	b.mu.Lock()
	if b.subs[topic] == nil {
		b.subs[topic] = make(map[chan string]struct{})
	}
	b.subs[topic][ch] = struct{}{}
	b.mu.Unlock()

	go func() {
		<-ctx.Done()
		b.mu.Lock()
		if set, ok := b.subs[topic]; ok {
			delete(set, ch)
			if len(set) == 0 {
				delete(b.subs, topic)
			}
		}
		b.mu.Unlock()
		close(ch)
	}()

	return ch
}
