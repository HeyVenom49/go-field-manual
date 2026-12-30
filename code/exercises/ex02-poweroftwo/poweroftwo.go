// Package poweroftwo is exercise 02.
package poweroftwo

// IsPowerOfTwo reports whether n is 1, 2, 4, 8, ... Zero and negative numbers
// are not powers of two.
func IsPowerOfTwo(n int) bool {
	// A power of two has exactly one bit set; n-1 flips that bit and sets
	// every bit below it, so n & (n-1) clears the only set bit.
	return n > 0 && n&(n-1) == 0
}
