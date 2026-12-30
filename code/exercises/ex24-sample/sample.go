// Package sample is exercise 24.
package sample

import (
	"math/rand/v2"
	"slices"
)

// Sample returns k different items of s in random order, using r so that the
// same seed always gives the same result. k larger than len(s) returns all of
// s, shuffled; k <= 0 returns none. s is not modified.
func Sample(r *rand.Rand, s []string, k int) []string {
	out := slices.Clone(s) // shuffle a copy, never the caller's slice
	r.Shuffle(len(out), func(i, j int) { out[i], out[j] = out[j], out[i] })
	return out[:max(0, min(k, len(out)))]
}
