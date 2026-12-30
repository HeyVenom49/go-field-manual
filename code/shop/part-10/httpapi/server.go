// Package httpapi is the shop's JSON web API.
package httpapi

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/you/dukaan/auth"
	"github.com/you/dukaan/catalog"
	"github.com/you/dukaan/checkout"
	"github.com/you/dukaan/obs"
	"github.com/you/dukaan/order"
)

// Store is everything the API needs from storage. It starts as just a
// checkout.Store; Topic 38 adds accounts, sessions and admin updates.
type Store interface {
	checkout.Store
	auth.Users
	UpsertProduct(ctx context.Context, p catalog.Product) error
	ListOrders(ctx context.Context, customerID string, limit int) ([]order.Order, error)
}

// api holds what every handler needs.
type api struct {
	svc   *checkout.Service
	store Store
	log   *slog.Logger

	loginLimit int           // tries per minute per IP; 0 means no limit
	logins     *loginLimiter // Topic 44; nil when loginLimit is 0
	metrics    *obs.Metrics  // Topic 47; nil means no metrics
}

// New returns the shop's whole API as one http.Handler. With no options
// it logs to slog.Default(), allows 5 login tries a minute per IP address
// and records no metrics; see options.go.
func New(svc *checkout.Service, store Store, opts ...Option) http.Handler {
	a := &api{svc: svc, store: store, log: slog.Default(), loginLimit: 5}
	for _, opt := range opts {
		opt(a)
	}
	if a.loginLimit > 0 {
		a.logins = newLoginLimiter(a.loginLimit)
	}
	log := a.log
	mux := http.NewServeMux()
	// Go 1.22+ patterns: a method, then a path with {wildcards}.
	mux.HandleFunc("GET /healthz", a.healthz)
	mux.HandleFunc("GET /v1/products/{sku}", a.getProduct)
	mux.HandleFunc("GET /v1/products", a.listProducts)
	mux.HandleFunc("POST /v1/orders", a.requireUser(a.createOrder))
	mux.HandleFunc("GET /v1/orders/{id}", a.requireUser(a.getOrder))
	mux.HandleFunc("POST /v1/signup", a.signup)
	mux.HandleFunc("POST /v1/login", a.login)
	mux.HandleFunc("POST /v1/logout", a.logout)
	mux.HandleFunc("GET /v1/orders", a.requireUser(a.listOrders))
	mux.HandleFunc("POST /v1/admin/products", a.requireAdmin(a.createProduct))
	mux.HandleFunc("PATCH /v1/admin/products/{sku}", a.requireAdmin(a.patchProduct))

	// Each line wraps h in one more layer. The last one added is the
	// outermost, so it runs first on every request.
	var h http.Handler = mux
	h = a.measure(h)                               // Topic 47: right around the mux, to see r.Pattern
	h = securityHeaders(h)                         // Topic 44
	h = http.NewCrossOriginProtection().Handler(h) // Topic 44: Go 1.25+, refuses cross-site POSTs (CSRF)
	h = a.limitLogins(h)                           // Topic 44
	// requestID is outermost, so the log and the recoverer both see the ID.
	h = requestID(accessLog(log, recoverer(log, h)))
	return h
}

func (a *api) healthz(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("ok\n"))
}

// writeJSON sends v as JSON with the given status code.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v) // the status is already sent, so an error here can't change it
}
