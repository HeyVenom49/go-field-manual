// "errgroup" with only the standard library: run tasks concurrently, return
// the first error, and cancel the others. (golang.org/x/sync/errgroup does
// exactly this; see the static figure on the page.)
package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

type Group struct {
	wg     sync.WaitGroup
	once   sync.Once
	err    error
	cancel context.CancelFunc
}

func WithContext(ctx context.Context) (*Group, context.Context) {
	ctx, cancel := context.WithCancel(ctx)
	return &Group{cancel: cancel}, ctx
}

func (g *Group) Go(f func() error) {
	g.wg.Go(func() {
		if err := f(); err != nil {
			g.once.Do(func() { // only the first error is kept
				g.err = err
				g.cancel() // tell the other tasks to stop
			})
		}
	})
}

func (g *Group) Wait() error {
	g.wg.Wait()
	g.cancel()
	return g.err
}

func task(ctx context.Context, name string, d time.Duration, fail bool) error {
	select {
	case <-time.After(d):
		if fail {
			return fmt.Errorf("%s: service unavailable", name)
		}
		return nil
	case <-ctx.Done():
		return ctx.Err() // cancelled because a sibling failed
	}
}

func main() {
	g, ctx := WithContext(context.Background())
	var mu sync.Mutex
	cancelled := 0
	run := func(name string, d time.Duration, fail bool) {
		g.Go(func() error {
			err := task(ctx, name, d, fail)
			if errors.Is(err, context.Canceled) {
				mu.Lock()
				cancelled++
				mu.Unlock()
			}
			return err
		})
	}
	run("inventory", 20*time.Millisecond, true) // fails fast
	run("pricing", 500*time.Millisecond, false)
	run("reviews", 500*time.Millisecond, false)

	err := g.Wait()
	fmt.Println("first error:", err)
	fmt.Println("tasks cancelled early:", cancelled)
}
