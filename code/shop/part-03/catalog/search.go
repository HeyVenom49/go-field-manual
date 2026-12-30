package catalog

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
)

// Search finds products where every word of q appears in the SKU, name
// or category, ignoring upper and lower case.
func Search(items []Product, q string) []Product {
	words := strings.Fields(strings.ToLower(q))
	var out []Product
	for _, p := range items {
		text := strings.ToLower(p.SKU + " " + p.Name + " " + p.Category)
		all := true
		for _, w := range words {
			if !strings.Contains(text, w) {
				all = false
				break
			}
		}
		if all {
			out = append(out, p)
		}
	}
	return out
}

// SortBy sorts in place by "price" (cheapest first, then name) or "name".
func SortBy(items []Product, by string) error {
	switch by {
	case "price":
		slices.SortFunc(items, func(a, b Product) int {
			return cmp.Or(cmp.Compare(a.Price, b.Price), cmp.Compare(a.Name, b.Name))
		})
	case "name":
		slices.SortFunc(items, func(a, b Product) int {
			return cmp.Or(cmp.Compare(a.Name, b.Name), cmp.Compare(a.SKU, b.SKU))
		})
	default:
		return fmt.Errorf("can't sort by %q: use price or name", by)
	}
	return nil
}
