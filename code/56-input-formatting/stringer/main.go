// Give a type a String method and every fmt verb that prints values (%v, %s,
// Println) uses it. GoString controls %#v. Watch the recursion trap.
package main

import "fmt"

type Money int64 // cents

func (m Money) String() string { return fmt.Sprintf("₹%d.%02d", m/100, m%100) }

type Status int

const (
	Pending Status = iota
	Paid
	Refunded
)

func (s Status) String() string {
	switch s {
	case Pending:
		return "pending"
	case Paid:
		return "paid"
	case Refunded:
		return "refunded"
	}
	return fmt.Sprintf("Status(%d)", int(s)) // int(s): avoids calling String again
}

type Invoice struct {
	ID     int
	Total  Money
	Status Status
}

func main() {
	inv := Invoice{ID: 7, Total: 129950, Status: Paid}
	fmt.Println(inv.Total, inv.Status)
	fmt.Printf("%v\n%+v\n", inv, inv) // String is used inside structs too
	fmt.Printf("%d %s\n", inv.Status, Status(9))

	// The trap: inside String, fmt.Sprintf("%v", s) calls String again,
	// forever, until the stack overflows. Convert to the underlying type first:
	//   func (s Status) String() string { return fmt.Sprintf("%v", s) }      // infinite recursion
	//   func (s Status) String() string { return fmt.Sprintf("%d", int(s)) } // fine
}
