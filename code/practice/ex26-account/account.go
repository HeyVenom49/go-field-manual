// Package account is exercise 26.
package account

// Account holds money in paise. The balance is unexported, so the only way
// to change it is through the methods, which keep it from going negative.
type Account struct {
	// TODO: add an unexported field
}

// Deposit adds amount; non-positive amounts are ignored.
func (a *Account) Deposit(amount int) { panic("TODO") }

// Withdraw removes amount if it is positive and the balance covers it, and
// reports whether it did.
func (a *Account) Withdraw(amount int) bool { panic("TODO") }

// Balance returns the current balance.
func (a *Account) Balance() int { panic("TODO") }
