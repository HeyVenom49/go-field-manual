package logparse

import (
	"errors"
	"maps"
	"testing"
)

func TestParse(t *testing.T) {
	e, err := Parse(`2026-12-29T10:00:00Z level=warn msg="disk 91% full" host=db1`)
	if err != nil {
		t.Fatal(err)
	}
	if e.Time != "2026-12-29T10:00:00Z" || e.Level != "warn" || e.Msg != "disk 91% full" {
		t.Fatalf("got %+v", e)
	}
	if want := map[string]string{"host": "db1"}; !maps.Equal(e.Fields, want) {
		t.Fatalf("Fields = %v, want %v", e.Fields, want)
	}
}

func TestParseQuotedValueWithEquals(t *testing.T) {
	e, err := Parse(`2026-12-29T10:00:01Z level=info msg="login ok" query="a=1&b=2" user=asha`)
	if err != nil {
		t.Fatal(err)
	}
	if e.Fields["query"] != "a=1&b=2" || e.Fields["user"] != "asha" {
		t.Fatalf("Fields = %v", e.Fields)
	}
}

func TestParseMalformed(t *testing.T) {
	for _, line := range []string{
		"",
		`2026-12-29T10:00:00Z msg="no level"`,
		`2026-12-29T10:00:00Z level=warn msg="unterminated`,
		`level=warn msg="no timestamp"`,
	} {
		_, err := Parse(line)
		if !errors.Is(err, ErrMalformed) {
			t.Errorf("Parse(%q) error = %v, want ErrMalformed", line, err)
		}
	}
}
