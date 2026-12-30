package memlimit

import "testing"

func TestParse(t *testing.T) {
	ok := []struct {
		in   string
		want int64
	}{
		{"256MiB", 256 << 20},
		{"1GiB", 1 << 30},
		{"512KiB", 512 << 10},
		{"1048576", 1 << 20}, // plain bytes
		{" 64MiB ", 64 << 20},
		{"", -1}, // not set: leave Go's default alone
	}
	for _, c := range ok {
		got, err := Parse(c.in)
		if err != nil || got != c.want {
			t.Errorf("Parse(%q) = %d, %v; want %d", c.in, got, err, c.want)
		}
	}
	for _, bad := range []string{"12XB", "MiB", "-5MiB", "1.5GiB", "0"} {
		if _, err := Parse(bad); err == nil {
			t.Errorf("Parse(%q): want an error", bad)
		}
	}
}
