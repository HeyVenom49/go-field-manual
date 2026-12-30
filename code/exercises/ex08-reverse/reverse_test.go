package reverse

import (
	"slices"
	"testing"
)

func TestReverse(t *testing.T) {
	cases := []struct{ in, want []int }{
		{[]int{}, []int{}},
		{[]int{1}, []int{1}},
		{[]int{1, 2}, []int{2, 1}},
		{[]int{1, 2, 3}, []int{3, 2, 1}},
		{[]int{1, 2, 3, 4}, []int{4, 3, 2, 1}},
	}
	for _, tc := range cases {
		s := slices.Clone(tc.in)
		Reverse(s) // in place: no return value
		if !slices.Equal(s, tc.want) {
			t.Errorf("Reverse(%v) left %v, want %v", tc.in, s, tc.want)
		}
	}
}

func TestReverseNil(t *testing.T) {
	Reverse(nil) // must not panic
}
