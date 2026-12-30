// Pool exhaustion: with MaxConns=2, the third concurrent request waits for a
// connection. Long transactions or leaked rows make this happen in production.
package main

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"goguide/ext/37-databases/internal/dbdemo"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	ctx := context.Background()
	cfg, err := pgxpool.ParseConfig(dbdemo.DSN())
	if err != nil {
		log.Fatal(err)
	}
	cfg.MaxConns = 2
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			// pg_sleep holds the connection for 300ms, like a slow query.
			if _, err := pool.Exec(ctx, `SELECT pg_sleep(0.3)`); err != nil {
				log.Println(err)
			}
		})
	}
	wg.Wait()

	s := pool.Stat()
	fmt.Println("max conns:", s.MaxConns())
	fmt.Println("acquires: ", s.AcquireCount())
	fmt.Println("had to wait for a connection:", s.EmptyAcquireCount() > 0)
	fmt.Println("total wait over 250ms:", s.AcquireDuration() > 250*time.Millisecond)

	// A request with a deadline gives up instead of queueing forever.
	short, cancel := context.WithTimeout(ctx, 50*time.Millisecond)
	defer cancel()
	c1, _ := pool.Acquire(ctx)
	c2, _ := pool.Acquire(ctx)
	_, err = pool.Acquire(short)
	fmt.Println("third acquire with 50ms deadline:", err)
	c1.Release()
	c2.Release()
}
