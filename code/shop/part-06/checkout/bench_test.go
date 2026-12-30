package checkout_test

import (
	"context"
	"testing"

	"github.com/you/dukaan/catalog"
	"github.com/you/dukaan/checkout"
	"github.com/you/dukaan/memstore"
	"github.com/you/dukaan/order"
	"github.com/you/dukaan/payment"
)

// BenchmarkCheckout measures a whole checkout against the memory store:
// pricing, reserving stock, payment and marking the order paid.
func BenchmarkCheckout(b *testing.B) {
	store := memstore.New(
		catalog.Product{SKU: "TEA-01", Price: 25000, Stock: 1 << 30},
		catalog.Product{SKU: "MUG-02", Price: 19900, Stock: 1 << 30},
	)
	svc := &checkout.Service{Store: store, Payments: &payment.Fake{}}
	lines := []order.Line{{SKU: "TEA-01", Qty: 2}, {SKU: "MUG-02", Qty: 1}}
	ctx := context.Background()
	for b.Loop() {
		if _, err := svc.Checkout(ctx, "cust_1", lines, ""); err != nil {
			b.Fatal(err)
		}
	}
}
