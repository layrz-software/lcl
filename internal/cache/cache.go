package cache

import "sync"

// Bounded is a small concurrency-safe string-keyed cache that stops
// accepting new entries once it holds max items, which keeps memory bounded
// when formulas build patterns or zone names dynamically.
type Bounded[V any] struct {
	mu  sync.RWMutex
	m   map[string]V
	max int
}

// New returns an empty cache that holds at most max entries.
func New[V any](max int) *Bounded[V] {
	return &Bounded[V]{max: max}
}

// Get returns the cached value for key, if any.
func (c *Bounded[V]) Get(key string) (V, bool) {
	c.mu.RLock()
	v, ok := c.m[key]
	c.mu.RUnlock()
	return v, ok
}

// Put stores v under key unless the cache is full.
func (c *Bounded[V]) Put(key string, v V) {
	c.mu.Lock()
	if c.m == nil {
		c.m = make(map[string]V)
	}
	if len(c.m) < c.max {
		c.m[key] = v
	}
	c.mu.Unlock()
}
