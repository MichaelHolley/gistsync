package main

import (
	"path/filepath"
	"testing"
)

func TestCheckContent(t *testing.T) {
	tests := []struct {
		name    string
		data    []byte
		wantErr bool
	}{
		{"empty", nil, false},
		{"text", []byte("set number\n"), false},
		{"utf8 and crlf", []byte("grüße\r\n"), false},
		{"nul byte", []byte("a\x00b"), true},
		{"invalid utf8", []byte{0xff, 0xfe}, true},
	}
	for _, tt := range tests {
		if err := checkContent("f", tt.data); (err != nil) != tt.wantErr {
			t.Errorf("%s: err = %v, wantErr %v", tt.name, err, tt.wantErr)
		}
	}
}

func TestDeriveName(t *testing.T) {
	tests := map[string]string{
		"/home/u/.vimrc":    "vimrc",
		"/home/u/notes.md":  "notes.md",
		"/home/u/..profile": "profile",
		"/home/u/...":       "",
	}
	for path, want := range tests {
		if got := deriveName(path); got != want {
			t.Errorf("deriveName(%q) = %q, want %q", path, got, want)
		}
	}
}

func TestResolvePath(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Chdir(home)

	tests := map[string]string{
		"~":           home,
		"~/.vimrc":    filepath.Join(home, ".vimrc"),
		"rel/file":    filepath.Join(home, "rel", "file"),
		"/abs/file":   "/abs/file",
		"~other/file": filepath.Join(home, "~other", "file"),
	}
	for in, want := range tests {
		got, err := resolvePath(in)
		if err != nil {
			t.Fatalf("resolvePath(%q): %v", in, err)
		}
		if got != want {
			t.Errorf("resolvePath(%q) = %q, want %q", in, got, want)
		}
	}
}
