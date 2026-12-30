// Bulkhead + timeout + fallback: calls to the optional recommendations
// service get at most 2 concurrent slots and 100ms each. When it's slow, the
// product page still renders, just without recommendations, and the slow
// dependency can't eat all goroutines and connections.
package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

var ErrBulkheadFull = errors.New("bulkhead full")

type Bulkhead struct{ slots chan struct{} }

func NewBulkhead(n int) *Bulkhead { return &Bulkhead{slots: make(chan struct{}, n)} }

func (b *Bulkhead) Do(ctx context.Context, fn func(context.Context) error) error {
	select {
	case b.slots <- struct{}{}: // take a slot…
		defer func() { <-b.slots }()
		return fn(ctx)
	default: // …or fail immediately instead of queueing
		return ErrBulkheadFull
	}
}

func slowRecommendations(ctx context.Context) error {
	select {
	case <-time.After(2 * time.Second): // the service is having a bad day
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func productPage(ctx context.Context, bh *Bulkhead) string {
	recs := "3 recommendations"
	ctx, cancel := context.WithTimeout(ctx, 100*time.Millisecond)
	defer cancel()
	if err := bh.Do(ctx, slowRecommendations); err != nil {
		recs = "no recommendations (" + err.Error() + ")" // fallback: degrade, don't fail
	}
	return "200 product page, " + recs
}

func main() {
	bh := NewBulkhead(2)
	results := make([]string, 5)
	var wg sync.WaitGroup
	start := time.Now()
	for i := range 5 {
		wg.Go(func() { results[i] = productPage(context.Background(), bh) })
	}
	wg.Wait()

	counts := map[string]int{}
	for _, r := range results {
		counts[r]++
	}
	fmt.Println(counts["200 product page, no recommendations (context deadline exceeded)"], "requests: timed out after 100ms → fallback")
	fmt.Println(counts["200 product page, no recommendations (bulkhead full)"], "requests: bulkhead full → fallback immediately")
	fmt.Println("all 5 pages rendered in under 500ms:", time.Since(start) < 500*time.Millisecond)
}
