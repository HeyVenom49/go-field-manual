// Package safecounter is exercise 39.
package safecounter

// SafeCounter counts by key and is safe to use from many goroutines. The zero
// value is ready to use. Don't copy a SafeCounter after first use.
type SafeCounter struct {
	// TODO: a sync.Mutex and a map
}

// Inc adds one to key's count.
func (c *SafeCounter) Inc(key string) { panic("TODO") }

// Value returns key's count (0 if it was never incremented).
func (c *SafeCounter) Value(key string) int {
	panic("TODO: reads need the lock too; run go test -race")
}
