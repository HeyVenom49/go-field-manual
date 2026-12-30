package pgstore

import (
	"testing"

	"github.com/you/dukaan/internal/storetest"
)

func TestSetAdminContract(t *testing.T) {
	storetest.RunSetAdmin(t, func(t *testing.T) storetest.AdminStore { return New(testPool(t)) })
}
