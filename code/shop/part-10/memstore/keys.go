package memstore

import (
	"bytes"
	"context"

	"github.com/you/dukaan/checkout"
)

type keyRow struct {
	hash    []byte
	orderID string // "" while the order is being placed
}

func (s *Store) ClaimKey(ctx context.Context, customerID, key string, requestHash []byte) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.keys == nil {
		s.keys = map[string]keyRow{}
	}
	k := customerID + "\x00" + key
	row, seen := s.keys[k]
	switch {
	case !seen:
		s.keys[k] = keyRow{hash: requestHash}
		return "", nil
	case !bytes.Equal(row.hash, requestHash):
		return "", checkout.ErrKeyReused
	case row.orderID == "":
		return "", checkout.ErrKeyInFlight
	}
	return row.orderID, nil
}

func (s *Store) CompleteKey(ctx context.Context, customerID, key, orderID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	k := customerID + "\x00" + key
	row := s.keys[k]
	row.orderID = orderID
	s.keys[k] = row
	return nil
}

func (s *Store) ReleaseKey(ctx context.Context, customerID, key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.keys, customerID+"\x00"+key)
	return nil
}
