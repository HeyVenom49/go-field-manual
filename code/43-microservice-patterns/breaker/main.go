// A circuit breaker: after too many consecutive failures it "opens" and fails
// fast for a cool-down period, then lets one probe through ("half-open"). A
// sick dependency gets time to recover, and callers stop wasting time on it.
package main

import (
	"errors"
	"fmt"
	"sync"
	"time"
)

type State int

const (
	Closed State = iota
	Open
	HalfOpen
)

func (s State) String() string { return [...]string{"closed", "open", "half-open"}[s] }

var ErrOpen = errors.New("circuit open: failing fast")

type Breaker struct {
	mu        sync.Mutex
	state     State
	failures  int
	threshold int
	cooldown  time.Duration
	openedAt  time.Time
	now       func() time.Time
}

func (b *Breaker) Call(fn func() error) error {
	b.mu.Lock()
	if b.state == Open {
		if b.now().Sub(b.openedAt) < b.cooldown {
			b.mu.Unlock()
			return ErrOpen // don't even try
		}
		b.state = HalfOpen // cool-down over: allow one probe
	}
	b.mu.Unlock()

	err := fn()

	b.mu.Lock()
	defer b.mu.Unlock()
	if err != nil {
		b.failures++
		if b.state == HalfOpen || b.failures >= b.threshold {
			b.state, b.openedAt = Open, b.now()
		}
		return err
	}
	b.state, b.failures = Closed, 0
	return nil
}

func main() {
	clock := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	b := &Breaker{threshold: 3, cooldown: 10 * time.Second, now: func() time.Time { return clock }}

	healthy := false
	calls := 0
	recommendations := func() error {
		calls++
		if !healthy {
			return errors.New("503 from recommendations")
		}
		return nil
	}
	try := func(label string) {
		err := b.Call(recommendations)
		fmt.Printf("%-24s err=%-28v state=%-9v backend calls=%d\n", label, err, b.state, calls)
	}

	for i := 1; i <= 5; i++ {
		try(fmt.Sprintf("request %d", i))
	}
	clock = clock.Add(11 * time.Second)
	try("after cooldown (probe)") // still failing → open again
	clock = clock.Add(11 * time.Second)
	healthy = true
	try("after cooldown (probe)") // succeeds → closed
	try("normal traffic")
}
