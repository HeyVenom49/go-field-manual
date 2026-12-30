// Package receipt is exercise 15.
package receipt

// Item is one line on a receipt.
type Item struct {
	Name  string
	Price float64
	Qty   int
}

// Receipt formats one line per item as "%-12s%4d%9.2f" (name, quantity, line
// total), then a "TOTAL" line formatted as "%-16s%9.2f". Each line ends in "\n".
func Receipt(items []Item) string {
	panic("TODO: fmt.Fprintf into a strings.Builder (Topic 56)")
}
