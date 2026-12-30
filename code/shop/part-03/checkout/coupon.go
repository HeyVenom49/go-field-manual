package checkout

import (
	"strings"

	"github.com/you/dukaan/money"
)

// CouponDiscount returns how much a coupon takes off, and whether it applies.
func CouponDiscount(code string, subtotal money.Paise) (money.Paise, bool) {
	switch strings.ToUpper(strings.TrimSpace(code)) {
	case "WELCOME10": // 10% off any order
		return subtotal - subtotal.PercentOff(10), true
	case "FLAT50": // ₹50 off orders of ₹500 or more
		if subtotal >= 50000 {
			return 5000, true
		}
		return 0, false
	default:
		return 0, false
	}
}
