package state

import (
	"slices"
	"testing"

	"github.com/MichaelHolley/gistsync/internal/store"
)

func TestPutFindRemove(t *testing.T) {
	var s State
	s.Put(Record{Name: "a", GistID: "1"})
	s.Put(Record{Name: "b", GistID: "2"})
	s.Put(Record{Name: "a", GistID: "3"})

	if got, _ := s.Find("a"); got.GistID != "3" {
		t.Errorf("Put did not replace existing record: %+v", got)
	}
	if len(s.Files) != 2 {
		t.Errorf("len = %d, want 2", len(s.Files))
	}

	if !s.Remove("a") || s.Remove("a") {
		t.Error("Remove should succeed once, then report false")
	}
	if _, ok := s.Find("a"); ok {
		t.Error("removed record still found")
	}
}

func TestLoadMissingIsEmpty(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	s, err := Load()
	if err != nil || len(s.Files) != 0 {
		t.Fatalf("Load() = %+v, %v", s, err)
	}
}

func TestSaveLoadRoundTrip(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	if _, _, err := store.Init(); err != nil {
		t.Fatal(err)
	}

	want := State{Files: []Record{{Name: "vimrc", GistID: "abc", LastSyncedHash: "h", LastSyncedGistSHA: "g"}}}
	if err := want.Save(); err != nil {
		t.Fatal(err)
	}

	got, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(got.Files, want.Files) {
		t.Errorf("round trip = %+v, want %+v", got.Files, want.Files)
	}
}
