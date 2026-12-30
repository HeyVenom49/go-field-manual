package checkout_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/you/dukaan/order"
	"github.com/you/dukaan/payment"
)

func TestCheckoutPaymentTimeoutRestoresStock(t *testing.T) {
	svc, store := newService(&payment.Fake{Delay: 2 * time.Second})
	svc.PaymentTimeout = 20 * time.Millisecond
	start := time.Now()
	_, err := svc.Checkout(context.Background(), "cust_1", []order.Line{{SKU: "TEA-01", Qty: 2}}, "k")
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err = %v, want context.DeadlineExceeded inside", err)
	}
	if time.Since(start) > time.Second {
		t.Error("checkout waited for the slow payment instead of giving up")
	}
	if got := stock(t, store, "TEA-01"); got != 5 {
		t.Errorf("stock = %d, want 5 (given back)", got)
	}
	o, _ := store.GetOrder(context.Background(), "ord_1")
	if o.Status != order.Cancelled {
		t.Errorf("status = %s, want cancelled", o.Status)
	}
}
