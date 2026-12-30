// Redis with go-redis v9: cache-aside with JSON values and jittered TTLs,
// invalidation on write, pipelines, and a fixed-window rate limiter.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"time"

	"github.com/redis/go-redis/v9"
)

type Product struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Price int    `json:"price"`
}

var dbCalls int

func loadFromDB(_ context.Context, id int) (Product, error) {
	dbCalls++
	return Product{ID: id, Name: "Kettle", Price: 149900}, nil
}

// getProduct is cache-aside: Redis first, the database on a miss.
func getProduct(ctx context.Context, rdb *redis.Client, id int) (Product, string, error) {
	key := fmt.Sprintf("product:%d", id)
	raw, err := rdb.Get(ctx, key).Bytes()
	switch {
	case err == nil:
		var p Product
		if err := json.Unmarshal(raw, &p); err == nil {
			return p, "hit", nil
		}
		// a corrupt entry falls through to the DB
	case !errors.Is(err, redis.Nil): // redis.Nil = key not found; anything else is a Redis error
		log.Println("redis unavailable, serving from DB:", err) // degrade, don't fail
	}
	p, err := loadFromDB(ctx, id)
	if err != nil {
		return Product{}, "", err
	}
	b, _ := json.Marshal(p)
	ttl := 10*time.Minute + time.Duration(rand.IntN(60))*time.Second // jitter: keys don't all expire together
	rdb.Set(ctx, key, b, ttl)
	return p, "miss", nil
}

func allow(ctx context.Context, rdb *redis.Client, client string, limit int64) (bool, error) {
	key := fmt.Sprintf("ratelimit:%s:%d", client, time.Now().Unix()/60) // one key per minute
	pipe := rdb.TxPipeline()
	incr := pipe.Incr(ctx, key)
	pipe.Expire(ctx, key, 2*time.Minute)
	if _, err := pipe.Exec(ctx); err != nil { // one round trip for both commands
		return false, err
	}
	return incr.Val() <= limit, nil
}

func main() {
	ctx := context.Background()
	addr := os.Getenv("REDIS_ADDR")
	if addr == "" {
		addr = "127.0.0.1:56379" // the guide's throwaway redis:7-alpine container
	}
	rdb := redis.NewClient(&redis.Options{Addr: addr, DialTimeout: time.Second, ReadTimeout: 500 * time.Millisecond})
	defer rdb.Close()
	if err := rdb.Ping(ctx).Err(); err != nil {
		log.Fatal(err)
	}
	rdb.FlushDB(ctx) // demo only: start empty

	for range 3 {
		p, how, _ := getProduct(ctx, rdb, 42)
		fmt.Printf("GET product 42 → %-4s %+v (db calls: %d)\n", how, p, dbCalls)
	}
	ttl := rdb.TTL(ctx, "product:42").Val()
	fmt.Println("TTL between 10m and 11m:", ttl > 9*time.Minute && ttl <= 11*time.Minute)

	// On update: write the database, then delete the cache key.
	rdb.Del(ctx, "product:42")
	_, how, _ := getProduct(ctx, rdb, 42)
	fmt.Println("after update + DEL →", how)

	_, err := rdb.Get(ctx, "product:999").Result()
	fmt.Println("missing key error is redis.Nil:", errors.Is(err, redis.Nil))

	fmt.Print("rate limit 3/min for client-a: ")
	for range 5 {
		ok, _ := allow(ctx, rdb, "client-a", 3)
		fmt.Print(ok, " ")
	}
	fmt.Println()
}
