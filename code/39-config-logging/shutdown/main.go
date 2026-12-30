// Graceful shutdown: on SIGTERM, fail readiness, stop accepting connections,
// let in-flight requests finish (with a deadline), then close resources.
// The demo sends SIGTERM to itself while a slow request is in progress.
package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

var (
	mu  sync.Mutex
	seq int
)

func event(format string, args ...any) {
	mu.Lock()
	defer mu.Unlock()
	seq++
	fmt.Printf("%d. %s\n", seq, fmt.Sprintf(format, args...))
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer stop()

	var ready atomic.Bool
	ready.Store(true)
	started := make(chan struct{})

	mux := http.NewServeMux()
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		if !ready.Load() {
			http.Error(w, "shutting down", http.StatusServiceUnavailable)
			return
		}
		fmt.Fprint(w, "ok")
	})
	mux.HandleFunc("GET /report", func(w http.ResponseWriter, r *http.Request) {
		event("slow request started")
		close(started)
		time.Sleep(400 * time.Millisecond) // work that must not be cut off
		fmt.Fprint(w, "report done")
	})

	ln, err := net.Listen("tcp", "127.0.0.1:0") // random free port (not printed)
	if err != nil {
		panic(err)
	}
	srv := &http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	serveErr := make(chan error, 1)
	go func() { serveErr <- srv.Serve(ln) }()
	base := "http://" + ln.Addr().String()

	// A client request that is in flight when the signal arrives.
	clientDone := make(chan string)
	go func() {
		resp, err := http.Get(base + "/report")
		if err != nil {
			clientDone <- "error: " + err.Error()
			return
		}
		defer resp.Body.Close()
		clientDone <- resp.Status
	}()

	<-started
	syscall.Kill(os.Getpid(), syscall.SIGTERM) // what Kubernetes does on a rollout

	<-ctx.Done()
	event("SIGTERM received")
	ready.Store(false)
	event("readiness now fails, so the load balancer stops sending traffic")
	// Real services often sleep a few seconds here so load balancers notice.

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	event("Shutdown: closing listeners, waiting for in-flight requests")
	if err := srv.Shutdown(shutdownCtx); err != nil {
		event("forced close after timeout: %v", err)
		srv.Close()
	}
	event("in-flight client got: %s", <-clientDone)
	event("Serve returned http.ErrServerClosed: %v", errors.Is(<-serveErr, http.ErrServerClosed))

	_, err = net.DialTimeout("tcp", ln.Addr().String(), time.Second)
	event("new connections refused: %v", err != nil)
	event("closing database pool, flushing logs and traces")
	event("exit 0")
}
