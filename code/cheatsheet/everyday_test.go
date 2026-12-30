package cheatsheet

import (
	"slices"
	"testing"
	"time"
)

var _ = []any{printVerbs, readLines}

func TestEverydayBasics(t *testing.T) {
	s, due, next, err := timeLayouts()
	if err != nil || s != "29 Dec 2026 00:00" || due.Format(time.TimeOnly) != "01:30:00" || next.Format(time.DateOnly) != "2027-01-29" {
		t.Fatalf("timeLayouts = %q %v %v %v", s, due, next, err)
	}

	tree := &TreeNode{Val: 1, Left: &TreeNode{Val: 2, Right: &TreeNode{Val: 3}}}
	if depth(tree) != 3 || depth(nil) != 0 {
		t.Fatalf("depth = %d", depth(tree))
	}

	n, b, m, err := parseBits("refund ORD-42 now")
	if err != nil || n != 255 || !b || !slices.Equal(m, []string{"ORD-42", "42"}) {
		t.Fatalf("parseBits = %d %t %q %v", n, b, m, err)
	}
	if _, _, m, _ := parseBits("nothing here"); m != nil {
		t.Fatalf("no match should give nil, got %q", m)
	}

	ps := []Player{{"zoe", 90}, {"li", 99}, {"asha", 90}}
	rank(ps)
	if ps[0].Name != "li" || ps[1].Name != "asha" || ps[2].Name != "zoe" {
		t.Fatalf("rank = %v", ps)
	}

	roll, seeded, token := randoms()
	_, seeded2, _ := randoms()
	if roll < 1 || roll > 6 || seeded != seeded2 || len(token) != 26 {
		t.Fatalf("randoms = %d %d %d %q", roll, seeded, seeded2, token)
	}
}
