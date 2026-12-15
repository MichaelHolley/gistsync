package main

import (
	"slices"
	"testing"
)

func TestParseFlagsDoubleDash(t *testing.T) {
	tests := []struct {
		args       []string
		wantName   string
		wantPaths  []string
		wantForced bool
	}{
		{[]string{"--", "--odd"}, "", []string{"--odd"}, false},
		{[]string{"file", "--name", "x", "--", "-dash"}, "x", []string{"file", "-dash"}, false},
		{[]string{"--force", "--", "--name"}, "", []string{"--name"}, true},
	}
	for _, tt := range tests {
		fs := newFlagSet("test")
		name := fs.String("name", "", "")
		force := fs.Bool("force", false, "")

		if err := parseFlags(fs, tt.args, ""); err != nil {
			t.Fatalf("parseFlags(%q): %v", tt.args, err)
		}
		if *name != tt.wantName || *force != tt.wantForced || !slices.Equal(fs.Args(), tt.wantPaths) {
			t.Errorf("parseFlags(%q): name=%q force=%v args=%q, want name=%q force=%v args=%q",
				tt.args, *name, *force, fs.Args(), tt.wantName, tt.wantForced, tt.wantPaths)
		}
	}
}
