package main

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

// With an explicit --config, `config path` resolves without touching the
// filesystem, so this is a unit test.
func TestConfigPathCommand(t *testing.T) {
	var buf bytes.Buffer
	cmd := newRootCommand()
	cmd.Writer = &buf

	args := []string{"peek", "--config", "/tmp/custom.toml", "config", "path"}
	if err := cmd.Run(context.Background(), args); err != nil {
		t.Fatalf("run config path: %v", err)
	}

	if got, want := strings.TrimSpace(buf.String()), "/tmp/custom.toml"; got != want {
		t.Errorf("config path = %q, want %q", got, want)
	}
}
