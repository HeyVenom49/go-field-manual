// Package sample is exercise 24.
package sample

import "math/rand/v2"

// Sample returns k different items of s in random order, using r so that the
// same seed always gives the same result. k larger than len(s) returns all of
// s, shuffled; k <= 0 returns none. s is not modified.
func Sample(r *rand.Rand, s []string, k int) []string {
	panic("TODO: picking r.IntN(len(s)) k times can repeat items; think shuffle")
}
