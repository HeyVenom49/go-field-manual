package patterns

import (
	"slices"
	"testing"
)

func TestMergeIntervals(t *testing.T) {
	tests := []struct {
		in, want [][2]int
	}{
		{[][2]int{{1, 3}, {2, 6}, {8, 10}, {15, 18}}, [][2]int{{1, 6}, {8, 10}, {15, 18}}},
		{[][2]int{{1, 4}, {4, 5}}, [][2]int{{1, 5}}},                 // touching intervals merge
		{[][2]int{{5, 7}, {1, 2}, {2, 3}}, [][2]int{{1, 3}, {5, 7}}}, // unsorted input
		{[][2]int{{1, 10}, {2, 3}}, [][2]int{{1, 10}}},               // contained
		{nil, nil},
	}
	for _, tt := range tests {
		in := slices.Clone(tt.in)
		if got := MergeIntervals(in); !slices.Equal(got, tt.want) {
			t.Errorf("MergeIntervals(%v) = %v, want %v", tt.in, got, tt.want)
		}
	}
}
