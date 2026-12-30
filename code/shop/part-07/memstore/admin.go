package memstore

import (
	"context"

	"github.com/you/dukaan/catalog"
)

// UpsertProduct adds a product, or replaces the one with the same SKU.
func (s *Store) UpsertProduct(ctx context.Context, p catalog.Product) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.products[p.SKU] = p
	return nil
}
