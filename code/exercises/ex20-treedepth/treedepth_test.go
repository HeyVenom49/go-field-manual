package treedepth

import "testing"

func TestDepth(t *testing.T) {
	leaf := func(v int) *Node { return &Node{Val: v} }
	deep := &Node{Val: 1, Children: []*Node{
		leaf(2),
		{Val: 3, Children: []*Node{
			{Val: 4, Children: []*Node{leaf(5)}},
		}},
		leaf(6),
	}}
	cases := []struct {
		name string
		n    *Node
		want int
	}{
		{"nil", nil, 0},
		{"single node", leaf(1), 1},
		{"one level of children", &Node{Val: 1, Children: []*Node{leaf(2), leaf(3)}}, 2},
		{"uneven branches", deep, 4},
	}
	for _, tc := range cases {
		if got := Depth(tc.n); got != tc.want {
			t.Errorf("%s: Depth = %d, want %d", tc.name, got, tc.want)
		}
	}
}
