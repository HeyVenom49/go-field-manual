package topn

import (
	"slices"
	"testing"
)

func TestTopN(t *testing.T) {
	scores := map[string]int{"asha": 90, "ravi": 75, "zoe": 90, "ben": 60, "li": 99}
	cases := []struct {
		n    int
		want []string
	}{
		{3, []string{"li", "asha", "zoe"}},
		{1, []string{"li"}},
		{10, []string{"li", "asha", "zoe", "ravi", "ben"}},
		{0, []string{}},
		{-1, []string{}},
	}
	for _, tc := range cases {
		got := TopN(scores, tc.n)
		if got == nil || !slices.Equal(got, tc.want) {
			t.Errorf("TopN(scores, %d) = %q, want %q", tc.n, got, tc.want)
		}
	}
}
