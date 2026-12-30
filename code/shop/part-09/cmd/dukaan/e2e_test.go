package main

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/prometheus/client_golang/prometheus/testutil"

	"github.com/you/dukaan/auth"
	"github.com/you/dukaan/config"
	"github.com/you/dukaan/receipt/fakemail"
)

// TestEndToEnd runs the shop exactly as main builds it (memory store),
// over real HTTPS, and walks through a customer's first order.
func TestEndToEnd(t *testing.T) {
	ctx := context.Background()
	defer func(c int) { auth.Cost = c }(auth.Cost)
	auth.Cost = 4 // fast hashing for the test; main keeps 12
	cfg, err := config.Load(func(string) string { return "" })
	if err != nil {
		t.Fatal(err)
	}
	mail := &fakemail.Mailer{}
	app, err := build(ctx, cfg, slog.New(slog.DiscardHandler), mail)
	if err != nil {
		t.Fatal(err)
	}
	defer app.close()
	srv := httptest.NewTLSServer(app.handler) // HTTPS, so Secure cookies work as in production
	defer srv.Close()

	client := func() *http.Client { // a browser with its own cookies
		c := srv.Client()
		c.Jar, _ = cookiejar.New(nil)
		return c
	}
	call := func(c *http.Client, method, path, body string, hdr ...string) (int, string) {
		t.Helper()
		req, _ := http.NewRequest(method, srv.URL+path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		for i := 0; i+1 < len(hdr); i += 2 {
			req.Header.Set(hdr[i], hdr[i+1])
		}
		res, err := c.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		b, _ := io.ReadAll(res.Body)
		return res.StatusCode, string(b)
	}
	step := func(name string, got, want int, body string) {
		t.Helper()
		if got != want {
			t.Fatalf("%s: %d, want %d: %s", name, got, want, body)
		}
		t.Logf("%-28s %d", name, got)
	}

	admin, shopper := client(), client()

	// The first admin is made directly in the store (Part 9's dukaanctl does this for real).
	h, _ := auth.HashPassword("owner password 1")
	app.store.CreateUser(ctx, auth.User{ID: "usr_owner", Email: "owner@example.com", PasswordHash: h, Admin: true})
	code, body := call(admin, "POST", "/v1/login", `{"email":"owner@example.com","password":"owner password 1"}`)
	step("admin logs in", code, 204, body)
	code, body = call(admin, "POST", "/v1/admin/products", `{"sku":"DAL-06","name":"Toor dal 1kg","category":"Groceries","price":16500,"stock":20}`)
	step("admin adds a product", code, 201, body)

	code, body = call(shopper, "POST", "/v1/signup", `{"email":"asha@example.com","password":"asha password 1"}`)
	step("customer signs up", code, 201, body)
	code, body = call(shopper, "POST", "/v1/login", `{"email":"asha@example.com","password":"asha password 1"}`)
	step("customer logs in", code, 204, body)
	code, body = call(shopper, "GET", "/v1/products/DAL-06", "")
	step("customer sees the product", code, 200, body)
	code, body = call(shopper, "POST", "/v1/orders", `{"lines":[{"sku":"DAL-06","qty":2}]}`, "Idempotency-Key", "first-order")
	step("customer orders", code, 201, body)
	if !strings.Contains(body, `"total_display":"₹330.00"`) {
		t.Errorf("order = %s, want a total of ₹330.00", body)
	}

	if n, err := app.worker.Once(ctx); n != 1 || err != nil {
		t.Fatalf("outbox worker sent %d, err %v", n, err)
	}
	if sent := mail.Sent(); len(sent) != 1 || sent[0].To != "asha@example.com" || !strings.Contains(sent[0].Body, "DAL-06") {
		t.Fatalf("emails = %+v", sent)
	}
	t.Logf("%-28s %s", "receipt emailed to", mail.Sent()[0].To)

	code, body = call(shopper, "GET", "/v1/orders", "")
	step("customer lists orders", code, 200, body)
	if strings.Count(body, `"status":"paid"`) != 1 {
		t.Errorf("orders = %s, want one paid order", body)
	}
	code, body = call(shopper, "GET", "/readyz", "")
	step("shop is ready", code, 200, body)

	// Topic 47: the metrics saw it all.
	if got := testutil.ToFloat64(app.metrics.Orders.WithLabelValues("paid")); got != 1 {
		t.Errorf("orders{paid} = %v, want 1", got)
	}
	if got := testutil.ToFloat64(app.metrics.Requests.WithLabelValues("/v1/login", "POST", "204")); got != 2 {
		t.Errorf("successful logins counted = %v, want 2", got)
	}
}
