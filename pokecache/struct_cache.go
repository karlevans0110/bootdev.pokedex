package pokecache

import (
	"sync"
	"time"
)

type Cache struct {
	Mutex sync.RWMutex
	Dane  map[string]cacheEntry
}

type cacheEntry struct {
	createdAt time.Time
	val       []byte
}
