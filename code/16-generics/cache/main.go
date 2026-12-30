// A generic type: a typed, concurrency-safe in-memory cache.
package main

import (
	"fmt"
	"sync"
)

type Cache[K comparable, V any] struct {
	mu   sync.RWMutex
	data map[K]V
}

func NewCache[K comparable, V any]() *Cache[K, V] {
	return &Cache[K, V]{data: make(map[K]V)}
}

// Methods use the type's parameters; they can't declare new ones of their own.
func (c *Cache[K, V]) Set(key K, val V) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.data[key] = val
}

func (c *Cache[K, V]) Get(key K) (V, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	v, ok := c.data[key]
	return v, ok
}

type Session struct {
	UserID int
	Role   string
}

func main() {
	sessions := NewCache[string, Session]()
	sessions.Set("tok_abc", Session{UserID: 7, Role: "admin"})

	if s, ok := sessions.Get("tok_abc"); ok {
		fmt.Println("user", s.UserID, "role", s.Role) // s is a Session: no type assertion
	}
	_, ok := sessions.Get("tok_zzz")
	fmt.Println("missing token found?", ok)

	rates := NewCache[int, float64]() // same code, different types
	rates.Set(429, 0.5)
	r, _ := rates.Get(429)
	fmt.Println("rate:", r)
}
