package order

import "time"

// IST is India Standard Time: UTC + 5:30, all year.
var IST = time.FixedZone("IST", 5*60*60+30*60)

// Stamp shows when an order was placed, in the shop's time zone.
func Stamp(t time.Time) string {
	return t.In(IST).Format("2006-01-02 15:04 MST")
}

// DeliveryBy is the arrival date after `days` working days (no Sundays).
func DeliveryBy(from time.Time, days int) time.Time {
	d := from.In(IST)
	for days > 0 {
		d = d.AddDate(0, 0, 1)
		if d.Weekday() != time.Sunday {
			days--
		}
	}
	return d
}
