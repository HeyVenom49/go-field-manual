package fizzbuzz

import (
	"slices"
	"testing"
)

func TestFizzBuzz15(t *testing.T) {
	want := []string{"1", "2", "Fizz", "4", "Buzz", "Fizz", "7", "8", "Fizz", "Buzz", "11", "Fizz", "13", "14", "FizzBuzz"}
	if got := FizzBuzz(15); !slices.Equal(got, want) {
		t.Fatalf("FizzBuzz(15) = %q, want %q", got, want)
	}
}

func TestFizzBuzzZero(t *testing.T) {
	if got := FizzBuzz(0); len(got) != 0 {
		t.Fatalf("FizzBuzz(0) = %q, want an empty slice", got)
	}
}
