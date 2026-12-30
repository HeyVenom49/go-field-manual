package safedivide

import (
	"strings"
	"testing"
)

func TestSafeDivide(t *testing.T) {
	q, err := SafeDivide(7, 2)
	if err != nil || q != 3 {
		t.Fatalf("SafeDivide(7, 2) = %d, %v; want 3, nil", q, err)
	}
	q, err = SafeDivide(-9, 3)
	if err != nil || q != -3 {
		t.Fatalf("SafeDivide(-9, 3) = %d, %v; want -3, nil", q, err)
	}
}

func TestSafeDivideByZero(t *testing.T) {
	q, err := SafeDivide(1, 0) // must not crash the test
	if err == nil {
		t.Fatal("SafeDivide(1, 0): want an error")
	}
	if !strings.Contains(err.Error(), "divide by zero") {
		t.Fatalf("error %q should mention \"divide by zero\"", err)
	}
	if q != 0 {
		t.Fatalf("q = %d, want 0 on error", q)
	}
}
