// Checkout: create an order and decrement stock atomically, with pgx's native
// pool. SELECT … FOR UPDATE stops two buyers from taking the last item.
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"sync"
	"sync/atomic"

	"goguide/ext/37-databases/internal/dbdemo"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrOutOfStock = errors.New("out of stock")

func checkout(ctx context.Context, pool *pgxpool.Pool, sku string, qty int) (orderID int64, err error) {
	tx, err := pool.Begin(ctx) // one connection is held until Commit/Rollback
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx) // no-op after a successful Commit

	var stock int
	// FOR UPDATE locks this row; a concurrent checkout waits here.
	err = tx.QueryRow(ctx, `SELECT stock FROM inventory WHERE sku = $1 FOR UPDATE`, sku).Scan(&stock)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, fmt.Errorf("sku %s: %w", sku, err)
	} else if err != nil {
		return 0, err
	}
	if stock < qty {
		return 0, ErrOutOfStock // deferred Rollback releases the lock
	}
	if _, err = tx.Exec(ctx, `UPDATE inventory SET stock = stock - $1 WHERE sku = $2`, qty, sku); err != nil {
		return 0, err
	}
	err = tx.QueryRow(ctx, `INSERT INTO orders (sku, qty) VALUES ($1, $2) RETURNING id`, sku, qty).Scan(&orderID)
	if err != nil {
		return 0, err
	}
	return orderID, tx.Commit(ctx)
}

func main() {
	ctx := context.Background()
	cfg, err := pgxpool.ParseConfig(dbdemo.DSN())
	if err != nil {
		log.Fatal(err)
	}
	cfg.MaxConns = 10
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	for _, q := range []string{
		`DROP TABLE IF EXISTS orders, inventory`,
		`CREATE TABLE inventory (sku text PRIMARY KEY, stock int NOT NULL CHECK (stock >= 0))`,
		`CREATE TABLE orders (id bigserial PRIMARY KEY, sku text NOT NULL REFERENCES inventory, qty int NOT NULL)`,
		`INSERT INTO inventory VALUES ('KETTLE-1', 5)`,
	} {
		if _, err := pool.Exec(ctx, q); err != nil {
			log.Fatal(err)
		}
	}

	// A flash sale: 8 buyers at once for 5 kettles.
	var ok, sold atomic.Int32
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			_, err := checkout(ctx, pool, "KETTLE-1", 1)
			switch {
			case err == nil:
				ok.Add(1)
			case errors.Is(err, ErrOutOfStock):
				sold.Add(1)
			default:
				log.Println("unexpected:", err)
			}
		})
	}
	wg.Wait()

	var stock, orders int
	pool.QueryRow(ctx, `SELECT stock FROM inventory WHERE sku = 'KETTLE-1'`).Scan(&stock)
	pool.QueryRow(ctx, `SELECT count(*) FROM orders`).Scan(&orders)
	fmt.Printf("successful checkouts: %d, out of stock: %d\n", ok.Load(), sold.Load())
	fmt.Printf("stock left: %d, orders in table: %d\n", stock, orders)

	_, err = checkout(ctx, pool, "NOPE", 1)
	fmt.Println("unknown sku:", err)
}
