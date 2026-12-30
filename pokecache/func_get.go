package pokecache

func (c *Cache) Get(key string) ([]byte, bool) {
	c.Mutex.RLock()
	defer c.Mutex.RUnlock()
	value, ok := c.Dane[key]
	if !ok {
		return nil, false
	}
	return value.val, true
}
