// Repository → service → HTTP handler: sentinel errors and error types travel
// up the layers wrapped with context, and the handler maps them to status codes.
package main

import (
	"errors"
	"fmt"
	"net/http"
)

// ErrNotFound is a sentinel: callers compare with errors.Is.
var ErrNotFound = errors.New("not found")

// ValidationError is an error type: callers extract details with errors.As.
type ValidationError struct {
	Field, Reason string
}

func (e *ValidationError) Error() string { return e.Field + ": " + e.Reason }

// --- repository layer
func findUser(id int) (string, error) {
	if id == 404 {
		return "", ErrNotFound
	}
	if id == 500 {
		return "", errors.New("connection refused")
	}
	return "asha", nil
}

// --- service layer
func renameUser(id int, name string) error {
	if name == "" {
		return &ValidationError{Field: "name", Reason: "must not be empty"}
	}
	if _, err := findUser(id); err != nil {
		return fmt.Errorf("rename user %d: %w", id, err) // wrap with context
	}
	return nil
}

// --- HTTP layer: decide the status code once, at the edge
func statusFor(err error) int {
	var verr *ValidationError
	switch {
	case err == nil:
		return http.StatusOK
	case errors.Is(err, ErrNotFound):
		return http.StatusNotFound
	case errors.As(err, &verr):
		return http.StatusBadRequest
	default:
		return http.StatusInternalServerError // log the details, show a generic message
	}
}

func main() {
	cases := []struct {
		id   int
		name string
	}{{1, "ravi"}, {404, "ravi"}, {1, ""}, {500, "ravi"}}

	for _, c := range cases {
		err := renameUser(c.id, c.name)
		fmt.Printf("id=%-4d %-36v → %d\n", c.id, err, statusFor(err))
	}
}
