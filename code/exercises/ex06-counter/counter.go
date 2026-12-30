// Package counter is exercise 06.
package counter

// NewCounter returns two closures over the same hidden count: inc adds one
// and returns the new value, get returns the current value. Each call to
// NewCounter makes an independent counter.
func NewCounter() (inc func() int, get func() int) {
	n := 0 // captured by both closures; lives as long as they do
	inc = func() int {
		n++
		return n
	}
	get = func() int { return n }
	return inc, get
}
