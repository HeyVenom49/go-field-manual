package catalog

import "testing"

func TestHas(t *testing.T) {
	p := Product{SKU: "TEA-01", Stock: 3}
	if !p.Has(3) || p.Has(4) {
		t.Errorf("stock 3: Has(3)=%v Has(4)=%v, want true false", p.Has(3), p.Has(4))
	}
}

func TestTake(t *testing.T) {
	p := Product{SKU: "TEA-01", Stock: 5}
	if !p.Take(3) || p.Stock != 2 {
		t.Fatalf("take 3 of 5: stock %d, want 2", p.Stock)
	}
	if p.Take(3) || p.Stock != 2 {
		t.Fatalf("take 3 of 2: want false, stock still 2; got %d", p.Stock)
	}
}
