package checkout

import (
	"context"
	"fmt"
	"sync"

	"github.com/you/dukaan/order"
)

// maxLookups caps how many product lookups run at once, so one big cart
// can't use up all of the store's connections.
const maxLookups = 4

// Quote fills in each line's price from the store, looking products up
// at the same time, at most 4 at once. The first error cancels the rest.
// The result keeps the cart's order.
func Quote(ctx context.Context, store Store, lines []order.Line) ([]order.Line, error) {
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)

	for _, l := range lines { // check the whole cart before starting any goroutine
		if l.Qty < 1 || l.Qty > 999 {
			return nil, fmt.Errorf("%s: %w", l.SKU, ErrBadQty)
		}
	}

	priced := make([]order.Line, len(lines))
	sem := make(chan struct{}, maxLookups) // a semaphore: 4 slots
	var wg sync.WaitGroup
	for i, l := range lines {
		wg.Go(func() {
			select {
			case sem <- struct{}{}: // take a slot, waiting if all 4 are taken
				defer func() { <-sem }()
			case <-ctx.Done():
				return // something already failed: don't start
			}
			p, err := store.GetProduct(ctx, l.SKU)
			if err != nil {
				cancel(fmt.Errorf("checkout: %w", err)) // only the first cause is kept
				return
			}
			priced[i] = order.Line{SKU: p.SKU, Qty: l.Qty, Price: p.Price} // never trust a price from the cart
		})
	}
	wg.Wait()
	if err := context.Cause(ctx); err != nil {
		return nil, err
	}
	return priced, nil
}
