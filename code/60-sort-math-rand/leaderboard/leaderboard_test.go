package leaderboard

import (
	"slices"
	"testing"
)

func names(ps []Player) []string {
	out := make([]string, len(ps))
	for i, p := range ps {
		out[i] = p.Name
	}
	return out
}

func TestRank(t *testing.T) {
	in := []Player{
		{Name: "ravi", Score: 90, JoinedAt: 3},
		{Name: "asha", Score: 120, JoinedAt: 5},
		{Name: "zoe", Score: 90, JoinedAt: 1}, // ties ravi on score, joined earlier
		{Name: "ben", Score: 90, JoinedAt: 3}, // ties ravi on score and JoinedAt: name decides
		{Name: "li", Score: 150, JoinedAt: 9},
		{Name: "omar", Score: 10, JoinedAt: 0},
	}
	before := slices.Clone(in)
	got := names(Rank(in))
	want := []string{"li", "asha", "zoe", "ben", "ravi", "omar"}
	if !slices.Equal(got, want) {
		t.Fatalf("Rank = %v, want %v", got, want)
	}
	if !slices.Equal(in, before) {
		t.Fatalf("Rank modified its input: %v", in)
	}
}

func TestRankEmpty(t *testing.T) {
	got := Rank(nil)
	if got == nil || len(got) != 0 {
		t.Fatalf("Rank(nil) = %#v, want an empty non-nil slice", got)
	}
}
