// At-least-once delivery in miniature: messages stay "in flight" until the
// consumer acks them. A consumer that crashes before acking gets the message
// redelivered, so consumers must be idempotent. Messages that keep failing go
// to a dead-letter queue instead of blocking the line.
package main

import (
	"errors"
	"fmt"
)

type Message struct {
	ID       string // idempotency key, set by the producer
	Body     string
	Attempts int
}

type Broker struct {
	queue    []Message
	inflight map[string]Message
	dead     []Message
	maxTries int
}

func NewBroker(maxTries int) *Broker {
	return &Broker{inflight: map[string]Message{}, maxTries: maxTries}
}

func (b *Broker) Publish(m Message) { b.queue = append(b.queue, m) }

// Receive hands out the next message and remembers it until Ack.
func (b *Broker) Receive() (Message, bool) {
	if len(b.queue) == 0 {
		return Message{}, false
	}
	m := b.queue[0]
	b.queue = b.queue[1:]
	m.Attempts++
	b.inflight[m.ID] = m
	return m, true
}

func (b *Broker) Ack(id string) { delete(b.inflight, id) }

// Nack (or a visibility timeout expiring) puts the message back, or into the
// dead-letter queue after too many attempts.
func (b *Broker) Nack(id string) {
	m := b.inflight[id]
	delete(b.inflight, id)
	if m.Attempts >= b.maxTries {
		b.dead = append(b.dead, m)
		return
	}
	b.queue = append(b.queue, m)
}

// TimeoutAll simulates the broker noticing that consumers died.
func (b *Broker) TimeoutAll() {
	for id := range b.inflight {
		b.Nack(id)
	}
}

// --- an idempotent consumer: sends each receipt exactly once ---

type ReceiptSender struct {
	processed map[string]bool // in production: a DB table with a unique key
	sent      int
}

var errMailDown = errors.New("mail provider returned 503")

func (r *ReceiptSender) Handle(m Message, crashAfterSend bool, failing map[string]bool) error {
	if r.processed[m.ID] {
		fmt.Printf("  %s attempt %d: duplicate, already sent → ack, no second email\n", m.ID, m.Attempts)
		return nil
	}
	if failing[m.ID] {
		return errMailDown
	}
	r.sent++
	fmt.Printf("  %s attempt %d: email sent (%s)\n", m.ID, m.Attempts, m.Body)
	r.processed[m.ID] = true // recorded together with the send (same DB transaction)
	if crashAfterSend {
		return errors.New("crashed before ack") // work done and recorded, but the broker never heard
	}
	return nil
}

func main() {
	b := NewBroker(3)
	r := &ReceiptSender{processed: map[string]bool{}}
	b.Publish(Message{ID: "order-A1", Body: "receipt for ₹1499"})
	b.Publish(Message{ID: "order-B2", Body: "receipt for ₹249"})
	b.Publish(Message{ID: "order-C3", Body: "receipt for ₹99"})

	fmt.Println("round 1 (consumer crashes after sending A1's email):")
	for {
		m, ok := b.Receive()
		if !ok {
			break
		}
		err := r.Handle(m, m.ID == "order-A1" && m.Attempts == 1, map[string]bool{"order-C3": true})
		switch {
		case err == nil:
			b.Ack(m.ID)
		case err.Error() == "crashed before ack":
			fmt.Printf("  %s: %v\n", m.ID, err) // no Ack: the broker still thinks A1 is in flight
		default:
			fmt.Printf("  %s attempt %d: %v → nack, retry later\n", m.ID, m.Attempts, err)
			b.Nack(m.ID)
		}
	}

	fmt.Println("visibility timeout passes: unacked messages are redelivered")
	b.TimeoutAll()
	for {
		m, ok := b.Receive()
		if !ok {
			break
		}
		if err := r.Handle(m, false, map[string]bool{"order-C3": true}); err != nil {
			fmt.Printf("  %s attempt %d: %v → nack\n", m.ID, m.Attempts, err)
			b.Nack(m.ID)
			continue
		}
		b.Ack(m.ID)
	}
	fmt.Printf("emails sent: %d, dead-lettered: %d (%s after %d attempts)\n", r.sent, len(b.dead), b.dead[0].ID, b.dead[0].Attempts)
}
