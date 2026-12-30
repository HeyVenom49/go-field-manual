package receipt

import (
	"context"
	"errors"
	"sync"
)

// SendAll sends every receipt at the same time, one goroutine each, and
// waits for all of them. Ten slow emails take as long as the slowest
// one, not ten times as long. Every failure is reported, joined into one
// error.
func SendAll(ctx context.Context, m Mailer, jobs []Job) error {
	errs := make([]error, len(jobs)) // each goroutine writes only its own slot
	var wg sync.WaitGroup
	for i, j := range jobs {
		wg.Go(func() { // Go 1.25+: Add(1), go func, and Done() in one call
			errs[i] = m.Send(ctx, j.To, j.Subject(), j.Body())
		})
	}
	wg.Wait()
	return errors.Join(errs...) // nil if every send worked
}
