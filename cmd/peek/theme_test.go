package main

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

// With --config pointing at a nonexistent file, config resolves to defaults, so
// the active theme is deterministic and no real config is read.
func TestThemeListMarksActive(t *testing.T) {
	var buf bytes.Buffer
	cmd := newRootCommand()
	cmd.Writer = &buf

	args := []string{"peek", "--config", "/no/such/config.toml", "theme", "list"}
	if err := cmd.Run(context.Background(), args); err != nil {
		t.Fatalf("run theme list: %v", err)
	}

	out := buf.String()
	for _, name := range []string{"catppuccin-mocha", "dracula", "catppuccin-latte"} {
		if !strings.Contains(out, name) {
			t.Errorf("theme list missing %q\n%s", name, out)
		}
	}
	if !strings.Contains(out, "* catppuccin-mocha") {
		t.Errorf("default theme should be marked active\n%s", out)
	}
}

func TestThemeShowByName(t *testing.T) {
	var buf bytes.Buffer
	cmd := newRootCommand()
	cmd.Writer = &buf

	if err := cmd.Run(context.Background(), []string{"peek", "theme", "show", "dracula"}); err != nil {
		t.Fatalf("run theme show: %v", err)
	}

	out := buf.String()
	for _, want := range []string{"dracula", "title", "#bd93f9", "connect_command"} {
		if !strings.Contains(out, want) {
			t.Errorf("theme show missing %q\n%s", want, out)
		}
	}
}

func TestThemeShowUnknownErrors(t *testing.T) {
	cmd := newRootCommand()
	cmd.Writer = &bytes.Buffer{}

	err := cmd.Run(context.Background(), []string{"peek", "theme", "show", "bogus"})
	if err == nil {
		t.Fatal("expected error for unknown theme")
	}
}
