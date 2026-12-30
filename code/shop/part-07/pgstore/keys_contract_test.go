package pgstore

import (
	"testing"

	"github.com/you/dukaan/checkout"
	"github.com/you/dukaan/internal/storetest"
)

func TestKeysContract(t *testing.T) {
	storetest.RunKeys(t, func(t *testing.T) checkout.Keys { return New(testPool(t)) })
}
