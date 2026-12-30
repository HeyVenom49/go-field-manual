// errors.Join collects several errors, e.g. every invalid field in a form.
package main

import (
	"errors"
	"fmt"
	"strings"
)

var ErrRequired = errors.New("required")

type SignupForm struct {
	Email, Password string
	Age             int
}

func (f SignupForm) Validate() error {
	var errs []error
	if f.Email == "" {
		errs = append(errs, fmt.Errorf("email: %w", ErrRequired))
	} else if !strings.Contains(f.Email, "@") {
		errs = append(errs, errors.New("email: invalid format"))
	}
	if len(f.Password) < 8 {
		errs = append(errs, errors.New("password: at least 8 characters"))
	}
	if f.Age < 13 {
		errs = append(errs, errors.New("age: must be 13 or older"))
	}
	return errors.Join(errs...) // nil if errs is empty
}

func main() {
	err := SignupForm{Password: "abc", Age: 10}.Validate()
	fmt.Println(err) // one line per joined error
	fmt.Println("--")
	fmt.Println("any field required?", errors.Is(err, ErrRequired)) // Is searches every branch

	// The joined error exposes its parts via Unwrap() []error
	if multi, ok := err.(interface{ Unwrap() []error }); ok {
		fmt.Println("problems:", len(multi.Unwrap()))
	}

	fmt.Println("valid form error:", SignupForm{"a@x.io", "longpassword", 30}.Validate())
}
