// Custom error types can carry data, define how they match (Is), and be
// extracted generically with errors.AsType (Go 1.26+).
package main

import (
	"errors"
	"fmt"
	"time"
)

// APIError is returned by a payment provider client.
type APIError struct {
	Code       string
	StatusCode int
	RetryAfter time.Duration
}

func (e *APIError) Error() string {
	return fmt.Sprintf("payment API: %s (HTTP %d)", e.Code, e.StatusCode)
}

// Is lets errors.Is(err, ErrRateLimited) match any APIError with code "rate_limited".
func (e *APIError) Is(target error) bool {
	t, ok := target.(*APIError)
	return ok && t.Code == e.Code
}

var ErrRateLimited = &APIError{Code: "rate_limited"}

func charge() error {
	err := &APIError{Code: "rate_limited", StatusCode: 429, RetryAfter: 2 * time.Second}
	return fmt.Errorf("charge order 1001: %w", err)
}

func main() {
	err := charge()
	fmt.Println(err)

	fmt.Println("rate limited?", errors.Is(err, ErrRateLimited))

	// classic form: declare a target variable and pass its address
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		fmt.Println("As: retry after", apiErr.RetryAfter)
	}

	// generic form (Go 1.26+): no target variable needed
	if e, ok := errors.AsType[*APIError](err); ok {
		fmt.Println("AsType: status", e.StatusCode)
	}

	fmt.Println("unwrapped once:", errors.Unwrap(err))
}
