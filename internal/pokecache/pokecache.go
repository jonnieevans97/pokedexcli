package pokecache

import (
	"sync"
	"time"
)

type Cache struct {
	cacheMap map[string]cacheEntry
	mu       sync.Mutex
}

type cacheEntry struct {
	createdAt time.Time
	val       []byte
}

func NewCache(interval time.Duration) *Cache {
	newCache := Cache{
		cacheMap: map[string]cacheEntry{},
	}
	go newCache.reapLoop(interval)

	return &newCache
}

func (c *Cache) Add(key string, val []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.cacheMap[key] = cacheEntry{
		createdAt: time.Now(),
		val:       val,
	}

}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	val, exists := c.cacheMap[key]
	if exists {
		return val.val, exists
	}
	return nil, exists
}

func (c *Cache) reapLoop(interval time.Duration) {
	myTicker := time.NewTicker(interval)
	for range myTicker.C {
		c.mu.Lock()
		cutoff := time.Now().Add(-interval)
		for key, entry := range c.cacheMap {

			if entry.createdAt.Before(cutoff) {
				delete(c.cacheMap, key)
			}
		}
		c.mu.Unlock()
	}
}
