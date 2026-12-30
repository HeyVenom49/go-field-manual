package minmax

import "testing"

func TestMinMax(t *testing.T) {
	cases := []struct {
		in               []int
		wantMin, wantMax int
		wantOK           bool
	}{
		{nil, 0, 0, false},
		{[]int{7}, 7, 7, true},
		{[]int{3, -2, 9, 0}, -2, 9, true},
		{[]int{-5, -1, -9}, -9, -1, true},
	}
	for _, tc := range cases {
		lo, hi, ok := MinMax(tc.in...)
		if lo != tc.wantMin || hi != tc.wantMax || ok != tc.wantOK {
			t.Errorf("MinMax(%v) = %d, %d, %t; want %d, %d, %t", tc.in, lo, hi, ok, tc.wantMin, tc.wantMax, tc.wantOK)
		}
	}
}

func TestMinMaxVariadic(t *testing.T) {
	if lo, hi, ok := MinMax(4, 1, 8); lo != 1 || hi != 8 || !ok {
		t.Fatalf("MinMax(4, 1, 8) = %d, %d, %t; want 1, 8, true", lo, hi, ok)
	}
}
