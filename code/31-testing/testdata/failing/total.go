// Package failing is deliberately buggy, to show what a failing test prints.
// It lives under testdata/ so `go test ./...` skips it.
package failing

// Total should add the line items, but it forgets the last one.
func Total(items []int) int {
	sum := 0
	for i := 0; i < len(items)-1; i++ { // BUG: off by one
		sum += items[i]
	}
	return sum
}
