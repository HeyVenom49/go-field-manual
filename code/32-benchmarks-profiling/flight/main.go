// A flight recorder (Go 1.25+) keeps the last few seconds of execution trace
// in memory. When something goes wrong (a slow request, a timeout), you dump
// that window to a file and open it with `go tool trace`.
package main

import (
	"bytes"
	"fmt"
	"runtime/trace"
	"sync"
	"time"
)

func handleRequest(id int) time.Duration {
	start := time.Now()
	var wg sync.WaitGroup
	for range 4 { // some concurrent work worth tracing
		wg.Go(func() {
			sum := 0
			for i := range 200_000 {
				sum += i % (id + 1)
			}
			_ = sum
		})
	}
	wg.Wait()
	return time.Since(start)
}

func main() {
	fr := trace.NewFlightRecorder(trace.FlightRecorderConfig{
		MinAge:   5 * time.Second, // keep at least the last 5s
		MaxBytes: 4 << 20,         // but no more than ~4 MiB
	})
	if err := fr.Start(); err != nil {
		panic(err)
	}
	defer fr.Stop()

	const slow = time.Hour // pretend threshold; real code uses e.g. 500ms
	dumped := false
	for id := range 20 {
		if d := handleRequest(id); d > slow || id == 19 { // dump on the last one for the demo
			var buf bytes.Buffer // real code writes to a file
			if _, err := fr.WriteTo(&buf); err != nil {
				panic(err)
			}
			dumped = buf.Len() > 0
		}
	}
	fmt.Println("flight recorder enabled:", fr.Enabled())
	fmt.Println("trace snapshot written:", dumped)
	fmt.Println("inspect with: go tool trace snapshot.trace")
}
