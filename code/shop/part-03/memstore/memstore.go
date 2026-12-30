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

	"github.com/you/dukaan/catalog"
	"github.com/you/dukaan/checkout"
	"github.com/you/dukaan/order"
)

// Store is an in-memory checkout.Store.
type Store struct {
	products map[string]catalog.Product
	orders   map[string]order.Order
}

// New makes a store holding the given products.
func New(products ...catalog.Product) *Store {
	s := &Store{products: map[string]catalog.Product{}, orders: map[string]order.Order{}}
	for _, p := range products {
		s.products[p.SKU] = p
	}
	return s
}

func (s *Store) GetProduct(ctx context.Context, sku string) (catalog.Product, error) {
	p, ok := s.products[sku]
	if !ok {
		return catalog.Product{}, fmt.Errorf("get %s: %w", sku, catalog.ErrNotFound)
	}
	return p, nil
}

// ListProducts returns every product, sorted by SKU so the order is the
// same every time (a map's order changes from run to run).
func (s *Store) ListProducts(ctx context.Context) ([]catalog.Product, error) {
	var out []catalog.Product
	for _, sku := range slices.Sorted(maps.Keys(s.products)) {
		out = append(out, s.products[sku])
	}
	return out, nil
}

func (s *Store) PlaceOrder(ctx context.Context, o order.Order) error {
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
	o, ok := s.orders[id]
	if !ok {
		return order.Order{}, fmt.Errorf("get order %s: %w", id, order.ErrNotFound)
	}
	o.Lines = slices.Clone(o.Lines)
	return o, nil
}

func (s *Store) SetStatus(ctx context.Context, id string, st order.Status) error {
	o, ok := s.orders[id]
	if !ok {
		return fmt.Errorf("set status %s: %w", id, order.ErrNotFound)
	}
	if o.Status == order.Cancelled {
		return errors.New("set status: order is already cancelled")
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
		for _, sku := range slices.Sorted(maps.Keys(s.products)) {
			if !yield(s.products[sku]) {
				return
			}
		}
	}
}
