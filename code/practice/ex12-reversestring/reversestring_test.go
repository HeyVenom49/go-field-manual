package reversestring

import "testing"

func TestReverseString(t *testing.T) {
	cases := map[string]string{
		"":       "",
		"a":      "a",
		"hello":  "olleh",
		"héllo":  "olléh",
		"Go✓":    "✓oG",
		"नमस्ते": "ेत्समन",
	}
	for in, want := range cases {
		if got := ReverseString(in); got != want {
			t.Errorf("ReverseString(%q) = %q, want %q", in, got, want)
		}
	}
}
