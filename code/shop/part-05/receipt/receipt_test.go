package receipt

import (
	"testing"

	"github.com/you/dukaan/order"
)

func TestRender(t *testing.T) {
	o := order.Order{ID: "ord_1", Lines: []order.Line{
		{SKU: "TEA-01", Qty: 2, Price: 25000},
		{SKU: "MUG-02", Qty: 1, Price: 19900},
	}}
	want := "" +
		"Order ord_1\n" +
		"TEA-01     2 x   ₹250.00 =    ₹500.00\n" +
		"MUG-02     1 x   ₹199.00 =    ₹199.00\n" +
		"-------------------------------------\n" +
		"Total                         ₹699.00\n" +
		"  includes GST (18%)          ₹106.63\n"
	if got := Render(o); got != want {
		t.Errorf("receipt:\n%s\nwant:\n%s", got, want)
	}
}
