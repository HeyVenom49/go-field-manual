// A context carries a deadline and a cancellation signal down a call chain.
// Functions that may block take ctx as their first parameter and watch ctx.Done().
package main

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// queryOrders pretends to be a DB call that takes `cost` and respects ctx.
func queryOrders(ctx context.Context, cost time.Duration) ([]string, error) {
	select {
	case <-time.After(cost):
		return []string{"#1001", "#1002"}, nil
	case <-ctx.Done():
		return nil, ctx.Err() // context.DeadlineExceeded or context.Canceled
	}
}

func main() {
	// 1. Deadline: the query is fast enough
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	orders, err := queryOrders(ctx, 10*time.Millisecond)
	cancel() // always call cancel to release the timer and children
	fmt.Println("fast query:", orders, err)

	// 2. Deadline: the query is too slow
	ctx, cancel = context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	_, err = queryOrders(ctx, 400*time.Millisecond)
	fmt.Println("slow query:", err, "| is DeadlineExceeded:", errors.Is(err, context.DeadlineExceeded))

	// 3. Manual cancel with a cause (Go 1.20+)
	ctx2, cancel2 := context.WithCancelCause(context.Background())
	cancel2(errors.New("user logged out"))
	_, err = queryOrders(ctx2, time.Second)
	fmt.Println("cancelled:", err, "| cause:", context.Cause(ctx2))
}
