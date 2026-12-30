package cli

import (
	"bytes"
	"context"
	"log/slog"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"goguide/45-capstone/internal/httpapi"
	"goguide/45-capstone/internal/memstore"
	"goguide/45-capstone/link"
)

// server starts the real capstone API (in memory) for the CLI to talk to.
func server(t *testing.T) string {
	t.Helper()
	n := 0
	svc := link.NewService(memstore.New(),
		func() time.Time { return time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC) },
		func() string { n++; return []string{"Abc2345", "Def3456", "Ghi4567"}[n-1] })
	srv := httptest.NewServer(httpapi.New(svc, slog.New(slog.DiscardHandler),
		httpapi.Config{BaseURL: "https://sho.rt", APIKey: "secret"}))
	t.Cleanup(srv.Close)
	return srv.URL
}

type result struct {
	code           int
	stdout, stderr string
}

func runCLI(t *testing.T, env map[string]string, stdin string, args ...string) result {
	t.Helper()
	var out, errb bytes.Buffer
	code := Run(t.Context(), args, func(k string) string { return env[k] }, strings.NewReader(stdin), &out, &errb)
	return result{code, out.String(), errb.String()}
}

func TestShortenThenStats(t *testing.T) {
	env := map[string]string{"LINKCTL_SERVER": server(t)}
	r := runCLI(t, env, "", "shorten", "https://go.dev/doc")
	if r.code != 0 || r.stdout != "https://sho.rt/Abc2345\n" || r.stderr != "" {
		t.Fatalf("shorten: %+v", r)
	}
	r = runCLI(t, env, "", "stats", "Abc2345")
	if r.code != 0 || !strings.Contains(r.stdout, "https://go.dev/doc") || !strings.Contains(r.stdout, "hits:     0") {
		t.Fatalf("stats: %+v", r)
	}
}

func TestShortenWithAlias(t *testing.T) {
	env := map[string]string{"LINKCTL_SERVER": server(t)}
	r := runCLI(t, env, "", "shorten", "-alias", "launch", "https://example.com/launch")
	if r.code != 0 || r.stdout != "https://sho.rt/launch\n" {
		t.Fatalf("%+v", r)
	}
}

func TestShortenReadsURLsFromStdin(t *testing.T) {
	env := map[string]string{"LINKCTL_SERVER": server(t)}
	r := runCLI(t, env, "https://a.example\n\nhttps://b.example\n", "shorten", "-")
	want := "https://sho.rt/Abc2345\nhttps://sho.rt/Def3456\n"
	if r.code != 0 || r.stdout != want {
		t.Fatalf("got %+v, want stdout %q", r, want)
	}
}

func TestJSONOutputForScripts(t *testing.T) {
	env := map[string]string{"LINKCTL_SERVER": server(t)}
	r := runCLI(t, env, "", "shorten", "-json", "https://go.dev")
	if r.code != 0 || !strings.HasPrefix(r.stdout, `{"code":"Abc2345","short_url":"https://sho.rt/Abc2345"`) {
		t.Fatalf("%+v", r)
	}
}

func TestUsageErrorsExit2(t *testing.T) {
	env := map[string]string{"LINKCTL_SERVER": "http://unused"}
	for _, args := range [][]string{
		{},
		{"frobnicate"},
		{"shorten"},
		{"stats", "a", "b"},
		{"shorten", "-nope", "https://x"},
	} {
		r := runCLI(t, env, "", args...)
		if r.code != 2 || r.stdout != "" || r.stderr == "" {
			t.Errorf("%q: want exit 2, empty stdout, message on stderr; got %+v", args, r)
		}
	}
}

func TestHelpExits0(t *testing.T) {
	r := runCLI(t, nil, "", "-h")
	if r.code != 0 || !strings.Contains(r.stderr, "Usage: linkctl") {
		t.Fatalf("%+v", r)
	}
}

func TestServerErrorsExit1(t *testing.T) {
	env := map[string]string{"LINKCTL_SERVER": server(t)}
	r := runCLI(t, env, "", "stats", "Nope999")
	if r.code != 1 || r.stdout != "" || !strings.Contains(r.stderr, "no link with that code (HTTP 404)") {
		t.Fatalf("missing link: %+v", r)
	}
	r = runCLI(t, env, "", "shorten", "ftp://bad")
	if r.code != 1 || !strings.Contains(r.stderr, "url") {
		t.Fatalf("invalid url: %+v", r)
	}
}

func TestDeleteNeedsAPIKey(t *testing.T) {
	env := map[string]string{"LINKCTL_SERVER": server(t)}
	runCLI(t, env, "", "shorten", "https://go.dev")
	if r := runCLI(t, env, "", "delete", "Abc2345"); r.code != 1 || !strings.Contains(r.stderr, "401") {
		t.Fatalf("without key: %+v", r)
	}
	env["LINKCTL_API_KEY"] = "secret"
	if r := runCLI(t, env, "", "delete", "Abc2345"); r.code != 0 || r.stdout != "deleted Abc2345\n" {
		t.Fatalf("with key: %+v", r)
	}
}

func TestServerFlagOverridesEnv(t *testing.T) {
	env := map[string]string{"LINKCTL_SERVER": "http://127.0.0.1:1"} // nothing listens here
	r := runCLI(t, env, "", "-server", server(t), "shorten", "https://go.dev")
	if r.code != 0 {
		t.Fatalf("%+v", r)
	}
}

func TestUnreachableServer(t *testing.T) {
	env := map[string]string{"LINKCTL_SERVER": "http://127.0.0.1:1"}
	r := runCLI(t, env, "", "stats", "Abc2345")
	if r.code != 1 || !strings.Contains(r.stderr, "cannot reach") {
		t.Fatalf("%+v", r)
	}
}

func TestCancelledContextStops(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel() // as if the user pressed Ctrl+C
	var out, errb bytes.Buffer
	code := Run(ctx, []string{"-server", server(t), "stats", "Abc2345"}, func(string) string { return "" }, strings.NewReader(""), &out, &errb)
	if code != 1 || !strings.Contains(errb.String(), "canceled") {
		t.Fatalf("code %d, stderr %q", code, errb.String())
	}
}

func TestVersion(t *testing.T) {
	r := runCLI(t, nil, "", "version")
	if r.code != 0 || !strings.HasPrefix(r.stdout, "linkctl ") {
		t.Fatalf("%+v", r)
	}
}
