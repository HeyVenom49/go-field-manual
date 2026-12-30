// Middleware is func(http.Handler) http.Handler. Each layer can act before
// and after the next one, like layers of an onion.
package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
)

func layer(name string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			fmt.Println("→ enter", name)
			next.ServeHTTP(w, r)
			fmt.Println("← leave", name)
		})
	}
}

// chain applies middleware so the first listed is the outermost layer.
func chain(h http.Handler, mws ...func(http.Handler) http.Handler) http.Handler {
	for i := len(mws) - 1; i >= 0; i-- {
		h = mws[i](h)
	}
	return h
}

func main() {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("   handler runs")
	})
	h := chain(handler, layer("requestID"), layer("logging"), layer("recover"), layer("auth"))
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/", nil))
}
