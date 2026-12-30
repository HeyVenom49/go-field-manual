// Package discount computes checkout prices. Amounts are in paise (₹1 = 100).
package discount

import (
	"errors"
	"fmt"
)

type Tier int

const (
	Regular Tier = iota
	Gold
)

var ErrNegative = errors.New("amount must not be negative")

// Price applies the tier discount (Gold: 10%) and then a flat coupon
// (SAVE100: ₹100 off). The result never goes below zero.
func Price(amount int, tier Tier, coupon string) (int, error) {
	if amount < 0 {
		return 0, fmt.Errorf("price %d: %w", amount, ErrNegative)
	}
	if tier == Gold {
		amount -= amount / 10
	}
	switch coupon {
	case "":
	case "SAVE100":
		amount -= 100_00
	default:
		return 0, fmt.Errorf("unknown coupon %q", coupon)
	}
	return max(amount, 0), nil
}
