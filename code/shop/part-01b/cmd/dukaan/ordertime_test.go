package main

import (
	"testing"
	"time"
)

func TestOrderStamp(t *testing.T) {
	at := time.Date(2026, 3, 7, 10, 0, 0, 0, time.UTC)
	if got, want := orderStamp(at), "2026-03-07 15:30 IST"; got != want {
		t.Errorf("orderStamp = %q, want %q", got, want)
	}
}

func TestDeliveryBy(t *testing.T) {
	sat := time.Date(2026, 3, 7, 12, 0, 0, 0, ist) // a Saturday
	fri := sat.AddDate(0, 0, -1)
	cases := []struct {
		from time.Time
		days int
		want string
	}{
		{sat, 1, "2026-03-09"}, // Sunday is skipped
		{fri, 2, "2026-03-09"},
		{fri, 1, "2026-03-07"},
		{sat, 0, "2026-03-07"},
	}
	for _, c := range cases {
		if got := deliveryBy(c.from, c.days).Format(time.DateOnly); got != c.want {
			t.Errorf("deliveryBy(%s, %d) = %s, want %s", c.from.Format("Mon 2006-01-02"), c.days, got, c.want)
		}
	}
}
