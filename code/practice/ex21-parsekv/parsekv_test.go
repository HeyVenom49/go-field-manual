package parsekv

import (
	"errors"
	"maps"
	"strconv"
	"testing"
)

func TestParseKV(t *testing.T) {
	cases := []struct {
		in   string
		want map[string]int
	}{
		{"a=1, b=22", map[string]int{"a": 1, "b": 22}},
		{"  x = -3 ,y=4", map[string]int{"x": -3, "y": 4}},
		{"a=1,a=2", map[string]int{"a": 2}},
		{"", map[string]int{}},
	}
	for _, tc := range cases {
		got, err := ParseKV(tc.in)
		if err != nil || got == nil || !maps.Equal(got, tc.want) {
			t.Errorf("ParseKV(%q) = %v, %v; want %v, nil", tc.in, got, err, tc.want)
		}
	}
}

func TestParseKVBadNumber(t *testing.T) {
	_, err := ParseKV("a=1, b=two")
	var numErr *strconv.NumError
	if !errors.As(err, &numErr) {
		t.Fatalf("error %v should wrap the *strconv.NumError (use %%w)", err)
	}
}

func TestParseKVMissingEquals(t *testing.T) {
	for _, in := range []string{"a", "a=1, b", "=3"} {
		if _, err := ParseKV(in); err == nil {
			t.Errorf("ParseKV(%q): want an error", in)
		}
	}
}
