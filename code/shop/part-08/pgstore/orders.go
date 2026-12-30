package pgstore

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/you/dukaan/order"
)

// ListOrders returns the customer's newest orders first, at most limit.
// The orders_by_customer index makes this fast however many orders
// the shop has.
func (s *Store) ListOrders(ctx context.Context, customerID string, limit int) ([]order.Order, error) {
	rows, err := s.pool.Query(ctx, `SELECT id FROM orders WHERE customer_id = $1
		ORDER BY created_at DESC LIMIT $2`, customerID, limit)
	if err != nil {
		return nil, err
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, err
	}
	out := make([]order.Order, 0, len(ids))
	for _, id := range ids { // a few queries per page of orders is fine at this size
		o, err := s.GetOrder(ctx, id)
		if err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	return out, nil
}
