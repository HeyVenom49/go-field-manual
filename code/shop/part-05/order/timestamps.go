package order

import "time"

// Timestamps records when something was created and last changed.
// Embed it in any struct that needs it.
type Timestamps struct {
	CreatedAt time.Time
	UpdatedAt time.Time
}

// Touch marks a change at now. The first Touch also sets CreatedAt.
func (t *Timestamps) Touch(now time.Time) {
	if t.CreatedAt.IsZero() {
		t.CreatedAt = now
	}
	t.UpdatedAt = now
}
