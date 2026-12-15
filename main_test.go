package main

import (
	"slices"
	"testing"
)

func TestFlagsFirst(t *testing.T) {
	fs := newFlagSet("test")
	fs.String("name", "", "")
	fs.Bool("force", false, "")

	tests := []struct{ in, want []string }{
		{[]string{"file", "--name", "x"}, []string{"--name", "x", "file"}},
		{[]string{"file", "--name=x"}, []string{"--name=x", "file"}},
		{[]string{"vimrc", "--force"}, []string{"--force", "vimrc"}},
		{[]string{"--force", "vimrc"}, []string{"--force", "vimrc"}},
		{[]string{"-"}, []string{"-"}},
	}
	for _, tt := range tests {
		if got := flagsFirst(fs, tt.in); !slices.Equal(got, tt.want) {
			t.Errorf("flagsFirst(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}
