// Package treedepth is exercise 20.
package treedepth

// Node is a tree node with any number of children.
type Node struct {
	Val      int
	Children []*Node
}

// Depth returns the number of nodes on the longest path from n down to a
// leaf. A nil tree has depth 0, a single node depth 1.
func Depth(n *Node) int {
	if n == nil {
		return 0 // base case
	}
	deepest := 0
	for _, c := range n.Children {
		deepest = max(deepest, Depth(c))
	}
	return 1 + deepest
}
