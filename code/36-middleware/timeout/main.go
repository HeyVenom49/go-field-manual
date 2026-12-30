// http.TimeoutHandler gives a handler a deadline: past it, the client gets a
// 503 and the handler's context is cancelled so its work can stop.
package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"time"
)

func main() {
	stopped := make(chan error, 1)
	slow := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-time.After(2 * time.Second): // a slow report query
			fmt.Fprint(w, "report")
		case <-r.Context().Done():
			stopped <- r.Context().Err() // stop work nobody is waiting for
		}
	})
	h := http.TimeoutHandler(slow, 50*time.Millisecond, "report took too long, try again later")

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/reports/annual", nil))
	fmt.Println("status:", rec.Code)
	fmt.Println("body:  ", rec.Body.String())
	fmt.Println("handler saw:", <-stopped)
}
