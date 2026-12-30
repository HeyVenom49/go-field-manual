// Package daysuntil is exercise 17.
package daysuntil

import "time"

// DaysUntil counts calendar days from from to to, as seen on a calendar in
// from's time zone: 23:00 today to 01:00 tomorrow is 1 day. It is negative
// when to is in the past.
func DaysUntil(from, to time.Time) int {
	loc := from.Location()
	y1, m1, d1 := from.Date()
	y2, m2, d2 := to.In(loc).Date()
	// Midnight UTC on each calendar date: every UTC day is exactly 24 hours
	// long, so DST changes can't make the division come out wrong.
	a := time.Date(y1, m1, d1, 0, 0, 0, 0, time.UTC)
	b := time.Date(y2, m2, d2, 0, 0, 0, 0, time.UTC)
	return int(b.Sub(a).Hours() / 24)
}
