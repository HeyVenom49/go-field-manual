// Server-side sessions: a random ID in a locked-down cookie, the session data
// on the server. Logging out deletes it, so revocation is instant.
package main

import (
	"crypto/rand"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"time"
)

type sessionStore struct {
	mu   sync.Mutex
	data map[string]string // session ID → user ID (Redis in production)
}

func (s *sessionStore) login(w http.ResponseWriter, userID string) {
	id := rand.Text() // Go 1.24+: ≥128 bits of randomness, base32
	s.mu.Lock()
	s.data[id] = userID
	s.mu.Unlock()
	http.SetCookie(w, &http.Cookie{
		Name:     "sid",
		Value:    id,
		Path:     "/",
		MaxAge:   int((8 * time.Hour).Seconds()),
		HttpOnly: true,                 // JavaScript can't read it (XSS can't steal it)
		Secure:   true,                 // only sent over HTTPS
		SameSite: http.SameSiteLaxMode, // not sent on cross-site POSTs (CSRF)
	})
}

func (s *sessionStore) user(r *http.Request) (string, bool) {
	c, err := r.Cookie("sid")
	if err != nil {
		return "", false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	u, ok := s.data[c.Value]
	return u, ok
}

func (s *sessionStore) logout(r *http.Request) {
	if c, err := r.Cookie("sid"); err == nil {
		s.mu.Lock()
		delete(s.data, c.Value)
		s.mu.Unlock()
	}
}

func main() {
	store := &sessionStore{data: map[string]string{}}

	rec := httptest.NewRecorder()
	store.login(rec, "u_42")
	setCookie := rec.Header().Get("Set-Cookie")
	id := rec.Result().Cookies()[0].Value
	fmt.Println("Set-Cookie:", strings.Replace(setCookie, id, "<random-id>", 1))
	fmt.Println("session ID length:", len(id))

	req := httptest.NewRequest("GET", "/me", nil)
	req.AddCookie(&http.Cookie{Name: "sid", Value: id})
	u, ok := store.user(req)
	fmt.Println("lookup:", u, ok)

	store.logout(req)
	_, ok = store.user(req)
	fmt.Println("after logout:", ok)

	guess := httptest.NewRequest("GET", "/me", nil)
	guess.AddCookie(&http.Cookie{Name: "sid", Value: "AAAAAAAAAAAAAAAAAAAAAAAAAA"})
	_, ok = store.user(guess)
	fmt.Println("guessed ID:", ok)
}
