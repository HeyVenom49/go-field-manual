// A scripted session against the real handler stack, over real HTTP via
// httptest.Server. The clock and code generator are fixed so the output is
// the same on every run.
package main

import (
	"bytes"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"time"

	"goguide/45-capstone/internal/httpapi"
	"goguide/45-capstone/internal/memstore"
	"goguide/45-capstone/link"
)

func main() {
	codes := []string{"Kp7wQ2m", "Rt3vX9a"}
	svc := link.NewService(memstore.New(),
		func() time.Time { return time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC) },
		func() string { c := codes[0]; codes = codes[1:]; return c })
	h := httpapi.New(svc, slog.New(slog.DiscardHandler), httpapi.Config{
		BaseURL: "https://sho.rt", APIKey: "demo-key", RateLimit: 100,
	})
	srv := httptest.NewServer(h)
	defer srv.Close()

	client := &http.Client{
		Timeout: 5 * time.Second,
		// Show redirects instead of following them.
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	call := func(method, path, body string, hdr ...string) {
		req, _ := http.NewRequest(method, srv.URL+path, bytes.NewBufferString(body))
		if body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		for i := 0; i+1 < len(hdr); i += 2 {
			req.Header.Set(hdr[i], hdr[i+1])
		}
		resp, err := client.Do(req)
		if err != nil {
			fmt.Println("error:", err)
			return
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		fmt.Printf("%s %s", method, path)
		if body != "" {
			fmt.Printf(" %s", body)
		}
		fmt.Printf("\n  → %d", resp.StatusCode)
		if loc := resp.Header.Get("Location"); loc != "" {
			fmt.Printf("  Location: %s", loc)
		}
		if s := strings.TrimSpace(string(b)); s != "" && resp.StatusCode != http.StatusFound {
			fmt.Printf("\n    %s", s)
		}
		fmt.Println()
	}

	call("POST", "/api/links", `{"url":"https://go.dev/doc/effective_go"}`)
	call("POST", "/api/links", `{"url":"https://pkg.go.dev/net/http","alias":"nethttp"}`)
	call("POST", "/api/links", `{"url":"https://example.com","alias":"nethttp"}`)
	call("POST", "/api/links", `{"url":"javascript:alert(1)"}`)
	call("GET", "/Kp7wQ2m", "")
	call("GET", "/Kp7wQ2m", "")
	call("GET", "/api/links/Kp7wQ2m", "")
	call("DELETE", "/api/links/nethttp", "")
	call("DELETE", "/api/links/nethttp", "", "Authorization", "Bearer demo-key")
	call("GET", "/nethttp", "")
	call("GET", "/readyz", "")
}
