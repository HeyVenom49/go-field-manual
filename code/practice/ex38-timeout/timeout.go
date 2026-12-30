// Package timeout is exercise 38.
package timeout

import "time"

// WithTimeout runs f and returns its result with ok true, unless f takes
// longer than d: then it returns 0, false right away (f keeps running in the
// background, but its goroutine can still finish and exit).
func WithTimeout(f func() int, d time.Duration) (int, bool) {
	panic("TODO: select on a result channel and time.After (Topic 23)")
}
