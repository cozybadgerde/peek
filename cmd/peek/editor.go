package main

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"strings"
)

// errNoEditor is returned when neither $VISUAL nor $EDITOR is set. peek does not
// guess vi/nano: it asks the user to choose rather than launching a surprise.
var errNoEditor = errors.New("no editor set: export $EDITOR or $VISUAL")

// resolveEditor returns the editor command, preferring $VISUAL over $EDITOR.
// getenv is injected so the precedence is testable without touching the
// process environment.
func resolveEditor(getenv func(string) string) (string, error) {
	for _, key := range []string{"VISUAL", "EDITOR"} {
		if v := strings.TrimSpace(getenv(key)); v != "" {
			return v, nil
		}
	}
	return "", errNoEditor
}

// editorCommand splits a resolved editor value into the program and its
// arguments, appending the file to edit. The editor value may carry its own
// arguments (e.g. "code --wait"), so it is split on whitespace. The caller
// guarantees a non-empty editor (resolveEditor rejects blank values), so
// fields[0] is always present.
func editorCommand(editor, path string) (string, []string) {
	fields := strings.Fields(editor)
	args := append([]string{}, fields[1:]...)
	args = append(args, path)
	return fields[0], args
}

// editFile opens path in the user's editor, inheriting the terminal.
func editFile(ctx context.Context, path string) error {
	editor, err := resolveEditor(os.Getenv)
	if err != nil {
		return err
	}
	name, args := editorCommand(editor, path)

	// #nosec G204 -- launches the user's configured $VISUAL / $EDITOR.
	c := exec.CommandContext(ctx, name, args...)
	c.Stdin, c.Stdout, c.Stderr = os.Stdin, os.Stdout, os.Stderr
	return c.Run()
}
