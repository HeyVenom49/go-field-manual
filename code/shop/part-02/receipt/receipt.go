// Package receipt turns an order into text a customer can read.
package receipt

import (
	"fmt"
	"strings"

	"github.com/you/dukaan/money"
	"github.com/you/dukaan/order"
)

// Render prints an order as a receipt with the amounts in one column.
func Render(o order.Order) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Order %s\n", o.ID)
	for _, l := range o.Lines {
		line := l.Price * money.Paise(l.Qty)
		fmt.Fprintf(&b, "%-8s %3d x %9s = %10s\n", l.SKU, l.Qty, l.Price, line)
	}
	total := o.Sum()
	b.WriteString(strings.Repeat("-", 37) + "\n")
	fmt.Fprintf(&b, "%-27s%10s\n", "Total", total)
	fmt.Fprintf(&b, "%-27s%10s\n", fmt.Sprintf("  includes GST (%d%%)", money.GSTPercent), total.GSTPart(money.GSTPercent))
	return b.String()
}
