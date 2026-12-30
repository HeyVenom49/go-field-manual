package catalog

import "iter"

// InCategory yields only the products in category cat.
// It wraps another sequence, so nothing is copied into a new slice.
func InCategory(seq iter.Seq[Product], cat string) iter.Seq[Product] {
	return func(yield func(Product) bool) {
		for p := range seq {
			if p.Category == cat && !yield(p) {
				return // the loop said stop (break): stop asking for more
			}
		}
	}
}
