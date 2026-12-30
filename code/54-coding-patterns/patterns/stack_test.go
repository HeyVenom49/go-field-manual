package patterns

import "testing"

func TestValidParens(t *testing.T) {
	tests := []struct {
		s    string
		want bool
	}{
		{"()[]{}", true},
		{"{[()()]}", true},
		{"(]", false},
		{"([)]", false},
		{"((", false},
		{"))", false},
		{"", true},
		{"func() { return x[0] }", true}, // other characters are ignored
	}
	for _, tt := range tests {
		if got := ValidParens(tt.s); got != tt.want {
			t.Errorf("ValidParens(%q) = %v, want %v", tt.s, got, tt.want)
		}
	}
}
