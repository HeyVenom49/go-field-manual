package money

import "testing"

func TestAppendMatchesString(t *testing.T) {
	for _, p := range []Paise{0, 5, 1250, 25000, -1250, 123456789} {
		if got := string(p.Append(nil)); got != p.String() {
			t.Errorf("Append(%d) = %q, want %q", int64(p), got, p.String())
		}
	}
	buf := []byte("Total: ")
	if got := string(Paise(69900).Append(buf)); got != "Total: ₹699.00" {
		t.Errorf("Append keeps what's in dst: got %q", got)
	}
}
