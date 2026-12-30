package receipt_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/you/dukaan/receipt"
	"github.com/you/dukaan/receipt/fakemail"
)

func TestTrySubmitBusy(t *testing.T) {
	m := &fakemail.Mailer{Delay: 200 * time.Millisecond} // the one worker is busy with its first email
	p := receipt.NewPool(m, 1, 2)
	defer p.Close()
	js := jobs(4)
	var busy int
	for _, j := range js {
		if err := p.TrySubmit(j); errors.Is(err, receipt.ErrBusy) {
			busy++
		}
	}
	// One job is with the worker, two wait in the queue, the fourth is refused.
	// (The worker may not have taken the first job yet, so allow 1 or 2.)
	if busy < 1 || busy > 2 {
		t.Errorf("busy = %d, want 1 or 2", busy)
	}
}

func TestSendStopsWhenCancelled(t *testing.T) {
	m := &fakemail.Mailer{Delay: time.Minute}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	start := time.Now()
	err := m.Send(ctx, "a@example.com", "s", "b")
	if !errors.Is(err, context.Canceled) {
		t.Errorf("err = %v, want context.Canceled", err)
	}
	if time.Since(start) > time.Second {
		t.Error("Send waited out its delay instead of stopping")
	}
}
