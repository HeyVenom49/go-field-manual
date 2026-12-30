// Package parseage is exercise 33.
package parseage

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// ErrNegative is returned for ages below zero. Callers check it with errors.Is.
var ErrNegative = errors.New("age is negative")

// ParseAge parses an age, ignoring surrounding spaces. A non-number returns
// an error wrapping strconv's error; a negative number wraps ErrNegative.
func ParseAge(s string) (int, error) {
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		return 0, fmt.Errorf("parse age %q: %w", s, err)
	}
	if n < 0 {
		return 0, fmt.Errorf("parse age %q: %w", s, ErrNegative)
	}
	return n, nil
}
