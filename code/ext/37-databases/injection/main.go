// SQL injection: what string concatenation lets an attacker do, and how
// placeholders stop it.
package main

import (
	"context"
	"fmt"
	"log"

	"goguide/ext/37-databases/internal/dbdemo"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dbdemo.DSN())
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()
	pool.Exec(ctx, `DROP TABLE IF EXISTS users`)
	pool.Exec(ctx, `CREATE TABLE users (email text, role text)`)
	pool.Exec(ctx, `INSERT INTO users VALUES ('asha@example.com','customer'), ('root@example.com','admin')`)

	input := "nobody@example.com' OR '1'='1" // typed into a login or search box

	// VULNERABLE: user input concatenated into SQL. The quote in the input
	// ends the string literal and the attacker's OR clause becomes SQL.
	unsafe := "SELECT email, role FROM users WHERE email = '" + input + "'"
	fmt.Println("concatenated:", count(ctx, pool, unsafe), "rows (every user leaked)")

	// FIX: a placeholder sends the value separately from the SQL text, so it
	// can only ever be compared as data.
	fmt.Println("placeholder: ", count(ctx, pool, "SELECT email, role FROM users WHERE email = $1", input), "rows")
}

func count(ctx context.Context, pool *pgxpool.Pool, sql string, args ...any) int {
	rows, err := pool.Query(ctx, sql, args...)
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()
	n := 0
	for rows.Next() {
		n++
	}
	return n
}
