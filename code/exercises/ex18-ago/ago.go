// Package ago is exercise 18.
package ago

import (
	"fmt"
	"time"
)

// Ago describes how long ago something happened: "just now" under a minute
// (including negative durations), then "N minute(s) ago", "N hour(s) ago" and
// "N day(s) ago", always rounding down.
func Ago(d time.Duration) string {
	switch {
	case d < time.Minute:
		return "just now"
	case d < time.Hour:
		return plural(int(d/time.Minute), "minute")
	case d < 24*time.Hour:
		return plural(int(d/time.Hour), "hour")
	default:
		return plural(int(d/(24*time.Hour)), "day")
	}
}

func plural(n int, unit string) string {
	if n == 1 {
		return fmt.Sprintf("1 %s ago", unit)
	}
	return fmt.Sprintf("%d %ss ago", n, unit)
}
