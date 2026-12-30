// Send order-confirmation emails concurrently and collect failures safely.
package main

import (
	"errors"
	"fmt"
	"slices"
	"sync"
)

func sendEmail(to string) error {
	if to == "bounce@x.io" {
		return errors.New("mailbox does not exist")
	}
	return nil // pretend we talked to an SMTP server
}

func main() {
	recipients := []string{"asha@x.io", "ravi@x.io", "bounce@x.io", "meera@x.io"}

	var (
		wg     sync.WaitGroup
		mu     sync.Mutex // protects failed: many goroutines append to it
		failed []string
		sent   int
	)
	for _, to := range recipients {
		wg.Go(func() {
			err := sendEmail(to)
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				failed = append(failed, to+" ("+err.Error()+")")
				return
			}
			sent++
		})
	}
	wg.Wait()

	slices.Sort(failed) // goroutines finish in any order: sort before printing
	fmt.Println("sent:", sent)
	fmt.Println("failed:", failed)
}
