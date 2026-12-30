package order

import (
	"testing"
	"time"
)

func TestTouch(t *testing.T) {
	t1 := time.Date(2026, 3, 7, 10, 0, 0, 0, time.UTC)
	t2 := t1.Add(time.Hour)
	var o Order
	o.Touch(t1) // promoted from the embedded Timestamps
	o.Touch(t2)
	if !o.CreatedAt.Equal(t1) {
		t.Errorf("CreatedAt = %v, want %v (set once)", o.CreatedAt, t1)
	}
	if !o.UpdatedAt.Equal(t2) {
		t.Errorf("UpdatedAt = %v, want %v (every Touch)", o.UpdatedAt, t2)
	}
}
