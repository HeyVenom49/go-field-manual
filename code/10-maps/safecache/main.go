// Maps are not safe for concurrent writes. Protect them with a mutex.
package main

import (
	"fmt"
	"sync"
)

type Cache struct {
	mu   sync.RWMutex
	data map[string]int
}

func NewCache() *Cache { return &Cache{data: make(map[string]int)} }

func (c *Cache) Incr(key string) {
	c.mu.Lock() // exclusive lock for writers
	defer c.mu.Unlock()
	c.data[key]++
}

func (c *Cache) Get(key string) int {
	c.mu.RLock() // many readers may hold RLock at once
	defer c.mu.RUnlock()
	return c.data[key]
}

func main() {
	c := NewCache()
	var wg sync.WaitGroup
	for range 100 { // 100 goroutines, like 100 concurrent HTTP requests
		wg.Go(func() { // Go 1.25+: Add(1) + go + Done in one call
			for range 10 {
				c.Incr("page_views")
			}
		})
	}
	wg.Wait()
	fmt.Println("page_views:", c.Get("page_views")) // always 1000

	// Without the mutex the runtime would detect it and crash the whole process:
	// "fatal error: concurrent map writes" (this cannot be recovered).
}
