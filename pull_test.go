package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWriteLocalCreatesMissingDirs(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a", "b", "file")

	if err := writeLocal(path, []byte("hi")); err != nil {
		t.Fatal(err)
	}

	got, err := os.ReadFile(path)
	if err != nil || string(got) != "hi" {
		t.Fatalf("content = %q, err = %v", got, err)
	}
}

func TestWriteLocalKeepsPermissions(t *testing.T) {
	path := filepath.Join(t.TempDir(), "secret")
	if err := os.WriteFile(path, []byte("old"), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := writeLocal(path, []byte("new")); err != nil {
		t.Fatal(err)
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Errorf("perm = %o, want 600", perm)
	}
}
