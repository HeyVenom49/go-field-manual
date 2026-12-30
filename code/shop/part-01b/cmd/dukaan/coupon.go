package main

// couponDiscount returns how much a coupon takes off, and whether it applies.
func couponDiscount(code string, subtotal paise) (paise, bool) {
	switch code {
	case "WELCOME10": // 10% off any order
		return subtotal - percentOff(subtotal, 10), true
	case "FLAT50": // ₹50 off orders of ₹500 or more
		if subtotal >= 50000 {
			return 5000, true
		}
		return 0, false
	default:
		return 0, false
	}
}
