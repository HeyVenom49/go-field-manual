package readnumbers

import (
	"slices"
	"strings"
	"testing"
)

func TestReadNumbers(t *testing.T) {
	got, err := ReadNumbers(strings.NewReader("1 2\n3\t-4\n\n  50  "))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if want := []int{1, 2, 3, -4, 50}; !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestReadNumbersEmpty(t *testing.T) {
	got, err := ReadNumbers(strings.NewReader(""))
	if err != nil || len(got) != 0 {
		t.Fatalf("got %v, %v; want no numbers and no error", got, err)
	}
}

func TestReadNumbersBadToken(t *testing.T) {
	_, err := ReadNumbers(strings.NewReader("1 two 3"))
	if err == nil {
		t.Fatal("want an error for the token \"two\"")
	}
	if !strings.Contains(err.Error(), `"two"`) {
		t.Fatalf("error %q should name the bad token \"two\"", err)
	}
}
