// Package checkout turns a cart into a paid order.
//
// It doesn't care where products are stored or how payments are taken:
// it only needs something with the methods below. That's what lets the
// shop start with an in-memory store and switch to Postgres later
// without changing checkout.
package checkout

import (
	"context"

	"github.com/you/dukaan/catalog"
	"github.com/you/dukaan/money"
	"github.com/you/dukaan/order"
	"github.com/you/dukaan/page"
)

// Store keeps products and orders.
type Store interface {
	GetProduct(ctx context.Context, sku string) (catalog.Product, error)
	// ListProducts returns one page of products in SKU order.
	ListProducts(ctx context.Context, offset, limit int) (page.Page[catalog.Product], error)
	// PlaceOrder saves a pending order and takes its stock, all or nothing.
	PlaceOrder(ctx context.Context, o order.Order) error
	GetOrder(ctx context.Context, id string) (order.Order, error)
	// SetStatus moves an order on. Cancelling puts its stock back.
	SetStatus(ctx context.Context, id string, s order.Status) error
}

// Payments takes money from the customer. The key makes a retry safe:
// charging twice with the same key charges once.
type Payments interface {
	Charge(ctx context.Context, key string, amount money.Paise) (paymentID string, err error)
}
