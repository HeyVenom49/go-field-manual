// Package payment talks to payment providers. For now there is only a
// fake one, which is all tests and local runs need.
package payment

import (
	"context"

	"github.com/you/dukaan/money"
)

// Fake pretends to charge cards. Set Fail to make every charge fail.
type Fake struct {
	Fail error
}

// Charge returns a payment ID made from the key, or Fail.
func (f *Fake) Charge(ctx context.Context, key string, amount money.Paise) (string, error) {
	if f.Fail != nil {
		return "", f.Fail
	}
	return "pay_" + key, nil
}
