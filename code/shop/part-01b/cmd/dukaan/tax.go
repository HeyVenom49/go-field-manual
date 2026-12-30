package main

// divRound divides a by b (b > 0) and rounds to the nearest whole number.
// A half rounds away from zero: 1.5 → 2, -1.5 → -2.
func divRound(a, b int64) int64 {
	if a < 0 {
		return -((-a + b/2) / b)
	}
	return (a + b/2) / b
}

// gstPart is the GST already inside a price. Indian shop prices include
// GST, so for ₹118 at 18%: 118 × 18 / 118 = ₹18 of it is GST.
func gstPart(price paise, ratePct int64) paise {
	return paise(divRound(int64(price)*ratePct, 100+ratePct))
}

// percentOff is the price after a discount of pct percent.
func percentOff(price paise, pct int64) paise {
	return price - paise(divRound(int64(price)*pct, 100))
}
