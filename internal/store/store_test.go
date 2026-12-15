package store

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWriteFileAtomic(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "file")
	if err := os.WriteFile(path, []byte("old content"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := WriteFileAtomic(path, []byte("new"), 0o600); err != nil {
		t.Fatal(err)
	}

	got, err := os.ReadFile(path)
	if err != nil || string(got) != "new" {
		t.Fatalf("content = %q, err = %v", got, err)
	}
	info, _ := os.Stat(path)
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Errorf("perm = %o, want 600", perm)
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 1 {
		t.Errorf("temp file left behind: %v", entries)
	}
}

func TestInitKeepsExistingFiles(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	dir, created, err := Init()
	if err != nil || !created {
		t.Fatalf("first Init: created = %v, err = %v", created, err)
	}
	if err := os.WriteFile(StatePath(dir), []byte("custom"), 0o644); err != nil {
		t.Fatal(err)
	}

	_, created, err = Init()
	if err != nil || created {
		t.Fatalf("second Init: created = %v, err = %v", created, err)
	}
	if got, _ := os.ReadFile(StatePath(dir)); string(got) != "custom" {
		t.Errorf("Init overwrote state.json: %q", got)
	}
}
