// Package safedivide is exercise 35.
package safedivide

// SafeDivide returns a / b. Instead of crashing when b is 0, it recovers the
// runtime panic and returns it as an error.
func SafeDivide(a, b int) (q int, err error) {
	panic("TODO: let a / b panic, and recover() in a deferred func (Topic 20)")
}
