package poweroftwo

import "testing"

func TestIsPowerOfTwo(t *testing.T) {
	cases := []struct {
		n    int
		want bool
	}{
		{1, true}, {2, true}, {4, true}, {1024, true}, {1 << 62, true},
		{0, false}, {-2, false}, {-8, false}, {3, false}, {6, false}, {12, false}, {1023, false},
	}
	for _, tc := range cases {
		if got := IsPowerOfTwo(tc.n); got != tc.want {
			t.Errorf("IsPowerOfTwo(%d) = %t, want %t", tc.n, got, tc.want)
		}
	}
}
