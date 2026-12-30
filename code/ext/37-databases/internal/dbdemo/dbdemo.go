// Package dbdemo holds the connection string shared by the topic 37 examples.
package dbdemo

import "os"

// DSN reads DATABASE_URL, defaulting to the throwaway container the guide uses:
//
//	docker run --rm -d --name guide-pg -p 127.0.0.1:55432:5432 \
//	  -e POSTGRES_PASSWORD=guide postgres:17-alpine
func DSN() string {
	if v := os.Getenv("DATABASE_URL"); v != "" {
		return v
	}
	return "postgres://postgres:guide@127.0.0.1:55432/postgres?sslmode=disable"
}
