package memstore

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/you/dukaan/auth"
)

// users holds accounts and sessions, with its own mutex: logging in
// doesn't have to wait for a checkout holding the product lock.
type users struct {
	mu       sync.Mutex
	byEmail  map[string]auth.User
	sessions map[string]session // key: the token hash, as a string
}

type session struct {
	userID  string
	expires time.Time
}

func (s *Store) CreateUser(ctx context.Context, u auth.User) error {
	s.u.mu.Lock()
	defer s.u.mu.Unlock()
	if s.u.byEmail == nil {
		s.u.byEmail = map[string]auth.User{}
	}
	if _, taken := s.u.byEmail[u.Email]; taken {
		return fmt.Errorf("create user: %w", auth.ErrEmailTaken)
	}
	s.u.byEmail[u.Email] = u
	return nil
}

func (s *Store) UserByEmail(ctx context.Context, email string) (auth.User, error) {
	s.u.mu.Lock()
	defer s.u.mu.Unlock()
	u, ok := s.u.byEmail[email]
	if !ok {
		return auth.User{}, auth.ErrNoUser
	}
	return u, nil
}

func (s *Store) CreateSession(ctx context.Context, userID string, tokenHash []byte, expires time.Time) error {
	s.u.mu.Lock()
	defer s.u.mu.Unlock()
	if s.u.sessions == nil {
		s.u.sessions = map[string]session{}
	}
	s.u.sessions[string(tokenHash)] = session{userID: userID, expires: expires}
	return nil
}

func (s *Store) SessionUser(ctx context.Context, tokenHash []byte, now time.Time) (auth.User, error) {
	s.u.mu.Lock()
	defer s.u.mu.Unlock()
	sess, ok := s.u.sessions[string(tokenHash)]
	if !ok || !now.Before(sess.expires) {
		return auth.User{}, auth.ErrNoSession
	}
	for _, u := range s.u.byEmail {
		if u.ID == sess.userID {
			return u, nil
		}
	}
	return auth.User{}, auth.ErrNoSession
}

func (s *Store) DeleteSession(ctx context.Context, tokenHash []byte) error {
	s.u.mu.Lock()
	defer s.u.mu.Unlock()
	delete(s.u.sessions, string(tokenHash))
	return nil
}

// SetAdmin makes an account an admin, or takes that away.
func (s *Store) SetAdmin(ctx context.Context, email string, admin bool) error {
	s.u.mu.Lock()
	defer s.u.mu.Unlock()
	u, ok := s.u.byEmail[email]
	if !ok {
		return auth.ErrNoUser
	}
	u.Admin = admin
	s.u.byEmail[email] = u
	return nil
}
