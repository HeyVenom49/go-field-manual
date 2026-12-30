package main

import (
	"cmp"
	"fmt"
	"slices"
)

// sortEntries sorts the catalog in place, by "price" (cheapest first,
// then by name) or by "name". cmp.Or uses the first comparison that
// isn't a tie.
func sortEntries(items []catalogEntry, by string) error {
	switch by {
	case "price":
		slices.SortFunc(items, func(a, b catalogEntry) int {
			return cmp.Or(cmp.Compare(a.price, b.price), cmp.Compare(a.name, b.name))
		})
	case "name":
		slices.SortFunc(items, func(a, b catalogEntry) int {
			return cmp.Or(cmp.Compare(a.name, b.name), cmp.Compare(a.sku, b.sku))
		})
	default:
		return fmt.Errorf("can't sort by %q: use price or name", by)
	}
	return nil
}
