package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"goguide/45-capstone/internal/memstore"
	"goguide/45-capstone/link"
)

func newTestAPI(t *testing.T, cfg Config) http.Handler {
	t.Helper()
	if cfg.BaseURL == "" {
		cfg.BaseURL = "https://sho.rt"
	}
	codes := []string{"Abc2345", "Xyz6789"}
	svc := link.NewService(memstore.New(),
		func() time.Time { return time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC) },
		func() string { c := codes[0]; codes = codes[1:]; return c })
	return New(svc, slog.New(slog.DiscardHandler), cfg)
}

func do(h http.Handler, method, path, body string, hdr ...string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	for i := 0; i+1 < len(hdr); i += 2 {
		req.Header.Set(hdr[i], hdr[i+1])
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestCreateRedirectStats(t *testing.T) {
	h := newTestAPI(t, Config{})
	rec := do(h, "POST", "/api/links", `{"url":"https://go.dev/doc"}`)
	if rec.Code != http.StatusCreated || rec.Header().Get("Location") != "/api/links/Abc2345" {
		t.Fatalf("create: %d %s", rec.Code, rec.Body)
	}
	var got linkResp
	json.Unmarshal(rec.Body.Bytes(), &got)
	if got.ShortURL != "https://sho.rt/Abc2345" {
		t.Fatalf("short_url = %q", got.ShortURL)
	}
	for range 2 {
		rec = do(h, "GET", "/Abc2345", "")
		if rec.Code != http.StatusFound || rec.Header().Get("Location") != "https://go.dev/doc" {
			t.Fatalf("redirect: %d %q", rec.Code, rec.Header().Get("Location"))
		}
	}
	rec = do(h, "GET", "/api/links/Abc2345", "")
	json.Unmarshal(rec.Body.Bytes(), &got)
	if got.Hits != 2 {
		t.Fatalf("hits = %d, want 2", got.Hits)
	}
}

func TestErrorMapping(t *testing.T) {
	h := newTestAPI(t, Config{})
	do(h, "POST", "/api/links", `{"url":"https://go.dev","alias":"go"}`) // too short: 400
	do(h, "POST", "/api/links", `{"url":"https://go.dev","alias":"golang"}`)
	tests := []struct {
		name, method, path, body string
		want                     int
	}{
		{"malformed json", "POST", "/api/links", `{"url":`, 400},
		{"unknown field", "POST", "/api/links", `{"url":"https://go.dev","admin":true}`, 400},
		{"invalid url", "POST", "/api/links", `{"url":"not a url"}`, 400},
		{"alias taken", "POST", "/api/links", `{"url":"https://go.dev","alias":"golang"}`, 409},
		{"unknown code", "GET", "/nope123", "", 404},
		{"unknown stats", "GET", "/api/links/nope123", "", 404},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := do(h, tt.method, tt.path, tt.body)
			if rec.Code != tt.want {
				t.Fatalf("got %d, want %d: %s", rec.Code, tt.want, rec.Body)
			}
			if ct := rec.Header().Get("Content-Type"); ct != "application/problem+json" {
				t.Fatalf("Content-Type = %q", ct)
			}
		})
	}
}

func TestDeleteRequiresAPIKey(t *testing.T) {
	h := newTestAPI(t, Config{APIKey: "s3cret"})
	do(h, "POST", "/api/links", `{"url":"https://go.dev","alias":"golang"}`)
	if rec := do(h, "DELETE", "/api/links/golang", ""); rec.Code != 401 {
		t.Fatalf("no key: %d", rec.Code)
	}
	if rec := do(h, "DELETE", "/api/links/golang", "", "Authorization", "Bearer wrong"); rec.Code != 401 {
		t.Fatalf("wrong key: %d", rec.Code)
	}
	if rec := do(h, "DELETE", "/api/links/golang", "", "Authorization", "Bearer s3cret"); rec.Code != 204 {
		t.Fatalf("right key: %d", rec.Code)
	}
	if rec := do(h, "GET", "/golang", ""); rec.Code != 404 {
		t.Fatalf("after delete: %d", rec.Code)
	}
}

func TestRateLimit(t *testing.T) {
	h := newTestAPI(t, Config{RateLimit: 2})
	var codes []int
	for range 3 {
		codes = append(codes, do(h, "POST", "/api/links", `{"url":"https://go.dev"}`).Code)
	}
	if codes[0] != 201 || codes[1] != 201 || codes[2] != 429 {
		t.Fatalf("codes = %v, want [201 201 429]", codes)
	}
}

func TestRequestIDAndRecovery(t *testing.T) {
	api := &API{log: slog.New(slog.DiscardHandler)}
	boom := http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic("nil map write") })
	h := chain(boom, requestID, api.recoverPanics)
	rec := do(h, "GET", "/", "", "X-Request-ID", "req-42")
	if rec.Code != 500 || rec.Header().Get("X-Request-ID") != "req-42" {
		t.Fatalf("got %d, id %q", rec.Code, rec.Header().Get("X-Request-ID"))
	}
	body, _ := io.ReadAll(rec.Body)
	if strings.Contains(string(body), "nil map") {
		t.Fatal("panic details leaked to the client")
	}
}

type downStore struct{ link.Store }

func (downStore) Ping(context.Context) error { return errors.New("connection refused") }

func TestReadiness(t *testing.T) {
	h := New(link.NewService(downStore{}, nil, nil), slog.New(slog.DiscardHandler), Config{})
	if rec := do(h, "GET", "/readyz", ""); rec.Code != 503 {
		t.Fatalf("readyz with store down: %d", rec.Code)
	}
	if rec := do(h, "GET", "/healthz", ""); rec.Code != 200 {
		t.Fatalf("healthz: %d", rec.Code)
	}
}
