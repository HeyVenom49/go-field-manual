// A production-shaped http.Server: timeouts set, request bodies limited.
package main

import (
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"time"
)

func upload(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<10) // 1 KiB limit for this endpoint
	data, err := io.ReadAll(r.Body)
	var tooBig *http.MaxBytesError
	switch {
	case errors.As(err, &tooBig):
		http.Error(w, fmt.Sprintf("body over %d bytes", tooBig.Limit), http.StatusRequestEntityTooLarge)
		return
	case err != nil:
		http.Error(w, "bad body", http.StatusBadRequest)
		return
	}
	fmt.Fprintf(w, "stored %d bytes", len(data))
}

func newServer(addr string, h http.Handler) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           h,
		ReadHeaderTimeout: 5 * time.Second,  // slowloris: clients trickling headers
		ReadTimeout:       15 * time.Second, // whole request, including body
		WriteTimeout:      30 * time.Second, // handler + writing the response
		IdleTimeout:       60 * time.Second, // keep-alive connections between requests
		MaxHeaderBytes:    1 << 20,
	}
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /upload", upload)
	srv := newServer(":8080", mux)
	fmt.Println("ReadHeaderTimeout:", srv.ReadHeaderTimeout, "WriteTimeout:", srv.WriteTimeout)

	for _, size := range []int{100, 5000} {
		rec := httptest.NewRecorder()
		srv.Handler.ServeHTTP(rec, httptest.NewRequest("POST", "/upload", strings.NewReader(strings.Repeat("x", size))))
		fmt.Printf("upload %4d bytes → %d %s", size, rec.Code, rec.Body)
		if !strings.HasSuffix(rec.Body.String(), "\n") {
			fmt.Println()
		}
	}

	if false { // in a real program:
		log.Fatal(srv.ListenAndServe())
	}
}
