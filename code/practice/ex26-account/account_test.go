package account

import "testing"

func TestAccount(t *testing.T) {
	var a Account // the zero value must be ready to use
	if a.Balance() != 0 {
		t.Fatalf("new account balance = %d, want 0", a.Balance())
	}
	a.Deposit(500)
	a.Deposit(250)
	if !a.Withdraw(300) {
		t.Fatal("Withdraw(300) with 750 available returned false")
	}
	if got := a.Balance(); got != 450 {
		t.Fatalf("balance = %d, want 450", got)
	}
}

func TestAccountRejectsOverdraft(t *testing.T) {
	var a Account
	a.Deposit(100)
	if a.Withdraw(101) {
		t.Fatal("Withdraw(101) with 100 available returned true")
	}
	if a.Balance() != 100 {
		t.Fatalf("a failed withdrawal changed the balance to %d", a.Balance())
	}
}

func TestAccountIgnoresNonPositive(t *testing.T) {
	var a Account
	a.Deposit(100)
	a.Deposit(-50)
	a.Deposit(0)
	if a.Withdraw(-10) || a.Withdraw(0) {
		t.Fatal("Withdraw of a non-positive amount returned true")
	}
	if a.Balance() != 100 {
		t.Fatalf("balance = %d, want 100", a.Balance())
	}
}
