// Package cache keeps product reads in a fast shared cache (Redis), so
// the busiest page (a product) rarely touches the database.
package cache

import (
	"context"
	"encoding/json"
	"math/rand/v2"
	"time"

	"golang.org/x/sync/singleflight"

	"github.com/you/dukaan/catalog"
	"github.com/you/dukaan/checkout"
)

// Backend is where cached bytes live: Redis in production, a map in tests.
type Backend interface {
	Get(ctx context.Context, key string) (v []byte, ok bool, err error)
	Set(ctx context.Context, key string, v []byte, ttl time.Duration) error
	Del(ctx context.Context, keys ...string) error
}

// Store is what Products wraps: a checkout.Store that admins can update.
type Store interface {
	checkout.Store
	UpsertProduct(ctx context.Context, p catalog.Product) error
}

// TTL is how long a cached product lives. Updates through UpsertProduct
// clear it at once; the TTL limits how stale anything else can get.
const TTL = 5 * time.Minute

// Products is a Store whose GetProduct goes through the cache
// ("cache-aside": look in the cache; on a miss, read the store and fill
// the cache). Every other method goes straight to the store.
type Products struct {
	Store
	b     Backend
	group singleflight.Group
}

func NewProducts(store Store, b Backend) *Products {
	return &Products{Store: store, b: b}
}

func key(sku string) string { return "product:" + sku }

func (p *Products) GetProduct(ctx context.Context, sku string) (catalog.Product, error) {
	var prod catalog.Product
	// A broken cache must never break the shop: any cache error is
	// treated as a miss, and the store answers.
	if v, ok, err := p.b.Get(ctx, key(sku)); err == nil && ok && json.Unmarshal(v, &prod) == nil {
		return prod, nil
	}
	// singleflight: if 50 requests miss at once, one reads the store and
	// the other 49 wait for its answer. Without it, a popular product
	// expiring sends a burst of identical queries to the database.
	v, err, _ := p.group.Do(sku, func() (any, error) {
		prod, err := p.Store.GetProduct(ctx, sku)
		if err != nil {
			return nil, err // not-found isn't cached: a product added a second later shows up
		}
		if b, err := json.Marshal(prod); err == nil {
			p.b.Set(ctx, key(sku), b, jitter(TTL))
		}
		return prod, nil
	})
	if err != nil {
		return catalog.Product{}, err
	}
	return v.(catalog.Product), nil
}

// UpsertProduct writes to the store first, then deletes the cached copy,
// so the next read fetches the new one. (Deleting is safer than writing
// the new value: two updates racing can't leave the older one cached.)
func (p *Products) UpsertProduct(ctx context.Context, prod catalog.Product) error {
	if err := p.Store.UpsertProduct(ctx, prod); err != nil {
		return err
	}
	return p.b.Del(ctx, key(prod.SKU))
}

// jitter returns d ± 10%, so products cached together don't all expire
// in the same second.
func jitter(d time.Duration) time.Duration {
	return d - d/10 + rand.N(d/5+1)
}
