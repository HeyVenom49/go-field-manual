// Recovery middleware: one buggy handler must not take down the whole server,
// and the client should get a clean 500 instead of a dropped connection.
package main

import (
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime/debug"
)

func recoverer(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				if rec == http.ErrAbortHandler { // the documented "abort quietly" panic
					panic(rec)
				}
				stack := debug.Stack() // full goroutine trace for the logs
				logger.Error("panic in handler", "path", r.URL.Path, "panic", rec, "stack_captured", len(stack) > 0)
				http.Error(w, "internal server error", http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func main() {
	// a logger without timestamps so the output is reproducible
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		ReplaceAttr: func(_ []string, a slog.Attr) slog.Attr {
			if a.Key == slog.TimeKey {
				return slog.Attr{}
			}
			return a
		},
	}))

	mux := http.NewServeMux()
	mux.HandleFunc("GET /ok", func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, "fine") })
	mux.HandleFunc("GET /buggy", func(http.ResponseWriter, *http.Request) {
		var discounts map[string]int
		discounts["SAVE10"] = 10 // bug: nil map
	})
	h := recoverer(logger, mux)

	for _, path := range []string{"/buggy", "/ok"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		fmt.Printf("%s → %d %q\n", path, w.Code, w.Body.String())
	}
}
