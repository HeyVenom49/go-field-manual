// The transactional outbox: write the business change AND the event in the
// same database transaction, then a relay publishes events from the outbox
// table. No more "order saved but event lost" (or "event sent, order rolled
// back"). The demo's "database" is a mutex-protected struct.
package main

import (
	"errors"
	"fmt"
	"sync"
)

type DB struct {
	mu     sync.Mutex
	orders map[string]int
	outbox []OutboxRow
}

type OutboxRow struct {
	ID        int
	Topic     string
	Payload   string
	Published bool
}

// PlaceOrder: both inserts commit together, or neither does.
func (db *DB) PlaceOrder(id string, total int, fail bool) error {
	db.mu.Lock() // BEGIN
	defer db.mu.Unlock()
	if fail {
		return errors.New("constraint violation") // ROLLBACK: no order, no event
	}
	db.orders[id] = total
	db.outbox = append(db.outbox, OutboxRow{ID: len(db.outbox) + 1, Topic: "order.placed", Payload: fmt.Sprintf(`{"order_id":%q,"total":%d}`, id, total)})
	return nil // COMMIT
}

type Broker struct{ published []string }

func (b *Broker) Publish(topic, payload string) error {
	b.published = append(b.published, topic+" "+payload)
	return nil
}

// Relay runs in the background (polling, or reading the DB's change stream).
func (db *DB) Relay(b *Broker) int {
	db.mu.Lock()
	defer db.mu.Unlock()
	n := 0
	for i := range db.outbox {
		row := &db.outbox[i]
		if row.Published {
			continue
		}
		if err := b.Publish(row.Topic, row.Payload); err != nil {
			break // retry on the next tick; order is preserved
		}
		row.Published = true // if we crash right here, the row is published again: at-least-once
		n++
	}
	return n
}

func main() {
	db := &DB{orders: map[string]int{}}
	b := &Broker{}

	fmt.Println("place A1:", db.PlaceOrder("A1", 149900, false))
	fmt.Println("place B2:", db.PlaceOrder("B2", 0, true))
	fmt.Println("place C3:", db.PlaceOrder("C3", 9900, false))
	fmt.Printf("orders in DB: %d, outbox rows: %d\n", len(db.orders), len(db.outbox))

	fmt.Println("relay published:", db.Relay(b))
	fmt.Println("relay again (nothing new):", db.Relay(b))
	for _, p := range b.published {
		fmt.Println("  →", p)
	}
}
