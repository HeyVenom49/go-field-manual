// database/sql basics with the pgx driver: the pool, queries, scanning,
// sql.ErrNoRows and NULLs.
package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"time"

	"goguide/ext/37-databases/internal/dbdemo"

	_ "github.com/jackc/pgx/v5/stdlib" // registers the "pgx" driver
)

type Product struct {
	ID       int64
	Name     string
	Price    int64           // paise
	Discount sql.Null[int64] // Go 1.22+: a nullable column of any type
}

func main() {
	ctx := context.Background()
	db, err := sql.Open("pgx", dbdemo.DSN()) // no connection yet: *sql.DB is a pool
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	db.SetMaxOpenConns(10)                  // cap connections to the database
	db.SetMaxIdleConns(5)                   // keep some warm
	db.SetConnMaxLifetime(30 * time.Minute) // recycle (load balancers, failovers)
	db.SetConnMaxIdleTime(5 * time.Minute)

	if err := db.PingContext(ctx); err != nil { // now it really connects
		log.Fatal(err)
	}

	mustExec(ctx, db, `DROP TABLE IF EXISTS products`)
	mustExec(ctx, db, `CREATE TABLE products (
		id bigserial PRIMARY KEY, name text NOT NULL, price bigint NOT NULL, discount bigint)`)

	// ExecContext for statements without rows. $1, $2 are placeholders: never
	// build SQL by concatenating input.
	res, err := db.ExecContext(ctx,
		`INSERT INTO products (name, price, discount) VALUES ($1, $2, $3), ($4, $5, NULL)`,
		"kettle", 149900, 10000, "toaster", 249900)
	if err != nil {
		log.Fatal(err)
	}
	n, _ := res.RowsAffected()
	fmt.Println("inserted rows:", n)

	// QueryContext returns rows: always Close, always check rows.Err.
	rows, err := db.QueryContext(ctx, `SELECT id, name, price, discount FROM products ORDER BY id`)
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var p Product
		if err := rows.Scan(&p.ID, &p.Name, &p.Price, &p.Discount); err != nil {
			log.Fatal(err)
		}
		disc := "none"
		if p.Discount.Valid {
			disc = fmt.Sprint(p.Discount.V)
		}
		fmt.Printf("  #%d %-8s price=%d discount=%s\n", p.ID, p.Name, p.Price, disc)
	}
	if err := rows.Err(); err != nil { // errors during iteration land here
		log.Fatal(err)
	}

	// QueryRowContext for exactly one row; "not found" is sql.ErrNoRows.
	var name string
	err = db.QueryRowContext(ctx, `SELECT name FROM products WHERE id = $1`, 99).Scan(&name)
	if errors.Is(err, sql.ErrNoRows) {
		fmt.Println("product 99: not found (sql.ErrNoRows → HTTP 404)")
	}

	s := db.Stats()
	fmt.Printf("pool: open=%d inUse=%d idle=%d maxOpen=%d\n", s.OpenConnections, s.InUse, s.Idle, s.MaxOpenConnections)
}

func mustExec(ctx context.Context, db *sql.DB, q string) {
	if _, err := db.ExecContext(ctx, q); err != nil {
		log.Fatal(err)
	}
}
