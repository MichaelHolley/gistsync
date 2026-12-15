package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"

	"github.com/MichaelHolley/gistsync/internal/config"
	"github.com/MichaelHolley/gistsync/internal/gh"
	"github.com/MichaelHolley/gistsync/internal/state"
)

func runPush(args []string) error {
	fs := newFlagSet("push")
	force := fs.Bool("force", false, "overwrite the gist with local content")
	if err := parseFlags(fs, args, "Usage: gistsync push <name> [--force]"); err != nil {
		return err
	}
	name, err := nameArg("push", fs.Args())
	if err != nil {
		return err
	}

	entry, err := trackedFile("push", name)
	if err != nil {
		return err
	}

	content, err := os.ReadFile(entry.Path)
	if err != nil {
		return fmt.Errorf("push: %w", err)
	}
	if err := checkContent(entry.Path, content); err != nil {
		return fmt.Errorf("push: %w", err)
	}

	if err := gh.Preflight(context.Background()); err != nil {
		return fmt.Errorf("push: %w", err)
	}

	st, err := state.Load()
	if err != nil {
		return fmt.Errorf("push: %w", err)
	}
	record, _ := st.Find(name)

	gist, err := pushContent(entry, record, content, *force)
	if err != nil {
		return fmt.Errorf("push: %w", err)
	}
	if gist.ID == "" {
		fmt.Printf("%s is already up to date with %s\n", entry.Path, gistURL(record.GistID))
		return nil
	}

	st.Put(state.Record{
		Name:              name,
		GistID:            gist.ID,
		LastSyncedHash:    hashContent(content),
		LastSyncedGistSHA: gist.Version(),
	})
	if err := st.Save(); err != nil {
		return fmt.Errorf("push: %w", err)
	}

	fmt.Printf("Pushed %s → %s\n", entry.Path, gistURL(gist.ID))
	return nil
}

// pushContent returns a zero Gist when the gist already matches local content
// and there is nothing to upload. Each gh call gets its own spinner so the
// override prompt never runs while one is on screen.
func pushContent(entry config.File, record state.Record, content []byte, force bool) (gist gh.Gist, err error) {
	if record.GistID == "" {
		var existing string
		err = spin("Checking for an existing gist…", func(ctx context.Context) (err error) {
			existing, err = gh.FindGistID(ctx, entry.Name)
			return err
		})
		if err != nil {
			return gh.Gist{}, err
		}
		if existing != "" {
			return gh.Gist{}, fmt.Errorf("a gist for %q already exists (%s) — run 'gistsync link %s' to adopt it", entry.Name, gistURL(existing), entry.Name)
		}
		err = spin("Creating gist…", func(ctx context.Context) (err error) {
			gist, err = gh.CreateGist(ctx, entry.Name, content)
			return err
		})
		return gist, err
	}

	err = spin("Fetching gist…", func(ctx context.Context) (err error) {
		gist, err = gh.GetGist(ctx, record.GistID)
		return err
	})
	if err != nil {
		return gh.Gist{}, err
	}

	if !force {
		switch s := classify(record, hashContent(content), gist.Version()); s {
		case stateClean:
			return gh.Gist{}, nil
		case stateBehind, stateConflict:
			if err := override(refuse("push", entry, record, s), "Overwrite the gist with your local file?"); err != nil {
				return gh.Gist{}, err
			}
		}
	}

	err = spin("Uploading…", func(ctx context.Context) (err error) {
		gist, err = gh.UpdateGist(ctx, record.GistID, entry.Name, content)
		return err
	})
	return gist, err
}

func hashContent(content []byte) string {
	sum := sha256.Sum256(content)
	return hex.EncodeToString(sum[:])
}
