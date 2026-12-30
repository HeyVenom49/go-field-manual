package evens

import (
	"slices"
	"testing"
)

func TestEvens(t *testing.T) {
	if got := slices.Collect(Evens(10)); !slices.Equal(got, []int{0, 2, 4, 6, 8}) {
		t.Fatalf("Evens(10) = %v, want [0 2 4 6 8]", got)
	}
	if got := slices.Collect(Evens(1)); !slices.Equal(got, []int{0}) {
		t.Fatalf("Evens(1) = %v, want [0]", got)
	}
	if got := slices.Collect(Evens(0)); len(got) != 0 {
		t.Fatalf("Evens(0) = %v, want nothing", got)
	}
}

// If the iterator ignores yield's false result, Go panics:
// "range function continued iteration after function for loop body returned false".
func TestEvensStopsOnBreak(t *testing.T) {
	var got []int
	for n := range Evens(1_000_000) {
		if n > 4 {
			break
		}
		got = append(got, n)
	}
	if !slices.Equal(got, []int{0, 2, 4}) {
		t.Fatalf("got %v, want [0 2 4]", got)
	}
}
