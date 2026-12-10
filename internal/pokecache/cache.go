package pokecache

import (
	"sync"
	"time"
)

// cacheEntry stores the creation time and the actual data.
type cacheEntry struct {
	createdAt time.Time
	val       []byte
}

// Cache stores entries using a string key and cacheEntry value.
type Cache struct {
	mu    sync.Mutex
	cache map[string]cacheEntry
}

// NewCache creates and initializes a new Cache.
func NewCache(interval time.Duration) *Cache {
	cache := &Cache{
		cache: make(map[string]cacheEntry),
	}

	go cache.reapLoop(interval)

	return cache
}

// Add stores data in the cache along with the current creation time.
// If the key already exists, its previous entry is replaced.
func (c *Cache) Add(key string, val []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.cache[key] = cacheEntry{
		createdAt: time.Now(),
		val:       val,
	}
}

// Get retrieves the data associated with a key.
// Returns the stored bytes and true if the key exists.
// Returns nil and false if the key doesn't exist.
func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	entry, ok := c.cache[key]
	if !ok {
		return nil, false
	}

	return entry.val, true
}

// reapLoop periodically removes entries that have expired.
func (c *Cache) reapLoop(interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for range ticker.C {
		c.mu.Lock()

		for key, entry := range c.cache {
			if time.Since(entry.createdAt) > interval {
				delete(c.cache, key)
			}
		}

		c.mu.Unlock()
	}
}
