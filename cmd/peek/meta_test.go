package main

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

// Routing `peek version` through the assembled command tree with an in-memory
// writer crosses no real boundary, so this is a unit test.
func TestVersionCommand(t *testing.T) {
	var buf bytes.Buffer
	cmd := newRootCommand()
	cmd.Writer = &buf

	if err := cmd.Run(context.Background(), []string{"peek", "version"}); err != nil {
		t.Fatalf("run version: %v", err)
	}

	if got, want := buf.String(), "peek dev\n"; got != want {
		t.Errorf("version output = %q, want %q", got, want)
	}
}

func TestAboutCommand(t *testing.T) {
	var buf bytes.Buffer
	cmd := newRootCommand()
	cmd.Writer = &buf

	if err := cmd.Run(context.Background(), []string{"peek", "about"}); err != nil {
		t.Fatalf("run about: %v", err)
	}

	out := buf.String()
	for _, want := range []string{
		"peek - Cozy peek at your server inventory.",
		"Homepage:  " + homepage,
		"Issues:    " + issues,
		"Contact:   " + contact,
		"License:   " + license,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("about output missing %q\n--- got ---\n%s", want, out)
		}
	}
}
