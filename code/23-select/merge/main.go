// Merge two streams until both are closed, using nil to switch off a case.
package main

import "fmt"

func stream(prefix string, n int) <-chan string {
	ch := make(chan string)
	go func() {
		defer close(ch)
		for i := 1; i <= n; i++ {
			ch <- fmt.Sprintf("%s-%d", prefix, i)
		}
	}()
	return ch
}

func main() {
	orders, refunds := stream("order", 3), stream("refund", 2)
	got := map[string]int{}

	for orders != nil || refunds != nil {
		select {
		case _, ok := <-orders:
			if !ok {
				orders = nil // receiving from nil blocks forever: this case is now disabled
				continue
			}
			got["orders"]++
		case _, ok := <-refunds:
			if !ok {
				refunds = nil
				continue
			}
			got["refunds"]++
		}
	}
	fmt.Println("orders:", got["orders"], "refunds:", got["refunds"]) // arrival order varies; counts don't
}
