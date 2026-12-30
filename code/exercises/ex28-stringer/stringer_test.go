package stringer

import (
	"fmt"
	"testing"
)

func TestStackString(t *testing.T) {
	cases := []struct {
		s    Stack
		want string
	}{
		{Stack{1, 2, 3}, "[1 2 3]"},
		{Stack{42}, "[42]"},
		{Stack{}, "[]"},
		{nil, "[]"},
	}
	for _, tc := range cases {
		if got := tc.s.String(); got != tc.want {
			t.Errorf("String() = %q, want %q", got, tc.want)
		}
		// fmt uses the String method automatically.
		if got := fmt.Sprint(tc.s); got != tc.want {
			t.Errorf("fmt.Sprint = %q, want %q", got, tc.want)
		}
	}
}
