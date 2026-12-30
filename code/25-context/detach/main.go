// context.WithoutCancel (Go 1.21+) keeps values but drops cancellation:
// for work that must finish even after the request ends, like an audit log.
package main

import (
	"context"
	"fmt"
	"sync"
)

type key struct{}

func main() {
	reqCtx, cancel := context.WithCancel(context.WithValue(context.Background(), key{}, "req-42"))

	var wg sync.WaitGroup
	bg := context.WithoutCancel(reqCtx) // same values, never cancelled by the parent
	cancel()                            // the HTTP response has been sent

	wg.Go(func() {
		fmt.Println("audit log for", bg.Value(key{}), "| ctx err:", bg.Err())
	})
	wg.Wait()
	fmt.Println("request ctx err:", reqCtx.Err())
}
