// Package parseage is exercise 33.
package parseage

import "errors"

// ErrNegative is returned for ages below zero. Callers check it with errors.Is.
var ErrNegative = errors.New("age is negative")

// ParseAge parses an age, ignoring surrounding spaces. A non-number returns
// an error wrapping strconv's error; a negative number wraps ErrNegative.
func ParseAge(s string) (int, error) {
	panic("TODO: fmt.Errorf with %w keeps errors.Is working (Topic 19)")
}
