// Package receipt turns an order into text a customer can read.
package receipt

import (
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/you/dukaan/money"
	"github.com/you/dukaan/order"
)

// lineWidth is how wide each receipt line is, in characters.
const lineWidth = 37

// Render prints an order as a receipt with the amounts in one column.
//
// It's written to allocate little, because every order renders one:
// the builder is sized once up front, padding is written by hand instead
// of through fmt (which turns every argument into an interface value that
// may escape to the heap), and amounts are written through a small buffer
// on the stack instead of becoming a new string each (Topic 28).
func Render(o order.Order) string {
	var b strings.Builder
	b.Grow((len(o.Lines) + 4) * (lineWidth + 8)) // +8: "₹" is 3 bytes, and room to spare

	b.WriteString("Order ")
	b.WriteString(o.ID)
	b.WriteByte('\n')
	for _, l := range o.Lines {
		pad(&b, l.SKU, 8, false)
		b.WriteByte(' ')
		pad(&b, strconv.Itoa(l.Qty), 3, true)
		b.WriteString(" x ")
		padMoney(&b, l.Price, 9)
		b.WriteString(" = ")
		padMoney(&b, l.Price*money.Paise(l.Qty), 10)
		b.WriteByte('\n')
	}
	total := o.Sum()
	b.WriteString(strings.Repeat("-", lineWidth))
	b.WriteByte('\n')
	pad(&b, "Total", 27, false)
	padMoney(&b, total, 10)
	b.WriteByte('\n')
	pad(&b, "  includes GST ("+strconv.Itoa(money.GSTPercent)+"%)", 27, false)
	padMoney(&b, total.GSTPart(money.GSTPercent), 10)
	b.WriteByte('\n')
	return b.String()
}

// pad writes s padded with spaces to width characters (not bytes:
// "₹" is one character but three bytes). right puts the spaces first.
func pad(b *strings.Builder, s string, width int, right bool) {
	n := width - utf8.RuneCountInString(s)
	if right {
		for range n {
			b.WriteByte(' ')
		}
	}
	b.WriteString(s)
	if !right {
		for range n {
			b.WriteByte(' ')
		}
	}
}

// padMoney writes p right-aligned to width characters. buf lives on the
// stack: Append fills it, and nothing keeps it after this call returns.
func padMoney(b *strings.Builder, p money.Paise, width int) {
	var buf [32]byte
	s := p.Append(buf[:0])
	for range width - utf8.RuneCount(s) {
		b.WriteByte(' ')
	}
	b.Write(s)
}
