// Formatting and parsing use a reference time instead of codes like YYYY:
// Mon Jan 2 15:04:05 MST 2006, which is 01/02 03:04:05PM '06 -0700.
package main

import (
	"fmt"
	"time"
)

func main() {
	t := time.Date(2026, time.March, 7, 14, 5, 9, 123456789, time.UTC)

	fmt.Println("-- format with layouts")
	for _, layout := range []string{
		time.RFC3339,                 // APIs and JSON: 2006-01-02T15:04:05Z07:00
		time.RFC3339Nano,             // with fractional seconds
		time.DateOnly,                // 2006-01-02 (Go 1.20+)
		time.DateTime,                // 2006-01-02 15:04:05 (Go 1.20+)
		time.Kitchen,                 // 3:04PM
		"02/01/2006",                 // day/month/year, common in India and Europe
		"Mon, 2 Jan 2006 at 3:04 PM", // for humans
		"2006-01-02 15:04:05.000",    // milliseconds
	} {
		fmt.Printf("%-38q %s\n", layout, t.Format(layout))
	}

	fmt.Println("-- the classic mistake: YYYY-MM-DD is not a layout")
	fmt.Println(t.Format("YYYY-MM-DD"))
	swapped := "2006-02-01" // a variable here; as a literal, go vet flags it
	fmt.Println(t.Format(swapped), "(02 and 01 swapped: day and month)")

	fmt.Println("-- parse")
	p, err := time.Parse(time.DateOnly, "2026-12-29")
	fmt.Println(p, err)
	p, err = time.Parse(time.RFC3339, "2026-12-29T10:30:00+05:30")
	fmt.Println(p.Format(time.RFC3339), err, "| in UTC:", p.UTC().Format(time.RFC3339))
	// (Printing p directly can show a zone name like IST that depends on the
	// machine: Parse names the offset after the local zone when they match.)
	_, err = time.Parse(time.DateOnly, "2026-02-30")
	fmt.Println("Feb 30:", err)
	_, err = time.Parse(time.DateOnly, "29/12/2026")
	fmt.Println("wrong layout:", err)
}
