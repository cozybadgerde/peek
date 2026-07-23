package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Validate reads a config file from disk, so it crosses the filesystem boundary
// and is an integration test.
func TestValidate_integration(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	known := []string{"ssh_config", "yaml"}

	t.Run("missing file uses defaults", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "nope.toml")
		rep, err := Validate(path, known)
		if err != nil {
			t.Fatalf("Validate: %v", err)
		}
		if !rep.UsedDefaults {
			t.Error("missing file should set UsedDefaults")
		}
		if !rep.OK() {
			t.Errorf("missing file should have no problems, got %v", rep.Problems)
		}
	})

	t.Run("valid config", func(t *testing.T) {
		rep := validateContent(t, known, `
theme = "adaptive"
theme_dark = "dracula"
theme_light = "catppuccin-latte"
connection_order = ["ssh"]

[[sources]]
type = "ssh_config"
path = "~/.ssh/config"

[connections.ssh]
command = "ssh {{.host}}"
when = "host"
`)
		if !rep.OK() {
			t.Errorf("expected no problems, got %v", rep.Problems)
		}
	})

	t.Run("collects every problem", func(t *testing.T) {
		rep := validateContent(t, known, `
theme = "nonsense"
priorty = 10
connection_order = ["ghost"]

[[sources]]
type = "mystery"
path = "/x"

[connections.broken]
command = "ssh {{.host"

[connections.blank]
command = ""
`)
		wantFields := []string{
			"theme",
			"priorty",
			"sources[0].type",
			"connections.broken.command",
			"connections.blank.command",
			"connection_order[0]",
		}
		for _, f := range wantFields {
			if !hasField(rep.Problems, f) {
				t.Errorf("missing problem for %q; got %v", f, rep.Problems)
			}
		}
	})

	t.Run("source without path is flagged", func(t *testing.T) {
		// A source with a known type but no path passes the type check yet would
		// silently contribute nothing at fetch time; the schema requires path.
		rep := validateContent(t, known, `
[[sources]]
type = "yaml"
`)
		if !hasField(rep.Problems, "sources[0].path") {
			t.Errorf("missing path should be flagged; got %v", rep.Problems)
		}
	})

	t.Run("invalid TOML", func(t *testing.T) {
		rep := validateContent(t, known, "this is = = not toml")
		if rep.OK() {
			t.Fatal("expected a parse problem")
		}
		if !strings.Contains(rep.Problems[0].Message, "invalid TOML") {
			t.Errorf("first problem = %q, want an invalid-TOML message", rep.Problems[0])
		}
	})
}

func validateContent(t *testing.T, known []string, content string) *Report {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.toml")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}
	rep, err := Validate(path, known)
	if err != nil {
		t.Fatalf("Validate: %v", err)
	}
	return rep
}

func hasField(ps []Problem, field string) bool {
	for _, p := range ps {
		if p.Field == field {
			return true
		}
	}
	return false
}
