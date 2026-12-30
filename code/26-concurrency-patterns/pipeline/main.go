// Pipeline: stages connected by channels, each stage its own goroutine.
// A context lets the consumer stop the whole pipeline early.
package main

import (
	"context"
	"fmt"
	"strings"
)

// Stage 1: emit raw log lines
func readLines(ctx context.Context, lines []string) <-chan string {
	out := make(chan string)
	go func() {
		defer close(out)
		for _, l := range lines {
			select {
			case out <- l:
			case <-ctx.Done():
				return
			}
		}
	}()
	return out
}

// Stage 2: keep only errors
func filterErrors(ctx context.Context, in <-chan string) <-chan string {
	out := make(chan string)
	go func() {
		defer close(out)
		for l := range in {
			if !strings.Contains(l, "ERROR") {
				continue
			}
			select {
			case out <- l:
			case <-ctx.Done():
				return
			}
		}
	}()
	return out
}

// Stage 3: extract the service name
func service(ctx context.Context, in <-chan string) <-chan string {
	out := make(chan string)
	go func() {
		defer close(out)
		for l := range in {
			select {
			case out <- strings.Fields(l)[1]:
			case <-ctx.Done():
				return
			}
		}
	}()
	return out
}

func main() {
	logs := []string{
		"INFO  api    request ok",
		"ERROR db     connection refused",
		"INFO  worker job done",
		"ERROR api    upstream timeout",
		"ERROR cache  eviction storm",
		"ERROR db     deadlock detected",
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel() // stops every stage if we return early

	n := 0
	for svc := range service(ctx, filterErrors(ctx, readLines(ctx, logs))) {
		fmt.Println("alert:", svc)
		n++
		if n == 3 { // we only need the first 3 alerts
			break // deferred cancel() unblocks the upstream stages
		}
	}
}
