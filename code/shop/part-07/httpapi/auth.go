package httpapi

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"net/http"
	"sync"
	"time"

	"github.com/you/dukaan/auth"
)

const sessionCookie = "dukaan_session"

const userKey ctxKey = iota + 100

// userFrom returns the logged-in user that requireUser put in the context.
func userFrom(ctx context.Context) auth.User {
	u, _ := ctx.Value(userKey).(auth.User)
	return u
}

type credentialsJSON struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// POST /v1/signup makes an account. It doesn't log in: that's /v1/login.
func (a *api) signup(w http.ResponseWriter, r *http.Request) {
	var in credentialsJSON
	if !decodeJSON(w, r, &in) {
		return
	}
	email, err := auth.NormalizeEmail(in.Email)
	if err != nil {
		writeProblem(w, http.StatusBadRequest, "that isn't an email address")
		return
	}
	hash, err := auth.HashPassword(in.Password)
	if errors.Is(err, auth.ErrBadPassword) {
		writeProblem(w, http.StatusBadRequest, err.Error())
		return
	}
	if err != nil {
		a.fail(w, r, err)
		return
	}
	b := make([]byte, 8)
	rand.Read(b)
	u := auth.User{ID: "usr_" + hex.EncodeToString(b), Email: email, PasswordHash: hash}
	if err := a.store.CreateUser(r.Context(), u); errors.Is(err, auth.ErrEmailTaken) {
		writeProblem(w, http.StatusConflict, "that email already has an account")
		return
	} else if err != nil {
		a.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"id": u.ID, "email": u.Email})
}

// dummyHash is checked when the email has no account, so a wrong email
// takes as long as a wrong password and the timing gives nothing away.
var dummyHash = sync.OnceValue(func() string {
	h, _ := auth.HashPassword("no such user, but take the time anyway")
	return h
})

// POST /v1/login checks the password and sets the session cookie.
func (a *api) login(w http.ResponseWriter, r *http.Request) {
	var in credentialsJSON
	if !decodeJSON(w, r, &in) {
		return
	}
	email, _ := auth.NormalizeEmail(in.Email)
	u, err := a.store.UserByEmail(r.Context(), email)
	if err != nil && !errors.Is(err, auth.ErrNoUser) {
		a.fail(w, r, err)
		return
	}
	hash := u.PasswordHash
	if err != nil {
		hash = dummyHash()
	}
	if !auth.CheckPassword(hash, in.Password) || err != nil {
		// One message for both cases: never tell a stranger which emails exist.
		writeProblem(w, http.StatusUnauthorized, "email or password is wrong")
		return
	}
	token, tokenHash := auth.NewToken()
	expires := time.Now().Add(auth.SessionTTL)
	if err := a.store.CreateSession(r.Context(), u.ID, tokenHash, expires); err != nil {
		a.fail(w, r, err)
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    token,
		Path:     "/",
		Expires:  expires,
		HttpOnly: true,                 // page JavaScript can't read it, so an XSS bug can't steal it
		Secure:   true,                 // only sent over HTTPS (browsers allow http://localhost too)
		SameSite: http.SameSiteLaxMode, // not sent on cross-site form posts
	})
	w.WriteHeader(http.StatusNoContent)
}

// POST /v1/logout ends the session in the store, not just in the browser.
func (a *api) logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(sessionCookie); err == nil {
		if err := a.store.DeleteSession(r.Context(), auth.HashToken(c.Value)); err != nil {
			a.fail(w, r, err)
			return
		}
	}
	http.SetCookie(w, &http.Cookie{Name: sessionCookie, Value: "", Path: "/", MaxAge: -1, HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode})
	w.WriteHeader(http.StatusNoContent)
}

// requireUser lets a request through only with a live session, and puts
// the user in its context.
func (a *api) requireUser(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie(sessionCookie)
		if err != nil {
			writeProblem(w, http.StatusUnauthorized, "log in first")
			return
		}
		u, err := a.store.SessionUser(r.Context(), auth.HashToken(c.Value), time.Now())
		if errors.Is(err, auth.ErrNoSession) {
			writeProblem(w, http.StatusUnauthorized, "log in first")
			return
		}
		if err != nil {
			a.fail(w, r, err)
			return
		}
		next(w, r.WithContext(context.WithValue(r.Context(), userKey, u)))
	}
}

// requireAdmin is requireUser plus an admin check. Logged in but not an
// admin is 403 Forbidden: we know who you are, and the answer is no.
func (a *api) requireAdmin(next http.HandlerFunc) http.HandlerFunc {
	return a.requireUser(func(w http.ResponseWriter, r *http.Request) {
		if !userFrom(r.Context()).Admin {
			writeProblem(w, http.StatusForbidden, "admins only")
			return
		}
		next(w, r)
	})
}
