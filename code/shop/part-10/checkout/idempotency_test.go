package checkout_test

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/you/dukaan/catalog"
	"github.com/you/dukaan/checkout"
	"github.com/you/dukaan/memstore"
	"github.com/you/dukaan/money"
	"github.com/you/dukaan/order"
	"github.com/you/dukaan/payment"
)

// countingPay counts charges that reach the payment provider.
type countingPay struct {
	payment.Fake
	n atomic.Int32
}

func (c *countingPay) Charge(ctx context.Context, key string, amount money.Paise) (string, error) {
	c.n.Add(1)
	return c.Fake.Charge(ctx, key, amount)
}

func idemService() (*checkout.Service, *memstore.Store, *countingPay) {
	store := memstore.New(catalog.Product{SKU: "TEA-01", Price: 25000, Stock: 50})
	pay := &countingPay{}
	return &checkout.Service{Store: store, Payments: pay, Keys: store}, store, pay
}

var tea2 = []order.Line{{SKU: "TEA-01", Qty: 2}}

func TestIdempotentSameKeySameOrder(t *testing.T) {
	svc, _, pay := idemService()
	ctx := context.Background()
	first, err := svc.Checkout(ctx, "cust_1", tea2, "key-1")
	if err != nil {
		t.Fatal(err)
	}
	// The phone lost the answer and sent the same request again.
	again, err := svc.Checkout(ctx, "cust_1", tea2, "key-1")
	if err != nil || again.ID != first.ID {
		t.Fatalf("retry = %s, %v; want the same order %s", again.ID, err, first.ID)
	}
	if n := pay.n.Load(); n != 1 {
		t.Errorf("charged %d times, want 1", n)
	}
	// The same key from a different customer is a different key.
	other, err := svc.Checkout(ctx, "cust_2", tea2, "key-1")
	if err != nil || other.ID == first.ID {
		t.Errorf("another customer's key-1 = %s, %v; want a new order", other.ID, err)
	}
}

func TestIdempotentDifferentBody422(t *testing.T) {
	svc, _, _ := idemService()
	ctx := context.Background()
	svc.Checkout(ctx, "cust_1", tea2, "key-1")
	_, err := svc.Checkout(ctx, "cust_1", []order.Line{{SKU: "TEA-01", Qty: 3}}, "key-1")
	if !errors.Is(err, checkout.ErrKeyReused) {
		t.Errorf("err = %v, want ErrKeyReused", err)
	}
}

func TestIdempotentFailureCanRetry(t *testing.T) {
	svc, _, pay := idemService()
	ctx := context.Background()
	pay.Fail = errors.New("card declined")
	if _, err := svc.Checkout(ctx, "cust_1", tea2, "key-1"); !errors.Is(err, checkout.ErrPayment) {
		t.Fatalf("err = %v", err)
	}
	pay.Fail = nil // the customer fixed their card and tapped "pay" again
	if _, err := svc.Checkout(ctx, "cust_1", tea2, "key-1"); err != nil {
		t.Errorf("retry after a failure = %v, want success", err)
	}
}

func TestIdempotentConcurrentSameKey(t *testing.T) {
	for range 20 { // races are about timing: try many times
		svc, store, pay := idemService()
		ctx := context.Background()
		var wg sync.WaitGroup
		ids := make([]string, 2)
		errs := make([]error, 2)
		for i := range 2 {
			wg.Go(func() {
				o, err := svc.Checkout(ctx, "cust_1", tea2, "double-tap")
				ids[i], errs[i] = o.ID, err
			})
		}
		wg.Wait()
		orders, _ := store.ListOrders(ctx, "cust_1", 10)
		if pay.n.Load() != 1 || len(orders) != 1 {
			t.Fatalf("charges = %d, orders = %d; want 1 and 1 (results %v %v)", pay.n.Load(), len(orders), ids, errs)
		}
		for i, err := range errs {
			if err != nil && !errors.Is(err, checkout.ErrKeyInFlight) {
				t.Errorf("request %d: %v", i, err)
			}
			if err == nil && ids[i] != orders[0].ID {
				t.Errorf("request %d got order %s, want %s", i, ids[i], orders[0].ID)
			}
		}
	}
}
