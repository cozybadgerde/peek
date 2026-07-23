package config

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/BurntSushi/toml"
)

func TestDefaultPath(t *testing.T) {
	t.Run("honors XDG_CONFIG_HOME", func(t *testing.T) {
		t.Setenv("XDG_CONFIG_HOME", "/xdg")
		if got, want := DefaultPath(), filepath.Join("/xdg", "peek", "config.toml"); got != want {
			t.Errorf("DefaultPath() = %q, want %q", got, want)
		}
	})
	t.Run("falls back to ~/.config on every platform", func(t *testing.T) {
		t.Setenv("XDG_CONFIG_HOME", "")
		home, err := os.UserHomeDir()
		if err != nil {
			t.Skip("no home dir to test fallback")
		}
		if got, want := DefaultPath(), filepath.Join(home, ".config", "peek", "config.toml"); got != want {
			t.Errorf("DefaultPath() = %q, want %q", got, want)
		}
	})
}

func TestResolvedPath(t *testing.T) {
	if got := ResolvedPath("/custom/path.toml"); got != "/custom/path.toml" {
		t.Errorf("explicit path = %q, want passthrough", got)
	}
	if got := ResolvedPath(""); got != DefaultPath() {
		t.Errorf("empty path = %q, want DefaultPath %q", got, DefaultPath())
	}
}

func TestEncodeRoundTrips(t *testing.T) {
	orig := Default()

	var buf bytes.Buffer
	if err := orig.Encode(&buf); err != nil {
		t.Fatalf("encode: %v", err)
	}

	got := decode(t, buf.String())
	if len(got.Sources) != 1 || got.Sources[0].Type != "ssh_config" {
		t.Errorf("sources after round-trip = %+v", got.Sources)
	}
	for _, name := range []string{"ssh", "web"} {
		if _, ok := got.Connections[name]; !ok {
			t.Errorf("missing connection %q after round-trip", name)
		}
	}
}

// decode parses TOML and normalizes it, mirroring Load without touching disk.
func decode(t *testing.T, s string) *Config {
	t.Helper()
	var cfg Config
	if err := toml.Unmarshal([]byte(s), &cfg); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if err := cfg.normalize(); err != nil {
		t.Fatalf("normalize: %v", err)
	}
	return &cfg
}

func TestParseSourcesAndMap(t *testing.T) {
	cfg := decode(t, `
[[sources]]
type = "ssh_config"
name = "ssh"
priority = 10
path = "/etc/ssh/ssh_config"

[[sources]]
type = "yaml"
priority = 20
path = "/tmp/servers.yaml"
[sources.map]
name = "hostname"
host = "ip"
`)
	if len(cfg.Sources) != 2 {
		t.Fatalf("want 2 sources, got %d", len(cfg.Sources))
	}
	// An omitted name defaults to the type.
	if got := cfg.Sources[1].Name; got != "yaml" {
		t.Errorf("missing name should default to type, got %q", got)
	}
	if got := cfg.Sources[1].Map["host"]; got != "ip" {
		t.Errorf("map sub-table not parsed: host = %q, want ip", got)
	}
}

func TestParseAdaptiveTheme(t *testing.T) {
	cfg := decode(t, `
theme = "adaptive"
theme_dark = "catppuccin-mocha"
theme_light = "catppuccin-latte"
`)
	if cfg.Theme != "adaptive" {
		t.Errorf("theme = %q, want adaptive", cfg.Theme)
	}
	if cfg.ThemeDark != "catppuccin-mocha" {
		t.Errorf("theme_dark = %q, want catppuccin-mocha", cfg.ThemeDark)
	}
	if cfg.ThemeLight != "catppuccin-latte" {
		t.Errorf("theme_light = %q, want catppuccin-latte", cfg.ThemeLight)
	}
}

func TestNormalizeFillsConnectionDefaults(t *testing.T) {
	cfg := decode(t, `
[[sources]]
type = "ssh_config"
path = "/etc/ssh/ssh_config"
`)
	if len(cfg.Connections) == 0 {
		t.Error("empty connections should inherit defaults")
	}
	if len(cfg.ConnectionOrder) == 0 {
		t.Error("empty connection_order should be derived from connections")
	}
}

func TestDerivedConnectionOrderIsSorted(t *testing.T) {
	// With connections defined but connection_order omitted, the order is
	// derived from a map (randomized iteration), so it must be sorted to keep
	// the Enter default and menu order stable across runs.
	cfg := decode(t, `
[connections.web]
command = "{{.url}}"
when = "url"
browser = true

[connections.mosh]
command = "mosh {{.address}}"
when = "address"

[connections.ssh]
command = "ssh {{.address}}"
when = "address"
`)
	want := []string{"mosh", "ssh", "web"}
	if !reflect.DeepEqual(cfg.ConnectionOrder, want) {
		t.Errorf("derived connection_order = %v, want sorted %v", cfg.ConnectionOrder, want)
	}
}

func TestExplicitConnectionsPreserved(t *testing.T) {
	cfg := decode(t, `
connection_order = ["web"]

[connections.web]
command = "{{.url}}"
when = "url"
browser = true
`)
	if len(cfg.ConnectionOrder) != 1 || cfg.ConnectionOrder[0] != "web" {
		t.Errorf("explicit connection_order not preserved: %v", cfg.ConnectionOrder)
	}
	w, ok := cfg.Connections["web"]
	if !ok || !w.Browser || w.When != "url" || w.Command != "{{.url}}" {
		t.Errorf("connection not parsed: %+v", w)
	}
}

func TestPathExpansion(t *testing.T) {
	t.Setenv("PEEK_TEST_DIR", "/srv/data")
	cfg := decode(t, `
[[sources]]
type = "yaml"
path = "${PEEK_TEST_DIR}/servers.yaml"

[[sources]]
type = "ssh_config"
path = "~/.ssh/config"
`)
	if got := cfg.Sources[0].Path; got != "/srv/data/servers.yaml" {
		t.Errorf("${ENV} not expanded, got %q", got)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skip("no home dir to test ~ expansion")
	}
	if got, want := cfg.Sources[1].Path, filepath.Join(home, ".ssh", "config"); got != want {
		t.Errorf("~ not expanded, got %q, want %q", got, want)
	}
}

func TestExpandPathUnsetVar(t *testing.T) {
	// An unset variable must error and name itself, rather than silently
	// expanding to "" and a broken path.
	_, err := expandPath("${PEEK_TEST_UNSET_VAR}/servers.yaml")
	if err == nil {
		t.Fatal("unset variable should error")
	}
	if !strings.Contains(err.Error(), "PEEK_TEST_UNSET_VAR") {
		t.Errorf("error %q should name the unset variable", err)
	}

	// A variable set to the empty string is the user's choice and is honored.
	t.Setenv("PEEK_TEST_EMPTY_VAR", "")
	got, err := expandPath("${PEEK_TEST_EMPTY_VAR}/servers.yaml")
	if err != nil {
		t.Fatalf("empty-but-set variable should not error: %v", err)
	}
	if got != "/servers.yaml" {
		t.Errorf("got %q, want /servers.yaml", got)
	}
}
