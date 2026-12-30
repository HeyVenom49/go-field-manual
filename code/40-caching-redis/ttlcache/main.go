// An in-process cache-aside TTL cache, generic over value type. The clock is
// injectable so expiry can be shown (and tested) without sleeping.
package main

import (
	"fmt"
	"sync"
	"time"
)

type entry[V any] struct {
	val     V
	expires time.Time
}

type Cache[K comparable, V any] struct {
	mu   sync.RWMutex
	data map[K]entry[V]
	ttl  time.Duration
	now  func() time.Time

	hits, misses int
}

func New[K comparable, V any](ttl time.Duration, now func() time.Time) *Cache[K, V] {
	return &Cache[K, V]{data: map[K]entry[V]{}, ttl: ttl, now: now}
}

// GetOrLoad is cache-aside: look in the cache, otherwise load from the source
// of truth and remember the result for ttl.
func (c *Cache[K, V]) GetOrLoad(key K, load func(K) (V, error)) (V, error) {
	c.mu.RLock()
	e, ok := c.data[key]
	c.mu.RUnlock()
	if ok && c.now().Before(e.expires) {
		c.mu.Lock()
		c.hits++
		c.mu.Unlock()
		return e.val, nil
	}
	v, err := load(key)
	if err != nil {
		var zero V
		return zero, err // don't cache errors (or cache them briefly, on purpose)
	}
	c.mu.Lock()
	c.misses++
	c.data[key] = entry[V]{val: v, expires: c.now().Add(c.ttl)}
	c.mu.Unlock()
	return v, nil
}

// Invalidate drops a key after the source of truth changes.
func (c *Cache[K, V]) Invalidate(key K) {
	c.mu.Lock()
	delete(c.data, key)
	c.mu.Unlock()
}

func main() {
	clock := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	cache := New[int, string](time.Minute, func() time.Time { return clock })

	db := map[int]string{42: "Kettle ₹1499"}
	dbCalls := 0
	load := func(id int) (string, error) {
		dbCalls++
		return db[id], nil
	}

	get := func(label string) {
		v, _ := cache.GetOrLoad(42, load)
		fmt.Printf("%-28s → %-14q db calls so far: %d\n", label, v, dbCalls)
	}
	get("first request (miss)")
	get("second request (hit)")
	clock = clock.Add(30 * time.Second)
	get("30s later (still fresh)")

	db[42] = "Kettle ₹1299" // price drop in the database…
	get("after DB update (stale!)")
	cache.Invalidate(42) // …so writes must invalidate
	get("after invalidation")

	clock = clock.Add(2 * time.Minute)
	get("2 min later (expired)")
	fmt.Printf("hits=%d misses=%d\n", cache.hits, cache.misses)
}
