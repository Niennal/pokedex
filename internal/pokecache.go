package pokecache

import (
	"log"
	"sync"
	"time"
)

type cacheEntry struct {
	createdAt time.Time
	val       []byte
}
type Cache struct {
	m  map[string]cacheEntry
	mu sync.Mutex
}

func NewCache(interval time.Duration) *Cache {
	ticker := time.NewTicker(interval)
	m := map[string]cacheEntry{}
	c := &Cache{
		m,
		sync.Mutex{},
	}
	go func() {
		for range ticker.C {
			c.reapLoop(5 * time.Minute)
		}
	}()
	return c
}
func (c *Cache) Add(key string, value []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.m[key] = cacheEntry{
		createdAt: time.Now(),
		val:       value,
	}
	log.Println("data added to the cache")
}
func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	log.Println("cache has been read")
	value, ok := c.m[key]
	if ok {
		log.Println("data read from cache")
	}
	return value.val, ok
}

func (c *Cache) reapLoop(interval time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for i, v := range c.m {
		if time.Since(v.createdAt) > interval {
			delete(c.m, i)
			log.Println("value removed from the cache")
		}
	}
}
