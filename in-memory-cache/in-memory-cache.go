package main

import (
	"fmt"
	"sync"
)

type Cache struct {
	m     sync.RWMutex
	cache map[string]string
}

func NewCache() *Cache {
	return &Cache{
		cache: make(map[string]string),
	}
}

func (c *Cache) Set(key string, value string) {
	c.m.Lock()
	defer c.m.Unlock()
	c.cache[key] = value
}

func (c *Cache) Get(key string) (string, bool) {
	c.m.RLock()
	defer c.m.Unlock()
	if v, ok := c.cache[key]; ok {
		return v, true
	} else {
		return "", false
	}
}

func (c *Cache) Delete(key string) {
	c.m.Lock()
	defer c.m.Unlock()
	delete(c.cache, key)
}

func (c *Cache) Size() int {
	c.m.Lock()
	defer c.m.Unlock()
	return len(c.cache)
}

func main() {
	cache := NewCache()
	var wg sync.WaitGroup

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 10000; j++ {
				key := fmt.Sprintf("%d", j)
				cache.Set(key, "value")
			}
		}()
	}

	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()

			for j := 0; j < 10000; j++ {
				key := fmt.Sprintf("%d", j)
				cache.Get(key)
			}
		}()
	}

	wg.Wait()
}
