// Package parsekv is exercise 21.
package parsekv

// ParseKV parses "key=value" pairs separated by commas, such as "a=1, b=22",
// into a map. Spaces around keys and values are ignored, a repeated key keeps
// its last value, and "" gives an empty map. A pair without "=" or a key, or
// a value that isn't an integer, is an error; number errors are wrapped.
func ParseKV(s string) (map[string]int, error) {
	panic("TODO: strings.Split, strings.Cut, strings.TrimSpace, strconv.Atoi")
}
