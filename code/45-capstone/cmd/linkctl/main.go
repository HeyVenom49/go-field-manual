// Command linkctl is a command-line client for the shortener API.
//
//	go run ./45-capstone/cmd/linkctl shorten https://go.dev
//	cat urls.txt | linkctl shorten - > short.txt
package main

import (
	"context"
	"os"
	"os/signal"

	"goguide/45-capstone/cli"
)

func main() {
	// Ctrl+C cancels the context, so an in-flight request stops cleanly.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	code := cli.Run(ctx, os.Args[1:], os.Getenv, os.Stdin, os.Stdout, os.Stderr)
	stop()
	os.Exit(code) // after stop: os.Exit skips deferred calls
}
