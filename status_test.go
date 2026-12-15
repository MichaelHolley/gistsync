package main

import (
	"testing"

	"github.com/MichaelHolley/gistsync/internal/state"
)

func TestClassify(t *testing.T) {
	rec := state.Record{LastSyncedHash: "h1", LastSyncedGistSHA: "g1"}

	tests := []struct {
		localHash, gistSHA string
		want               syncState
	}{
		{"h1", "g1", stateClean},
		{"h2", "g1", stateAhead},
		{"h1", "g2", stateBehind},
		{"h2", "g2", stateConflict},
	}
	for _, tt := range tests {
		if got := classify(rec, tt.localHash, tt.gistSHA); got != tt.want {
			t.Errorf("classify(%q, %q) = %q, want %q", tt.localHash, tt.gistSHA, got, tt.want)
		}
	}
}

func TestClassifyNeverSyncedIsConflict(t *testing.T) {
	rec := state.Record{GistID: "abc"}

	if got := classify(rec, "h", "g"); got != stateConflict {
		t.Errorf("classify with empty markers = %q, want %q", got, stateConflict)
	}
}
