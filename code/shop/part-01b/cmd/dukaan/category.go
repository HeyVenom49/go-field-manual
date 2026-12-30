package main

// category is one shelf of the shop. A shelf can hold smaller shelves:
// Food holds Tea, Tea holds Green. That's a tree.
type category struct {
	name     string
	children []category
}

// categoryPaths lists every shelf as a path: "Food", "Food/Tea", ...
// It calls itself for each child. The base case is a shelf with no
// children: the loop runs zero times and the function just returns.
func categoryPaths(c category, prefix string) []string {
	path := c.name
	if prefix != "" {
		path = prefix + "/" + c.name
	}
	out := []string{path}
	for _, child := range c.children {
		out = append(out, categoryPaths(child, path)...)
	}
	return out
}
