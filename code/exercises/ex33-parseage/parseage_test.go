package parseage

import (
	"errors"
	"strconv"
	"testing"
)

func TestParseAge(t *testing.T) {
	for in, want := range map[string]int{"42": 42, "0": 0, " 7 ": 7} {
		got, err := ParseAge(in)
		if err != nil || got != want {
			t.Errorf("ParseAge(%q) = %d, %v; want %d, nil", in, got, err, want)
		}
	}
}

func TestParseAgeNegative(t *testing.T) {
	_, err := ParseAge("-3")
	if !errors.Is(err, ErrNegative) {
		t.Fatalf("ParseAge(\"-3\") error = %v; want errors.Is(err, ErrNegative)", err)
	}
}

func TestParseAgeNotANumber(t *testing.T) {
	_, err := ParseAge("forty")
	if !errors.Is(err, strconv.ErrSyntax) {
		t.Fatalf("ParseAge(\"forty\") error = %v; want it to wrap strconv.ErrSyntax", err)
	}
	if errors.Is(err, ErrNegative) {
		t.Fatal("a syntax error should not match ErrNegative")
	}
}
