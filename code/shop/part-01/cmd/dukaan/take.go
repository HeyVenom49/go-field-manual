package main

// product is one thing the shop sells.
type product struct {
	sku   string
	price paise
	stock int
}

// takeStock removes n items from p's stock, if there are enough.
// It takes a pointer so the change happens to the caller's product,
// not to a copy that is thrown away when the function returns.
func takeStock(p *product, n int) bool {
	if p.stock < n {
		return false
	}
	p.stock -= n
	return true
}
