package main

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

// An unknown subcommand must error out rather than fall through to the root
// Action and launch the TUI. Routing through the assembled command tree with an
// in-memory writer crosses no real boundary, so this is a unit test.
func TestUnknownSubcommandErrors(t *testing.T) {
	cmd := newRootCommand()
	cmd.Writer = &bytes.Buffer{}

	err := cmd.Run(context.Background(), []string{"peek", "lst"})
	if err == nil {
		t.Fatal("unknown subcommand returned nil error, want a failure")
	}
	if !strings.Contains(err.Error(), "lst") {
		t.Errorf("error %q does not name the unknown command", err)
	}
}
