package pokecache

import "time"

func (c *Cache) Add(key string, value []byte) {
	c.Mutex.Lock()
	defer c.Mutex.Unlock()
	c.Dane[key] = cacheEntry{
		createdAt: time.Now(),
		val:       value,
	}
}
