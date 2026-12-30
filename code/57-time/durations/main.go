// time.Duration is an int64 count of nanoseconds, with constants and methods.
package main

import (
	"fmt"
	"time"
)

func main() {
	d := 90 * time.Minute
	fmt.Println(d, d.Hours(), d.Minutes(), int64(d)) // prints as 1h30m0s

	timeout := 2*time.Second + 500*time.Millisecond
	fmt.Println(timeout, timeout.Seconds())

	// Converting a number to a Duration: multiply a Duration by it.
	retries := 3
	backoff := time.Duration(retries) * time.Second // ok
	fmt.Println(backoff)
	// backoff = retries * time.Second // compile error: int * Duration (mismatched types)
	fmt.Println(time.Duration(5), "<- time.Duration(5) is 5 nanoseconds, not 5 seconds")

	d, err := time.ParseDuration("1h15m30.5s")
	fmt.Println(d, err)
	_, err = time.ParseDuration("2 days")
	fmt.Println(err, "(no d unit: use 48h)")

	// Differences between instants are Durations.
	start := time.Date(2026, 3, 7, 9, 0, 0, 0, time.UTC)
	end := time.Date(2026, 3, 8, 11, 45, 30, 0, time.UTC)
	gap := end.Sub(start)
	fmt.Println(gap, gap.Truncate(time.Hour), gap.Round(time.Hour))
	fmt.Println(start.Add(36 * time.Hour).Format(time.DateTime))
	fmt.Println(end.After(start), end.Before(start), start.Compare(end))
}
