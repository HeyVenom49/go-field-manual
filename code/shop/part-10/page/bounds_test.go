package page

import "testing"

func TestBounds(t *testing.T) {
	for _, c := range []struct{ off, lim, wantOff, wantLim int }{
		{0, 0, 0, 20}, {5, 10, 5, 10}, {-3, 500, 0, 100}, {0, -1, 0, 20},
	} {
		if o, l := Bounds(c.off, c.lim); o != c.wantOff || l != c.wantLim {
			t.Errorf("Bounds(%d, %d) = %d, %d; want %d, %d", c.off, c.lim, o, l, c.wantOff, c.wantLim)
		}
	}
}
