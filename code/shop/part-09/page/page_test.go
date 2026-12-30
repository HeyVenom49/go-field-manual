package page

import (
	"slices"
	"testing"
)

func nums(n int) []int {
	out := make([]int, n)
	for i := range out {
		out[i] = i
	}
	return out
}

func TestOf(t *testing.T) {
	p := Of(nums(45), 40, 20)
	if len(p.Items) != 5 || p.Total != 45 || p.Offset != 40 || p.Limit != 20 {
		t.Errorf("Of(45, 40, 20) = %+v", p)
	}
	if p := Of(nums(45), 0, 0); p.Limit != 20 || len(p.Items) != 20 {
		t.Errorf("limit 0: Limit=%d items=%d, want 20 20", p.Limit, len(p.Items))
	}
	if p := Of(nums(500), 0, 500); p.Limit != 100 || len(p.Items) != 100 {
		t.Errorf("limit 500: Limit=%d, want 100", p.Limit)
	}
	if p := Of(nums(45), 99, 20); len(p.Items) != 0 || p.Total != 45 {
		t.Errorf("offset past the end: %+v, want no items and Total 45", p)
	}
	if p := Of(nums(5), -3, 2); p.Offset != 0 || !slices.Equal(p.Items, []int{0, 1}) {
		t.Errorf("negative offset: %+v, want offset 0", p)
	}
	if p := Of([]string{"a", "b"}, 0, 10); !slices.Equal(p.Items, []string{"a", "b"}) {
		t.Errorf("strings: %+v", p) // the same code works for any type
	}
}

func TestFilter(t *testing.T) {
	even := Filter(nums(7), func(n int) bool { return n%2 == 0 })
	if !slices.Equal(even, []int{0, 2, 4, 6}) {
		t.Errorf("Filter even = %v", even)
	}
}
