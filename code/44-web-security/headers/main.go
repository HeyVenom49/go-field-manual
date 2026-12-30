// Defense-in-depth middleware: security headers, cross-origin (CSRF)
// protection with http.CrossOriginProtection (Go 1.25), a body-size limit,
// and safe cookie attributes.
package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"sort"
)

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", "default-src 'self'; frame-ancestors 'none'")
		h.Set("Strict-Transport-Security", "max-age=63072000; includeSubDomains")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20) // 1 MiB
		next.ServeHTTP(w, r)
	})
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /account/email", func(w http.ResponseWriter, r *http.Request) {
		http.SetCookie(w, &http.Cookie{
			Name: "session", Value: "opaque-id", Path: "/",
			HttpOnly: true,                 // JavaScript can't read it (limits XSS damage)
			Secure:   true,                 // HTTPS only
			SameSite: http.SameSiteLaxMode, // not sent on cross-site POSTs
		})
		fmt.Fprint(w, "email changed")
	})
	csrf := http.NewCrossOriginProtection()
	h := securityHeaders(csrf.Handler(mux))

	send := func(label string, mod func(*http.Request)) *httptest.ResponseRecorder {
		req := httptest.NewRequest("POST", "https://shop.example/account/email", nil)
		mod(req)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		fmt.Printf("%-34s → %d\n", label, rec.Code)
		return rec
	}
	rec := send("same-origin form POST", func(r *http.Request) { r.Header.Set("Sec-Fetch-Site", "same-origin") })
	send("POST from evil.example (CSRF)", func(r *http.Request) { r.Header.Set("Sec-Fetch-Site", "cross-site") })

	keys := make([]string, 0)
	for k := range rec.Header() {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Printf("  %s: %s\n", k, rec.Header().Get(k))
	}
}
