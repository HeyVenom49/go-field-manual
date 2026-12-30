package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"net/mail"
	"strings"
	"time"
)

// SessionTTL is how long a login lasts.
const SessionTTL = 7 * 24 * time.Hour

var (
	ErrNoUser     = errors.New("auth: no such user")
	ErrEmailTaken = errors.New("auth: email already has an account")
	ErrNoSession  = errors.New("auth: not logged in") // missing, expired or logged out
	ErrBadEmail   = errors.New("auth: not an email address")
)

// User is a shop account.
type User struct {
	ID           string
	Email        string // always lowercase (NormalizeEmail)
	PasswordHash string
	Admin        bool
}

// Users stores accounts and sessions. A session is stored by the hash of
// its token, never the token itself: someone who reads the database
// still can't log in as anyone.
type Users interface {
	CreateUser(ctx context.Context, u User) error // ErrEmailTaken if the email is used
	UserByEmail(ctx context.Context, email string) (User, error)
	CreateSession(ctx context.Context, userID string, tokenHash []byte, expires time.Time) error
	// SessionUser returns the session's user, or ErrNoSession if the
	// session doesn't exist or has expired by now.
	SessionUser(ctx context.Context, tokenHash []byte, now time.Time) (User, error)
	DeleteSession(ctx context.Context, tokenHash []byte) error
}

// NewToken makes a session token: 32 random bytes, as text for the cookie,
// and its hash for the store.
func NewToken() (token string, hash []byte) {
	b := make([]byte, 32)
	rand.Read(b)
	token = base64.RawURLEncoding.EncodeToString(b)
	return token, HashToken(token)
}

// HashToken is the SHA-256 of a token. A fast hash is right here (unlike
// passwords): the token is already 256 random bits, so there's nothing to
// guess.
func HashToken(token string) []byte {
	h := sha256.Sum256([]byte(token))
	return h[:]
}

// NormalizeEmail trims and lowercases an email address, and checks it is
// one bare address ("asha@example.com", not "Asha <asha@example.com>").
func NormalizeEmail(s string) (string, error) {
	s = strings.ToLower(strings.TrimSpace(s))
	a, err := mail.ParseAddress(s)
	if err != nil || a.Address != s || len(s) > 254 {
		return "", ErrBadEmail
	}
	return s, nil
}
