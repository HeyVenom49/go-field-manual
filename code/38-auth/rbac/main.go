// Authentication (who are you? → 401) and authorization (are you allowed? →
// 403) as two middleware, with role-based access control.
package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
)

type User struct {
	ID    string
	Roles []string
}

type ctxKey struct{}

// tokens stands in for session lookup or JWT verification.
var tokens = map[string]User{
	"tok-asha": {ID: "asha", Roles: []string{"support"}},
	"tok-ravi": {ID: "ravi", Roles: []string{"support", "admin"}},
}

func authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		user, found := tokens[raw]
		if !ok || !found {
			w.Header().Set("WWW-Authenticate", `Bearer realm="internal"`)
			http.Error(w, "unauthenticated", http.StatusUnauthorized) // 401: who are you?
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, user)))
	})
}

func requireRole(role string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user := r.Context().Value(ctxKey{}).(User)
		if !slices.Contains(user.Roles, role) {
			http.Error(w, "forbidden", http.StatusForbidden) // 403: known, but not allowed
			return
		}
		next.ServeHTTP(w, r)
	})
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /tickets", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "ticket list")
	})
	mux.Handle("DELETE /users/{id}", requireRole("admin", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "deleted ", r.PathValue("id"))
	})))
	app := authenticate(mux) // every route needs a valid token

	for _, tc := range []struct{ method, path, token string }{
		{"GET", "/tickets", ""},
		{"GET", "/tickets", "tok-forged"},
		{"GET", "/tickets", "tok-asha"},
		{"DELETE", "/users/9", "tok-asha"},
		{"DELETE", "/users/9", "tok-ravi"},
	} {
		req := httptest.NewRequest(tc.method, tc.path, nil)
		if tc.token != "" {
			req.Header.Set("Authorization", "Bearer "+tc.token)
		}
		rec := httptest.NewRecorder()
		app.ServeHTTP(rec, req)
		who := tc.token
		if who == "" {
			who = "(no token)"
		}
		fmt.Printf("%-6s %-9s %-11s → %d %s\n", tc.method, tc.path, who, rec.Code, strings.TrimSpace(rec.Body.String()))
	}
}
