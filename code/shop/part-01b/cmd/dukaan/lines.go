package main

// lineItem is one row of a cart: which product, and how many.
// (Topic 13 covers structs properly.)
type lineItem struct {
	sku string
	qty int
}

// addLine adds an item to the cart. The same SKU twice becomes one line.
// Like append, it returns the new slice: always use the result.
func addLine(items []lineItem, it lineItem) []lineItem {
	for i := range items {
		if items[i].sku == it.sku {
			items[i].qty += it.qty
			return items
		}
	}
	return append(items, it)
}

// removeLine returns the cart without sku, keeping the other lines in order.
// It builds a new slice, so the caller's slice isn't changed underneath them.
func removeLine(items []lineItem, sku string) []lineItem {
	out := make([]lineItem, 0, len(items))
	for _, it := range items {
		if it.sku != sku {
			out = append(out, it)
		}
	}
	return out
}
