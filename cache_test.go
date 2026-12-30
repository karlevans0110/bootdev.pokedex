package main

import (
	"bootdotdev/pokedexcli/pokecache"
	"testing"
	"time"
)

func TestCache(t *testing.T) {
	cache := pokecache.NewCache(5 * time.Second)
	cache.Add("key1", []byte("value1"))
	value, ok := cache.Get("key1")
	if !ok {
		t.Errorf("Expected value for key1")
	}
	if string(value) != "value1" {
		t.Errorf("Expected 'value1', got '%s'", string(value))
	}
}
