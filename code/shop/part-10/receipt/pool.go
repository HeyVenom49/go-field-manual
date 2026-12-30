package receipt

import (
	"context"
	"errors"
	"log/slog"
	"sync"

	"github.com/you/dukaan/internal/safe"
)

// Pool sends receipts in the background with a fixed number of workers.
// Checkout hands a job over and carries on; the customer never waits for
// the email. The number of workers caps how hard the email provider is
// hit, however many orders arrive at once.
type Pool struct {
	m    Mailer
	jobs chan Job
	wg   sync.WaitGroup
}

// NewPool starts `workers` goroutines. Up to `queue` jobs can wait.
func NewPool(m Mailer, workers, queue int) *Pool {
	p := &Pool{m: m, jobs: make(chan Job, queue)}
	for range workers {
		p.wg.Go(p.work)
	}
	return p
}

// Submit queues a receipt. If the queue is full, it waits for room.
func (p *Pool) Submit(j Job) {
	p.jobs <- j
}

// Close stops taking jobs, lets the workers finish the queue, and waits
// for them to exit. Don't call Submit after Close: sending on a closed
// channel panics.
func (p *Pool) Close() {
	close(p.jobs) // the sender closes; each worker's range loop then ends
	p.wg.Wait()
}

func (p *Pool) work() {
	for j := range p.jobs {
		err := safe.Do(func() error { // one bad email can't kill the worker
			return p.m.Send(context.Background(), j.To, j.Subject(), j.Body())
		})
		if err != nil {
			slog.Error("receipt not sent", "order", j.Order.ID, "err", err)
		}
	}
}

// ErrBusy means the queue is full right now.
var ErrBusy = errors.New("receipt: queue is full")

// TrySubmit queues a receipt only if there's room, and never waits.
// The default case runs when the send can't happen straight away.
func (p *Pool) TrySubmit(j Job) error {
	select {
	case p.jobs <- j:
		return nil
	default:
		return ErrBusy
	}
}
