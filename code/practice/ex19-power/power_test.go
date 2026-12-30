package power

import "testing"

func TestPower(t *testing.T) {
	cases := []struct{ base, exp, want int }{
		{2, 10, 1024},
		{3, 0, 1},
		{0, 0, 1},
		{0, 5, 0},
		{5, 3, 125},
		{-2, 3, -8},
		{-2, 4, 16},
		{2, 62, 1 << 62},
		{1, 1_000_000_000, 1}, // a loop of a billion steps would be slow
	}
	for _, tc := range cases {
		if got := Power(tc.base, tc.exp); got != tc.want {
			t.Errorf("Power(%d, %d) = %d, want %d", tc.base, tc.exp, got, tc.want)
		}
	}
}
