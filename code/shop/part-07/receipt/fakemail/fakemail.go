// Package fakemail is a Mailer for tests: it remembers what it "sent".
package fakemail

import (
	"context"
	"slices"
	"sync"
	"time"
)

// Email is one message the fake sent.
type Email struct{ To, Subject, Body string }

// Mailer records every email instead of sending it. It's safe to use
// from many goroutines at once: the mutex (Topic 24) guards sent.
type Mailer struct {
	Fail func(to string) error // nil means every send works

	// Delay makes each send take this long. A cancelled ctx stops the wait.
	Delay time.Duration

	mu   sync.Mutex
	sent []Email
	keys map[string]bool // keys SendOnce has seen
}

func (m *Mailer) Send(ctx context.Context, to, subject, body string) error {
	if m.Delay > 0 {
		select {
		case <-time.After(m.Delay):
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	if m.Fail != nil {
		if err := m.Fail(to); err != nil {
			return err
		}
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sent = append(m.sent, Email{To: to, Subject: subject, Body: body})
	return nil
}

// Sent returns a copy of every email sent so far.
func (m *Mailer) Sent() []Email {
	m.mu.Lock()
	defer m.mu.Unlock()
	return slices.Clone(m.sent)
}

// SendOnce sends unless this key was sent before, the way an email
// provider's idempotency key works.
func (m *Mailer) SendOnce(ctx context.Context, key, to, subject, body string) error {
	m.mu.Lock()
	seen := m.keys[key]
	m.mu.Unlock()
	if seen {
		return nil
	}
	if err := m.Send(ctx, to, subject, body); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.keys == nil {
		m.keys = map[string]bool{}
	}
	m.keys[key] = true
	return nil
}
