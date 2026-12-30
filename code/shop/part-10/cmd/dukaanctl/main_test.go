package main

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/you/dukaan/auth"
	"github.com/you/dukaan/memstore"
)

// ctl runs dukaanctl against a memory store, the way main would run it.
func ctl(t *testing.T, store *memstore.Store, args ...string) (code int, stdout, stderr string) {
	t.Helper()
	var out, errOut bytes.Buffer
	d := &deps{
		stdin: strings.NewReader(""), stdout: &out, stderr: &errOut,
		open: func(context.Context) (ctlStore, func(), error) { return store, func() {}, nil },
	}
	code = run(context.Background(), args, d)
	return code, out.String(), errOut.String()
}

func TestPromote(t *testing.T) {
	store := memstore.New()
	store.CreateUser(context.Background(), auth.User{ID: "usr_1", Email: "owner@example.com", PasswordHash: "x"})

	code, out, errOut := ctl(t, store, "users", "promote", " Owner@Example.com ")
	if code != 0 || out != "owner@example.com is now an admin\n" || errOut != "" {
		t.Fatalf("promote = %d, stdout %q, stderr %q", code, out, errOut)
	}
	if u, _ := store.UserByEmail(context.Background(), "owner@example.com"); !u.Admin {
		t.Error("the account isn't an admin")
	}

	code, out, errOut = ctl(t, store, "users", "promote", "nobody@example.com")
	if code != 1 || out != "" || !strings.Contains(errOut, "no account with that email") {
		t.Errorf("unknown email = %d, stdout %q, stderr %q; want 1 and an error on stderr", code, out, errOut)
	}
}

func TestUnknownCommandExit2(t *testing.T) {
	for _, args := range [][]string{
		{"frobnicate"},              // no such command
		{},                          // no command at all
		{"users", "promote"},        // missing the email
		{"users", "promote", "--x"}, // no such flag
	} {
		code, out, errOut := ctl(t, memstore.New(), args...)
		if code != 2 || out != "" || !strings.Contains(errOut, "Usage:") {
			t.Errorf("dukaanctl %q = %d, stdout %q, stderr %q; want 2, usage on stderr, nothing on stdout", args, code, out, errOut)
		}
	}
	// Asking for help isn't a mistake: usage goes to stdout, exit 0.
	if code, out, _ := ctl(t, memstore.New(), "--help"); code != 0 || !strings.Contains(out, "Usage:") {
		t.Errorf("--help = %d, stdout %q", code, out)
	}
}

func TestNeedsDatabaseURL(t *testing.T) {
	var errOut bytes.Buffer
	d := realDeps(func(string) string { return "" })
	d.stdout, d.stderr = &bytes.Buffer{}, &errOut
	if code := run(context.Background(), []string{"migrate"}, d); code != 1 || !strings.Contains(errOut.String(), "DUKAAN_DATABASE_URL") {
		t.Errorf("migrate without a database = %d, stderr %q", code, errOut.String())
	}
}
