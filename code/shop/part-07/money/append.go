package money

import "strconv"

// Append writes p the way String does ("₹12.50") onto the end of dst and
// returns the longer slice. Passing a buffer you already have avoids a
// new string for every amount, which matters on hot paths like receipts.
func (p Paise) Append(dst []byte) []byte {
	if p < 0 {
		dst = append(dst, '-')
		p = -p
	}
	dst = append(dst, "₹"...)
	dst = strconv.AppendInt(dst, int64(p)/100, 10)
	dst = append(dst, '.')
	if p%100 < 10 {
		dst = append(dst, '0')
	}
	return strconv.AppendInt(dst, int64(p)%100, 10)
}
