package httpapi

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/you/dukaan/catalog"
	"github.com/you/dukaan/money"
)

// productJSON is what a product looks like on the wire. It's separate
// from catalog.Product so the API's shape can't change by accident when
// the Go struct does. Prices are whole paise: JSON numbers are floats in
// many clients, and paise never need a decimal point.
type productJSON struct {
	SKU          string      `json:"sku"`
	Name         string      `json:"name"`
	Category     string      `json:"category"`
	Price        money.Paise `json:"price"`
	PriceDisplay string      `json:"price_display"`
	Stock        int         `json:"stock"`
}

func toProductJSON(p catalog.Product) productJSON {
	return productJSON{SKU: p.SKU, Name: p.Name, Category: p.Category, Price: p.Price, PriceDisplay: p.Price.String(), Stock: p.Stock}
}

func (a *api) getProduct(w http.ResponseWriter, r *http.Request) {
	p, err := a.store.GetProduct(r.Context(), r.PathValue("sku"))
	if errors.Is(err, catalog.ErrNotFound) {
		writeProblem(w, http.StatusNotFound, "no product with that SKU")
		return
	}
	if err != nil {
		a.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toProductJSON(p))
}

// fail logs an unexpected error and sends a 500 that gives nothing away.
func (a *api) fail(w http.ResponseWriter, r *http.Request, err error) {
	a.log.ErrorContext(r.Context(), "request failed", "path", r.URL.Path, "err", err)
	writeProblem(w, http.StatusInternalServerError, "something went wrong on our side")
}

// listProducts serves one page: GET /v1/products?offset=20&limit=20.
func (a *api) listProducts(w http.ResponseWriter, r *http.Request) {
	offset, err1 := queryInt(r, "offset")
	limit, err2 := queryInt(r, "limit")
	if err := errors.Join(err1, err2); err != nil {
		writeProblem(w, http.StatusBadRequest, err.Error())
		return
	}
	p, err := a.store.ListProducts(r.Context(), offset, limit)
	if err != nil {
		a.fail(w, r, err)
		return
	}
	items := make([]productJSON, len(p.Items))
	for i, prod := range p.Items {
		items[i] = toProductJSON(prod)
	}
	writeJSON(w, http.StatusOK, productPageJSON{Items: items, Offset: p.Offset, Limit: p.Limit, Total: p.Total})
}

// productPageJSON is one page of products on the wire. page.Page has no
// json tags (it's not an API type), so the API gets its own.
type productPageJSON struct {
	Items  []productJSON `json:"items"`
	Offset int           `json:"offset"`
	Limit  int           `json:"limit"`
	Total  int           `json:"total"`
}

// queryInt reads a whole number from the query string; missing means 0.
func queryInt(r *http.Request, name string) (int, error) {
	v := r.URL.Query().Get(name)
	if v == "" {
		return 0, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return 0, errors.New(name + " must be a whole number")
	}
	return n, nil
}
