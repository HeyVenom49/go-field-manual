package order

import "testing"

func TestSum(t *testing.T) {
	o := Order{Lines: []Line{{SKU: "A", Qty: 2, Price: 1250}, {SKU: "B", Qty: 1, Price: 500}}}
	if got := o.Sum(); got != 3000 {
		t.Errorf("Sum = %d, want 3000", got)
	}
}
