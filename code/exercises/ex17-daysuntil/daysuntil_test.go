package daysuntil

import (
	"testing"
	"time"
	_ "time/tzdata" // zone data for the test, on any machine
)

func zone(t *testing.T, name string) *time.Location {
	t.Helper()
	loc, err := time.LoadLocation(name)
	if err != nil {
		t.Fatal(err)
	}
	return loc
}

func TestDaysUntil(t *testing.T) {
	ist := zone(t, "Asia/Kolkata")
	ny := zone(t, "America/New_York")
	cases := []struct {
		name     string
		from, to time.Time
		want     int
	}{
		{"same day", time.Date(2026, 12, 29, 10, 0, 0, 0, ist), time.Date(2026, 12, 29, 22, 0, 0, 0, ist), 0},
		{"two hours but next day", time.Date(2026, 12, 29, 23, 0, 0, 0, ist), time.Date(2026, 12, 30, 1, 0, 0, 0, ist), 1},
		{"across a year", time.Date(2026, 12, 31, 12, 0, 0, 0, ist), time.Date(2027, 1, 1, 9, 0, 0, 0, ist), 1},
		{"past is negative", time.Date(2026, 12, 29, 9, 0, 0, 0, ist), time.Date(2026, 12, 25, 9, 0, 0, 0, ist), -4},
		{"to is read in from's zone", time.Date(2026, 12, 29, 10, 0, 0, 0, ist), time.Date(2026, 12, 29, 20, 0, 0, 0, time.UTC), 1},
		{"across a DST change", time.Date(2026, 3, 7, 12, 0, 0, 0, ny), time.Date(2026, 3, 9, 12, 0, 0, 0, ny), 2},
		{"leap day", time.Date(2028, 2, 28, 0, 0, 0, 0, ist), time.Date(2028, 3, 1, 0, 0, 0, 0, ist), 2},
	}
	for _, tc := range cases {
		if got := DaysUntil(tc.from, tc.to); got != tc.want {
			t.Errorf("%s: DaysUntil = %d, want %d", tc.name, got, tc.want)
		}
	}
}
