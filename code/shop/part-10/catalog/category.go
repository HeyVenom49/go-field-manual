package catalog

// Category is one shelf of the shop; shelves can hold smaller shelves.
type Category struct {
	Name     string
	Children []Category
}

// Paths lists this shelf and every shelf inside it: "Food", "Food/Tea", ...
func (c Category) Paths() []string {
	return c.paths("")
}

func (c Category) paths(prefix string) []string {
	path := c.Name
	if prefix != "" {
		path = prefix + "/" + c.Name
	}
	out := []string{path}
	for _, child := range c.Children {
		out = append(out, child.paths(path)...)
	}
	return out
}
