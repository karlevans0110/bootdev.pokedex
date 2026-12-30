package pokecache

import "time"

func NewCache(interval time.Duration) *Cache {
	cache := &Cache{
		Dane: make(map[string]cacheEntry),
	}
	go cache.reapLoop(interval)
	return cache
}
