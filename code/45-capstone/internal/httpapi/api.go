// Package httpapi is the HTTP adapter: routes, JSON in and out, mapping
// domain errors to status codes, and the middleware stack.
package httpapi

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"goguide/45-capstone/link"
)

type Config struct {
	BaseURL   string // public prefix for short links, e.g. https://sho.rt
	APIKey    string // required for DELETE
	RateLimit int    // requests per client per minute on POST /api/links
}

type API struct {
	svc *link.Service
	log *slog.Logger
	cfg Config
}

// New returns the fully wrapped handler.
func New(svc *link.Service, logger *slog.Logger, cfg Config) http.Handler {
	a := &API{svc: svc, log: logger, cfg: cfg}
	limiter := newLimiter(cfg.RateLimit, time.Minute, time.Now)

	mux := http.NewServeMux()
	mux.Handle("POST /api/links", limiter.middleware(http.HandlerFunc(a.create)))
	mux.HandleFunc("GET /api/links/{code}", a.stats)
	mux.Handle("DELETE /api/links/{code}", a.requireAPIKey(http.HandlerFunc(a.delete)))
	mux.HandleFunc("GET /{code}", a.redirect)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("ok")) })
	mux.HandleFunc("GET /readyz", a.ready)

	// Outermost first: every request gets an ID, is logged, and can't crash the server.
	return chain(mux, requestID, a.logRequests, a.recoverPanics)
}

type createReq struct {
	URL   string `json:"url"`
	Alias string `json:"alias,omitempty"`
}

type linkResp struct {
	Code      string    `json:"code"`
	ShortURL  string    `json:"short_url"`
	URL       string    `json:"url"`
	Hits      int64     `json:"hits"`
	CreatedAt time.Time `json:"created_at"`
}

func (a *API) toResp(l link.Link) linkResp {
	return linkResp{Code: l.Code, ShortURL: a.cfg.BaseURL + "/" + l.Code, URL: l.URL, Hits: l.Hits, CreatedAt: l.CreatedAt}
}

func (a *API) create(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 4<<10)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	var req createReq
	if err := dec.Decode(&req); err != nil {
		writeProblem(w, http.StatusBadRequest, "malformed JSON body")
		return
	}
	l, err := a.svc.Create(r.Context(), req.URL, req.Alias)
	if err != nil {
		a.writeError(w, r, err)
		return
	}
	w.Header().Set("Location", "/api/links/"+l.Code)
	writeJSON(w, http.StatusCreated, a.toResp(l))
}

func (a *API) redirect(w http.ResponseWriter, r *http.Request) {
	target, err := a.svc.Resolve(r.Context(), r.PathValue("code"))
	if err != nil {
		a.writeError(w, r, err)
		return
	}
	http.Redirect(w, r, target, http.StatusFound) // 302: every visit reaches us and is counted
}

func (a *API) stats(w http.ResponseWriter, r *http.Request) {
	l, err := a.svc.Stats(r.Context(), r.PathValue("code"))
	if err != nil {
		a.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, a.toResp(l))
}

func (a *API) delete(w http.ResponseWriter, r *http.Request) {
	if err := a.svc.Delete(r.Context(), r.PathValue("code")); err != nil {
		a.writeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *API) ready(w http.ResponseWriter, r *http.Request) {
	if err := a.svc.Ready(r.Context()); err != nil {
		a.log.WarnContext(r.Context(), "not ready", "err", err)
		writeProblem(w, http.StatusServiceUnavailable, "store unavailable")
		return
	}
	w.Write([]byte("ready"))
}

// writeError maps domain errors to HTTP. Unknown errors are logged in full
// and hidden from the client.
func (a *API) writeError(w http.ResponseWriter, r *http.Request, err error) {
	var ve *link.ValidationError
	switch {
	case errors.As(err, &ve):
		writeProblem(w, http.StatusBadRequest, ve.Error())
	case errors.Is(err, link.ErrNotFound):
		writeProblem(w, http.StatusNotFound, "no link with that code")
	case errors.Is(err, link.ErrCodeTaken):
		writeProblem(w, http.StatusConflict, "that alias is already taken")
	default:
		a.log.ErrorContext(r.Context(), "request failed", "err", err, "request_id", RequestIDFrom(r.Context()))
		writeProblem(w, http.StatusInternalServerError, "internal error")
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

// writeProblem sends an RFC 9457 problem details body (Topic 35).
func writeProblem(w http.ResponseWriter, status int, detail string) {
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]any{
		"title":  http.StatusText(status),
		"status": status,
		"detail": detail,
	})
}
