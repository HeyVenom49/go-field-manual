// Package filter is exercise 30.
package filter

// Filter returns a new slice with the elements of s for which keep returns
// true, in order. s is not modified; the result is never nil.
func Filter[T any](s []T, keep func(T) bool) []T {
	out := make([]T, 0) // a new backing array: never write into s
	for _, v := range s {
		if keep(v) {
			out = append(out, v)
		}
	}
	return out
}
