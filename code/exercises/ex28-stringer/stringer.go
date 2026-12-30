// Package stringer is exercise 28.
package stringer

import (
	"strconv"
	"strings"
)

// Stack is a stack of ints; the top is the last element.
type Stack []int

// String formats the stack like "[1 2 3]", bottom first.
func (s Stack) String() string {
	// fmt.Sprint(s) here would call String again, forever. Build the text
	// by hand (or format []int(s), which has no String method).
	parts := make([]string, len(s))
	for i, v := range s {
		parts[i] = strconv.Itoa(v)
	}
	return "[" + strings.Join(parts, " ") + "]"
}
