package payment

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/you/dukaan/money"
)

// ErrOpen means the breaker is open: the provider failed too often, so
// the shop fails fast instead of making every customer wait for a
// timeout. It's not retryable.
var ErrOpen = errors.New("payment: circuit breaker open")

// Breaker is a circuit breaker. Closed: calls go through. After
// Threshold failures in a row it opens: calls fail at once. After
// Cooldown it lets one probe through (half-open). If the probe works it
// closes again; if not, it stays open for another Cooldown.
type Breaker struct {
	Next      Payments
	Threshold int              // zero means 5
	Cooldown  time.Duration    // zero means 30s
	Now       func() time.Time // nil means time.Now; tests pass a fake clock

	mu       sync.Mutex
	failures int
	open     bool
	openedAt time.Time
	probing  bool
}

func (b *Breaker) Charge(ctx context.Context, key string, amount money.Paise) (string, error) {
	if err := b.before(); err != nil {
		return "", err
	}
	id, err := b.Next.Charge(ctx, key, amount)
	b.after(errors.Is(err, ErrUnavailable)) // a declined card means the provider is fine
	return id, err
}

func (b *Breaker) before() error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if !b.open {
		return nil
	}
	if b.probing || b.now().Sub(b.openedAt) < b.cooldown() {
		return ErrOpen
	}
	b.probing = true // half-open: this call is the one probe
	return nil
}

func (b *Breaker) after(failed bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	wasProbe := b.probing
	b.probing = false
	if !failed {
		b.open, b.failures = false, 0
		return
	}
	b.failures++
	if wasProbe || b.failures >= b.threshold() {
		b.open, b.openedAt = true, b.now()
	}
}

func (b *Breaker) now() time.Time {
	if b.Now != nil {
		return b.Now()
	}
	return time.Now()
}

func (b *Breaker) threshold() int {
	if b.Threshold > 0 {
		return b.Threshold
	}
	return 5
}

func (b *Breaker) cooldown() time.Duration {
	if b.Cooldown > 0 {
		return b.Cooldown
	}
	return 30 * time.Second
}
