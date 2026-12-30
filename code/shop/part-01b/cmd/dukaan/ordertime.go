package main

import "time"

// ist is India Standard Time: 5 hours 30 minutes ahead of UTC, all year.
var ist = time.FixedZone("IST", 5*60*60+30*60)

// orderStamp shows when an order was placed, in the shop's time zone.
// The layout is Go's reference time (Jan 2 15:04 2006) written the way
// the result should look.
func orderStamp(t time.Time) string {
	return t.In(ist).Format("2006-01-02 15:04 MST")
}

// deliveryBy is the date an order arrives if it takes `days` working days.
// The courier doesn't deliver on Sundays, so Sundays don't count.
func deliveryBy(from time.Time, days int) time.Time {
	d := from.In(ist)
	for days > 0 {
		d = d.AddDate(0, 0, 1)
		if d.Weekday() != time.Sunday {
			days--
		}
	}
	return d
}
