// Package coupon parses discount codes like "PCT15" (15% off).
package coupon

import (
	"fmt"
	"strconv"
	"strings"
)

// ParsePercent returns the percentage in a "PCT<n>" code, 1 to 90.
func ParsePercent(code string) (int, error) {
	digits, ok := strings.CutPrefix(code, "PCT")
	if !ok {
		return 0, fmt.Errorf("coupon %q: missing PCT prefix", code)
	}
	n, err := strconv.Atoi(digits)
	if err != nil || n < 1 || n > 90 {
		return 0, fmt.Errorf("coupon %q: percent must be 1-90", code)
	}
	return n, nil
}
