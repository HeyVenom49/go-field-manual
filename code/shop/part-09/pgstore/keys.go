package pgstore

import (
	"bytes"
	"context"

	"github.com/you/dukaan/checkout"
)

func (s *Store) ClaimKey(ctx context.Context, customerID, key string, requestHash []byte) (string, error) {
	tag, err := s.pool.Exec(ctx, `INSERT INTO idempotency_keys (customer_id, key, request_hash)
		VALUES ($1, $2, $3) ON CONFLICT DO NOTHING`, customerID, key, requestHash)
	if err != nil {
		return "", err
	}
	if tag.RowsAffected() == 1 {
		return "", nil // we won: this is a new key
	}
	var hash []byte
	var orderID *string // a pointer can hold SQL NULL
	err = s.pool.QueryRow(ctx, "SELECT request_hash, order_id FROM idempotency_keys WHERE customer_id = $1 AND key = $2",
		customerID, key).Scan(&hash, &orderID)
	switch {
	case err != nil:
		return "", err
	case !bytes.Equal(hash, requestHash):
		return "", checkout.ErrKeyReused
	case orderID == nil:
		return "", checkout.ErrKeyInFlight
	}
	return *orderID, nil
}

func (s *Store) CompleteKey(ctx context.Context, customerID, key, orderID string) error {
	_, err := s.pool.Exec(ctx, "UPDATE idempotency_keys SET order_id = $3 WHERE customer_id = $1 AND key = $2",
		customerID, key, orderID)
	return err
}

func (s *Store) ReleaseKey(ctx context.Context, customerID, key string) error {
	_, err := s.pool.Exec(ctx, "DELETE FROM idempotency_keys WHERE customer_id = $1 AND key = $2 AND order_id IS NULL",
		customerID, key)
	return err
}
