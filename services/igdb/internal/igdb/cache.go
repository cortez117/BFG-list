package igdb

import (
	"sync"
	"time"
)

// cache remembers answers for a while, so that asking the same thing again does
// not use up the rate limit. It is generic: K is the type of the question and V
// the type of the answer. It is safe to use from several requests at once.
type cache[K comparable, V any] struct {
	ttl  time.Duration // how long an answer stays good
	size int           // the most answers to keep
	now  func() time.Time

	mu      sync.Mutex
	entries map[K]entry[V]
}

type entry[V any] struct {
	value   V
	expires time.Time
}

func newCache[K comparable, V any](ttl time.Duration, size int) *cache[K, V] {
	return &cache[K, V]{ttl: ttl, size: size, now: time.Now, entries: map[K]entry[V]{}}
}

func (c *cache[K, V]) get(key K) (V, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	found, ok := c.entries[key]
	if !ok || !c.now().Before(found.expires) {
		var none V
		return none, false
	}
	return found.value, true
}

func (c *cache[K, V]) put(key K, value V) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if _, exists := c.entries[key]; !exists && len(c.entries) >= c.size {
		c.makeRoom()
	}
	c.entries[key] = entry[V]{value: value, expires: c.now().Add(c.ttl)}
}

// makeRoom drops everything that has expired. If nothing had, it drops one entry,
// whichever comes first: Go visits a map in no particular order.
func (c *cache[K, V]) makeRoom() {
	for key, e := range c.entries {
		if !c.now().Before(e.expires) {
			delete(c.entries, key)
		}
	}
	for key := range c.entries {
		if len(c.entries) < c.size {
			return
		}
		delete(c.entries, key)
	}
}
