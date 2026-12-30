package order

import (
	"testing"
	"time"
)

func TestStamp(t *testing.T) {
	at := time.Date(2026, 3, 7, 10, 0, 0, 0, time.UTC)
	if got, want := Stamp(at), "2026-03-07 15:30 IST"; got != want {
		t.Errorf("Stamp = %q, want %q", got, want)
	}
}

func TestDeliveryBy(t *testing.T) {
	sat := time.Date(2026, 3, 7, 12, 0, 0, 0, IST)
	if got := DeliveryBy(sat, 1).Format(time.DateOnly); got != "2026-03-09" {
		t.Errorf("Saturday + 1 working day = %s, want 2026-03-09", got)
	}
	if got := DeliveryBy(sat.AddDate(0, 0, -1), 2).Format(time.DateOnly); got != "2026-03-09" {
		t.Errorf("Friday + 2 = %s, want 2026-03-09", got)
	}
}
