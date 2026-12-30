// Package safedivide is exercise 35.
package safedivide

import "fmt"

// SafeDivide returns a / b. Instead of crashing when b is 0, it recovers the
// runtime panic and returns it as an error.
func SafeDivide(a, b int) (q int, err error) {
	defer func() {
		if r := recover(); r != nil {
			// Named results let the deferred function set the return values.
			q, err = 0, fmt.Errorf("safe divide: %v", r)
		}
	}()
	return a / b, nil // panics with "runtime error: integer divide by zero"
}
