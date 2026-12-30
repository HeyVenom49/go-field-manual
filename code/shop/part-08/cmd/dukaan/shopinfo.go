package main

// Facts about the shop that never change while it runs.
const (
	shopName   = "dukaan"
	currency   = "INR"
	gstPercent = 18 // GST rate, in percent, included in every price
)

// ordersToday counts orders since the program started.
// Declared without a value, it starts at its zero value: 0.
var ordersToday int
