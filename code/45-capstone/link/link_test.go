package link

import (
	"context"
	"errors"
	"testing"
	"time"
)

// fakeStore records calls and can be told to fail.
type fakeStore struct {
	links      map[string]Link
	takenFirst int // report ErrCodeTaken for this many Create calls
}

func newFake() *fakeStore { return &fakeStore{links: map[string]Link{}} }

func (f *fakeStore) Create(_ context.Context, l Link) error {
	if f.takenFirst > 0 {
		f.takenFirst--
		return ErrCodeTaken
	}
	if _, ok := f.links[l.Code]; ok {
		return ErrCodeTaken
	}
	f.links[l.Code] = l
	return nil
}
func (f *fakeStore) Get(_ context.Context, code string) (Link, error) {
	l, ok := f.links[code]
	if !ok {
		return Link{}, ErrNotFound
	}
	return l, nil
}
func (f *fakeStore) IncrementHits(_ context.Context, code string) error {
	l := f.links[code]
	l.Hits++
	f.links[code] = l
	return nil
}
func (f *fakeStore) Delete(_ context.Context, code string) error {
	if _, ok := f.links[code]; !ok {
		return ErrNotFound
	}
	delete(f.links, code)
	return nil
}
func (f *fakeStore) Ping(context.Context) error { return nil }

func fixed() time.Time { return time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC) }

func TestCreateValidation(t *testing.T) {
	tests := []struct {
		name, url, alias string
		wantField        string // "" means success
	}{
		{"generated code", "https://example.com/a", "", ""},
		{"custom alias", "https://example.com/a", "launch-2027", ""},
		{"empty url", "", "", "url"},
		{"relative url", "/just/a/path", "", "url"},
		{"ftp scheme", "ftp://example.com/file", "", "url"},
		{"javascript url", "javascript:alert(1)", "", "url"},
		{"alias too short", "https://example.com", "ab", "alias"},
		{"alias with space", "https://example.com", "my link", "alias"},
		{"reserved alias", "https://example.com", "api", "alias"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := NewService(newFake(), fixed, func() string { return "abc1234" })
			_, err := svc.Create(t.Context(), tt.url, tt.alias)
			if tt.wantField == "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			var ve *ValidationError
			if !errors.As(err, &ve) || ve.Field != tt.wantField || !errors.Is(err, ErrInvalid) {
				t.Fatalf("got %v, want a ValidationError on %q", err, tt.wantField)
			}
		})
	}
}

func TestCreateRetriesGeneratedCodeCollision(t *testing.T) {
	store := newFake()
	store.takenFirst = 2
	codes := []string{"aaaaaaa", "bbbbbbb", "ccccccc"}
	svc := NewService(store, fixed, func() string { c := codes[0]; codes = codes[1:]; return c })
	l, err := svc.Create(t.Context(), "https://example.com", "")
	if err != nil || l.Code != "ccccccc" {
		t.Fatalf("got %+v, %v; want code ccccccc after two collisions", l, err)
	}
}

func TestCreateAliasTaken(t *testing.T) {
	svc := NewService(newFake(), fixed, nil)
	svc.Create(t.Context(), "https://example.com/1", "promo")
	_, err := svc.Create(t.Context(), "https://example.com/2", "promo")
	if !errors.Is(err, ErrCodeTaken) {
		t.Fatalf("got %v, want ErrCodeTaken", err)
	}
}

func TestResolveCountsHits(t *testing.T) {
	svc := NewService(newFake(), fixed, nil)
	svc.Create(t.Context(), "https://example.com/docs", "docs")
	for range 3 {
		if _, err := svc.Resolve(t.Context(), "docs"); err != nil {
			t.Fatal(err)
		}
	}
	l, _ := svc.Stats(t.Context(), "docs")
	if l.Hits != 3 {
		t.Fatalf("hits = %d, want 3", l.Hits)
	}
	if _, err := svc.Resolve(t.Context(), "nope"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("got %v, want ErrNotFound", err)
	}
}

func TestRandomCode(t *testing.T) {
	seen := map[string]bool{}
	for range 1000 {
		c := RandomCode()
		if !aliasRE.MatchString(c) || len(c) != 7 || seen[c] {
			t.Fatalf("bad or duplicate code %q", c)
		}
		seen[c] = true
	}
}
