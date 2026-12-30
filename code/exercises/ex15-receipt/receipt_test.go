package receipt

import "testing"

func TestReceipt(t *testing.T) {
	items := []Item{
		{Name: "Coffee", Price: 3.5, Qty: 2},
		{Name: "Croissant", Price: 2.25, Qty: 1},
		{Name: "Water", Price: 1, Qty: 12},
	}
	want := "" +
		"Coffee         2     7.00\n" +
		"Croissant      1     2.25\n" +
		"Water         12    12.00\n" +
		"TOTAL               21.25\n"
	if got := Receipt(items); got != want {
		t.Fatalf("Receipt =\n%s\nwant\n%s", got, want)
	}
}

func TestReceiptEmpty(t *testing.T) {
	want := "TOTAL                0.00\n"
	if got := Receipt(nil); got != want {
		t.Fatalf("Receipt(nil) = %q, want %q", got, want)
	}
}
