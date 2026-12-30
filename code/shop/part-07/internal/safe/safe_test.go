package safe

import (
	"errors"
	"strings"
	"testing"
)

func TestDoTurnsPanicIntoError(t *testing.T) {
	err := Do(func() error {
		var m map[string]int
		m["boom"] = 1 // writing to a nil map panics
		return nil
	})
	var pe *PanicError
	if !errors.As(err, &pe) {
		t.Fatalf("err = %v, want a *PanicError", err)
	}
	if !strings.Contains(err.Error(), "nil map") {
		t.Errorf("message %q should say what panicked", err)
	}
	if !strings.Contains(string(pe.Stack), "safe_test.go") {
		t.Error("Stack should show where the panic happened")
	}
}

func TestDoPassesErrorsThrough(t *testing.T) {
	want := errors.New("ordinary failure")
	if err := Do(func() error { return want }); err != want {
		t.Errorf("err = %v, want the function's own error", err)
	}
	if err := Do(func() error { return nil }); err != nil {
		t.Errorf("err = %v, want nil", err)
	}
}
