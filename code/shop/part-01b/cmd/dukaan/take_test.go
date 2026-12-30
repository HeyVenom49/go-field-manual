package main

import "testing"

func TestTakeStock(t *testing.T) {
	p := product{sku: "TEA-01", price: 25000, stock: 5}
	if !takeStock(&p, 3) || p.stock != 2 {
		t.Fatalf("take 3 of 5: ok=false or stock=%d, want true and 2", p.stock)
	}
	if takeStock(&p, 3) || p.stock != 2 {
		t.Fatalf("take 3 of 2: want false and stock still 2, got stock=%d", p.stock)
	}
}
