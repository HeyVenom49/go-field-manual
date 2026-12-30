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
	panic("TODO: 1 + the deepest child; what's the base case?")
}
