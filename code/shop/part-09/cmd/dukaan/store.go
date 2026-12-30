package main

import (
	"context"

	"github.com/you/dukaan/cache"
	"github.com/you/dukaan/catalog"
	"github.com/you/dukaan/httpapi"
)

// cachedStore is the store the API sees: product reads and admin
// updates go through the cache, everything else straight to the store.
// The checkout service is given the plain store, never this one.
type cachedStore struct {
	httpapi.Store
	products *cache.Products
}

func withCache(s httpapi.Store, b cache.Backend) httpapi.Store {
	return cachedStore{Store: s, products: cache.NewProducts(s, b)}
}

// These two methods replace the embedded store's: a method on the outer
// type wins over a promoted one with the same name.
func (c cachedStore) GetProduct(ctx context.Context, sku string) (catalog.Product, error) {
	return c.products.GetProduct(ctx, sku)
}

func (c cachedStore) UpsertProduct(ctx context.Context, p catalog.Product) error {
	return c.products.UpsertProduct(ctx, p)
}
