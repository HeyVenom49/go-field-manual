// CORS lets a browser app on another origin call your API. Separately,
// http.CrossOriginProtection (Go 1.25+) blocks cross-site form posts (CSRF).
package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
)

var allowedOrigins = []string{"https://shop.example.com"}

func cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		w.Header().Add("Vary", "Origin") // responses differ per origin: tell caches
		if slices.Contains(allowedOrigins, origin) {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Credentials", "true")
		}
		// Preflight: the browser asks before sending a non-simple request.
		if r.Method == http.MethodOptions && r.Header.Get("Access-Control-Request-Method") != "" {
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE")
			w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
			w.Header().Set("Access-Control-Max-Age", "600")
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func main() {
	api := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, "ok") })
	h := cors(api)

	try := func(method, origin string, preflight bool) {
		req := httptest.NewRequest(method, "/api/cart", nil)
		req.Header.Set("Origin", origin)
		if preflight {
			req.Header.Set("Access-Control-Request-Method", "PATCH")
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		allow := rec.Header().Get("Access-Control-Allow-Origin")
		if allow == "" {
			allow = "(none: browser blocks the response)"
		}
		fmt.Printf("%-7s from %-28s → %d, Allow-Origin: %s\n", method, origin, rec.Code, allow)
	}
	try("OPTIONS", "https://shop.example.com", true)
	try("GET", "https://shop.example.com", false)
	try("GET", "https://evil.example.net", false)

	// CSRF protection: a browser sends Sec-Fetch-Site on every request.
	csrf := http.NewCrossOriginProtection()
	protected := csrf.Handler(api)
	for _, site := range []string{"same-origin", "cross-site"} {
		req := httptest.NewRequest("POST", "/account/email", nil)
		req.Header.Set("Sec-Fetch-Site", site)
		rec := httptest.NewRecorder()
		protected.ServeHTTP(rec, req)
		fmt.Printf("POST with Sec-Fetch-Site: %-11s → %d\n", site, rec.Code)
	}
}
