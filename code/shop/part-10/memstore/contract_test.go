package memstore

import (
	"testing"

	"github.com/you/dukaan/catalog"
	"github.com/you/dukaan/checkout"
	"github.com/you/dukaan/internal/storetest"
)

// The memory store must pass the same tests as every other store.
func TestContract(t *testing.T) {
	storetest.Run(t, func(t *testing.T, seed ...catalog.Product) checkout.Store {
		return New(seed...)
	})
}

func TestListOrdersContract(t *testing.T) {
	storetest.RunListOrders(t, func(t *testing.T, seed ...catalog.Product) storetest.OrderLister {
		return New(seed...)
	})
}
