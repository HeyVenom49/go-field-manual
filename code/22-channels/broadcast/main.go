// Closing a channel wakes up every receiver at once: a "done" broadcast.
// chan struct{} carries no data, only the signal.
package main

import (
	"fmt"
	"slices"
	"sync"
)

func main() {
	done := make(chan struct{})
	var (
		wg      sync.WaitGroup
		mu      sync.Mutex
		stopped []string
	)
	for _, name := range []string{"metrics-flusher", "cache-janitor", "queue-poller"} {
		wg.Go(func() {
			<-done // every goroutine blocks here...
			mu.Lock()
			stopped = append(stopped, name)
			mu.Unlock()
		})
	}

	close(done) // ...and one close releases all of them
	wg.Wait()

	slices.Sort(stopped)
	fmt.Println("stopped:", stopped)
}
