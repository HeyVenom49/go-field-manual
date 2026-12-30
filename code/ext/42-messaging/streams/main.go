// Redis Streams with a consumer group: durable messages, several consumers
// sharing the work, per-message acks, and recovering messages from a consumer
// that crashed (XAUTOCLAIM).
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/redis/go-redis/v9"
)

const stream, group = "receipts", "mailers"

func main() {
	ctx := context.Background()
	addr := os.Getenv("REDIS_ADDR")
	if addr == "" {
		addr = "127.0.0.1:56379"
	}
	rdb := redis.NewClient(&redis.Options{Addr: addr})
	defer rdb.Close()
	rdb.Del(ctx, stream) // demo only: start empty

	// Producer: XADD appends to the stream (IDs are timestamps, not printed).
	for _, order := range []string{"A1", "B2", "C3"} {
		rdb.XAdd(ctx, &redis.XAddArgs{Stream: stream, Values: map[string]any{"order_id": order}})
	}
	rdb.XGroupCreate(ctx, stream, group, "0") // "0": the group starts from the beginning
	fmt.Println("stream length:", rdb.XLen(ctx, stream).Val())

	// Consumer c1 reads two messages, handles A1, then "crashes" before acking B2.
	res, err := rdb.XReadGroup(ctx, &redis.XReadGroupArgs{
		Group: group, Consumer: "c1", Streams: []string{stream, ">"}, Count: 2,
	}).Result()
	if err != nil {
		log.Fatal(err)
	}
	msgs := res[0].Messages
	fmt.Println("c1 received:", msgs[0].Values["order_id"], msgs[1].Values["order_id"])
	rdb.XAck(ctx, stream, group, msgs[0].ID)
	fmt.Println("c1 acked A1, then crashed while handling B2")

	// Consumer c2 gets the next new message.
	res, _ = rdb.XReadGroup(ctx, &redis.XReadGroupArgs{
		Group: group, Consumer: "c2", Streams: []string{stream, ">"}, Count: 10,
	}).Result()
	fmt.Println("c2 received:", res[0].Messages[0].Values["order_id"])
	rdb.XAck(ctx, stream, group, res[0].Messages[0].ID)

	pending := rdb.XPending(ctx, stream, group).Val()
	fmt.Printf("pending (delivered, not acked): %d, held by %v\n", pending.Count, pending.Consumers)

	// After a minimum idle time, c2 claims messages c1 never acked.
	time.Sleep(150 * time.Millisecond)
	claimed, _, err := rdb.XAutoClaim(ctx, &redis.XAutoClaimArgs{
		Stream: stream, Group: group, Consumer: "c2", MinIdle: 100 * time.Millisecond, Start: "0",
	}).Result()
	if err != nil {
		log.Fatal(err)
	}
	for _, m := range claimed {
		fmt.Println("c2 claimed and handled:", m.Values["order_id"], "(handler must be idempotent: c1 may have half-done it)")
		rdb.XAck(ctx, stream, group, m.ID)
	}
	fmt.Println("pending now:", rdb.XPending(ctx, stream, group).Val().Count)
}
