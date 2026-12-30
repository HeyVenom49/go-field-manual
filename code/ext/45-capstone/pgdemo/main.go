// Runs the capstone's link.Service against PostgreSQL through pgstore,
// including 50 concurrent redirects to show the atomic hit counter.
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"goguide/45-capstone/link"
	"goguide/ext/45-capstone/pgstore"
)

func main() {
	ctx := context.Background()
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://postgres:guide@127.0.0.1:55432/postgres?sslmode=disable"
	}
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()
	pool.Exec(ctx, `DROP TABLE IF EXISTS links`) // demo only: start empty
	if _, err := pool.Exec(ctx, pgstore.Schema); err != nil {
		log.Fatal(err)
	}

	svc := link.NewService(pgstore.New(pool),
		func() time.Time { return time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC) }, nil)
	fmt.Println("ready:", svc.Ready(ctx) == nil)

	l, err := svc.Create(ctx, "https://go.dev/doc/effective_go", "effective")
	fmt.Println("create:", l.Code, err)
	_, err = svc.Create(ctx, "https://example.com", "effective")
	fmt.Println("create again: ErrCodeTaken?", errors.Is(err, link.ErrCodeTaken))

	var wg sync.WaitGroup
	for range 50 {
		wg.Go(func() {
			if _, err := svc.Resolve(ctx, "effective"); err != nil {
				log.Print(err)
			}
		})
	}
	wg.Wait()
	l, _ = svc.Stats(ctx, "effective")
	fmt.Println("hits after 50 concurrent redirects:", l.Hits)
	fmt.Println("created_at:", l.CreatedAt.UTC().Format(time.RFC3339))

	fmt.Println("delete:", svc.Delete(ctx, "effective"))
	_, err = svc.Resolve(ctx, "effective")
	fmt.Println("resolve after delete: ErrNotFound?", errors.Is(err, link.ErrNotFound), "→", err)
}
