package cart

import (
	"slices"
	"testing"

	"github.com/you/dukaan/order"
)

func TestAddMergesAndSorts(t *testing.T) {
	c := New()
	for _, add := range []struct {
		sku string
		qty int
	}{{"tea-01", 2}, {"MUG-02", 1}, {"TEA-01", 1}} {
		if err := c.Add(add.sku, add.qty); err != nil {
			t.Fatal(err)
		}
	}
	want := []order.Line{{SKU: "MUG-02", Qty: 1}, {SKU: "TEA-01", Qty: 3}}
	if got := c.Lines(); !slices.Equal(got, want) {
		t.Errorf("Lines = %v, want %v", got, want)
	}
}

func TestAddRejects(t *testing.T) {
	c := New()
	for _, bad := range []struct {
		sku string
		qty int
	}{{"A B", 1}, {"TEA-01", 0}, {"TEA-01", 1000}} {
		if err := c.Add(bad.sku, bad.qty); err == nil {
			t.Errorf("Add(%q, %d): want an error", bad.sku, bad.qty)
		}
	}
	c.Add("TEA-01", 999)
	if err := c.Add("TEA-01", 1); err == nil {
		t.Error("999 + 1 of one SKU: want an error")
	}
}

func TestRemove(t *testing.T) {
	c := New()
	c.Add("TEA-01", 1)
	c.Add("MUG-02", 1)
	c.Remove("tea-01")
	if got := c.Lines(); len(got) != 1 || got[0].SKU != "MUG-02" {
		t.Errorf("after Remove: %v", got)
	}
}
