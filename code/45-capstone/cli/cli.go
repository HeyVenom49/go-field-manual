// Package cli implements linkctl, a command-line client for the shortener.
//
// Everything the program touches comes in as a parameter: arguments,
// environment, stdin, stdout, stderr and a context. main just passes the
// real ones, and tests pass buffers, which is what makes a CLI testable.
package cli

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Version is stamped at build time with -ldflags "-X goguide/45-capstone/cli.Version=v1.4.0".
var Version = "dev"

// Exit codes: scripts check these, so they are part of the interface.
const (
	exitOK    = 0
	exitError = 1 // the command ran and failed
	exitUsage = 2 // the command line was wrong
)

const usage = `Usage: linkctl [-server URL] <command> [flags] [args]

Commands:
  shorten [-alias NAME] [-json] URL   shorten a URL ("-" reads URLs from stdin)
  stats   [-json] CODE                show a link's target and hit count
  delete  CODE                        delete a link (needs LINKCTL_API_KEY)
  version                             print the version

Environment:
  LINKCTL_SERVER    API address (default http://localhost:8080)
  LINKCTL_API_KEY   key for delete
`

// usageError marks mistakes in the command line itself (exit code 2).
type usageError struct{ msg string }

func (e usageError) Error() string { return e.msg }

type app struct {
	server, apiKey string
	stdin          io.Reader
	stdout         io.Writer
	http           *http.Client
}

// Run executes linkctl and returns the process exit code.
func Run(ctx context.Context, args []string, getenv func(string) string, stdin io.Reader, stdout, stderr io.Writer) int {
	global := flag.NewFlagSet("linkctl", flag.ContinueOnError)
	global.SetOutput(io.Discard) // we print our own usage and errors
	server := global.String("server", "", "API address")
	if err := global.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fmt.Fprint(stderr, usage)
			return exitOK
		}
		return fail(stderr, usageError{err.Error()})
	}

	a := &app{
		server: firstNonEmpty(*server, getenv("LINKCTL_SERVER"), "http://localhost:8080"),
		apiKey: getenv("LINKCTL_API_KEY"),
		stdin:  stdin, stdout: stdout,
		http: &http.Client{Timeout: 10 * time.Second},
	}
	rest := global.Args()
	if len(rest) == 0 {
		return fail(stderr, usageError{"missing command"})
	}
	var err error
	switch cmd, cmdArgs := rest[0], rest[1:]; cmd {
	case "shorten":
		err = a.shorten(ctx, cmdArgs)
	case "stats":
		err = a.stats(ctx, cmdArgs)
	case "delete":
		err = a.delete(ctx, cmdArgs)
	case "version":
		_, err = fmt.Fprintln(stdout, "linkctl", Version)
	default:
		err = usageError{fmt.Sprintf("unknown command %q", cmd)}
	}
	if err != nil {
		return fail(stderr, err)
	}
	return exitOK
}

func fail(stderr io.Writer, err error) int {
	fmt.Fprintln(stderr, "linkctl:", err)
	if errors.As(err, new(usageError)) {
		fmt.Fprintln(stderr, "Run 'linkctl -h' for usage.")
		return exitUsage
	}
	return exitError
}

// parse parses a subcommand's flags and checks its positional arg count.
func parse(fs *flag.FlagSet, args []string, want int, what string) ([]string, error) {
	fs.SetOutput(io.Discard)
	if err := fs.Parse(args); err != nil {
		return nil, usageError{fs.Name() + ": " + err.Error()}
	}
	if fs.NArg() != want {
		return nil, usageError{fmt.Sprintf("%s: want %s", fs.Name(), what)}
	}
	return fs.Args(), nil
}

type linkResp struct {
	Code     string `json:"code"`
	ShortURL string `json:"short_url"`
	URL      string `json:"url"`
	Hits     int64  `json:"hits"`
}

func (a *app) shorten(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("shorten", flag.ContinueOnError)
	alias := fs.String("alias", "", "custom short code")
	asJSON := fs.Bool("json", false, "print JSON")
	pos, err := parse(fs, args, 1, "one URL (or - for stdin)")
	if err != nil {
		return err
	}
	urls := pos
	if pos[0] == "-" { // read one URL per line, so linkctl works in pipes
		urls = nil
		sc := bufio.NewScanner(a.stdin)
		for sc.Scan() {
			if line := strings.TrimSpace(sc.Text()); line != "" {
				urls = append(urls, line)
			}
		}
		if err := sc.Err(); err != nil {
			return fmt.Errorf("reading stdin: %w", err)
		}
	}
	for _, u := range urls {
		body, _ := json.Marshal(map[string]string{"url": u, "alias": *alias})
		raw, err := a.call(ctx, http.MethodPost, "/api/links", body, http.StatusCreated)
		if err != nil {
			return fmt.Errorf("shorten %s: %w", u, err)
		}
		if err := a.print(raw, *asJSON, func(l linkResp) string { return l.ShortURL }); err != nil {
			return err
		}
	}
	return nil
}

func (a *app) stats(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("stats", flag.ContinueOnError)
	asJSON := fs.Bool("json", false, "print JSON")
	pos, err := parse(fs, args, 1, "one CODE")
	if err != nil {
		return err
	}
	raw, err := a.call(ctx, http.MethodGet, "/api/links/"+url.PathEscape(pos[0]), nil, http.StatusOK)
	if err != nil {
		return err
	}
	return a.print(raw, *asJSON, func(l linkResp) string {
		return fmt.Sprintf("code:     %s\ntarget:   %s\nhits:     %d", l.Code, l.URL, l.Hits)
	})
}

func (a *app) delete(ctx context.Context, args []string) error {
	pos, err := parse(flag.NewFlagSet("delete", flag.ContinueOnError), args, 1, "one CODE")
	if err != nil {
		return err
	}
	if _, err := a.call(ctx, http.MethodDelete, "/api/links/"+url.PathEscape(pos[0]), nil, http.StatusNoContent); err != nil {
		return err
	}
	_, err = fmt.Fprintln(a.stdout, "deleted", pos[0])
	return err
}

// print writes JSON for scripts, or a human-readable line.
func (a *app) print(raw []byte, asJSON bool, human func(linkResp) string) error {
	if asJSON {
		_, err := fmt.Fprintf(a.stdout, "%s\n", bytes.TrimSpace(raw))
		return err
	}
	var l linkResp
	if err := json.Unmarshal(raw, &l); err != nil {
		return fmt.Errorf("unexpected response: %w", err)
	}
	_, err := fmt.Fprintln(a.stdout, human(l))
	return err
}

// call sends a request and turns non-success responses into readable errors.
func (a *app) call(ctx context.Context, method, path string, body []byte, want int) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, method, strings.TrimRight(a.server, "/")+path, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if a.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+a.apiKey)
	}
	resp, err := a.http.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err() // "context canceled": the user pressed Ctrl+C
		}
		return nil, fmt.Errorf("cannot reach %s: %w", a.server, err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != want {
		var p struct {
			Detail string `json:"detail"`
		}
		if json.Unmarshal(raw, &p) == nil && p.Detail != "" {
			return nil, fmt.Errorf("%s (HTTP %d)", p.Detail, resp.StatusCode)
		}
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return raw, nil
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}
