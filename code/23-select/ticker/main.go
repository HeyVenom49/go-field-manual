// A for-select loop with a Ticker: do periodic work until told to stop.
package main

import (
	"fmt"
	"time"
)

func flusher(ticks int, every time.Duration, quit <-chan struct{}, done chan<- string) {
	ticker := time.NewTicker(every)
	defer ticker.Stop() // release the ticker when the loop ends

	buffered := 0
	for n := 1; ; {
		select {
		case <-ticker.C:
			buffered += 10 // pretend 10 metrics arrived since the last tick
			fmt.Printf("tick %d: flushed %d metrics\n", n, buffered)
			buffered = 0
			if n == ticks {
				done <- "finished after planned ticks"
				return
			}
			n++
		case <-quit:
			done <- "stopped by quit signal"
			return
		}
	}
}

func main() {
	done := make(chan string)

	go flusher(3, 20*time.Millisecond, nil, done) // a nil quit channel: that case can never fire
	fmt.Println(<-done)

	quit := make(chan struct{})
	go flusher(1000, time.Hour, quit, done) // hourly ticks: quit is the only thing that can happen
	close(quit)                             // stop it right away
	fmt.Println(<-done)
}
