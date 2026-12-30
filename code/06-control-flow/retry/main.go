// Labeled break/continue exit an OUTER loop from inside an inner loop or switch.
package main

import (
	"errors"
	"fmt"
)

var calls = 0

func callPaymentAPI() (int, error) {
	calls++
	if calls < 3 {
		return 503, errors.New("service unavailable")
	}
	return 200, nil
}

func main() {
retry: // a label names the loop
	for attempt := 1; attempt <= 5; attempt++ {
		status, err := callPaymentAPI()
		switch {
		case err == nil:
			fmt.Printf("attempt %d: success (%d)\n", attempt, status)
			break retry // a plain break would only leave the switch
		case status >= 500:
			fmt.Printf("attempt %d: %v, retrying\n", attempt, err)
			continue retry
		default:
			fmt.Println("permanent failure")
			break retry
		}
	}
	fmt.Println("done after", calls, "calls")
}
