// Package retry retries an operation with exponential backoff.
package retry

import (
	"context"
	"time"
)

// Do calls fn up to attempts times, sleeping base, 2*base, 4*base, ... between
// failures. It stops early if ctx is cancelled.
func Do(ctx context.Context, attempts int, base time.Duration, fn func() error) error {
	var err error
	delay := base
	for i := range attempts {
		if err = fn(); err == nil {
			return nil
		}
		if i == attempts-1 {
			break
		}
		select {
		case <-time.After(delay):
			delay *= 2
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	return err
}
