package main

import "testing"

func TestVersion(t *testing.T) {
	if version != "0.1.0" {
		t.Errorf("version = %q, want %q", version, "0.1.0")
	}
	if got, want := banner(), "dukaan 0.1.0"; got != want {
		t.Errorf("banner() = %q, want %q", got, want)
	}
}
