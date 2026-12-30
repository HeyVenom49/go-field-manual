// Package parsekv is exercise 21.
package parsekv

import (
	"fmt"
	"strconv"
	"strings"
)

// ParseKV parses "key=value" pairs separated by commas, such as "a=1, b=22",
// into a map. Spaces around keys and values are ignored, a repeated key keeps
// its last value, and "" gives an empty map. A pair without "=" or a key, or
// a value that isn't an integer, is an error; number errors are wrapped.
func ParseKV(s string) (map[string]int, error) {
	out := map[string]int{}
	if strings.TrimSpace(s) == "" {
		return out, nil
	}
	for pair := range strings.SplitSeq(s, ",") {
		k, v, ok := strings.Cut(pair, "=")
		k, v = strings.TrimSpace(k), strings.TrimSpace(v)
		if !ok || k == "" {
			return nil, fmt.Errorf("pair %q: want key=value", strings.TrimSpace(pair))
		}
		n, err := strconv.Atoi(v)
		if err != nil {
			return nil, fmt.Errorf("key %q: %w", k, err)
		}
		out[k] = n
	}
	return out, nil
}
