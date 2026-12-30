// Consistent error responses with RFC 9457 "problem details", plus field-level
// validation errors and a proper 201 Created with a Location header.
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
)

type Problem struct {
	Type   string       `json:"type"`
	Title  string       `json:"title"`
	Status int          `json:"status"`
	Detail string       `json:"detail,omitempty"`
	Errors []FieldError `json:"errors,omitempty"` // an extension member
}

type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

func writeJSON(w http.ResponseWriter, status int, contentType string, v any) {
	w.Header().Set("Content-Type", contentType)
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

type newProduct struct {
	Name  string `json:"name"`
	Price int    `json:"price"` // paise
}

func (p newProduct) validate() []FieldError {
	var errs []FieldError
	if strings.TrimSpace(p.Name) == "" {
		errs = append(errs, FieldError{"name", "is required"})
	}
	if p.Price <= 0 {
		errs = append(errs, FieldError{"price", "must be greater than 0"})
	}
	return errs
}

func createProduct(w http.ResponseWriter, r *http.Request) {
	var p newProduct
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		writeJSON(w, 400, "application/problem+json", Problem{Type: "about:blank", Title: "Bad Request", Status: 400, Detail: "body is not valid JSON"})
		return
	}
	if errs := p.validate(); len(errs) > 0 {
		writeJSON(w, 422, "application/problem+json", Problem{
			Type: "https://api.example.com/problems/validation", Title: "Validation failed", Status: 422, Errors: errs,
		})
		return
	}
	w.Header().Set("Location", "/products/p_101")
	writeJSON(w, http.StatusCreated, "application/json", map[string]any{"id": "p_101", "name": p.Name, "price": p.Price})
}

func main() {
	for _, body := range []string{`{"name":"Kettle","price":149900}`, `{"name":" ","price":0}`} {
		rec := httptest.NewRecorder()
		createProduct(rec, httptest.NewRequest("POST", "/products", strings.NewReader(body)))
		fmt.Printf("POST %s\n→ %d %s", body, rec.Code, rec.Header().Get("Content-Type"))
		if loc := rec.Header().Get("Location"); loc != "" {
			fmt.Printf(", Location: %s", loc)
		}
		fmt.Printf("\n%s\n", rec.Body)
	}
}
