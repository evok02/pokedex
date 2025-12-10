package pokecache

import (
	"time"
	"sync"
)


type cacheEntry struct {
	createdAt time.Time
	val []byte
}

type Cache struct {
	cache map[string]cacheEntry
	mu sync.Mutex
}

func NewCache(interval time.Duration) *Cache{
	c := Cache{cache: make(map[string]cacheEntry)}	
	c.reapLoop(interval)
	return &c
}

func (c *Cache) Add(key string, val []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.cache[key] = cacheEntry{createdAt: time.Now(), val: val}
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if cacheEntry, ok := c.cache[key]; ok {
		return cacheEntry.val, true
	} else {
		return []byte{}, false
	}
}

func (c *Cache) reapLoop(interval time.Duration) {
	ticker := time.NewTicker(interval)
	go func(){
		t := <-ticker.C
		for key := range c.cache{
			if t.Sub(c.cache[key].createdAt) > interval{
				c.mu.Lock()
				delete(c.cache, key)
				c.mu.Unlock()
			}
		}
	}()
}
