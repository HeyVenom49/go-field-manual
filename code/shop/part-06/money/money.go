// Package money handles amounts in paise. There are no floats anywhere:
// 100 paise = ₹1, and every amount is a whole number of paise.
package money

import (
	"fmt"
	"regexp"
	"strconv"
)

// GSTPercent is the GST rate included in every price in the shop.
const GSTPercent = 18

// Paise is an amount of money in paise.
type Paise int64

// String shows the amount the way a customer reads it: 1250 → "₹12.50".
// Because Paise has a String method, fmt prints it this way everywhere.
func (p Paise) String() string {
	sign := ""
	if p < 0 {
		sign = "-"
		p = -p
	}
	return fmt.Sprintf("%s₹%d.%02d", sign, int64(p)/100, int64(p)%100)
}

// GSTPart is the GST already inside a price: for ₹118 at 18%, ₹18.
func (p Paise) GSTPart(ratePct int64) Paise {
	return Paise(divRound(int64(p)*ratePct, 100+ratePct))
}

// PercentOff is the price after a discount of pct percent.
func (p Paise) PercentOff(pct int64) Paise {
	return p - Paise(divRound(int64(p)*pct, 100))
}

// divRound divides a by b (b > 0), rounding halves away from zero.
func divRound(a, b int64) int64 {
	if a < 0 {
		return -((-a + b/2) / b)
	}
	return (a + b/2) / b
}

var priceRE = regexp.MustCompile(`^([0-9]+)(?:\.([0-9]{1,2}))?$`)

// Parse turns rupees written as text ("12.50", "12.5", "12") into Paise.
func Parse(s string) (Paise, error) {
	m := priceRE.FindStringSubmatch(s)
	if m == nil {
		return 0, fmt.Errorf("bad price %q", s)
	}
	rupees, err := strconv.ParseInt(m[1], 10, 64)
	if err != nil {
		return 0, fmt.Errorf("bad price %q: %w", s, err)
	}
	// Pad the decimals to two digits: "" → "00", "5" → "50".
	p, _ := strconv.Atoi((m[2] + "00")[:2])
	return Paise(rupees*100 + int64(p)), nil
}
