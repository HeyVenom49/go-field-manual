// Package billing computes monthly renewal dates the way customers expect:
// a subscription started on the 31st renews on the last day of shorter months.
package billing

import "time"

// NextBillingDate returns start moved forward by months calendar months,
// clamped to the last day of the target month. It keeps start's time of day
// and location. (time.AddDate normalizes instead: Jan 31 + 1 month = Mar 3.)
func NextBillingDate(start time.Time, months int) time.Time {
	y, m, d := start.Date()
	first := time.Date(y, m+time.Month(months), 1, 0, 0, 0, 0, start.Location()) // day 1 never overflows
	ty, tm, _ := first.Date()
	if last := daysIn(ty, tm, start.Location()); d > last {
		d = last
	}
	h, mi, s := start.Clock()
	return time.Date(ty, tm, d, h, mi, s, start.Nanosecond(), start.Location())
}

// daysIn returns the number of days in month m of year y: day 0 of the next
// month is the last day of this one.
func daysIn(y int, m time.Month, loc *time.Location) int {
	return time.Date(y, m+1, 0, 0, 0, 0, 0, loc).Day()
}
