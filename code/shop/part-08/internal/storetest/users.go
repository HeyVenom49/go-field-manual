package storetest

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/you/dukaan/auth"
)

// RunUsers is the shared test suite for user and session storage.
func RunUsers(t *testing.T, newUsers func(t *testing.T) auth.Users) {
	ctx := context.Background()
	asha := auth.User{ID: "usr_1", Email: "asha@example.com", PasswordHash: "$2a$12$hash"}
	now := time.Date(2026, 3, 7, 10, 0, 0, 0, time.UTC)

	t.Run("CreateAndFind", func(t *testing.T) {
		u := newUsers(t)
		if err := u.CreateUser(ctx, asha); err != nil {
			t.Fatal(err)
		}
		got, err := u.UserByEmail(ctx, "asha@example.com")
		if err != nil || got != asha {
			t.Errorf("UserByEmail = %+v, %v; want %+v", got, err, asha)
		}
		if _, err := u.UserByEmail(ctx, "ravi@example.com"); !errors.Is(err, auth.ErrNoUser) {
			t.Errorf("unknown email: err = %v, want ErrNoUser", err)
		}
	})

	t.Run("EmailTaken", func(t *testing.T) {
		u := newUsers(t)
		u.CreateUser(ctx, asha)
		again := asha
		again.ID = "usr_2"
		if err := u.CreateUser(ctx, again); !errors.Is(err, auth.ErrEmailTaken) {
			t.Errorf("err = %v, want ErrEmailTaken", err)
		}
	})

	t.Run("SessionLifecycle", func(t *testing.T) {
		u := newUsers(t)
		u.CreateUser(ctx, asha)
		_, hash := auth.NewToken()
		if err := u.CreateSession(ctx, asha.ID, hash, now.Add(time.Hour)); err != nil {
			t.Fatal(err)
		}
		if got, err := u.SessionUser(ctx, hash, now); err != nil || got.ID != asha.ID {
			t.Errorf("SessionUser = %+v, %v; want asha", got, err)
		}
		if _, err := u.SessionUser(ctx, hash, now.Add(2*time.Hour)); !errors.Is(err, auth.ErrNoSession) {
			t.Errorf("expired: err = %v, want ErrNoSession", err)
		}
		if err := u.DeleteSession(ctx, hash); err != nil {
			t.Fatal(err)
		}
		if _, err := u.SessionUser(ctx, hash, now); !errors.Is(err, auth.ErrNoSession) {
			t.Errorf("after logout: err = %v, want ErrNoSession", err)
		}
		_, other := auth.NewToken()
		if _, err := u.SessionUser(ctx, other, now); !errors.Is(err, auth.ErrNoSession) {
			t.Errorf("unknown token: err = %v, want ErrNoSession", err)
		}
	})
}
