package main

import (
	"fmt"
	"strings"
)

// formatReceipt prints the cart as a receipt with lined-up columns.
// %-8s pads a string on the right to 8 characters, %3d pads a number on
// the left to 3, and %10s pads the amount so every ₹ sits in one column.
func formatReceipt(items []lineItem, prices map[string]paise) (string, error) {
	var b strings.Builder
	var total paise
	for _, it := range items {
		price, ok := prices[it.sku]
		if !ok {
			return "", fmt.Errorf("no price for %s", it.sku)
		}
		line, err := lineTotal(price, it.qty)
		if err != nil {
			return "", fmt.Errorf("%s: %w", it.sku, err)
		}
		total += line
		fmt.Fprintf(&b, "%-8s %3d x %9s = %10s\n", it.sku, it.qty, formatINR(price), formatINR(line))
	}
	b.WriteString(strings.Repeat("-", 37) + "\n")
	fmt.Fprintf(&b, "%-27s%10s\n", "Total", formatINR(total))
	fmt.Fprintf(&b, "%-27s%10s\n", fmt.Sprintf("  includes GST (%d%%)", gstPercent), formatINR(gstPart(total, gstPercent)))
	return b.String(), nil
}
