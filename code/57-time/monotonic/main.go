// time.Now carries a monotonic clock reading for measuring elapsed time.
// It's why you compare times with Equal, not ==.
package main

import (
	"encoding/json"
	"fmt"
	"time"
)

func main() {
	start := time.Now()
	work()
	elapsed := time.Since(start) // uses the monotonic reading: immune to clock changes
	fmt.Println("elapsed is positive:", elapsed > 0)

	stripped := start.Round(0) // Round(0) removes the monotonic reading
	fmt.Println("start == stripped:    ", start == stripped)
	fmt.Println("start.Equal(stripped):", start.Equal(stripped))

	// Zero values: an unset time is Jan 1, year 1, not "null".
	var t time.Time
	fmt.Println(t.IsZero(), t.Format(time.DateOnly))

	// JSON uses RFC 3339, with nanoseconds when they're present.
	type Event struct {
		Name string    `json:"name"`
		At   time.Time `json:"at"`
	}
	b, _ := json.Marshal(Event{"deploy", time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC)})
	fmt.Println(string(b))
	var e Event
	err := json.Unmarshal([]byte(`{"name":"x","at":"29-12-2026"}`), &e)
	fmt.Println(err)
}

func work() {
	s := 0
	for i := range 1_000_000 {
		s += i
	}
	_ = s
}
