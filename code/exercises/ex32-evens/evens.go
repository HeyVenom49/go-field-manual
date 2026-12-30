// Package evens is exercise 32.
package evens

import "iter"

// Evens yields the even numbers n with 0 <= n < limit, in order, and stops
// as soon as the caller's loop breaks.
func Evens(limit int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for n := 0; n < limit; n += 2 {
			if !yield(n) { // false means the loop body broke or returned
				return
			}
		}
	}
}
