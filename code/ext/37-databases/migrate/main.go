// A tiny migration runner: SQL files embedded in the binary, applied in order,
// each in its own transaction, recorded in schema_migrations. Real projects use
// goose, golang-migrate or atlas, which work the same way.
package main

import (
	"context"
	"embed"
	"fmt"
	"io/fs"
	"log"
	"sort"

	"goguide/ext/37-databases/internal/dbdemo"

	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed migrations/*.sql
var migrations embed.FS

func migrate(ctx context.Context, pool *pgxpool.Pool) error {
	if _, err := pool.Exec(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (version text PRIMARY KEY)`); err != nil {
		return err
	}
	names, err := fs.Glob(migrations, "migrations/*.sql")
	if err != nil {
		return err
	}
	sort.Strings(names) // 001_, 002_, … apply in order
	for _, name := range names {
		var done bool
		pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM schema_migrations WHERE version = $1)`, name).Scan(&done)
		if done {
			fmt.Println("skip   ", name)
			continue
		}
		sql, _ := migrations.ReadFile(name)
		tx, err := pool.Begin(ctx)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, string(sql)); err != nil {
			tx.Rollback(ctx)
			return fmt.Errorf("%s: %w", name, err)
		}
		if _, err := tx.Exec(ctx, `INSERT INTO schema_migrations VALUES ($1)`, name); err != nil {
			tx.Rollback(ctx)
			return err
		}
		if err := tx.Commit(ctx); err != nil {
			return err
		}
		fmt.Println("applied", name)
	}
	return nil
}

func main() {
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dbdemo.DSN())
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()
	pool.Exec(ctx, `DROP TABLE IF EXISTS customers, schema_migrations`) // fresh start for the demo

	fmt.Println("first deploy:")
	if err := migrate(ctx, pool); err != nil {
		log.Fatal(err)
	}
	fmt.Println("second deploy (nothing new):")
	if err := migrate(ctx, pool); err != nil {
		log.Fatal(err)
	}
}
