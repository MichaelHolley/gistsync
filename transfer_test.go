package main

import (
	"strings"
	"testing"

	"github.com/MichaelHolley/gistsync/internal/config"
	"github.com/MichaelHolley/gistsync/internal/state"
)

func TestRefuseCause(t *testing.T) {
	entry := config.File{Name: "vimrc", Path: "/home/u/.vimrc"}
	synced := state.Record{GistID: "abc", LastSyncedHash: "h", LastSyncedGistSHA: "g"}
	neverSynced := state.Record{GistID: "abc"}

	tests := []struct {
		name string
		rec  state.Record
		s    syncState
		want string
	}{
		{"conflict", synced, stateConflict, "both the local file and the gist changed"},
		{"never synced", neverSynced, stateConflict, "no common version"},
		{"behind", synced, stateBehind, "pushing would discard it"},
		{"ahead", synced, stateAhead, "pulling would discard it"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			msg := refuse("push", entry, tt.rec, tt.s).Error()
			for _, want := range []string{tt.want, entry.Path, "gistsync diff vimrc", "gistsync push --force vimrc", "gistsync pull --force vimrc"} {
				if !strings.Contains(msg, want) {
					t.Errorf("message missing %q:\n%s", want, msg)
				}
			}
		})
	}
}
