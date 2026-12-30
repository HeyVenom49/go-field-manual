// Package timeout is exercise 38.
package timeout

import "time"

// WithTimeout runs f and returns its result with ok true, unless f takes
// longer than d: then it returns 0, false right away (f keeps running in the
// background, but its goroutine can still finish and exit).
func WithTimeout(f func() int, d time.Duration) (int, bool) {
	// Buffered: if we've already timed out, the goroutine's send still
	// succeeds and the goroutine exits instead of blocking forever.
	result := make(chan int, 1)
	go func() { result <- f() }()
	select {
	case v := <-result:
		return v, true
	case <-time.After(d):
		return 0, false
	}
}
