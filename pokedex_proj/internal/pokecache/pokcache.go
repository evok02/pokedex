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
	cacheMap map[string]cacheEntry
	mu sync.Mutex
}

func NewCache(interval time.Duration) *Cache{
	c := Cache{cacheMap: make(map[string]cacheEntry)}	
	c.reapLoop(interval)
	return &c
}

func (c *Cache) Add(key string, val []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.cacheMap[key] = cacheEntry{createdAt: time.Now(), val: val}
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if cacheEntry, ok := c.cacheMap[key]; ok {
		return cacheEntry.val, true
	} else {
		return []byte{}, false
	}
}

func (c *Cache) reapLoop(interval time.Duration) {
	ticker := time.NewTicker(interval)
	go func(){
		for t := range ticker.C {
			c.mu.Lock()
			for key := range c.cacheMap{
				if t.Sub(c.cacheMap[key].createdAt) > interval{
					delete(c.cacheMap, key)
				}
			}
			c.mu.Unlock()
		}
	}()
}
