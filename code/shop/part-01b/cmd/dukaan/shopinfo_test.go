package main

import "testing"

func TestShopConstants(t *testing.T) {
	if gstPercent != 18 {
		t.Errorf("gstPercent = %d, want 18", gstPercent)
	}
	if currency != "INR" {
		t.Errorf("currency = %q, want INR", currency)
	}
	if ordersToday != 0 {
		t.Errorf("ordersToday starts at %d, want its zero value 0", ordersToday)
	}
}
