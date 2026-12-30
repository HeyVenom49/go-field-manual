// Backpressure: a bounded buffer between a fast producer and a slow consumer.
// When it's full you must choose: block the producer, drop, or reject (429).
// An unbounded queue just moves the failure to "out of memory".
package main

import (
	"fmt"
	"time"
)

func main() {
	jobs := make(chan int, 3) // bounded: at most 3 waiting jobs

	accepted, rejected := 0, 0
	for job := 1; job <= 6; job++ { // a burst arrives while the worker is busy
		select {
		case jobs <- job:
			accepted++
			fmt.Printf("job %d queued (%d/%d)\n", job, len(jobs), cap(jobs))
		default:
			rejected++
			fmt.Printf("job %d rejected: queue full → HTTP 429, Retry-After: 1\n", job)
		}
	}

	done := make(chan struct{})
	go func() { // the worker catches up
		for j := range jobs {
			time.Sleep(10 * time.Millisecond)
			fmt.Println("worker processed job", j)
		}
		close(done)
	}()
	close(jobs)
	<-done
	fmt.Printf("accepted=%d rejected=%d\n", accepted, rejected)
}
