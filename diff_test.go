package main

import (
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/MichaelHolley/gistsync/internal/config"
	"github.com/MichaelHolley/gistsync/internal/state"
)

func TestCompareContent(t *testing.T) {
	const sameText = "The text of every line is the same.\n"

	tests := []struct {
		name, local, gist, want string
	}{
		{"identical", "a\nb\n", "a\nb\n", ""},
		{"both empty", "", "", ""},
		{"changed line", "a\nb\nc\n", "a\nx\nc\n", "@@ -1,3 +1,3 @@\n a\n-b\n+x\n c\n"},
		{"empty local", "", "a\n", "@@ -0,0 +1,1 @@\n+a\nTrailing newline differs: only the gist ends with one.\n"},
		{"distant changes", "a\n1\n2\n3\n4\n5\n6\n7\nb\n", "x\n1\n2\n3\n4\n5\n6\n7\ny\n",
			"@@ -1,4 +1,4 @@\n-a\n+x\n 1\n 2\n 3\n@@ -6,4 +6,4 @@\n 5\n 6\n 7\n-b\n+y\n"},
		{"changes around repeated lines", "a\n1\n2\nb\n1\n2\nc\n", "x\n1\n2\ny\n1\n2\nz\n",
			"@@ -1,7 +1,7 @@\n-a\n+x\n 1\n 2\n-b\n+y\n 1\n 2\n-c\n+z\n"},
		{"crlf only", "a\r\nb\r\n", "a\nb\n",
			sameText + "Line endings differ: the local file has CRLF, the gist has LF.\n"},
		{"mixed on different lines", "a\r\nb\n", "a\nb\r\n",
			sameText + "Line endings differ: both sides have a mix of CRLF and LF, but on different lines.\n"},
		{"trailing newline only", "a\nb", "a\nb\n",
			sameText + "Trailing newline differs: only the gist ends with one.\n"},
		{"text and line endings", "a\r\nb\r\n", "a\nx\n",
			"@@ -1,2 +1,2 @@\n a\n-b\n+x\nLine endings differ: the local file has CRLF, the gist has LF.\n"},
		{"control characters", "a\x1b[2J\n", "\ufeffa\n", "@@ -1,1 +1,1 @@\n-a␛[2J\n+<BOM>a\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := compareContent(tt.local, tt.gist, false); got != tt.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, tt.want)
			}
		})
	}
}

// Every pair must join equal lines and ascend on both sides; otherwise the
// printed diff would hide or invent changes.
func TestMatchLinesPairsAreValid(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	randomLines := func() []textLine {
		lines := make([]textLine, rng.Intn(20))
		for i := range lines {
			lines[i].text = string(rune('a' + rng.Intn(12)))
		}
		return lines
	}

	for range 5000 {
		a, b := randomLines(), randomLines()
		last := linePair{-1, -1}
		for _, p := range matchLines(a, b) {
			if p.a <= last.a || p.b <= last.b || a[p.a].text != b[p.b].text {
				t.Fatalf("invalid pair %v after %v for\n%v\n%v", p, last, a, b)
			}
			last = p
		}
	}
}

func TestDiffErrorsBeforePreflight(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("PATH", "")
	was := interactive
	interactive = false
	t.Cleanup(func() { interactive = was })

	if err := os.MkdirAll(filepath.Join(home, ".gistsync"), 0o700); err != nil {
		t.Fatal(err)
	}
	missing := filepath.Join(home, "missing")
	cfg := config.Config{Files: []config.File{{Name: "unpushed", Path: missing}, {Name: "gone", Path: missing}}}
	if err := cfg.Save(); err != nil {
		t.Fatal(err)
	}
	st := state.State{Files: []state.Record{{Name: "gone", GistID: "abc"}}}
	if err := st.Save(); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		args []string
		want string
	}{
		{nil, "expected exactly one name"},
		{[]string{"other"}, "is not tracked"},
		{[]string{"unpushed"}, "has no gist yet"},
		{[]string{"gone"}, "does not exist"},
	}
	for _, tt := range tests {
		if err := runDiff(tt.args); err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("runDiff(%q) = %v, want error containing %q", tt.args, err, tt.want)
		}
	}
}
