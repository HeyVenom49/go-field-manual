// A time.Time is an instant plus a location used for display. Store and
// compare in UTC; convert to the user's zone only to show it.
package main

import (
	"fmt"
	"time"
	_ "time/tzdata" // embed the zone database so this runs the same everywhere
)

func main() {
	ist, _ := time.LoadLocation("Asia/Kolkata")
	ny, _ := time.LoadLocation("America/New_York")

	order := time.Date(2026, 12, 29, 18, 30, 0, 0, time.UTC)
	fmt.Println("UTC     ", order.Format(time.RFC3339))
	fmt.Println("Kolkata ", order.In(ist).Format(time.RFC3339))
	fmt.Println("New York", order.In(ny).Format(time.RFC3339))
	fmt.Println("same instant:", order.Equal(order.In(ist)), "| == says:", order == order.In(ist))

	// Parse a wall-clock time typed by a user in their own zone.
	local, _ := time.ParseInLocation(time.DateTime, "2026-12-30 09:00:00", ist)
	fmt.Println("9am in Kolkata is", local.UTC().Format(time.DateTime), "UTC")
	plain, _ := time.Parse(time.DateTime, "2026-12-30 09:00:00")
	fmt.Println("time.Parse assumes UTC:", plain.Location())

	// Daylight saving: a calendar day is not always 24 hours.
	before := time.Date(2026, 3, 7, 12, 0, 0, 0, ny) // clocks spring forward on Mar 8
	fmt.Println("+24h      ", before.Add(24*time.Hour).Format("Jan 2 15:04 MST"))
	fmt.Println("+1 day    ", before.AddDate(0, 0, 1).Format("Jan 2 15:04 MST"))
	fmt.Println("day length", before.AddDate(0, 0, 1).Sub(before))

	fixed := time.FixedZone("UTC+5:30", 5*3600+30*60)
	fmt.Println(order.In(fixed).Format(time.RFC1123Z))
}
