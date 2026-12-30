package patterns

import (
	"fmt"
	"testing"
)

func TestPermutations(t *testing.T) {
	tests := []struct {
		in   []int
		want string
	}{
		{[]int{1, 2, 3}, "[[1 2 3] [1 3 2] [2 1 3] [2 3 1] [3 1 2] [3 2 1]]"},
		{[]int{0, 1}, "[[0 1] [1 0]]"},
		{[]int{7}, "[[7]]"},
		{nil, "[[]]"}, // one way to arrange nothing
	}
	for _, tt := range tests {
		if got := fmt.Sprint(Permutations(tt.in)); got != tt.want {
			t.Errorf("Permutations(%v) = %s, want %s", tt.in, got, tt.want)
		}
	}
}

func TestPermutationsDoNotAlias(t *testing.T) {
	ps := Permutations([]int{1, 2, 3})
	ps[0][0] = 99 // each result must be its own slice
	if ps[1][0] == 99 {
		t.Fatal("permutations share a backing array")
	}
}
