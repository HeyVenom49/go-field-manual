package palindrome

import "testing"

func TestIsPalindrome(t *testing.T) {
	cases := []struct {
		in   string
		want bool
	}{
		{"A man, a plan, a canal: Panama", true},
		{"No 'x' in Nixon", true},
		{"race a car", false},
		{"12321", true},
		{"123", false},
		{"Été", true},
		{"", true},
		{"!!", true},
		{"ab", false},
	}
	for _, tc := range cases {
		if got := IsPalindrome(tc.in); got != tc.want {
			t.Errorf("IsPalindrome(%q) = %t, want %t", tc.in, got, tc.want)
		}
	}
}
