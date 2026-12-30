package filter

import (
	"slices"
	"strings"
	"testing"
)

func TestFilterInts(t *testing.T) {
	in := []int{1, 2, 3, 4, 5, 6}
	got := Filter(in, func(n int) bool { return n%2 == 0 })
	if !slices.Equal(got, []int{2, 4, 6}) {
		t.Fatalf("got %v, want [2 4 6]", got)
	}
	if !slices.Equal(in, []int{1, 2, 3, 4, 5, 6}) {
		t.Fatalf("Filter modified its input: %v", in)
	}
}

func TestFilterStrings(t *testing.T) {
	got := Filter([]string{"go", "rust", "gleam"}, func(s string) bool { return strings.HasPrefix(s, "g") })
	if !slices.Equal(got, []string{"go", "gleam"}) {
		t.Fatalf("got %q, want [go gleam]", got)
	}
}

func TestFilterNothingKept(t *testing.T) {
	got := Filter([]int{1, 3}, func(n int) bool { return n > 10 })
	if got == nil || len(got) != 0 {
		t.Fatalf("got %#v, want an empty, non-nil slice", got)
	}
}
