// A terminal session with linkctl, run against the real shortener API
// (in memory, on a local test server). Each "$" line is one invocation.
package main

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"net/http/httptest"
	"strings"
	"time"

	"goguide/45-capstone/cli"
	"goguide/45-capstone/internal/httpapi"
	"goguide/45-capstone/internal/memstore"
	"goguide/45-capstone/link"
)

func main() {
	codes := []string{"Abc2345", "Def3456", "Ghi4567"}
	svc := link.NewService(memstore.New(),
		func() time.Time { return time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC) },
		func() string { c := codes[0]; codes = codes[1:]; return c })
	srv := httptest.NewServer(httpapi.New(svc, slog.New(slog.DiscardHandler),
		httpapi.Config{BaseURL: "https://sho.rt", APIKey: "secret"}))
	defer srv.Close()

	env := map[string]string{"LINKCTL_SERVER": srv.URL}
	sh := func(stdin, line string) {
		fmt.Println("$", line)
		args := strings.Fields(line)[1:]
		if i := strings.Index(line, "| "); i >= 0 { // "printf ... | linkctl ..."
			args = strings.Fields(line[i+2:])[1:]
		}
		var out, errb bytes.Buffer
		code := cli.Run(context.Background(), args, func(k string) string { return env[k] },
			strings.NewReader(stdin), &out, &errb)
		fmt.Print(out.String(), errb.String())
		if code != 0 {
			fmt.Printf("[exit status %d]\n", code)
		}
	}

	sh("", "linkctl shorten https://go.dev/doc/effective_go")
	sh("", "linkctl shorten -alias launch https://example.com/launch-2027")
	sh("https://pkg.go.dev\nhttps://go.dev/blog\n", `printf 'https://pkg.go.dev\nhttps://go.dev/blog\n' | linkctl shorten -`)
	sh("", "linkctl stats launch")
	sh("", "linkctl stats -json Abc2345")
	sh("", "linkctl stats nope")
	sh("", "linkctl delete launch")
	env["LINKCTL_API_KEY"] = "secret"
	fmt.Println("$ export LINKCTL_API_KEY=…")
	sh("", "linkctl delete launch")
	sh("", "linkctl shorten")
	sh("", "linkctl frobnicate")
}
