package main

import (
	"context"
	"errors"
	"fmt"
	"os"

	"charm.land/huh/v2"
	"charm.land/huh/v2/spinner"

	"github.com/MichaelHolley/gistsync/internal/config"
)

// interactive gates every prompt and spinner, so pipes, redirects and scripts
// keep the plain, flag-driven behaviour.
var interactive = isTerminal(os.Stdin) && isTerminal(os.Stdout)

// spin runs action itself and waits for it: huh abandons its action on Ctrl-C, and gh would finish the write unseen.
func spin(title string, action func(context.Context) error) error {
	if !interactive {
		return action(context.Background())
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() {
		done <- action(ctx)
		cancel()
	}()

	spinErr := spinner.New().
		Title(title).
		WithOutput(os.Stderr).
		Context(ctx).
		Run()
	interrupted := ctx.Err() == nil
	cancel()

	err := <-done
	if err != nil && interrupted && spinErr != nil {
		return spinErr
	}
	return err
}

// nameArg returns the single positional name, or lets the user pick a tracked
// file when none was given on a terminal.
func nameArg(cmd string, args []string) (string, error) {
	if len(args) == 1 {
		return args[0], nil
	}
	if len(args) != 0 || !interactive {
		return "", fmt.Errorf("%s: expected exactly one name", cmd)
	}

	cfg, err := config.Load()
	if err != nil {
		return "", fmt.Errorf("%s: %w", cmd, err)
	}
	if len(cfg.Files) == 0 {
		return "", fmt.Errorf("%s: no files tracked — add one with 'gistsync add <path>'", cmd)
	}

	options := make([]huh.Option[string], 0, len(cfg.Files))
	for _, f := range cfg.Files {
		options = append(options, huh.NewOption(f.Name+"  "+f.Path, f.Name))
	}
	choice, err := pick("Which file do you want to "+cmd+"?", options)
	if err != nil {
		return "", fmt.Errorf("%s: %w", cmd, err)
	}
	return choice, nil
}

func pick(title string, options []huh.Option[string]) (string, error) {
	var choice string
	err := huh.NewSelect[string]().
		Title(title).
		Options(options...).
		Value(&choice).
		Run()
	return choice, err
}

func askInput(title, placeholder string, validate func(string) error) (string, error) {
	var value string
	err := huh.NewInput().
		Title(title).
		Placeholder(placeholder).
		Validate(validate).
		Value(&value).
		Run()
	return value, err
}

// askPath prompts for a file path, applying check to the resolved path.
func askPath(title string, check func(string) error) (string, error) {
	raw, err := askInput(title, "~/path/to/file", func(s string) error {
		if s == "" {
			return errors.New("a path is required")
		}
		path, err := resolvePath(s)
		if err != nil {
			return err
		}
		return check(path)
	})
	if err != nil {
		return "", err
	}
	return resolvePath(raw)
}

// override offers to force a refused transfer on a terminal. It returns nil
// when the user confirms, and the refusal itself otherwise.
func override(refusal error, question string) error {
	if !interactive {
		return refusal
	}

	confirmed := false
	err := huh.NewConfirm().
		Title(question).
		Description(refusal.Error()).
		Affirmative("Overwrite").
		Negative("Cancel").
		Value(&confirmed).
		Run()
	if err != nil || !confirmed {
		return refusal
	}
	return nil
}
