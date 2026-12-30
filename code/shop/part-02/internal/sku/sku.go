// Package sku cleans up product codes. It lives under internal/, so only
// code inside this module can import it.
package sku

import (
	"errors"
	"strings"
)

// Normalize cleans up a product code typed by a person: " tea-01 " →
// "TEA-01". Only A–Z, 0–9 and '-' are allowed, 3 to 32 characters long.
func Normalize(s string) (string, error) {
	s = strings.ToUpper(strings.TrimSpace(s))
	if len(s) < 3 || len(s) > 32 {
		return "", errors.New("sku must be 3 to 32 characters")
	}
	for _, r := range s {
		if !(r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-') {
			return "", errors.New("sku may only use A-Z, 0-9 and -")
		}
	}
	return s, nil
}
