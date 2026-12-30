// select with default never blocks: "try" to send or receive.
package main

import "fmt"

func main() {
	notifications := make(chan string, 2)

	trySend := func(msg string) {
		select {
		case notifications <- msg:
			fmt.Println("queued:", msg)
		default:
			fmt.Println("dropped (queue full):", msg) // e.g. best-effort metrics
		}
	}
	for _, m := range []string{"order shipped", "payment received", "review request"} {
		trySend(m)
	}

	for {
		select {
		case m := <-notifications:
			fmt.Println("delivering:", m)
		default:
			fmt.Println("nothing left to deliver")
			return
		}
	}
}
