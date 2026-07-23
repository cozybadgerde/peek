package config

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestBuiltinsParse ensures every embedded builtin parses, so mustParseBuiltin
// can never panic in a shipped binary.
func TestBuiltinsParse(t *testing.T) {
	entries, err := fs.ReadDir(builtinFS, "builtin")
	if err != nil {
		t.Fatalf("read builtin dir: %v", err)
	}
	if len(entries) == 0 {
		t.Fatal("no builtin configs embedded")
	}
	for _, e := range entries {
		name := strings.TrimSuffix(e.Name(), ".toml")
		t.Run(name, func(t *testing.T) {
			if cfg := mustParseBuiltin(name); cfg == nil {
				t.Fatal("nil config")
			}
		})
	}
}

// TestDefaultFromBuiltin locks the zero-config behavior the embedded
// default.toml must reproduce: one ssh_config source with an expanded path,
// the ssh and web presets, and connection_order [ssh web].
func TestDefaultFromBuiltin(t *testing.T) {
	cfg := Default()

	if len(cfg.Sources) != 1 || cfg.Sources[0].Type != "ssh_config" {
		t.Fatalf("want one ssh_config source, got %+v", cfg.Sources)
	}
	if home, err := os.UserHomeDir(); err == nil {
		want := filepath.Join(home, ".ssh", "config")
		if got := cfg.Sources[0].Path; got != want {
			t.Errorf("source path = %q, want %q (~ should be expanded)", got, want)
		}
	}

	for _, name := range []string{"ssh", "web"} {
		if _, ok := cfg.Connections[name]; !ok {
			t.Errorf("missing default connection %q", name)
		}
	}
	if !cfg.Connections["web"].Browser {
		t.Error("web connection should set browser = true")
	}

	if got := cfg.ConnectionOrder; len(got) != 2 || got[0] != "ssh" || got[1] != "web" {
		t.Errorf("connection_order = %v, want [ssh web]", got)
	}
}
