package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// `config validate` reads a config file from disk, so these cross the
// filesystem boundary and are integration tests.
func TestConfigValidateCommand_integration(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	run := func(t *testing.T, content string) (string, error) {
		t.Helper()
		path := filepath.Join(t.TempDir(), "config.toml")
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatalf("write config: %v", err)
		}
		var buf bytes.Buffer
		cmd := newRootCommand()
		cmd.Writer = &buf
		err := cmd.Run(context.Background(), []string{"peek", "--config", path, "config", "validate"})
		return buf.String(), err
	}

	t.Run("valid config exits zero", func(t *testing.T) {
		out, err := run(t, "theme = \"dracula\"\n")
		if err != nil {
			t.Fatalf("expected success, got err %v", err)
		}
		if !strings.HasPrefix(out, "ok:") {
			t.Errorf("output = %q, want an ok line", out)
		}
	})

	t.Run("problems exit non-zero and are listed", func(t *testing.T) {
		out, err := run(t, "theme = \"nope\"\n")
		if err == nil {
			t.Fatal("expected a non-nil error for a non-zero exit")
		}
		if !strings.Contains(out, "theme:") {
			t.Errorf("output = %q, want the theme problem listed", out)
		}
	})
}
