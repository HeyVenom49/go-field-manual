// Accept interfaces, return structs: the service depends on a small interface,
// so tests can swap the real payment provider for a fake.
package main

import (
	"errors"
	"fmt"
)

// PaymentGateway is defined by the consumer (the checkout code), not the provider.
type PaymentGateway interface {
	Charge(customerID string, cents int) (txID string, err error)
}

type Checkout struct {
	gw PaymentGateway
}

func NewCheckout(gw PaymentGateway) *Checkout { return &Checkout{gw: gw} }

func (c *Checkout) Pay(customerID string, cents int) string {
	tx, err := c.gw.Charge(customerID, cents)
	if err != nil {
		return "payment failed: " + err.Error()
	}
	return "paid, transaction " + tx
}

// StripeGateway would call the real API (simulated here).
type StripeGateway struct{ apiKey string }

func (s *StripeGateway) Charge(customerID string, cents int) (string, error) {
	return fmt.Sprintf("ch_%s_%d", customerID, cents), nil
}

// FakeGateway is used in tests: no network, scriptable failures, records calls.
type FakeGateway struct {
	Fail  bool
	Calls int
}

func (f *FakeGateway) Charge(string, int) (string, error) {
	f.Calls++
	if f.Fail {
		return "", errors.New("card declined")
	}
	return "fake_tx_1", nil
}

func main() {
	prod := NewCheckout(&StripeGateway{apiKey: "sk_live_..."})
	fmt.Println(prod.Pay("cus42", 49900))

	fake := &FakeGateway{Fail: true}
	test := NewCheckout(fake)
	fmt.Println(test.Pay("cus42", 49900), "| calls:", fake.Calls)
}
