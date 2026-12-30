package main

import "time"

// timed starts a stopwatch and returns the function that stops it.
// Use it with defer, and note the second pair of brackets:
//
//	defer timed("checkout", log.Printf)()
//
// timed runs now (starting the clock); the function it returns runs
// when the surrounding function finishes (logging how long it took).
func timed(name string, logf func(format string, args ...any)) func() {
	start := time.Now()
	return func() {
		logf("%s took %s", name, time.Since(start))
	}
}
