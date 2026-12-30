package receipt_test

import (
	"runtime"
	"testing"
	"time"

	"github.com/you/dukaan/receipt"
	"github.com/you/dukaan/receipt/fakemail"
)

// After Close, every worker goroutine must be gone.
func TestPoolCloseNoLeak(t *testing.T) {
	before := runtime.NumGoroutine()
	p := receipt.NewPool(&fakemail.Mailer{}, 8, 16)
	for _, j := range jobs(50) {
		p.Submit(j)
	}
	p.Close()
	deadline := time.Now().Add(time.Second)
	for runtime.NumGoroutine() > before && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if after := runtime.NumGoroutine(); after > before {
		t.Errorf("goroutines: %d before, %d after Close: workers leaked", before, after)
	}
}
