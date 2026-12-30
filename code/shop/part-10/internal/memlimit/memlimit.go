// Package memlimit reads the shop's memory limit setting.
package memlimit

import (
	"errors"
	"fmt"
	"runtime/debug"
	"strconv"
	"strings"
)

// Parse reads a size like "256MiB", "1GiB", "512KiB" or plain bytes.
// An empty string means "not set" and returns -1.
func Parse(s string) (int64, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return -1, nil
	}
	mult := int64(1)
	for _, u := range []struct {
		suffix string
		n      int64
	}{{"KiB", 1 << 10}, {"MiB", 1 << 20}, {"GiB", 1 << 30}} {
		if num, ok := strings.CutSuffix(s, u.suffix); ok {
			s, mult = num, u.n
			break
		}
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("memlimit: %q is not a size like 256MiB", s)
	}
	if n <= 0 {
		return 0, errors.New("memlimit: size must be more than 0")
	}
	return n * mult, nil
}

// Apply sets the Go runtime's soft memory limit from a setting such as
// DUKAAN_MEMORY_LIMIT. Near the limit the garbage collector runs more
// often, so the program stays under the container's hard limit instead
// of being killed. An empty setting changes nothing.
func Apply(setting string) error {
	n, err := Parse(setting)
	if err != nil || n < 0 {
		return err
	}
	debug.SetMemoryLimit(n)
	return nil
}
