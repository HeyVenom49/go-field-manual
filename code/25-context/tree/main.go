// Contexts form a tree: cancelling a parent cancels every descendant,
// but cancelling a child never affects the parent or siblings.
package main

import (
	"context"
	"fmt"
	"time"
)

func main() {
	request, cancelRequest := context.WithCancel(context.Background())

	dbCtx, cancelDB := context.WithTimeout(request, time.Hour)
	cacheCtx, cancelCache := context.WithCancel(request)
	defer cancelDB()

	cancelCache() // cancel only the cache branch
	fmt.Println("after cancelling cache:")
	fmt.Println("  request:", request.Err(), "| db:", dbCtx.Err(), "| cache:", cacheCtx.Err())

	cleaned := make(chan struct{})
	stop := context.AfterFunc(dbCtx, func() { // Go 1.21+: runs in its own goroutine when ctx is done
		fmt.Println("  AfterFunc: closing db cursor")
		close(cleaned)
	})
	defer stop()

	cancelRequest() // the client went away: cancel the whole request tree
	<-cleaned       // wait for the cleanup goroutine (never sleep to synchronize)
	fmt.Println("after cancelling request:")
	fmt.Println("  request:", request.Err(), "| db:", dbCtx.Err(), "| cache:", cacheCtx.Err())

	deadline, ok := dbCtx.Deadline()
	fmt.Println("db has a deadline:", ok, "| in the future:", deadline.After(time.Now()))
}
