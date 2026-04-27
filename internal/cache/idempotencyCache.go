package cache

import (
	"sync"
)

type CacheItem struct {
	Response []byte
	Status   string
}

type IdemCache struct {
	mu    sync.RWMutex
	store map[string]CacheItem
}

func NewIdemCache() *IdemCache {
	return &IdemCache{
		store: make(map[string]CacheItem),
	}
}

func (c *IdemCache) Get(key string) (CacheItem, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	val, ok := c.store[key]
	return val, ok
}

func (c *IdemCache) Set(key string, value CacheItem) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.store[key] = value
}
