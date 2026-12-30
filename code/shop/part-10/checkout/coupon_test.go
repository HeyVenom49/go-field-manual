package checkout

import (
	"testing"

	"github.com/you/dukaan/money"
)

func TestCouponDiscount(t *testing.T) {
	cases := []struct {
		code     string
		subtotal money.Paise
		off      money.Paise
		ok       bool
	}{
		{"WELCOME10", 50000, 5000, true},
		{"welcome10", 50000, 5000, true}, // codes are typed by people
		{"FLAT50", 49999, 0, false},
		{"FLAT50", 50000, 5000, true},
		{"BOGUS", 50000, 0, false},
	}
	for _, c := range cases {
		off, ok := CouponDiscount(c.code, c.subtotal)
		if off != c.off || ok != c.ok {
			t.Errorf("CouponDiscount(%q, %d) = %d, %v; want %d, %v", c.code, c.subtotal, off, ok, c.off, c.ok)
		}
	}
}
