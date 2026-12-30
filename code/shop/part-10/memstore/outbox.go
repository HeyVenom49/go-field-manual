package memstore

import (
	"context"

	"github.com/you/dukaan/receipt"
)

type outboxRow struct {
	id      int64
	orderID string
	sent    bool
	claimed bool // a worker has it right now
}

// ProcessOutbox hands unsent messages to fn. The lock isn't held while fn
// runs (it sends email, which is slow); claimed stops two workers taking
// the same message meanwhile.
func (s *Store) ProcessOutbox(ctx context.Context, limit int, fn func(context.Context, receipt.Message) error) (int, error) {
	s.mu.Lock()
	var batch []receipt.Message
	var custs []string
	for i := range s.outbox {
		r := &s.outbox[i]
		if r.sent || r.claimed || len(batch) == limit {
			continue
		}
		r.claimed = true
		batch = append(batch, receipt.Message{ID: r.id, OrderID: r.orderID})
		custs = append(custs, s.orders[r.orderID].CustomerID)
	}
	s.mu.Unlock()

	done := 0
	for i, m := range batch {
		m.To = s.emailOf(custs[i])
		err := fn(ctx, m)
		s.mu.Lock()
		r := &s.outbox[m.ID-1]
		r.claimed = false
		if err == nil {
			r.sent = true
			done++
		}
		s.mu.Unlock()
	}
	return done, nil
}

// emailOf finds a user's email by ID, or "" if there's no such user.
func (s *Store) emailOf(userID string) string {
	s.u.mu.Lock()
	defer s.u.mu.Unlock()
	for _, u := range s.u.byEmail {
		if u.ID == userID {
			return u.Email
		}
	}
	return ""
}

// OutboxPending counts messages not yet sent.
func (s *Store) OutboxPending(ctx context.Context) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := 0
	for _, r := range s.outbox {
		if !r.sent {
			n++
		}
	}
	return n, nil
}
