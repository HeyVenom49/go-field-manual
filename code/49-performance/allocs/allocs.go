// Package allocs pairs common code with its lower-allocation version.
// Fewer allocations means less GC work, usually the biggest Go perf win.
package allocs

import "strings"

// JoinNaive builds a string with +=, copying the whole string each time.
func JoinNaive(parts []string) string {
	s := ""
	for i, p := range parts {
		if i > 0 {
			s += ","
		}
		s += p
	}
	return s
}

// JoinBuilder sizes one buffer up front and writes into it.
func JoinBuilder(parts []string) string {
	n := len(parts)
	for _, p := range parts {
		n += len(p)
	}
	var b strings.Builder
	b.Grow(n)
	for i, p := range parts {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(p)
	}
	return b.String()
}

// SquaresAppend grows the slice as it goes: several reallocations.
func SquaresAppend(n int) []int {
	var out []int
	for i := range n {
		out = append(out, i*i)
	}
	return out
}

// SquaresPrealloc allocates exactly once.
func SquaresPrealloc(n int) []int {
	out := make([]int, 0, n)
	for i := range n {
		out = append(out, i*i)
	}
	return out
}

// CountNoHint lets the map grow and rehash as it fills.
func CountNoHint(words []string) map[string]int {
	m := map[string]int{}
	for _, w := range words {
		m[w]++
	}
	return m
}

// CountHint tells make how many keys to expect.
func CountHint(words []string) map[string]int {
	m := make(map[string]int, len(words))
	for _, w := range words {
		m[w]++
	}
	return m
}

type Point struct{ X, Y int }

// NewPoint returns a pointer, so the Point escapes to the heap.
func NewPoint(x, y int) *Point { return &Point{x, y} }

// MakePoint returns a value, which stays on the caller's stack.
func MakePoint(x, y int) Point { return Point{x, y} }
