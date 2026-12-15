package gh

import (
	"encoding/json"
	"testing"
)

func TestGistContentAndVersion(t *testing.T) {
	var g Gist
	err := json.Unmarshal([]byte(`{
		"id": "abc",
		"files": {
			"vimrc": {"content": "set nu\r\n"},
			"big": {"content": "", "truncated": true}
		},
		"history": [{"version": "v2"}, {"version": "v1"}]
	}`), &g)
	if err != nil {
		t.Fatal(err)
	}

	if got, err := g.Content("vimrc"); err != nil || string(got) != "set nu\r\n" {
		t.Errorf("Content = %q, %v", got, err)
	}
	if _, err := g.Content("missing"); err == nil {
		t.Error("expected error for missing file")
	}
	if _, err := g.Content("big"); err == nil {
		t.Error("expected error for truncated file")
	}
	if got := g.Version(); got != "v2" {
		t.Errorf("Version = %q, want newest history entry v2", got)
	}
	if got := (Gist{}).Version(); got != "" {
		t.Errorf("Version of empty history = %q", got)
	}
}

func TestGistBody(t *testing.T) {
	type body struct {
		Description *string                      `json:"description"`
		Public      *bool                        `json:"public"`
		Files       map[string]map[string]string `json:"files"`
	}
	decode := func(raw []byte, err error) body {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		var b body
		if err := json.Unmarshal(raw, &b); err != nil {
			t.Fatal(err)
		}
		return b
	}

	create := decode(gistBody("vimrc", []byte("x"), Description("vimrc")))
	if create.Description == nil || *create.Description != "gistsync:vimrc" {
		t.Errorf("create description = %v", create.Description)
	}
	if create.Public == nil || *create.Public {
		t.Error("created gist must be secret")
	}
	if create.Files["vimrc"]["content"] != "x" {
		t.Errorf("create files = %v", create.Files)
	}

	update := decode(gistBody("vimrc", []byte("y"), ""))
	if update.Description != nil || update.Public != nil {
		t.Error("update must not touch description or visibility")
	}
	if update.Files["vimrc"]["content"] != "y" {
		t.Errorf("update files = %v", update.Files)
	}
}
