package validation

import (
	"errors"
	"testing"
)

func TestValidateUserOK(t *testing.T) {
	// Comparing to nil catches the typed-nil trap: returning a nil
	// *ValidationError as an error gives a non-nil error.
	if err := ValidateUser("Asha", 30); err != nil {
		t.Fatalf("ValidateUser(\"Asha\", 30) = %v, want nil", err)
	}
}

func TestValidateUserErrors(t *testing.T) {
	cases := []struct {
		name      string
		age       int
		wantField string
	}{
		{"", 30, "name"},
		{"   ", 30, "name"},
		{"Asha", -1, "age"},
		{"Asha", 151, "age"},
		{"", -1, "name"}, // the first problem found is reported
	}
	for _, tc := range cases {
		err := ValidateUser(tc.name, tc.age)
		var ve *ValidationError
		if !errors.As(err, &ve) {
			t.Errorf("ValidateUser(%q, %d) = %v; want a *ValidationError", tc.name, tc.age, err)
			continue
		}
		if ve.Field != tc.wantField || ve.Msg == "" {
			t.Errorf("ValidateUser(%q, %d): Field=%q Msg=%q; want Field %q and a message", tc.name, tc.age, ve.Field, ve.Msg, tc.wantField)
		}
		if want := ve.Field + ": " + ve.Msg; err.Error() != want {
			t.Errorf("Error() = %q, want %q", err.Error(), want)
		}
	}
}
