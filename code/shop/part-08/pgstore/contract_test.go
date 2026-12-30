package pgstore

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/you/dukaan/catalog"
	"github.com/you/dukaan/checkout"
	"github.com/you/dukaan/internal/storetest"
)

// testPool connects to the test database and gives this test its own
// empty schema, dropped afterwards, so tests never see each other's rows.
// Without DUKAAN_TEST_POSTGRES the test is skipped: `go test ./...` works
// on any laptop, and `./check.sh --db` runs these against a real Postgres.
func testPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	url := os.Getenv("DUKAAN_TEST_POSTGRES")
	if url == "" {
		t.Skip("DUKAAN_TEST_POSTGRES not set")
	}
	ctx := context.Background()
	b := make([]byte, 6)
	rand.Read(b)
	schema := "test_" + hex.EncodeToString(b)

	admin, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(admin.Close)
	if _, err := admin.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { admin.Exec(context.Background(), "DROP SCHEMA "+schema+" CASCADE") })

	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatal(err)
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close) // runs before the DROP above: cleanups run last-in, first-out
	if err := Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	return pool
}

// The Postgres store must pass exactly the tests the memory store passes.
func TestContract(t *testing.T) {
	storetest.Run(t, func(t *testing.T, seed ...catalog.Product) checkout.Store {
		s := New(testPool(t))
		for _, p := range seed {
			if err := s.UpsertProduct(context.Background(), p); err != nil {
				t.Fatal(err)
			}
		}
		return s
	})
}

func TestMigrateTwiceIsSafe(t *testing.T) {
	pool := testPool(t)
	if err := Migrate(context.Background(), pool); err != nil {
		t.Errorf("second Migrate: %v", err)
	}
}

func TestListOrdersContract(t *testing.T) {
	storetest.RunListOrders(t, func(t *testing.T, seed ...catalog.Product) storetest.OrderLister {
		s := New(testPool(t))
		for _, p := range seed {
			if err := s.UpsertProduct(context.Background(), p); err != nil {
				t.Fatal(err)
			}
		}
		return s
	})
}
