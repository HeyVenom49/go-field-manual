package billing

import (
	"testing"
	"time"
)

func d(y int, m time.Month, day int) time.Time { return time.Date(y, m, day, 9, 0, 0, 0, time.UTC) }

func TestNextBillingDate(t *testing.T) {
	cases := []struct {
		start  time.Time
		months int
		want   time.Time
	}{
		{d(2025, 1, 31), 1, d(2025, 2, 28)},  // AddDate would give Mar 3
		{d(2024, 1, 31), 1, d(2024, 2, 29)},  // leap year
		{d(2025, 1, 15), 1, d(2025, 2, 15)},  // ordinary day
		{d(2025, 3, 31), 1, d(2025, 4, 30)},  // 30-day month
		{d(2025, 12, 31), 2, d(2026, 2, 28)}, // across a year
		{d(2025, 1, 31), 12, d(2026, 1, 31)}, // a whole year
	}
	for _, c := range cases {
		if got := NextBillingDate(c.start, c.months); !got.Equal(c.want) {
			t.Errorf("NextBillingDate(%s, %d) = %s, want %s", c.start.Format(time.DateOnly), c.months, got.Format(time.DateOnly), c.want.Format(time.DateOnly))
		}
	}
}

func TestNextBillingDateKeepsLocationAndClock(t *testing.T) {
	ist, err := time.LoadLocation("Asia/Kolkata")
	if err != nil {
		t.Skip("no tz database:", err)
	}
	start := time.Date(2025, 1, 31, 23, 30, 0, 0, ist)
	got := NextBillingDate(start, 1)
	want := time.Date(2025, 2, 28, 23, 30, 0, 0, ist)
	if !got.Equal(want) || got.Location() != ist {
		t.Fatalf("got %s (%s), want %s (%s)", got, got.Location(), want, ist)
	}
}
