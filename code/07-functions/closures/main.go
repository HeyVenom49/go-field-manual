// A closure is a function that remembers variables from where it was created.
package main

import (
	"fmt"
	"strings"
)

// newIDGenerator returns a function; each generator keeps its own counter alive.
func newIDGenerator(prefix string) func() string {
	n := 0
	return func() string {
		n++ // the closure captures n by reference, not a copy
		return fmt.Sprintf("%s-%03d", prefix, n)
	}
}

// withLogging wraps any handler: the same shape as HTTP middleware.
func withLogging(name string, next func(string) string) func(string) string {
	return func(in string) string {
		fmt.Println("  ->", name, "called with", in)
		out := next(in)
		fmt.Println("  <-", name, "returned", out)
		return out
	}
}

func main() {
	orderID := newIDGenerator("ORD")
	invoiceID := newIDGenerator("INV")
	fmt.Println(orderID(), orderID(), invoiceID(), orderID())

	shout := withLogging("shout", strings.ToUpper)
	fmt.Println("result:", shout("hello"))
}
