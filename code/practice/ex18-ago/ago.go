// Package ago is exercise 18.
package ago

import "time"

// Ago describes how long ago something happened: "just now" under a minute
// (including negative durations), then "N minute(s) ago", "N hour(s) ago" and
// "N day(s) ago", always rounding down.
func Ago(d time.Duration) string {
	panic("TODO: divide the Duration by time.Minute, time.Hour, ...")
}
