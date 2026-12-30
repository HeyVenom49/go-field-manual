// Package account is exercise 26.
package account

// Account holds money in paise. The balance is unexported, so the only way
// to change it is through the methods, which keep it from going negative.
type Account struct {
	balance int
}

// Deposit adds amount; non-positive amounts are ignored.
func (a *Account) Deposit(amount int) {
	if amount > 0 {
		a.balance += amount
	}
}

// Withdraw removes amount if it is positive and the balance covers it, and
// reports whether it did.
func (a *Account) Withdraw(amount int) bool {
	if amount <= 0 || amount > a.balance {
		return false
	}
	a.balance -= amount
	return true
}

// Balance returns the current balance.
func (a *Account) Balance() int { return a.balance }
