// Embedding an interface in a struct: wrap http.ResponseWriter to record the
// status code while forwarding everything else automatically.
package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
)

type statusRecorder struct {
	http.ResponseWriter // all methods promoted: Header, Write, WriteHeader
	status              int
}

// WriteHeader is overridden to remember the code, then forwards it.
func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

func logStatus(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, req)
		fmt.Printf("%s %s → %d\n", req.Method, req.URL.Path, rec.status)
	})
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /orders/{id}", func(w http.ResponseWriter, r *http.Request) {
		if r.PathValue("id") == "404" {
			http.Error(w, "order not found", http.StatusNotFound)
			return
		}
		fmt.Fprintln(w, "order", r.PathValue("id"))
	})
	h := logStatus(mux)

	for _, path := range []string{"/orders/42", "/orders/404"} {
		w := httptest.NewRecorder() // an in-memory ResponseWriter, no network needed
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
	}
}
