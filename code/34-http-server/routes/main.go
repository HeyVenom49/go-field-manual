// Go 1.22+ ServeMux patterns: methods, wildcards, precedence, 404 vs 405.
// Requests go straight to the mux through httptest, so no port is opened.
package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
)

// A handler with dependencies is a struct; its methods are the endpoints.
type catalogue struct {
	products map[string]string
}

func (c *catalogue) getProduct(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id") // the {id} wildcard
	name, ok := c.products[id]
	if !ok {
		http.Error(w, "no product "+id, http.StatusNotFound)
		return
	}
	fmt.Fprintf(w, "product %s: %s", id, name)
}

func main() {
	c := &catalogue{products: map[string]string{"42": "kettle"}}
	mux := http.NewServeMux()

	mux.HandleFunc("GET /products/{id}", c.getProduct)
	mux.HandleFunc("POST /products", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
		fmt.Fprint(w, "created")
	})
	// More specific beats less specific, whatever the registration order.
	mux.HandleFunc("GET /products/featured", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "featured list")
	})
	// {path...} matches the rest of the path.
	mux.HandleFunc("GET /files/{path...}", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "file: "+r.PathValue("path"))
	})
	// A trailing slash makes a subtree pattern; {$} means "exactly this path".
	mux.HandleFunc("GET /docs/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "docs subtree: "+r.URL.Path)
	})
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "home")
	})

	requests := []string{
		"GET /",
		"GET /products/42",
		"GET /products/7",
		"GET /products/featured",
		"POST /products",
		"DELETE /products/42",
		"GET /files/img/2026/logo.png",
		"GET /docs/http/routing",
		"GET /nope",
	}
	for _, line := range requests {
		method, path, _ := strings.Cut(line, " ")
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(method, path, nil))
		extra := ""
		if allow := rec.Header().Get("Allow"); allow != "" {
			extra = "  (Allow: " + allow + ")"
		}
		fmt.Printf("%-30s → %d %s%s\n", line, rec.Code, strings.TrimSpace(rec.Body.String()), extra)
	}
}
