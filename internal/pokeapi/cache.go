package pokeapi

import (
	"time"
	"sync"
)

const DEFAULT_CACHE_INTERVAL = time.Minute;

type CacheEntry struct {
	Data []byte
	CreatedAt time.Time
}

type Cacher interface {
	Get(key string) ([] byte, bool)
	Set(key string, data []byte) 
	SetInterval(time.Duration) 
	Close()
}

type Cache struct {
	mu 				sync.Mutex
	entries 		map[string]CacheEntry
	interval	time.Duration
	ticker 		*time.Ticker
	doneChan 	chan struct{}	
}

func NewCache() *Cache {
	c := &Cache{
		entries: make(map[string]CacheEntry),
		interval: DEFAULT_CACHE_INTERVAL,
		ticker: time.NewTicker(DEFAULT_CACHE_INTERVAL),
		doneChan: make(chan struct{}),
	}
	go c.reapLoop()

	return c
}

func (c *Cache) SetInterval(d time.Duration) {
	c.mu.Lock()
	c.interval = d;
	c.ticker = time.NewTicker(d)
	c.mu.Unlock()
}

func (c *Cache) Get(url string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	entry, found := c.entries[url]
	if !found {
		return nil, false
	}
	return entry.Data, true
}

func (c *Cache) Set(url string, data []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.entries[url] = CacheEntry {
		Data: data,
		CreatedAt: time.Now(),
	}
}

func (c *Cache) Close() {
	close(c.doneChan)
	c.ticker.Stop()
}

func (c *Cache) reapLoop() {
	for {
		select {
		case <- c.ticker.C:
			c.reap()
		case <- c.doneChan:
			return //exit safely
		}
	}
}

func (c *Cache) reap() {
	c.mu.Lock()
	defer c.mu.Unlock()

	expireBefore := time.Now().Add(-c.interval)

	for key, entry := range c.entries {
		if entry.CreatedAt.Before(expireBefore){
			delete(c.entries,key)
		}
	}
}
