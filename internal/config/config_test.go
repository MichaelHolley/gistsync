package config

import (
	"errors"
	"slices"
	"testing"

	"github.com/MichaelHolley/gistsync/internal/store"
)

func TestLoadWithoutInit(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	if _, err := Load(); !errors.Is(err, ErrNotInitialised) {
		t.Fatalf("err = %v, want ErrNotInitialised", err)
	}
}

func TestSaveLoadRoundTrip(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	if _, _, err := store.Init(); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	cfg.Add(File{Name: "vimrc", Path: "/home/u/.vimrc"})
	cfg.Add(File{Name: "zshrc", Path: "/home/u/.zshrc"})
	cfg.Remove("vimrc")
	if err := cfg.Save(); err != nil {
		t.Fatal(err)
	}

	got, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	want := []File{{Name: "zshrc", Path: "/home/u/.zshrc"}}
	if !slices.Equal(got.Files, want) {
		t.Errorf("round trip = %+v, want %+v", got.Files, want)
	}
}
