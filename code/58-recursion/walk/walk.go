// Package walk shows recursion over a tree (folders and files, a comment
// thread, an org chart) and the same walk done with an explicit stack.
package walk

// Node is a folder or file: Size is its own size, Children are its contents.
type Node struct {
	Name     string
	Size     int
	Children []*Node
}

// TotalSize adds up n and everything below it.
func TotalSize(n *Node) int {
	if n == nil { // base case: nothing to add
		return 0
	}
	total := n.Size
	for _, c := range n.Children {
		total += TotalSize(c) // recursive case: same problem, smaller tree
	}
	return total
}

// Paths lists every node's path, depth first, in child order.
func Paths(n *Node) []string {
	var out []string
	var visit func(n *Node, prefix string) // declared first so it can call itself
	visit = func(n *Node, prefix string) {
		path := prefix + n.Name
		out = append(out, path)
		for _, c := range n.Children {
			visit(c, path+"/")
		}
	}
	if n != nil {
		visit(n, "")
	}
	return out
}

// TotalSizeIter does the same work as TotalSize with a slice as the stack,
// so depth is limited only by memory, not by the goroutine's stack.
func TotalSizeIter(n *Node) int {
	if n == nil {
		return 0
	}
	total := 0
	stack := []*Node{n}
	for len(stack) > 0 {
		top := stack[len(stack)-1]
		stack = stack[:len(stack)-1] // pop
		total += top.Size
		stack = append(stack, top.Children...) // push the children
	}
	return total
}
