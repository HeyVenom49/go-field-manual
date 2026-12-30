package coupon

import "testing"

// A fuzz test. With plain `go test` it runs only the seed inputs below;
// `go test -fuzz=FuzzParsePercent` generates new inputs for as long as you let it.
func FuzzParsePercent(f *testing.F) {
	for _, seed := range []string{"PCT15", "PCT0", "PCT91", "pct10", "PCT", "PCT-5", ""} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, code string) {
		n, err := ParsePercent(code)
		if err == nil && (n < 1 || n > 90) { // the property that must always hold
			t.Errorf("ParsePercent(%q) = %d: accepted out-of-range percent", code, n)
		}
	})
}
