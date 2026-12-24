package memstore

import (
	"sync"
	"time"
)

type cacheEntry struct {
	val       string
	expiresAt time.Time
}

// TTLCache is a thread-safe in-memory key-value cache with per-entry TTL.
type TTLCache struct {
	mu      sync.RWMutex
	entries map[string]cacheEntry
}

// NewTTLCache creates an empty TTLCache.
func NewTTLCache() *TTLCache {
	return &TTLCache{
		entries: make(map[string]cacheEntry),
	}
}

// Get returns the cached string if present and unexpired.
func (c *TTLCache) Get(key string) (string, bool) {
	now := time.Now()
	c.mu.RLock()
	e, ok := c.entries[key]
	c.mu.RUnlock()
	if !ok {
		return "", false
	}
	if now.After(e.expiresAt) {
		c.mu.Lock()
		if cur, exists := c.entries[key]; exists && now.After(cur.expiresAt) {
			delete(c.entries, key)
		}
		c.mu.Unlock()
		return "", false
	}
	return e.val, true
}

// Set stores key with the given TTL.
func (c *TTLCache) Set(key, val string, ttl time.Duration) {
	if ttl <= 0 {
		return
	}
	c.mu.Lock()
	c.entries[key] = cacheEntry{
		val:       val,
		expiresAt: time.Now().Add(ttl),
	}
	c.mu.Unlock()
}
