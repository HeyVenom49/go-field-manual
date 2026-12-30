package pgstore

import (
	"testing"

	"github.com/you/dukaan/auth"
	"github.com/you/dukaan/internal/storetest"
)

func TestUsersContract(t *testing.T) {
	storetest.RunUsers(t, func(t *testing.T) auth.Users { return New(testPool(t)) })
}
