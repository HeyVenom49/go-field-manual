package main

import "fmt"

// paise is an amount of money in paise (100 paise = ₹1).
// Whole numbers only: floats can't hold 0.1 exactly, and money must add up.
type paise int64

// formatINR shows an amount the way a customer reads it: 1250 → "₹12.50".
func formatINR(p paise) string {
	sign := ""
	if p < 0 {
		sign = "-"
		p = -p
	}
	return fmt.Sprintf("%s₹%d.%02d", sign, p/100, p%100)
}
