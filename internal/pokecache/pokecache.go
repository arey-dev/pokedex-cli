package pokecache

import (
	"time"
	"sync"
)

type CacheEntry struct {
	createdAt time.Time
	val 			[]byte
}

type Cache struct {
	Items map[string]CacheEntry
	mu		sync.Mutex
}

func (c *Cache) Add(key string, val []byte) {
	c.mu.Lock()

	c.Items[key] = CacheEntry{
		createdAt: time.Now(),
		val: val,
	}

	c.mu.Unlock()
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	val, ok := c.Items[key]

	if !ok {
		return nil, false
	} 

	return val.val, true
}

func (c *Cache) reapLoop(interval time.Duration, done chan bool) {
	ticker := time.NewTicker(interval)
	
	for {
		select {
		case <-done:
			return
		case <-ticker.C:
			for key, val := range c.Items {
				c.mu.Lock()
				if time.Since(val.createdAt) >= interval {
					delete(c.Items, key)
				}
				c.mu.Unlock()
			}
		}
	}

}

func NewCache(interval time.Duration) Cache {
	cache := Cache{
		Items: make(map[string]CacheEntry),
	}

	done := make(chan bool)

	go cache.reapLoop(interval, done)

	return cache
}


