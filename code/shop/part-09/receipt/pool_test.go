package receipt_test

import (
	"testing"

	"github.com/you/dukaan/receipt"
	"github.com/you/dukaan/receipt/fakemail"
)

func TestPoolSendsEveryJob(t *testing.T) {
	m := &fakemail.Mailer{}
	p := receipt.NewPool(m, 3, 10)
	for _, j := range jobs(25) {
		p.Submit(j)
	}
	p.Close() // waits until every job is done
	if got := len(m.Sent()); got != 25 {
		t.Errorf("sent %d, want 25", got)
	}
}
