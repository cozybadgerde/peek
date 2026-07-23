package config

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Scaffold writes to a real filesystem path, so this crosses one boundary and
// is an integration test.
func TestScaffold_integration(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	path := filepath.Join(t.TempDir(), "sub", "config.toml")

	// First write creates parent dirs and a parseable, comment-preserving file.
	got, err := Scaffold(path, false)
	if err != nil {
		t.Fatalf("scaffold: %v", err)
	}
	if got != path {
		t.Errorf("returned path = %q, want %q", got, path)
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read scaffolded file: %v", err)
	}
	if !bytes.Contains(raw, []byte("# Peek configuration")) {
		t.Error("scaffold should preserve the template's comments")
	}
	if _, err := Load(path); err != nil {
		t.Errorf("scaffolded config should parse: %v", err)
	}

	// A second write without force refuses.
	if _, err := Scaffold(path, false); !errors.Is(err, ErrConfigExists) {
		t.Errorf("overwrite without force: err = %v, want ErrConfigExists", err)
	}

	// With force it overwrites cleanly.
	if _, err := Scaffold(path, true); err != nil {
		t.Errorf("force overwrite: %v", err)
	}
}

// Load reads a config file from disk, so its file-IO behavior (the not-exist
// fallback and a parse error) belongs in an integration test. Parsing and
// normalization of well-formed content are unit-tested via decode() in
// config_test.go.
func TestLoad_integration(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	t.Run("missing file falls back to defaults", func(t *testing.T) {
		// An explicit path that does not exist must not error: peek runs on the
		// built-in defaults (the zero-config ssh_config source).
		cfg, err := Load(filepath.Join(t.TempDir(), "absent.toml"))
		if err != nil {
			t.Fatalf("missing file should not error, got %v", err)
		}
		if len(cfg.Sources) != 1 || cfg.Sources[0].Type != "ssh_config" {
			t.Errorf("fallback sources = %+v, want the default ssh_config source", cfg.Sources)
		}
	})

	t.Run("invalid TOML errors", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "config.toml")
		if err := os.WriteFile(path, []byte("theme = \n"), 0o600); err != nil {
			t.Fatalf("write config: %v", err)
		}
		if _, err := Load(path); err == nil {
			t.Error("malformed TOML should error")
		}
	})

	t.Run("unset path variable errors", func(t *testing.T) {
		// A path referencing an undefined variable must fail loudly, not load a
		// source pointing at a wrong (empty-expanded) path.
		path := filepath.Join(t.TempDir(), "config.toml")
		body := "[[sources]]\ntype = \"yaml\"\npath = \"${PEEK_TEST_MISSING}/servers.yaml\"\n"
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatalf("write config: %v", err)
		}
		_, err := Load(path)
		if err == nil {
			t.Fatal("unset path variable should error")
		}
		if !strings.Contains(err.Error(), "PEEK_TEST_MISSING") {
			t.Errorf("error %q should name the unset variable", err)
		}
	})

	t.Run("unknown key errors and names the key", func(t *testing.T) {
		// A misspelled key would otherwise be dropped silently, loading a subtly
		// wrong config. Load must reject it and point at the offender.
		path := filepath.Join(t.TempDir(), "config.toml")
		body := "[[sources]]\ntype = \"ssh_config\"\npriorty = 5\n"
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatalf("write config: %v", err)
		}
		_, err := Load(path)
		if err == nil {
			t.Fatal("unknown key should error")
		}
		if !strings.Contains(err.Error(), "priorty") {
			t.Errorf("error %q does not name the unknown key", err)
		}
	})
}
