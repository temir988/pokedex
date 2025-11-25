package pokecache

import (
	"sync"
	"time"
)

type Cache struct {
	data map[string]cacheEntry
	mu   *sync.Mutex
}

type cacheEntry struct {
	createdAt time.Time
	val       []byte
}

func (c Cache) Add(key string, val []byte) {
	entry := cacheEntry{
		createdAt: time.Now(),
		val:       val,
	}
	c.mu.Lock()
	c.data[key] = entry
	c.mu.Unlock()
}

func (c Cache) Get(key string) ([]byte, bool) {
	c.mu.Lock()
	entry, ok := c.data[key]
	c.mu.Unlock()
	return entry.val, ok
}

func (c Cache) reapLoop(t time.Time) {
	for key, entry := range c.data {
		c.mu.Lock()
		passed := time.Since(entry.createdAt)

		if passed > time.Since(t) {
			delete(c.data, key)
		}
		c.mu.Unlock()
	}
}

func NewCache(interval time.Duration) Cache {
	ticker := time.NewTicker(interval)

	c := Cache{
		mu:   &sync.Mutex{},
		data: make(map[string]cacheEntry),
	}

	go func() {
		for t := range ticker.C { // wait for each tick

			// time.Since(entry.createdAt)
			c.reapLoop(t)
		}
	}()

	return c
}
