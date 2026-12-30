// Package grade is exercise 04.
package grade

// Grade converts a score from 0 to 100 into a letter: A for 90 and above,
// B for 80-89, C for 70-79, D for 60-69 and F below 60. ok is false, and the
// letter empty, for scores outside 0-100.
func Grade(score int) (string, bool) {
	switch {
	case score < 0 || score > 100:
		return "", false
	case score >= 90:
		return "A", true
	case score >= 80:
		return "B", true
	case score >= 70:
		return "C", true
	case score >= 60:
		return "D", true
	default:
		return "F", true
	}
}
