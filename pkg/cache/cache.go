package cache

import (
	"strings"
	"sync"
	"time"
)

// CacheItem represents a value with an expiration time
type CacheItem struct {
	Value    interface{}
	ExpireAt time.Time
}

// Cache is a thread-safe in-memory cache with TTL expiration and background cleanup
//
// Key conventions:
//   - Span by ID:           "span:{spanID}"
//   - Spans by traceID:     "trace:{traceID}" → stores []string of span IDs
//   - Process by ID:        "process:{processID}"
//   - Process by serviceName: "service:{serviceName}" → stores process ID
type Cache struct {
	mu       sync.RWMutex
	items    map[string]CacheItem
	ttl      time.Duration
	maxItems int
	stopCh   chan struct{}
	wg       sync.WaitGroup
}

// NewCache creates a new cache instance with the specified TTL and max items
func NewCache(ttl time.Duration, maxItems int) *Cache {
	return &Cache{
		items:    make(map[string]CacheItem),
		ttl:      ttl,
		maxItems: maxItems,
		stopCh:   make(chan struct{}),
	}
}

// Set stores a key-value pair with TTL expiration
// If the cache is at capacity and the key doesn't already exist, the set is rejected
func (c *Cache) Set(key string, value interface{}) {
	c.mu.Lock()
	defer c.mu.Unlock()

	// If at capacity and key doesn't exist, reject
	if len(c.items) >= c.maxItems {
		if _, exists := c.items[key]; !exists {
			return
		}
	}

	c.items[key] = CacheItem{
		Value:    value,
		ExpireAt: time.Now().Add(c.ttl),
	}
}

// Get retrieves a value by key, checking expiration lazily
// Returns nil, false if the key doesn't exist or has expired
func (c *Cache) Get(key string) (interface{}, bool) {
	c.mu.RLock()
	item, exists := c.items[key]
	c.mu.RUnlock()

	if !exists {
		return nil, false
	}

	// Lazy TTL check
	if time.Now().After(item.ExpireAt) {
		c.mu.Lock()
		// Double-check after acquiring write lock
		if item, exists = c.items[key]; exists && time.Now().After(item.ExpireAt) {
			delete(c.items, key)
		}
		c.mu.Unlock()
		return nil, false
	}

	return item.Value, true
}

// Delete removes a key from the cache
func (c *Cache) Delete(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.items, key)
}

// GetByPrefix returns all values for keys that start with the given prefix
// Expired items are skipped
func (c *Cache) GetByPrefix(prefix string) []interface{} {
	c.mu.RLock()
	defer c.mu.RUnlock()

	var results []interface{}
	now := time.Now()
	for key, item := range c.items {
		if strings.HasPrefix(key, prefix) {
			if now.After(item.ExpireAt) {
				continue
			}
			results = append(results, item.Value)
		}
	}
	return results
}

// StartCleanup begins a background goroutine that periodically removes expired items
// The interval determines how often cleanup runs
func (c *Cache) StartCleanup(interval time.Duration) {
	c.wg.Add(1)
	go func() {
		defer c.wg.Done()
		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				c.cleanup()
			case <-c.stopCh:
				return
			}
		}
	}()
}

// Stop gracefully shuts down the background cleanup goroutine
func (c *Cache) Stop() {
	close(c.stopCh)
	c.wg.Wait()
}

// cleanup removes all expired items from the cache
// Must be called with the mutex held
func (c *Cache) cleanup() {
	c.mu.Lock()
	defer c.mu.Unlock()

	now := time.Now()
	for key, item := range c.items {
		if now.After(item.ExpireAt) {
			delete(c.items, key)
		}
	}
}
