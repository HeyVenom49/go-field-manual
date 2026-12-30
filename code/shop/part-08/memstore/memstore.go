// Package memstore keeps the shop's products and orders in memory.
// It's fast and needs no setup, which makes it right for tests and for
// running the shop on your laptop. Everything is lost when it stops.
package memstore

import (
	"context"
	"errors"
	"fmt"
	"iter"
	"maps"
	"slices"
	"sync"

	"github.com/you/dukaan/catalog"
	"github.com/you/dukaan/checkout"
	"github.com/you/dukaan/order"
	"github.com/you/dukaan/page"
)

// Store is an in-memory checkout.Store.
type Store struct {
	mu       sync.Mutex // guards products and orders: many requests use the store at once
	products map[string]catalog.Product
	orders   map[string]order.Order
	skus     []string // every SKU, kept sorted: a page needs no sort and no full copy (Topic 49)
	u        users    // accounts and sessions (users.go)
	outbox   []outboxRow
	keys     map[string]keyRow // idempotency keys (keys.go)
}

// New makes a store holding the given products.
func New(products ...catalog.Product) *Store {
	s := &Store{products: map[string]catalog.Product{}, orders: map[string]order.Order{}}
	for _, p := range products {
		s.products[p.SKU] = p
	}
	s.skus = slices.Sorted(maps.Keys(s.products))
	return s
}

func (s *Store) GetProduct(ctx context.Context, sku string) (catalog.Product, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.products[sku]
	if !ok {
		return catalog.Product{}, fmt.Errorf("get %s: %w", sku, catalog.ErrNotFound)
	}
	return p, nil
}

// ListProducts returns one page of products in SKU order. It copies
// only the products on the page: the SKU index is already sorted.
func (s *Store) ListProducts(ctx context.Context, offset, limit int) (page.Page[catalog.Product], error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	skus := page.Of(s.skus, offset, limit) // a page of SKUs; nothing copied yet
	out := page.Page[catalog.Product]{Items: make([]catalog.Product, len(skus.Items)), Offset: skus.Offset, Limit: skus.Limit, Total: skus.Total}
	for i, sku := range skus.Items {
		out.Items[i] = s.products[sku]
	}
	return out, nil
}

// sorted returns a copy of every product in SKU order.
func (s *Store) sorted() []catalog.Product {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]catalog.Product, len(s.skus))
	for i, sku := range s.skus {
		out[i] = s.products[sku]
	}
	return out
}

func (s *Store) PlaceOrder(ctx context.Context, o order.Order) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	// Add up each SKU first: two lines of the same tea need both counted.
	want := map[string]int{}
	for _, l := range o.Lines {
		want[l.SKU] += l.Qty
	}
	// Check everything before changing anything: all or nothing.
	for sku, qty := range want {
		p, ok := s.products[sku]
		if !ok {
			return fmt.Errorf("place order: %s: %w", sku, catalog.ErrNotFound)
		}
		if !p.Has(qty) {
			return &checkout.OutOfStockError{SKU: sku, Want: qty, Have: p.Stock}
		}
	}
	for sku, qty := range want {
		p := s.products[sku]
		p.Take(qty)
		s.products[sku] = p // a map holds copies: write the changed product back
	}
	o.Lines = slices.Clone(o.Lines) // keep our own copy, not the caller's slice
	s.orders[o.ID] = o
	return nil
}

func (s *Store) GetOrder(ctx context.Context, id string) (order.Order, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	o, ok := s.orders[id]
	if !ok {
		return order.Order{}, fmt.Errorf("get order %s: %w", id, order.ErrNotFound)
	}
	o.Lines = slices.Clone(o.Lines)
	return o, nil
}

func (s *Store) SetStatus(ctx context.Context, id string, st order.Status) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	o, ok := s.orders[id]
	if !ok {
		return fmt.Errorf("set status %s: %w", id, order.ErrNotFound)
	}
	if o.Status == order.Cancelled {
		return errors.New("set status: order is already cancelled")
	}
	if st == order.Paid {
		s.outbox = append(s.outbox, outboxRow{id: int64(len(s.outbox) + 1), orderID: id}) // same lock as the status change
	}
	if st == order.Cancelled {
		for _, l := range o.Lines {
			p := s.products[l.SKU]
			p.Stock += l.Qty
			s.products[l.SKU] = p
		}
	}
	o.Status = st
	s.orders[id] = o
	return nil
}

// All yields every product in SKU order, one at a time.
// A loop over it can stop early with break.
func (s *Store) All() iter.Seq[catalog.Product] {
	return func(yield func(catalog.Product) bool) {
		// Take a snapshot under the lock, then yield without holding it,
		// so the loop body can call the store without waiting on itself.
		products := s.sorted()
		for _, p := range products {
			if !yield(p) {
				return
			}
		}
	}
}

// ListOrders returns the customer's newest orders first, at most limit.
func (s *Store) ListOrders(ctx context.Context, customerID string, limit int) ([]order.Order, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []order.Order
	for _, o := range s.orders {
		if o.CustomerID == customerID {
			out = append(out, o)
		}
	}
	slices.SortFunc(out, func(a, b order.Order) int { return b.CreatedAt.Compare(a.CreatedAt) })
	return out[:min(limit, len(out))], nil
}
