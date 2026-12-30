// select waits on several channel operations and runs whichever is ready
// first. A timer channel turns that into a timeout.
package main

import (
	"errors"
	"fmt"
	"time"
)

var ErrTimeout = errors.New("payment API timed out")

// callPaymentAPI simulates a provider that takes `latency` to answer.
func callPaymentAPI(latency time.Duration) <-chan string {
	ch := make(chan string, 1) // buffered: the goroutine can finish even if nobody waits
	go func() {
		time.Sleep(latency)
		ch <- "charge ok"
	}()
	return ch
}

func charge(latency, timeout time.Duration) (string, error) {
	select {
	case res := <-callPaymentAPI(latency):
		return res, nil
	case <-time.After(timeout): // fires once after the timeout
		return "", ErrTimeout
	}
}

func main() {
	res, err := charge(10*time.Millisecond, 200*time.Millisecond) // fast provider
	fmt.Printf("fast: result=%q err=%v\n", res, err)

	res, err = charge(300*time.Millisecond, 50*time.Millisecond) // slow provider
	fmt.Printf("slow: result=%q err=%v\n", res, err)
}
