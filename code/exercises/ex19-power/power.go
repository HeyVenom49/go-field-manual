// Package power is exercise 19.
package power

// Power returns base raised to exp (exp >= 0) using recursion and
// exponentiation by squaring, so it needs about log2(exp) steps.
func Power(base, exp int) int {
	if exp == 0 {
		return 1 // base case
	}
	half := Power(base, exp/2) // solve the half-size problem once
	if exp%2 == 0 {
		return half * half
	}
	return half * half * base
}
