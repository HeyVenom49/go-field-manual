// Exposing profiles from a running service with net/http/pprof. In production,
// serve this on a separate, internal-only port, never on the public listener.
package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/http/pprof"
	"strings"
)

func main() {
	debug := http.NewServeMux() // a dedicated mux, not http.DefaultServeMux
	debug.HandleFunc("/debug/pprof/", pprof.Index)
	debug.HandleFunc("/debug/pprof/profile", pprof.Profile) // CPU profile (?seconds=30)
	debug.HandleFunc("/debug/pprof/trace", pprof.Trace)     // execution trace

	srv := httptest.NewServer(debug) // stands in for an internal :6060 listener
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/debug/pprof/")
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)

	fmt.Println("status:", resp.StatusCode)
	for _, p := range []string{"goroutine", "heap", "allocs", "block", "mutex", "profile", "trace"} {
		fmt.Printf("  %-9s listed: %v\n", p, strings.Contains(string(body), p))
	}
	fmt.Println("fetch one with: go tool pprof http://localhost:6060/debug/pprof/heap")
}
