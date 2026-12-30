// Command dukaan is the online shop backend you build through the guide.
package main

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/you/dukaan/cache"
	"github.com/you/dukaan/catalog"
	"github.com/you/dukaan/checkout"
	"github.com/you/dukaan/config"
	"github.com/you/dukaan/httpapi"
	"github.com/you/dukaan/internal/memlimit"
	"github.com/you/dukaan/internal/runtimeinfo"
	"github.com/you/dukaan/memstore"
	"github.com/you/dukaan/obs"
	"github.com/you/dukaan/payment"
	"github.com/you/dukaan/pgstore"
	"github.com/you/dukaan/receipt"
)

// The catalog file is built into the program (Topic 51 explains embed).
// It fills the memory store when there's no database.
//
//go:embed catalog.csv
var catalogCSV string

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "dukaan:", err)
		os.Exit(1)
	}
}

// run is main with errors: every failure returns, so deferred clean-up
// always runs. os.Exit would skip it.
func run() error {
	cfg, err := config.Load(os.Getenv)
	if err != nil {
		return err
	}
	log := slog.New(slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{
		Level:       cfg.LogLevel,
		ReplaceAttr: httpapi.RedactSecrets, // a safety net: secrets never reach the log
	}))
	if err := memlimit.Apply(cfg.MemoryLimit); err != nil {
		return err
	}
	log.Info(welcome(), "runtime", runtimeinfo.Describe())

	// ctx is cancelled on Ctrl+C or SIGTERM (what Docker and Kubernetes send).
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// No email provider yet: receipts go to the log. A real one would
	// implement receipt.Mailer the same way.
	app, err := build(ctx, cfg, log, receipt.LogMailer{Log: log})
	if err != nil {
		return err
	}
	defer app.close()

	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           app.handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	workerCtx, stopWorker := context.WithCancel(context.Background())
	defer stopWorker() // on every return path, even an early one
	workerDone := make(chan struct{})
	go func() {
		defer close(workerDone)
		app.worker.Run(workerCtx)
	}()
	serveErr := make(chan error, 1)
	go func() { serveErr <- srv.ListenAndServe() }()
	log.Info("listening", "addr", cfg.Addr)

	// Metrics get their own port, so /metrics is never on the public API.
	metricsMux := http.NewServeMux()
	metricsMux.Handle("GET /metrics", app.metrics.Handler())
	metricsSrv := &http.Server{Addr: cfg.MetricsAddr, Handler: metricsMux, ReadHeaderTimeout: 5 * time.Second}
	go func() {
		if err := metricsSrv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			log.Error("metrics server stopped", "err", err)
		}
	}()
	log.Info("metrics", "addr", cfg.MetricsAddr)

	select {
	case err := <-serveErr:
		stopWorker()
		<-workerDone
		return err // the port was taken, for example
	case <-ctx.Done():
	}

	// Shut down in the reverse order of starting: stop being "ready",
	// finish the requests in flight, stop the receipt worker, and only
	// then (app.close, deferred) close the cache and the database.
	log.Info("shutting down", "timeout", cfg.ShutdownTimeout)
	app.health.Drain()
	// Kubernetes needs a few seconds to stop sending traffic once /readyz
	// fails; requests still arriving in that time get served (Topic 52).
	time.Sleep(cfg.DrainDelay)
	sctx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(sctx); err != nil {
		return fmt.Errorf("shutdown: %w", err)
	}
	if err := <-serveErr; !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	metricsSrv.Shutdown(sctx) // after the API: the last requests still get counted
	stopWorker()
	<-workerDone
	log.Info("stopped cleanly")
	return nil
}

// shopStore is everything the shop needs from its store. Both memstore
// and pgstore have all of it.
type shopStore interface {
	httpapi.Store
	checkout.Keys
	receipt.Outbox
	OutboxPending(ctx context.Context) (int, error)
}

// app is the whole shop, built and ready to serve.
type app struct {
	handler http.Handler
	health  *httpapi.Health
	worker  *receipt.Worker
	metrics *obs.Metrics
	store   shopStore // the plain store (tests use it to make an admin)
	closers []func()
}

// close releases everything build opened, newest first.
func (a *app) close() {
	for i := len(a.closers) - 1; i >= 0; i-- {
		a.closers[i]()
	}
}

// build wires the shop together: store → cache → checkout → API, plus
// the outbox worker. The end-to-end test calls it too, so the test runs
// exactly what main runs.
func build(ctx context.Context, cfg config.Config, log *slog.Logger, mailer receipt.Mailer) (*app, error) {
	a := &app{}
	store, ping, closeStore, err := openStore(ctx, cfg, log)
	if err != nil {
		return nil, err
	}
	a.closers = append(a.closers, closeStore)
	a.store = store

	// The API reads products through the cache; checkout never does.
	var apiStore httpapi.Store = store
	if cfg.RedisURL != "" {
		r, err := cache.NewRedis(cfg.RedisURL, "dukaan:")
		if err != nil {
			a.close()
			return nil, fmt.Errorf("redis: %w", err)
		}
		a.closers = append(a.closers, func() { r.Close() })
		apiStore = withCache(store, r)
		log.Info("product cache on", "backend", "redis")
	}

	svc := &checkout.Service{
		Store: store,
		Keys:  store,
		// Retry wraps Breaker: an open breaker fails at once and isn't retried.
		// payment.Fake approves every charge: there's no real payment provider.
		Payments: &payment.Retry{Next: &payment.Breaker{Next: &payment.Fake{}}},
	}
	a.metrics = obs.New()
	a.metrics.WatchOutbox(store.OutboxPending)
	a.health = &httpapi.Health{Ping: ping}
	mux := http.NewServeMux()
	mux.Handle("GET /readyz", a.health)
	mux.Handle("/", httpapi.New(svc, apiStore, httpapi.WithLogger(log), httpapi.WithMetrics(a.metrics)))
	a.handler = mux
	a.worker = &receipt.Worker{Outbox: store, Orders: store, Mailer: mailer, Log: log}
	return a, nil
}

// openStore connects to Postgres when DUKAAN_DATABASE_URL is set, and
// otherwise fills a memory store from the built-in catalog.
func openStore(ctx context.Context, cfg config.Config, log *slog.Logger) (shopStore, func(context.Context) error, func(), error) {
	if cfg.DatabaseURL == "" {
		items, err := catalog.ParseCSV(strings.NewReader(catalogCSV))
		if err != nil {
			return nil, nil, nil, err
		}
		log.Warn("no DUKAAN_DATABASE_URL: using the memory store; everything is lost on restart")
		return memstore.New(items...), nil, func() {}, nil
	}
	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("database: %w", err)
	}
	if err := pgstore.Migrate(ctx, pool); err != nil {
		pool.Close()
		return nil, nil, nil, err
	}
	log.Info("connected to Postgres", "max_conns", pool.Config().MaxConns)
	return pgstore.New(pool), pool.Ping, pool.Close, nil
}
