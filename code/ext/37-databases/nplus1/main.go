// The N+1 query problem: one query for the orders, then one more per order.
package main

import (
	"context"
	"fmt"
	"log"

	"goguide/ext/37-databases/internal/dbdemo"

	"github.com/jackc/pgx/v5/pgxpool"
)

type countingDB struct {
	*pgxpool.Pool
	queries int
}

func main() {
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dbdemo.DSN())
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()
	for _, q := range []string{
		`DROP TABLE IF EXISTS line_items, shop_orders`,
		`CREATE TABLE shop_orders (id int PRIMARY KEY)`,
		`CREATE TABLE line_items (order_id int REFERENCES shop_orders, sku text)`,
		`INSERT INTO shop_orders SELECT generate_series(1, 10)`,
		`INSERT INTO line_items SELECT g, 'SKU-' || g FROM generate_series(1, 10) g`,
	} {
		if _, err := pool.Exec(ctx, q); err != nil {
			log.Fatal(err)
		}
	}
	db := &countingDB{Pool: pool}

	// N+1: fetch IDs, then loop and query each order's items.
	ids := db.orderIDs(ctx)
	items := map[int][]string{}
	for _, id := range ids {
		db.queries++
		rows, _ := db.Query(ctx, `SELECT sku FROM line_items WHERE order_id = $1`, id)
		for rows.Next() {
			var sku string
			rows.Scan(&sku)
			items[id] = append(items[id], sku)
		}
		rows.Close()
	}
	fmt.Printf("N+1:     %d orders, %d queries\n", len(items), db.queries)

	// Batched: one query for all items with = ANY($1).
	db.queries = 0
	ids = db.orderIDs(ctx)
	items = map[int][]string{}
	db.queries++
	rows, _ := db.Query(ctx, `SELECT order_id, sku FROM line_items WHERE order_id = ANY($1)`, ids)
	for rows.Next() {
		var id int
		var sku string
		rows.Scan(&id, &sku)
		items[id] = append(items[id], sku)
	}
	rows.Close()
	fmt.Printf("batched: %d orders, %d queries\n", len(items), db.queries)
}

func (db *countingDB) orderIDs(ctx context.Context) []int {
	db.queries++
	rows, err := db.Query(ctx, `SELECT id FROM shop_orders ORDER BY id`)
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()
	var ids []int
	for rows.Next() {
		var id int
		rows.Scan(&id)
		ids = append(ids, id)
	}
	return ids
}
