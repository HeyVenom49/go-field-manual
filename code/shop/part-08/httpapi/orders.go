package httpapi

import (
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/you/dukaan/catalog"
	"github.com/you/dukaan/checkout"
	"github.com/you/dukaan/money"
	"github.com/you/dukaan/order"
)

// What a client sends to place an order. There's no price field: prices
// always come from the store.
type createOrderJSON struct {
	Lines []struct {
		SKU string `json:"sku"`
		Qty int    `json:"qty"`
	} `json:"lines"`
}

type lineJSON struct {
	SKU   string      `json:"sku"`
	Qty   int         `json:"qty"`
	Price money.Paise `json:"price"`
}

type orderJSON struct {
	ID           string      `json:"id"`
	Status       string      `json:"status"`
	Total        money.Paise `json:"total"`
	TotalDisplay string      `json:"total_display"`
	Lines        []lineJSON  `json:"lines"`
	CreatedAt    time.Time   `json:"created_at"`
}

func toOrderJSON(o order.Order) orderJSON {
	out := orderJSON{ID: o.ID, Status: string(o.Status), Total: o.Total, TotalDisplay: o.Total.String(), CreatedAt: o.CreatedAt, Lines: []lineJSON{}}
	for _, l := range o.Lines {
		out.Lines = append(out.Lines, lineJSON{SKU: l.SKU, Qty: l.Qty, Price: l.Price})
	}
	return out
}

// customerID says who is buying: the logged-in user that requireUser found.
func customerID(r *http.Request) string { return userFrom(r.Context()).ID }

func (a *api) createOrder(w http.ResponseWriter, r *http.Request) {
	// Topic 43: a key is required, so a retried request can't order twice.
	if r.Header.Get("Idempotency-Key") == "" {
		writeProblem(w, http.StatusBadRequest, "send an Idempotency-Key header (any unique string, e.g. a UUID)")
		return
	}
	var in createOrderJSON
	if !decodeJSON(w, r, &in) {
		return
	}
	lines := make([]order.Line, len(in.Lines))
	for i, l := range in.Lines {
		lines[i] = order.Line{SKU: l.SKU, Qty: l.Qty}
	}
	// The Idempotency-Key header lets a client retry safely (Topic 43).
	o, err := a.svc.Checkout(r.Context(), customerID(r), lines, r.Header.Get("Idempotency-Key"))
	if err != nil {
		a.metrics.OrderPlaced(orderOutcome(err)) // Topic 47
		a.checkoutProblem(w, r, err)
		return
	}
	a.metrics.OrderPlaced("paid") // Topic 47
	w.Header().Set("Location", "/v1/orders/"+o.ID)
	writeJSON(w, http.StatusCreated, toOrderJSON(o))
}

func (a *api) getOrder(w http.ResponseWriter, r *http.Request) {
	o, err := a.store.GetOrder(r.Context(), r.PathValue("id"))
	// Someone else's order looks exactly like a missing one: a 403 would
	// tell a stranger that the ID exists.
	if errors.Is(err, order.ErrNotFound) || err == nil && o.CustomerID != customerID(r) {
		writeProblem(w, http.StatusNotFound, "no order with that ID")
		return
	}
	if err != nil {
		a.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toOrderJSON(o))
}

// checkoutProblem turns each checkout error into the right status code.
func (a *api) checkoutProblem(w http.ResponseWriter, r *http.Request, err error) {
	if oos, ok := errors.AsType[*checkout.OutOfStockError](err); ok { // Go 1.26+
		writeProblem(w, http.StatusConflict, fmt.Sprintf("not enough %s: want %d, have %d", oos.SKU, oos.Want, oos.Have))
		return
	}
	switch {
	case errors.Is(err, checkout.ErrKeyReused):
		writeProblem(w, http.StatusUnprocessableEntity, err.Error())
	case errors.Is(err, checkout.ErrKeyInFlight):
		w.Header().Set("Retry-After", "1")
		writeProblem(w, http.StatusConflict, err.Error())
	case errors.Is(err, checkout.ErrEmptyCart), errors.Is(err, checkout.ErrBadQty):
		writeProblem(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, catalog.ErrNotFound):
		writeProblem(w, http.StatusBadRequest, "the cart has a product the shop doesn't sell")
	case errors.Is(err, checkout.ErrPayment):
		// 502 Bad Gateway: the shop is fine, the payment provider said no
		// (or didn't answer). Nothing was charged.
		writeProblem(w, http.StatusBadGateway, "the payment didn't go through; nothing was charged")
	default:
		a.fail(w, r, err)
	}
}

// GET /v1/orders lists the customer's own orders, newest first.
func (a *api) listOrders(w http.ResponseWriter, r *http.Request) {
	orders, err := a.store.ListOrders(r.Context(), customerID(r), 50)
	if err != nil {
		a.fail(w, r, err)
		return
	}
	items := make([]orderJSON, len(orders))
	for i, o := range orders {
		items[i] = toOrderJSON(o)
	}
	writeJSON(w, http.StatusOK, map[string][]orderJSON{"items": items})
}
