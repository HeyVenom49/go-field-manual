// Methods are functions with a receiver. A value receiver works on a copy;
// a pointer receiver works on the original.
package main

import (
	"errors"
	"fmt"
)

type Item struct {
	SKU   string
	Price int // cents
	Qty   int
}

type Order struct {
	ID    int
	Items []Item
	paid  bool
}

// NewOrder is the conventional constructor: Go has no constructors, just functions.
func NewOrder(id int) *Order {
	return &Order{ID: id}
}

// Total only reads the order: a value receiver is fine.
func (o Order) Total() int {
	sum := 0
	for _, it := range o.Items {
		sum += it.Price * it.Qty
	}
	return sum
}

// AddItem changes the order: it needs a pointer receiver.
func (o *Order) AddItem(it Item) error {
	if o.paid {
		return errors.New("order already paid")
	}
	o.Items = append(o.Items, it)
	return nil
}

func (o *Order) MarkPaid() { o.paid = true }

// BrokenMarkPaid has a value receiver, so it sets paid on a copy.
func (o Order) BrokenMarkPaid() { o.paid = true }

func main() {
	o := NewOrder(42)
	_ = o.AddItem(Item{"MUG-1", 49900, 2})
	_ = o.AddItem(Item{"TEE-9", 79900, 1})
	fmt.Println("total:", o.Total())

	o.BrokenMarkPaid()
	fmt.Println("after BrokenMarkPaid, paid =", o.paid)

	o.MarkPaid()
	fmt.Println("after MarkPaid, paid =", o.paid)
	fmt.Println("add after paid:", o.AddItem(Item{"CAP-2", 29900, 1}))

	// Go takes the address for you when calling a pointer method on an addressable value
	var v Order
	_ = v.AddItem(Item{"PEN-3", 1500, 4}) // same as (&v).AddItem(...)
	fmt.Println("v total:", v.Total())
}
