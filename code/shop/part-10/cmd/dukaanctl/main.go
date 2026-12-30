// Command dukaanctl is the shop owner's admin tool: it talks to the
// shop's database directly, so it never goes through the public API.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/you/dukaan/auth"
	"github.com/you/dukaan/catalog"
	"github.com/you/dukaan/page"
	"github.com/you/dukaan/pgstore"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	code := run(ctx, os.Args[1:], realDeps(os.Getenv))
	stop()
	os.Exit(code) // after stop: os.Exit skips deferred calls
}

// ctlStore is what the commands need from the shop's store.
type ctlStore interface {
	auth.Users
	SetAdmin(ctx context.Context, email string, admin bool) error
	UpsertProduct(ctx context.Context, p catalog.Product) error
	ListProducts(ctx context.Context, offset, limit int) (page.Page[catalog.Product], error) // Topic 51
}

// deps is everything the commands touch outside themselves. main passes
// the real ones; tests pass buffers and a memory store.
type deps struct {
	stdin          io.Reader
	stdout, stderr io.Writer
	// open connects to the store and returns a function that closes it.
	open func(ctx context.Context) (ctlStore, func(), error)
	// migrate brings the database's tables up to date.
	migrate func(ctx context.Context) error
}

func realDeps(getenv func(string) string) *deps {
	connect := func(ctx context.Context) (*pgxpool.Pool, error) {
		url := getenv("DUKAAN_DATABASE_URL")
		if url == "" {
			return nil, errors.New("DUKAAN_DATABASE_URL is not set")
		}
		return pgxpool.New(ctx, url)
	}
	return &deps{
		stdin: os.Stdin, stdout: os.Stdout, stderr: os.Stderr,
		open: func(ctx context.Context) (ctlStore, func(), error) {
			pool, err := connect(ctx)
			if err != nil {
				return nil, nil, err
			}
			return pgstore.New(pool), pool.Close, nil
		},
		migrate: func(ctx context.Context) error {
			pool, err := connect(ctx)
			if err != nil {
				return err
			}
			defer pool.Close()
			return pgstore.Migrate(ctx, pool)
		},
	}
}

// usageError is a mistake in how the command was typed: exit code 2,
// with the usage text, so the person can see what to type instead.
type usageError struct{ error }

// run is the whole program. It returns the exit code: 0 done, 1 the
// command failed, 2 the command line was wrong.
func run(ctx context.Context, args []string, d *deps) int {
	root := newRootCmd(d)
	root.SetArgs(args)
	cmd, err := root.ExecuteContextC(ctx)
	if err == nil {
		return 0
	}
	fmt.Fprintln(d.stderr, "dukaanctl:", err)
	if _, ok := errors.AsType[usageError](err); ok {
		fmt.Fprint(d.stderr, cmd.UsageString())
		return 2
	}
	return 1
}
