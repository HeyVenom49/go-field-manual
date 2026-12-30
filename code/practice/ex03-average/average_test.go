package average

import "testing"

func TestAverage(t *testing.T) {
	cases := []struct {
		in   []int
		want float64
	}{
		{nil, 0},
		{[]int{}, 0},
		{[]int{4}, 4},
		{[]int{1, 2}, 1.5},
		{[]int{-1, -2}, -1.5},
		{[]int{1, 2, 3, 4}, 2.5},
	}
	for _, tc := range cases {
		if got := Average(tc.in); got != tc.want {
			t.Errorf("Average(%v) = %v, want %v", tc.in, got, tc.want)
		}
	}
}
