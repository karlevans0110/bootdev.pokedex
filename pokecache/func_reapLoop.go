package pokecache

import "time"

func (c *Cache) reapLoop(interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for range ticker.C {
		c.Mutex.Lock()
		for key, entry := range c.Dane {
			if time.Since(entry.createdAt) > interval {
				delete(c.Dane, key)
			}
		}
		c.Mutex.Unlock()
	}
}
