package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLinkValidatesLocallyBeforePreflight(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	if err := os.MkdirAll(filepath.Join(home, ".gistsync"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, ".gistsync", "config.toml"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", "")
	was := interactive
	interactive = false
	t.Cleanup(func() { interactive = was })

	err := runLink([]string{"vimrc"})
	if err == nil || !strings.Contains(err.Error(), "is not tracked on this device") {
		t.Fatalf("runLink without gh: got %v, want the local 'not tracked' error", err)
	}
}
