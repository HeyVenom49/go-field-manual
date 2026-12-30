package main

import "testing"

func TestCoupon(t *testing.T) {
	cases := []struct {
		code     string
		subtotal paise
		off      paise
		ok       bool
	}{
		{"WELCOME10", 50000, 5000, true},
		{"FLAT50", 49999, 0, false}, // needs ₹500 or more
		{"FLAT50", 50000, 5000, true},
		{"BOGUS", 50000, 0, false},
	}
	for _, c := range cases {
		off, ok := couponDiscount(c.code, c.subtotal)
		if off != c.off || ok != c.ok {
			t.Errorf("couponDiscount(%q, %d) = %d, %v; want %d, %v", c.code, c.subtotal, off, ok, c.off, c.ok)
		}
	}
}
