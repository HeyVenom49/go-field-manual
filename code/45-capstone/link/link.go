// Package link is the domain core of the URL shortener: the Link type, the
// business rules (Service) and the storage port (Store). It imports no HTTP
// and no database code, so it is easy to test and the storage can be swapped.
//
// It lives outside internal/ so a store in another module (the Postgres store
// in code/ext/45-capstone/pgstore) can implement Store.
package link

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"time"
)

// Link is one short code pointing at a long URL.
type Link struct {
	Code      string
	URL       string
	Hits      int64
	CreatedAt time.Time
}

// Sentinel errors: callers check them with errors.Is (Topic 19).
var (
	ErrNotFound  = errors.New("link not found")
	ErrCodeTaken = errors.New("code already in use")
	ErrInvalid   = errors.New("invalid input")
)

// ValidationError says which field was wrong. errors.Is(err, ErrInvalid) is true.
type ValidationError struct {
	Field, Msg string
}

func (e *ValidationError) Error() string        { return e.Field + ": " + e.Msg }
func (e *ValidationError) Is(target error) bool { return target == ErrInvalid }

// Store is the port the service needs. Implementations: internal/memstore
// (tests, demo) and ext/45-capstone/pgstore (Postgres).
type Store interface {
	Create(ctx context.Context, l Link) error // ErrCodeTaken if the code exists
	Get(ctx context.Context, code string) (Link, error)
	IncrementHits(ctx context.Context, code string) error
	Delete(ctx context.Context, code string) error // ErrNotFound if missing
	Ping(ctx context.Context) error
}

// Service holds the business rules.
type Service struct {
	store   Store
	now     func() time.Time
	newCode func() string
}

// NewService wires a Service. now and newCode may be nil to use the real
// clock and random codes; tests and the demo pass fixed ones.
func NewService(store Store, now func() time.Time, newCode func() string) *Service {
	if now == nil {
		now = func() time.Time { return time.Now().UTC() }
	}
	if newCode == nil {
		newCode = RandomCode
	}
	return &Service{store: store, now: now, newCode: newCode}
}

var aliasRE = regexp.MustCompile(`^[A-Za-z0-9_-]{3,32}$`)

// reserved codes would shadow the API's own routes.
var reserved = map[string]bool{"api": true, "healthz": true, "readyz": true}

func validateURL(raw string) error {
	if raw == "" {
		return &ValidationError{"url", "is required"}
	}
	if len(raw) > 2048 {
		return &ValidationError{"url", "is longer than 2048 characters"}
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return &ValidationError{"url", "must be an absolute http or https URL"}
	}
	return nil
}

// Create stores a new link with the given alias, or a generated code.
func (s *Service) Create(ctx context.Context, rawURL, alias string) (Link, error) {
	if err := validateURL(rawURL); err != nil {
		return Link{}, err
	}
	if alias != "" {
		if !aliasRE.MatchString(alias) || reserved[alias] {
			return Link{}, &ValidationError{"alias", "must be 3-32 letters, digits, '-' or '_' and not reserved"}
		}
		l := Link{Code: alias, URL: rawURL, CreatedAt: s.now()}
		if err := s.store.Create(ctx, l); err != nil {
			return Link{}, fmt.Errorf("create %q: %w", alias, err)
		}
		return l, nil
	}
	// Generated codes can collide (rarely): retry a few times.
	for range 3 {
		l := Link{Code: s.newCode(), URL: rawURL, CreatedAt: s.now()}
		err := s.store.Create(ctx, l)
		if err == nil {
			return l, nil
		}
		if !errors.Is(err, ErrCodeTaken) {
			return Link{}, fmt.Errorf("create link: %w", err)
		}
	}
	return Link{}, fmt.Errorf("create link: no free code after 3 attempts: %w", ErrCodeTaken)
}

// Resolve returns the target URL and counts the visit.
func (s *Service) Resolve(ctx context.Context, code string) (string, error) {
	l, err := s.store.Get(ctx, code)
	if err != nil {
		return "", fmt.Errorf("resolve %q: %w", code, err)
	}
	if err := s.store.IncrementHits(ctx, code); err != nil {
		return "", fmt.Errorf("count hit %q: %w", code, err)
	}
	return l.URL, nil
}

// Stats returns a link with its hit count.
func (s *Service) Stats(ctx context.Context, code string) (Link, error) {
	l, err := s.store.Get(ctx, code)
	if err != nil {
		return Link{}, fmt.Errorf("stats %q: %w", code, err)
	}
	return l, nil
}

// Delete removes a link.
func (s *Service) Delete(ctx context.Context, code string) error {
	if err := s.store.Delete(ctx, code); err != nil {
		return fmt.Errorf("delete %q: %w", code, err)
	}
	return nil
}

// Ready reports whether the store is reachable (used by /readyz).
func (s *Service) Ready(ctx context.Context) error { return s.store.Ping(ctx) }

const alphabet = "abcdefghijkmnpqrstuvwxyzABCDEFGHJKLMNPQRSTUVWXYZ23456789" // no 0/O, 1/l/I

// RandomCode returns a 7-character code from crypto/rand (56^7 ≈ 1.7 trillion).
func RandomCode() string {
	b := make([]byte, 7)
	rand.Read(b)
	for i := range b {
		b[i] = alphabet[int(b[i])%len(alphabet)]
	}
	return string(b)
}
