// Package swap is exercise 14.
package swap

// Swap exchanges the values that a and b point to.
func Swap(a, b *int) {
	*a, *b = *b, *a // both right-hand values are read before either is assigned
}
