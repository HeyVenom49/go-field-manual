package money

import "testing"

func TestString(t *testing.T) {
	cases := map[Paise]string{0: "₹0.00", 1250: "₹12.50", 5: "₹0.05", -1250: "-₹12.50", 123456789: "₹1234567.89"}
	for in, want := range cases {
		if got := in.String(); got != want {
			t.Errorf("Paise(%d).String() = %q, want %q", in, got, want)
		}
	}
}

func TestGSTPart(t *testing.T) {
	cases := []struct{ price, want Paise }{{11800, 1800}, {999, 152}, {118, 18}, {1, 0}, {-11800, -1800}}
	for _, c := range cases {
		if got := c.price.GSTPart(GSTPercent); got != c.want {
			t.Errorf("Paise(%d).GSTPart(18) = %d, want %d", c.price, got, c.want)
		}
	}
}

func TestPercentOff(t *testing.T) {
	cases := []struct {
		price Paise
		pct   int64
		want  Paise
	}{{999, 10, 899}, {1000, 100, 0}, {1000, 0, 1000}, {15, 10, 13}}
	for _, c := range cases {
		if got := c.price.PercentOff(c.pct); got != c.want {
			t.Errorf("Paise(%d).PercentOff(%d) = %d, want %d", c.price, c.pct, got, c.want)
		}
	}
}

func TestParse(t *testing.T) {
	ok := map[string]Paise{"12.50": 1250, "12.5": 1250, "12": 1200, "0.05": 5}
	for in, want := range ok {
		if got, err := Parse(in); err != nil || got != want {
			t.Errorf("Parse(%q) = %d, %v; want %d", in, got, err, want)
		}
	}
	for _, in := range []string{"", "abc", "12.505", "-1", ".5"} {
		if got, err := Parse(in); err == nil {
			t.Errorf("Parse(%q) = %d, want an error", in, got)
		}
	}
}
