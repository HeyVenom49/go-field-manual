// Adding a month to Jan 31: AddDate normalizes (Feb 31 becomes Mar 3),
// but a billing system must renew on the last day of February.
package main

import (
	"fmt"
	"time"

	"goguide/57-time/billing"
)

func main() {
	start := time.Date(2025, 1, 31, 9, 0, 0, 0, time.UTC)
	fmt.Printf("%-8s %-12s %s\n", "months", "AddDate", "billing")
	for m := 1; m <= 4; m++ {
		fmt.Printf("%-8d %-12s %s\n", m,
			start.AddDate(0, m, 0).Format(time.DateOnly),
			billing.NextBillingDate(start, m).Format(time.DateOnly))
	}
}
