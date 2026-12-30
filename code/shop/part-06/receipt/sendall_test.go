package receipt_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/you/dukaan/order"
	"github.com/you/dukaan/receipt"
	"github.com/you/dukaan/receipt/fakemail"
)

func jobs(n int) []receipt.Job {
	out := make([]receipt.Job, n)
	for i := range out {
		out[i] = receipt.Job{To: fmt.Sprintf("c%d@example.com", i), Order: order.Order{ID: fmt.Sprintf("ord_%d", i)}}
	}
	return out
}

func TestSendAll(t *testing.T) {
	m := &fakemail.Mailer{}
	if err := receipt.SendAll(context.Background(), m, jobs(10)); err != nil {
		t.Fatal(err)
	}
	if got := len(m.Sent()); got != 10 {
		t.Errorf("sent %d emails, want 10", got)
	}
}

func TestSendAllReportsEveryFailure(t *testing.T) {
	down := errors.New("mail server down")
	m := &fakemail.Mailer{Fail: func(to string) error {
		if to == "c3@example.com" || to == "c7@example.com" {
			return down
		}
		return nil
	}}
	err := receipt.SendAll(context.Background(), m, jobs(10))
	if !errors.Is(err, down) {
		t.Fatalf("err = %v, want it to include the mail error", err)
	}
	if got := len(m.Sent()); got != 8 {
		t.Errorf("sent %d, want the other 8 to still go out", got)
	}
}
