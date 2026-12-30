package storetest

import (
	"context"
	"errors"
	"testing"

	"github.com/you/dukaan/auth"
)

// AdminStore can make an account an admin (dukaanctl users promote).
type AdminStore interface {
	auth.Users
	SetAdmin(ctx context.Context, email string, admin bool) error
}

// RunSetAdmin checks promoting and demoting an account.
func RunSetAdmin(t *testing.T, newStore func(t *testing.T) AdminStore) {
	ctx := context.Background()
	s := newStore(t)
	if err := s.CreateUser(ctx, auth.User{ID: "usr_1", Email: "owner@example.com", PasswordHash: "x"}); err != nil {
		t.Fatal(err)
	}
	for _, admin := range []bool{true, false} {
		if err := s.SetAdmin(ctx, "owner@example.com", admin); err != nil {
			t.Fatal(err)
		}
		if u, _ := s.UserByEmail(ctx, "owner@example.com"); u.Admin != admin {
			t.Errorf("after SetAdmin(%v): Admin = %v", admin, u.Admin)
		}
	}
	if err := s.SetAdmin(ctx, "nobody@example.com", true); !errors.Is(err, auth.ErrNoUser) {
		t.Errorf("unknown email: err = %v, want ErrNoUser", err)
	}
}
