package memstore

import (
	"sync"
	"time"
)

type windowCounter struct {
	count     int
	expiresAt time.Time
}

// Limiter provides in-memory fixed-window counters for project rate limiting
// and IP bad-key throttling when Redis is disabled.
type Limiter struct {
	mu       sync.Mutex
	counters map[string]windowCounter
}

// NewLimiter creates an empty in-memory Limiter.
func NewLimiter() *Limiter {
	return &Limiter{
		counters: make(map[string]windowCounter),
	}
}

// Allow increments key by n within window and returns whether the count stays <= limit.
func (l *Limiter) Allow(key string, n, limit int, window time.Duration) (bool, time.Duration) {
	now := time.Now()
	l.mu.Lock()
	defer l.mu.Unlock()

	cur, ok := l.counters[key]
	if !ok || now.After(cur.expiresAt) {
		cur = windowCounter{count: 0, expiresAt: now.Add(window)}
	}
	cur.count += n
	l.counters[key] = cur

	if cur.count > limit {
		rem := cur.expiresAt.Sub(now)
		if rem < time.Second {
			rem = time.Second
		}
		return false, rem
	}
	return true, 0
}

// Blocked reports whether key has reached at least limit hits in the active window.
func (l *Limiter) Blocked(key string, limit int) (bool, time.Duration) {
	now := time.Now()
	l.mu.Lock()
	defer l.mu.Unlock()

	cur, ok := l.counters[key]
	if !ok || now.After(cur.expiresAt) {
		if ok {
			delete(l.counters, key)
		}
		return false, 0
	}
	if cur.count >= limit {
		rem := cur.expiresAt.Sub(now)
		if rem < time.Second {
			rem = time.Second
		}
		return true, rem
	}
	return false, 0
}
