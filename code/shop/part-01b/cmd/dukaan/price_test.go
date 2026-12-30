package main

import "testing"

func TestFormatINR(t *testing.T) {
	cases := []struct {
		in   paise
		want string
	}{
		{0, "₹0.00"},
		{1250, "₹12.50"},
		{5, "₹0.05"},
		{-1250, "-₹12.50"},
		{123456789, "₹1234567.89"},
	}
	for _, c := range cases {
		if got := formatINR(c.in); got != c.want {
			t.Errorf("formatINR(%d) = %q, want %q", c.in, got, c.want)
		}
	}
}
