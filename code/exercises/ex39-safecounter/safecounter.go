// Package safecounter is exercise 39.
package safecounter

import "sync"

// SafeCounter counts by key and is safe to use from many goroutines. The zero
// value is ready to use. Don't copy a SafeCounter after first use.
type SafeCounter struct {
	mu     sync.Mutex
	counts map[string]int
}

// Inc adds one to key's count.
func (c *SafeCounter) Inc(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.counts == nil {
		c.counts = make(map[string]int) // lazy init keeps the zero value useful
	}
	c.counts[key]++
}

// Value returns key's count (0 if it was never incremented).
func (c *SafeCounter) Value(key string) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.counts[key] // reading a nil map is fine
}
