package pokeapi

import "time"

type CacheEntry struct {
	Data []byte
	Timestamp time.Time
}

type Cache struct {
	store map[string]CacheEntry
}

func NewCache() *Cache {
	return &Cache{store: make(map[string]CacheEntry)}
}

func (c *Cache) Get(url string) ([]byte, bool) {
	v, ok := c.store[url]
	return v.Data, ok
}

func (c *Cache) Set(url string, data []byte) {
	c.store[url] = CacheEntry {
		Data: data,
		Timestamp: time.Now(),
	}
}
