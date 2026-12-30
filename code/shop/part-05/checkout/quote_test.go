package checkout_test

import (
	"context"
	"errors"
	"fmt"
	"sync/atomic"
	"testing"
	"time"

	"github.com/you/dukaan/catalog"
	"github.com/you/dukaan/checkout"
	"github.com/you/dukaan/memstore"
	"github.com/you/dukaan/money"
	"github.com/you/dukaan/order"
)

// slowStore counts how many GetProduct calls run at the same time.
type slowStore struct {
	*memstore.Store
	now, max atomic.Int32
}

func (s *slowStore) GetProduct(ctx context.Context, sku string) (catalog.Product, error) {
	n := s.now.Add(1)
	defer s.now.Add(-1)
	for {
		m := s.max.Load()
		if n <= m || s.max.CompareAndSwap(m, n) {
			break
		}
	}
	time.Sleep(5 * time.Millisecond)
	return s.Store.GetProduct(ctx, sku)
}

func TestQuoteBounded(t *testing.T) {
	var products []catalog.Product
	var lines []order.Line
	for i := range 20 {
		sku := fmt.Sprintf("SKU-%02d", i)
		products = append(products, catalog.Product{SKU: sku, Price: money.Paise(100 * (i + 1)), Stock: 1})
		lines = append(lines, order.Line{SKU: sku, Qty: 1})
	}
	st := &slowStore{Store: memstore.New(products...)}
	got, err := checkout.Quote(context.Background(), st, lines)
	if err != nil {
		t.Fatal(err)
	}
	if m := st.max.Load(); m > 4 || m < 2 {
		t.Errorf("max concurrent lookups = %d, want 2..4", m)
	}
	for i, l := range got {
		if l.SKU != lines[i].SKU || l.Price != products[i].Price {
			t.Fatalf("line %d = %+v, want the store's price in the cart's order", i, l)
		}
	}
}

func TestQuoteStopsOnError(t *testing.T) {
	st := memstore.New(catalog.Product{SKU: "TEA-01", Price: 25000, Stock: 1})
	_, err := checkout.Quote(context.Background(), st, []order.Line{{SKU: "TEA-01", Qty: 1}, {SKU: "NOPE-1", Qty: 1}})
	if !errors.Is(err, catalog.ErrNotFound) {
		t.Errorf("err = %v, want catalog.ErrNotFound", err)
	}
}

func TestQuoteBadQtyStartsNothing(t *testing.T) {
	st := &slowStore{Store: memstore.New(catalog.Product{SKU: "TEA-01", Price: 25000, Stock: 9})}
	lines := []order.Line{{SKU: "TEA-01", Qty: 1}, {SKU: "TEA-01", Qty: 0}}
	if _, err := checkout.Quote(context.Background(), st, lines); !errors.Is(err, checkout.ErrBadQty) {
		t.Fatalf("err = %v, want ErrBadQty", err)
	}
	if n := st.max.Load(); n != 0 {
		t.Errorf("%d lookups ran; a bad cart should be refused before any lookup starts", n)
	}
}
