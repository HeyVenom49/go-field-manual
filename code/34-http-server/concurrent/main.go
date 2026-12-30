// net/http serves each request on its own goroutine. Three slow requests sent
// at once finish together, not one after another. That's also why handlers
// must not touch shared state without synchronization.
package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"time"
)

func main() {
	var inFlight, peak atomic.Int32
	slow := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := inFlight.Add(1)
		defer inFlight.Add(-1)
		for { // record the highest concurrency seen
			p := peak.Load()
			if n <= p || peak.CompareAndSwap(p, n) {
				break
			}
		}
		time.Sleep(200 * time.Millisecond) // a slow database call
		fmt.Fprint(w, "ok")
	})
	srv := httptest.NewServer(slow)
	defer srv.Close()

	start := time.Now()
	var wg sync.WaitGroup
	for range 3 {
		wg.Go(func() {
			resp, err := srv.Client().Get(srv.URL)
			if err == nil {
				resp.Body.Close()
			}
		})
	}
	wg.Wait()
	elapsed := time.Since(start)
	fmt.Println("peak concurrent handlers:", peak.Load())
	fmt.Println("3 × 200ms requests took under 600ms:", elapsed < 600*time.Millisecond)
}
