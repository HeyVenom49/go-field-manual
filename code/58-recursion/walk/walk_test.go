package walk

import (
	"slices"
	"testing"
)

func fixture() *Node {
	return &Node{Name: "root", Size: 4, Children: []*Node{
		{Name: "a", Size: 30, Children: []*Node{{Name: "x", Size: 200}}},
		{Name: "b", Size: 1000},
	}}
}

func TestTotalSize(t *testing.T) {
	if got := TotalSize(fixture()); got != 1234 {
		t.Fatalf("TotalSize = %d, want 1234", got)
	}
	if got := TotalSize(nil); got != 0 {
		t.Fatalf("TotalSize(nil) = %d, want 0", got)
	}
}

func TestPaths(t *testing.T) {
	want := []string{"root", "root/a", "root/a/x", "root/b"}
	if got := Paths(fixture()); !slices.Equal(got, want) {
		t.Fatalf("Paths = %q, want %q", got, want)
	}
}

func TestIterativeAgreesWithRecursive(t *testing.T) {
	// A 10 000-deep chain: fine for both, since goroutine stacks grow.
	chain := &Node{Name: "n0", Size: 1}
	for i, cur := 1, chain; i < 10_000; i++ {
		next := &Node{Name: "n", Size: 1}
		cur.Children = []*Node{next}
		cur = next
	}
	for _, n := range []*Node{fixture(), chain, nil} {
		if r, it := TotalSize(n), TotalSizeIter(n); r != it {
			t.Fatalf("TotalSize = %d but TotalSizeIter = %d", r, it)
		}
	}
	if got := TotalSizeIter(chain); got != 10_000 {
		t.Fatalf("TotalSizeIter(chain) = %d, want 10000", got)
	}
}
