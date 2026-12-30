package pgstore

import (
	"context"
	"testing"

	"github.com/you/dukaan/catalog"
	"github.com/you/dukaan/internal/storetest"
)

func TestOutboxContract(t *testing.T) {
	storetest.RunOutbox(t, func(t *testing.T, seed ...catalog.Product) storetest.OutboxStore {
		s := New(testPool(t))
		for _, p := range seed {
			if err := s.UpsertProduct(context.Background(), p); err != nil {
				t.Fatal(err)
			}
		}
		return s
	})
}
