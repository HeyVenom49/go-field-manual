// Broken access control (IDOR): authentication says WHO you are; every
// handler must still check that this user may access THIS object.
package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
)

type Order struct{ ID, OwnerID, Total string }

var orders = map[string]Order{
	"1001": {"1001", "alice", "₹1499"},
	"1002": {"1002", "bob", "₹249"},
}

// userFrom stands in for real auth middleware (Topic 38).
func userFrom(r *http.Request) string { return r.Header.Get("X-Demo-User") }

// VULNERABLE: any logged-in user can read any order by changing the ID.
func getOrderVulnerable(w http.ResponseWriter, r *http.Request) {
	o, ok := orders[r.PathValue("id")]
	if !ok {
		http.NotFound(w, r)
		return
	}
	fmt.Fprintf(w, "order %s total %s", o.ID, o.Total)
}

// Fix: scope the lookup to the caller. Return 404, not 403, so attackers
// can't learn which IDs exist. In SQL: WHERE id = $1 AND owner_id = $2.
func getOrder(w http.ResponseWriter, r *http.Request) {
	o, ok := orders[r.PathValue("id")]
	if !ok || o.OwnerID != userFrom(r) {
		http.NotFound(w, r)
		return
	}
	fmt.Fprintf(w, "order %s total %s", o.ID, o.Total)
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/orders/{id}", getOrderVulnerable)
	mux.HandleFunc("GET /v2/orders/{id}", getOrder)
	for _, path := range []string{"/v1/orders/1001", "/v1/orders/1002", "/v2/orders/1001", "/v2/orders/1002"} {
		req := httptest.NewRequest("GET", path, nil)
		req.Header.Set("X-Demo-User", "alice")
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		fmt.Printf("alice GET %s → %d %s\n", path, rec.Code, strings.TrimSpace(rec.Body.String()))
	}
}
