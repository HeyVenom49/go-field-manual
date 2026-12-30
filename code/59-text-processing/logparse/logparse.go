// Package logparse reads "logfmt"-style lines, as written by many Go services:
//
//	2026-12-29T10:00:00Z level=warn msg="disk 91% full" host=db1
//
// It shows strconv, regexp and strings working together.
package logparse

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// ErrMalformed is returned (wrapped with the line) for any line that can't be parsed.
var ErrMalformed = errors.New("malformed log line")

// Entry is one parsed line. Fields holds every key except level and msg.
type Entry struct {
	Time   string
	Level  string
	Msg    string
	Fields map[string]string
}

// pair matches one key=value at the start of the input: the value is either a
// double-quoted string (with \" escapes) or a run of non-space characters
// that doesn't start with a quote. Compiled once, at package level.
var pair = regexp.MustCompile(`^\s*(\w+)=("(?:[^"\\]|\\.)*"|[^"\s]\S*)`)

// Parse parses one line.
func Parse(line string) (Entry, error) {
	bad := func(why string) (Entry, error) {
		return Entry{}, fmt.Errorf("%w: %s: %q", ErrMalformed, why, line)
	}
	ts, rest, _ := strings.Cut(line, " ")
	if _, err := time.Parse(time.RFC3339, ts); err != nil {
		return bad("no RFC 3339 timestamp")
	}
	e := Entry{Time: ts, Fields: map[string]string{}}
	for strings.TrimSpace(rest) != "" {
		m := pair.FindStringSubmatch(rest)
		if m == nil {
			return bad("expected key=value near " + strconv.Quote(strings.TrimSpace(rest)))
		}
		key, val := m[1], m[2]
		if strings.HasPrefix(val, `"`) {
			u, err := strconv.Unquote(val) // handles \" and \n escapes
			if err != nil {
				return bad("bad quoted value for " + key)
			}
			val = u
		}
		switch key {
		case "level":
			e.Level = val
		case "msg":
			e.Msg = val
		default:
			e.Fields[key] = val
		}
		rest = rest[len(m[0]):]
	}
	if e.Level == "" {
		return bad("missing level")
	}
	return e, nil
}
