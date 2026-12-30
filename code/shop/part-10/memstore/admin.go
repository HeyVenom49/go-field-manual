package memstore

import (
	"context"
	"slices"

	"github.com/you/dukaan/catalog"
)

// UpsertProduct adds a product, or replaces the one with the same SKU.
func (s *Store) UpsertProduct(ctx context.Context, p catalog.Product) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.products[p.SKU]; !ok { // a new SKU joins the sorted index (Topic 49)
		i, _ := slices.BinarySearch(s.skus, p.SKU)
		s.skus = slices.Insert(s.skus, i, p.SKU)
	}
	s.products[p.SKU] = p
	return nil
}
