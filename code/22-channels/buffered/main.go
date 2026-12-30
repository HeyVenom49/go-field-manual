// A buffered channel is a queue: sends block only when it is full,
// receives block only when it is empty.
package main

import "fmt"

func main() {
	jobs := make(chan string, 3) // capacity 3

	jobs <- "resize img-1" // none of these block: there is room
	jobs <- "resize img-2"
	jobs <- "resize img-3"
	fmt.Println("len:", len(jobs), "cap:", cap(jobs))

	// A non-blocking send with select/default shows the queue is full
	select {
	case jobs <- "resize img-4":
		fmt.Println("queued img-4")
	default:
		fmt.Println("queue full: reject or apply backpressure")
	}

	fmt.Println("took:", <-jobs) // FIFO order
	jobs <- "resize img-4"       // room again
	for range 3 {
		fmt.Println("took:", <-jobs)
	}
}
