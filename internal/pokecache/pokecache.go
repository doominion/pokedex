package pokecache

import (
	"time"
	"sync"
	"encoding/json"
)

type Cache struct {
	data map[string]cacheEntry
	ttl  time.Duration
	mu   sync.RWMutex
}

type cacheEntry struct {
	timestamp time.Time
	value     []byte
}

func NewCache(ttl time.Duration) *Cache {
	cache := &Cache{
		data: make(map[string]cacheEntry),
		ttl:  ttl,
	}
	go cache.reapLoop(ttl)
	return cache
}

func (c *Cache) Add(key string, value []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.data[key] = cacheEntry {
		timestamp: time.Now(),
		value: value,
	}
}

func (c *Cache) Get(key string, destination interface{}) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	entry, exists := c.data[key]
	if !exists {
		return false
	}
	
	err := json.Unmarshal(entry.value, &destination)
	if err == nil {
		return true
	}

	return false
}

func (c *Cache) reapLoop(rate time.Duration) {
	ticker := time.NewTicker(rate)
	defer ticker.Stop()

	for {
		<-ticker.C
		c.mu.Lock()
		for key, entry := range c.data {
			if time.Since(entry.timestamp) > c.ttl {
				delete(c.data, key)
			}
		}
		c.mu.Unlock()
	}
}
