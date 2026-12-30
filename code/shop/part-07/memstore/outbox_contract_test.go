package memstore

import (
	"testing"

	"github.com/you/dukaan/catalog"
	"github.com/you/dukaan/internal/storetest"
)

func TestOutboxContract(t *testing.T) {
	storetest.RunOutbox(t, func(t *testing.T, seed ...catalog.Product) storetest.OutboxStore { return New(seed...) })
}
