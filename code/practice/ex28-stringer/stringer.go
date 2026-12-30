// Package stringer is exercise 28.
package stringer

// Stack is a stack of ints; the top is the last element.
type Stack []int

// String formats the stack like "[1 2 3]", bottom first.
func (s Stack) String() string {
	panic("TODO: careful, fmt.Sprint(s) in here calls String again")
}
