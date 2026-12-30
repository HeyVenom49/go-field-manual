package main

import "testing"

func TestGSTPart(t *testing.T) {
	cases := []struct {
		price paise
		rate  int64
		want  paise
	}{
		{11800, 18, 1800}, // ₹118 with 18% GST inside it: ₹18 is GST
		{999, 18, 152},    // 152.38 rounds down
		{118, 18, 18},
		{1, 18, 0}, // 0.15 rounds down
		{-11800, 18, -1800},
	}
	for _, c := range cases {
		if got := gstPart(c.price, c.rate); got != c.want {
			t.Errorf("gstPart(%d, %d) = %d, want %d", c.price, c.rate, got, c.want)
		}
	}
}

func TestPercentOff(t *testing.T) {
	cases := []struct {
		price paise
		pct   int64
		want  paise
	}{
		{999, 10, 899}, // 99.9 off rounds to 100
		{1000, 100, 0},
		{1000, 0, 1000},
		{15, 10, 13}, // 1.5 off rounds half up to 2
	}
	for _, c := range cases {
		if got := percentOff(c.price, c.pct); got != c.want {
			t.Errorf("percentOff(%d, %d) = %d, want %d", c.price, c.pct, got, c.want)
		}
	}
}
