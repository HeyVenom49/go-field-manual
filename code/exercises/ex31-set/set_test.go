package set

import (
	"slices"
	"testing"
)

func TestSetInts(t *testing.T) {
	s := NewSet(3, 1, 3)
	s.Add(2)
	s.Add(1)
	if s.Len() != 3 {
		t.Fatalf("Len() = %d, want 3 (duplicates count once)", s.Len())
	}
	if !s.Has(2) || s.Has(5) {
		t.Fatalf("Has(2) = %t, Has(5) = %t; want true, false", s.Has(2), s.Has(5))
	}
	if got := s.Items(); !slices.Equal(got, []int{1, 2, 3}) {
		t.Fatalf("Items() = %v, want [1 2 3]", got)
	}
}

func TestSetStrings(t *testing.T) {
	s := NewSet[string]()
	if s.Len() != 0 || len(s.Items()) != 0 {
		t.Fatal("an empty set should have no items")
	}
	s.Add("pear")
	s.Add("apple")
	if got := s.Items(); !slices.Equal(got, []string{"apple", "pear"}) {
		t.Fatalf("Items() = %q, want [apple pear]", got)
	}
}
