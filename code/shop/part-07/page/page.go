// Package page cuts long lists into pages, for any type of item.
package page

// Page is one page of items. T is a type parameter: Page[Product] holds
// products, Page[Order] holds orders, with the same code.
type Page[T any] struct {
	Items  []T
	Offset int // how many items came before this page
	Limit  int // the most items a page holds
	Total  int // how many items there are in all
}

const (
	defaultLimit = 20
	maxLimit     = 100
)

// Of returns the page of all that starts at offset. A limit of 0 or less
// means 20, and no page holds more than 100.
func Of[T any](all []T, offset, limit int) Page[T] {
	if limit <= 0 {
		limit = defaultLimit
	}
	limit = min(limit, maxLimit)
	offset = max(offset, 0)
	start := min(offset, len(all))
	end := min(start+limit, len(all))
	return Page[T]{Items: all[start:end], Offset: offset, Limit: limit, Total: len(all)}
}

// Filter returns the items for which keep returns true.
func Filter[T any](xs []T, keep func(T) bool) []T {
	var out []T
	for _, x := range xs {
		if keep(x) {
			out = append(out, x)
		}
	}
	return out
}
