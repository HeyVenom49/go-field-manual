// Package orders serves GET /orders/{id}. The store is an interface so tests
// can swap the real database for a small in-memory fake.
package orders

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
)

type Order struct {
	ID     string `json:"id"`
	Status string `json:"status"`
	Total  int    `json:"total"`
}

var ErrNotFound = errors.New("order not found")

// Store is the one method the handler needs. Defined here, by the consumer.
type Store interface {
	Order(ctx context.Context, id string) (Order, error)
}

func Handler(s Store) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /orders/{id}", func(w http.ResponseWriter, r *http.Request) {
		o, err := s.Order(r.Context(), r.PathValue("id"))
		switch {
		case errors.Is(err, ErrNotFound):
			http.Error(w, "order not found", http.StatusNotFound)
			return
		case err != nil:
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		enc.Encode(o)
	})
	return mux
}
