// An unbuffered channel is a hand-off: the send blocks until a receiver takes
// the value, so the two goroutines synchronize at that moment.
package main

import "fmt"

func main() {
	ch := make(chan string) // unbuffered: capacity 0
	ack := make(chan bool)

	go func() {
		order := <-ch // blocks until main sends
		fmt.Println("worker received:", order)
		ack <- true // hand control back
	}()

	fmt.Println("main sending")
	ch <- "order #1001" // blocks until the worker receives
	<-ack               // wait for the worker to finish printing
	fmt.Println("main: hand-off complete")

	// Values can also be results flowing back
	squares := make(chan int)
	go func() {
		for i := 1; i <= 3; i++ {
			squares <- i * i
		}
	}()
	fmt.Println(<-squares, <-squares, <-squares) // always 1 4 9: one sender, in order
}
