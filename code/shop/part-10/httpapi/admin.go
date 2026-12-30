package httpapi

import (
	"errors"
	"net/http"

	"github.com/you/dukaan/catalog"
	"github.com/you/dukaan/internal/sku"
	"github.com/you/dukaan/money"
)

type newProductJSON struct {
	SKU      string      `json:"sku"`
	Name     string      `json:"name"`
	Category string      `json:"category"`
	Price    money.Paise `json:"price"`
	Stock    int         `json:"stock"`
}

// POST /v1/admin/products adds a new product.
func (a *api) createProduct(w http.ResponseWriter, r *http.Request) {
	var in newProductJSON
	if !decodeJSON(w, r, &in) {
		return
	}
	code, err := sku.Normalize(in.SKU)
	if err != nil {
		writeProblem(w, http.StatusBadRequest, err.Error())
		return
	}
	p := catalog.Product{SKU: code, Name: in.Name, Category: in.Category, Price: in.Price, Stock: in.Stock}
	if msg := checkProduct(p); msg != "" {
		writeProblem(w, http.StatusBadRequest, msg)
		return
	}
	if _, err := a.store.GetProduct(r.Context(), code); err == nil {
		writeProblem(w, http.StatusConflict, "a product with that SKU already exists; PATCH it instead")
		return
	} else if !errors.Is(err, catalog.ErrNotFound) {
		a.fail(w, r, err)
		return
	}
	if err := a.store.UpsertProduct(r.Context(), p); err != nil {
		a.fail(w, r, err)
		return
	}
	w.Header().Set("Location", "/v1/products/"+code)
	writeJSON(w, http.StatusCreated, toProductJSON(p))
}

// patchProductJSON has pointer fields: nil means "not sent, leave it".
// A plain int can't tell "stock: 0" apart from "no stock field".
type patchProductJSON struct {
	Name     *string      `json:"name"`
	Category *string      `json:"category"`
	Price    *money.Paise `json:"price"`
	Stock    *int         `json:"stock"`
}

// PATCH /v1/admin/products/{sku} changes only the fields sent.
func (a *api) patchProduct(w http.ResponseWriter, r *http.Request) {
	code, err := sku.Normalize(r.PathValue("sku"))
	if err != nil {
		writeProblem(w, http.StatusBadRequest, err.Error())
		return
	}
	var in patchProductJSON
	if !decodeJSON(w, r, &in) {
		return
	}
	p, err := a.store.GetProduct(r.Context(), code)
	if errors.Is(err, catalog.ErrNotFound) {
		writeProblem(w, http.StatusNotFound, "no product with that SKU")
		return
	}
	if err != nil {
		a.fail(w, r, err)
		return
	}
	if in.Name != nil {
		p.Name = *in.Name
	}
	if in.Category != nil {
		p.Category = *in.Category
	}
	if in.Price != nil {
		p.Price = *in.Price
	}
	if in.Stock != nil {
		p.Stock = *in.Stock
	}
	if msg := checkProduct(p); msg != "" {
		writeProblem(w, http.StatusBadRequest, msg)
		return
	}
	if err := a.store.UpsertProduct(r.Context(), p); err != nil {
		a.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toProductJSON(p))
}

// checkProduct returns what's wrong with p, or "" if nothing is.
func checkProduct(p catalog.Product) string {
	switch {
	case p.Name == "":
		return "name is required"
	case p.Price < 0:
		return "price can't be negative"
	case p.Stock < 0:
		return "stock can't be negative"
	}
	return ""
}
