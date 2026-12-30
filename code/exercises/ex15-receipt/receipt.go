// Package receipt is exercise 15.
package receipt

import (
	"fmt"
	"strings"
)

// Item is one line on a receipt.
type Item struct {
	Name  string
	Price float64
	Qty   int
}

// Receipt formats one line per item as "%-12s%4d%9.2f" (name, quantity, line
// total), then a "TOTAL" line formatted as "%-16s%9.2f". Each line ends in "\n".
func Receipt(items []Item) string {
	var b strings.Builder
	total := 0.0
	for _, it := range items {
		line := it.Price * float64(it.Qty)
		total += line
		fmt.Fprintf(&b, "%-12s%4d%9.2f\n", it.Name, it.Qty, line)
	}
	fmt.Fprintf(&b, "%-16s%9.2f\n", "TOTAL", total)
	return b.String()
}
