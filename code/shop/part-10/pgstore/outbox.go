package pgstore

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/you/dukaan/receipt"
)

// maxAttempts is how often a message is tried before it's left for a
// person to look at.
const maxAttempts = 10

// ProcessOutbox claims up to limit unsent messages and hands them to fn,
// all inside one transaction.
//
// FOR UPDATE SKIP LOCKED is what lets several copies of the shop run
// workers at once: each locks the rows it takes, and the others skip
// those rows instead of waiting for them. If a worker crashes mid-batch,
// its transaction rolls back, the locks go, and the rows are unsent again.
func (s *Store) ProcessOutbox(ctx context.Context, limit int, fn func(context.Context, receipt.Message) error) (int, error) {
	done := 0
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT ob.id, ob.order_id, coalesce(u.email, '')
			FROM outbox ob
			JOIN orders o ON o.id = ob.order_id
			LEFT JOIN users u ON u.id = o.customer_id
			WHERE ob.sent_at IS NULL AND ob.attempts < $1
			ORDER BY ob.id LIMIT $2
			FOR UPDATE OF ob SKIP LOCKED`, maxAttempts, limit)
		if err != nil {
			return err
		}
		batch, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (receipt.Message, error) {
			var m receipt.Message
			err := r.Scan(&m.ID, &m.OrderID, &m.To)
			return m, err
		})
		if err != nil {
			return err
		}
		for _, m := range batch {
			q := "UPDATE outbox SET attempts = attempts + 1 WHERE id = $1"
			if fn(ctx, m) == nil {
				q = "UPDATE outbox SET sent_at = now() WHERE id = $1"
				done++
			}
			if _, err := tx.Exec(ctx, q, m.ID); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	return done, nil
}

// OutboxPending counts messages not yet sent. The partial index from
// 003_outbox.sql keeps this cheap however many sent rows pile up.
func (s *Store) OutboxPending(ctx context.Context) (int, error) {
	var n int
	err := s.pool.QueryRow(ctx, "SELECT count(*) FROM outbox WHERE sent_at IS NULL").Scan(&n)
	return n, err
}
