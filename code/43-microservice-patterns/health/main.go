// Liveness vs readiness. Liveness: "is the process stuck?" (restart it).
// Readiness: "can it serve traffic right now?" (stop routing to it).
package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"time"
)

type App struct {
	warmedUp atomic.Bool
	dbUp     atomic.Bool
}

func (a *App) pingDB(ctx context.Context) error {
	if !a.dbUp.Load() {
		return errors.New("db: connection refused")
	}
	return nil
}

func (a *App) routes() http.Handler {
	mux := http.NewServeMux()
	// Liveness: cheap, no dependencies. If this fails, the process is broken.
	mux.HandleFunc("GET /livez", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "ok")
	})
	// Readiness: can we do useful work? Checks critical dependencies, quickly.
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		if !a.warmedUp.Load() {
			http.Error(w, "warming up caches", http.StatusServiceUnavailable)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 500*time.Millisecond)
		defer cancel()
		if err := a.pingDB(ctx); err != nil {
			http.Error(w, err.Error(), http.StatusServiceUnavailable)
			return
		}
		fmt.Fprint(w, "ready")
	})
	return mux
}

func main() {
	app := &App{}
	app.dbUp.Store(true)
	h := app.routes()
	probe := func(stage string) {
		for _, path := range []string{"/livez", "/readyz"} {
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
			fmt.Printf("%-18s %-7s → %d %s", stage, path, rec.Code, rec.Body)
			if rec.Body.Len() > 0 && rec.Body.Bytes()[rec.Body.Len()-1] != '\n' {
				fmt.Println()
			}
		}
	}
	probe("starting up")
	app.warmedUp.Store(true)
	probe("warmed up")
	app.dbUp.Store(false)
	probe("database down")
}
