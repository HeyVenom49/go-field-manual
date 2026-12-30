package cache

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/you/dukaan/catalog"
	"github.com/you/dukaan/memstore"
)

// countingStore counts GetProduct calls that reach the real store.
type countingStore struct {
	*memstore.Store
	calls atomic.Int32
	delay time.Duration
}

func (c *countingStore) GetProduct(ctx context.Context, sku string) (catalog.Product, error) {
	c.calls.Add(1)
	time.Sleep(c.delay)
	return c.Store.GetProduct(ctx, sku)
}

func newCounting() *countingStore {
	return &countingStore{Store: memstore.New(catalog.Product{SKU: "TEA-01", Name: "Assam tea", Price: 25000, Stock: 5})}
}

func TestCacheHitSkipsStore(t *testing.T) {
	ctx := context.Background()
	store := newCounting()
	p := NewProducts(store, NewMemory())
	for range 3 {
		got, err := p.GetProduct(ctx, "TEA-01")
		if err != nil || got.Price != 25000 {
			t.Fatalf("GetProduct = %+v, %v", got, err)
		}
	}
	if n := store.calls.Load(); n != 1 {
		t.Errorf("store calls = %d, want 1 (then cache hits)", n)
	}
	if _, err := p.GetProduct(ctx, "NOPE-1"); err == nil {
		t.Error("missing product: want an error")
	}
}

func TestCacheSingleflight(t *testing.T) {
	store := newCounting()
	store.delay = 50 * time.Millisecond
	p := NewProducts(store, NewMemory())
	var wg sync.WaitGroup
	for range 50 {
		wg.Go(func() {
			if _, err := p.GetProduct(context.Background(), "TEA-01"); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	// 50 requests missed the cache at the same moment; one went to the store.
	if n := store.calls.Load(); n != 1 {
		t.Errorf("store calls = %d, want 1", n)
	}
}

func TestCacheInvalidatedOnAdminUpdate(t *testing.T) {
	ctx := context.Background()
	p := NewProducts(newCounting(), NewMemory())
	p.GetProduct(ctx, "TEA-01") // now cached at ₹250
	if err := p.UpsertProduct(ctx, catalog.Product{SKU: "TEA-01", Name: "Assam tea", Price: 26000, Stock: 5}); err != nil {
		t.Fatal(err)
	}
	if got, _ := p.GetProduct(ctx, "TEA-01"); got.Price != 26000 {
		t.Errorf("price after update = %d, want 26000 (the old price was still cached)", got.Price)
	}
}

func TestCacheBackendDownStillServes(t *testing.T) {
	p := NewProducts(newCounting(), brokenBackend{})
	if got, err := p.GetProduct(context.Background(), "TEA-01"); err != nil || got.Price != 25000 {
		t.Errorf("with the cache down: %+v, %v; want the product from the store", got, err)
	}
}

func TestTTLJitter(t *testing.T) {
	seen := map[time.Duration]bool{}
	for range 50 {
		d := jitter(5 * time.Minute)
		if d < 270*time.Second || d > 330*time.Second {
			t.Fatalf("jitter = %v, want 5m ±10%%", d)
		}
		seen[d] = true
	}
	if len(seen) < 10 {
		t.Error("jitter should spread expiry times out")
	}
}

type brokenBackend struct{}

func (brokenBackend) Get(context.Context, string) ([]byte, bool, error) {
	return nil, false, context.DeadlineExceeded
}
func (brokenBackend) Set(context.Context, string, []byte, time.Duration) error {
	return context.DeadlineExceeded
}
func (brokenBackend) Del(context.Context, ...string) error { return context.DeadlineExceeded }
