// Package config loads peek's TOML configuration: the list of data sources,
// the connection command presets, and the order in which presets are tried for
// the primary (Enter) action.
package config

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/BurntSushi/toml"
)

// ErrConfigExists is returned by Scaffold when the target file already exists
// and overwriting was not requested.
var ErrConfigExists = errors.New("config already exists")

// Config is the top-level peek configuration.
type Config struct {
	Sources     []SourceConfig        `toml:"sources"`
	Connections map[string]Connection `toml:"connections"`
	// ConnectionOrder is the ordered list of connection preset names; the first
	// one applicable to a server is the default fired on Enter, and it sets the
	// leading order of the connect menu.
	ConnectionOrder []string `toml:"connection_order"`
	// Theme names the color theme for the TUI. Empty resolves to the default.
	// The special value "adaptive" follows the terminal background, switching
	// between ThemeDark and ThemeLight.
	Theme string `toml:"theme"`
	// ThemeDark and ThemeLight name the themes used in adaptive mode (when
	// Theme is "adaptive"). Empty members fall back to the dark/light defaults.
	// They are ignored for a fixed Theme.
	ThemeDark  string `toml:"theme_dark"`
	ThemeLight string `toml:"theme_light"`
}

// SourceConfig describes one data source. Which fields are used depends on Type.
type SourceConfig struct {
	Type     string `toml:"type"`     // ssh_config | yaml
	Name     string `toml:"name"`     // display name; defaults to Type
	Priority int    `toml:"priority"` // higher wins field conflicts

	Path string `toml:"path"` // ssh_config, yaml

	// Map translates source keys into peek fields: target field -> source key.
	// The special target "id" sets an explicit identity; otherwise identity is
	// derived from host/ip/url. Aliases hostname/ip_address fold to host/ip.
	// When empty, the source's native keys are used as-is. Applies to yaml.
	Map map[string]string `toml:"map"`
}

// Connection is a command preset. Command is a Go text/template rendered with
// the selected server's fields (e.g. {{.host}}, {{.user}}).
type Connection struct {
	Command string `toml:"command"`
	// When names a field that must be present for this preset to apply to a
	// server. Empty means "always applicable".
	When string `toml:"when"`
	// Browser opens the rendered command (a URL) via the OS default opener
	// instead of spawning it in the terminal.
	Browser bool `toml:"browser"`
}

// Default returns the zero-config defaults, parsed from the embedded
// builtin/default.toml: read ~/.ssh/config and offer ssh and browser
// connections. peek is useful immediately with no config file.
func Default() *Config {
	cfg := mustParseBuiltin(builtinDefault)
	// The builtin path is "~/.ssh/config" with no variables, so normalize never
	// errors here; a failure would be a build-time bug, like mustParseBuiltin.
	if err := cfg.normalize(); err != nil {
		panic("config: malformed builtin default: " + err.Error())
	}
	return cfg
}

// Dir is peek's config directory: $XDG_CONFIG_HOME/peek, or ~/.config/peek when
// that is unset. peek is a terminal tool that sits next to dotfiles like
// ~/.ssh/config, so it uses ~/.config on every platform (macOS included) rather
// than os.UserConfigDir's ~/Library/Application Support. It is the shared base
// for both the config file and the conventional inventory location.
func Dir() string {
	if dir := os.Getenv("XDG_CONFIG_HOME"); dir != "" {
		return filepath.Join(dir, "peek")
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "peek")
}

// DefaultPath is the conventional config file location, inside Dir.
func DefaultPath() string {
	return filepath.Join(Dir(), "config.toml")
}

// ResolvedPath is the config file peek will use: the given path, or DefaultPath
// when it is empty. It is the single source of truth for "where is the config",
// shared by Load and the config subcommands.
func ResolvedPath(path string) string {
	if path == "" {
		return DefaultPath()
	}
	return path
}

// Encode writes the configuration as TOML. Comments are not preserved: this is
// the effective config after defaults and normalization, not the source file.
func (c *Config) Encode(w io.Writer) error {
	return toml.NewEncoder(w).Encode(c)
}

// Scaffold writes the embedded default config to path (or the resolved default
// path when empty), creating parent directories as needed. It refuses to
// overwrite an existing file unless force is set, returning ErrConfigExists.
// The bytes are copied verbatim, so the template's comments are preserved. It
// returns the path written.
func Scaffold(path string, force bool) (string, error) {
	path = ResolvedPath(path)
	if !force {
		switch _, err := os.Stat(path); {
		case err == nil:
			return path, fmt.Errorf("%s: %w", path, ErrConfigExists)
		case !os.IsNotExist(err):
			return path, fmt.Errorf("checking %s: %w", path, err)
		}
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return path, fmt.Errorf("creating config dir: %w", err)
	}
	// 0600: the config is the user's own and needs no group/other access.
	if err := os.WriteFile(path, builtinBytes(builtinDefault), 0o600); err != nil {
		return path, fmt.Errorf("writing config %s: %w", path, err)
	}
	return path, nil
}

// Load reads the config at path. If path is empty it uses DefaultPath; if that
// file does not exist it returns the zero-config Default. A config that omits
// connection presets inherits the defaults so Enter always does something sane.
func Load(path string) (*Config, error) {
	path = ResolvedPath(path)
	// #nosec G304 -- path is the user's own config (--config flag or discovery).
	raw, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return Default(), nil
		}
		return nil, fmt.Errorf("reading config %s: %w", path, err)
	}
	var cfg Config
	md, err := toml.Decode(string(raw), &cfg)
	if err != nil {
		return nil, fmt.Errorf("parsing config %s: %w", path, err)
	}
	// Unknown keys are almost always typos (e.g. priorty for priority). Silently
	// dropping them would load a subtly wrong config, so fail loudly instead.
	// `peek config validate` reports the same keys without halting.
	if undecoded := md.Undecoded(); len(undecoded) > 0 {
		keys := make([]string, len(undecoded))
		for i, k := range undecoded {
			keys[i] = k.String()
		}
		return nil, fmt.Errorf("config %s: unknown key(s): %s", path, strings.Join(keys, ", "))
	}
	if err := cfg.normalize(); err != nil {
		return nil, fmt.Errorf("config %s: %w", path, err)
	}
	return &cfg, nil
}

// normalize fills in sensible defaults and expands ~ and ${ENV} references in
// the fields where they are expected. It errors if a source path references an
// unset variable.
func (c *Config) normalize() error {
	if len(c.Connections) == 0 {
		c.Connections = mustParseBuiltin(builtinDefault).Connections
	}
	if len(c.ConnectionOrder) == 0 {
		for name := range c.Connections {
			c.ConnectionOrder = append(c.ConnectionOrder, name)
		}
		// Map iteration is randomized, so sort for a stable Enter default and
		// menu order. Authoring order is not recoverable from a decoded TOML
		// table; set connection_order explicitly to control it.
		sort.Strings(c.ConnectionOrder)
	}
	for i := range c.Sources {
		s := &c.Sources[i]
		if s.Name == "" {
			s.Name = s.Type
		}
		path, err := expandPath(s.Path)
		if err != nil {
			return fmt.Errorf("source %q path %q: %w", s.Name, s.Path, err)
		}
		s.Path = path
	}
	return nil
}

// expandPath expands any ${ENV} references and a leading ~ in the path. A path
// that references an unset variable is an error rather than a silent expansion
// to a wrong path: os.ExpandEnv would turn ${TYPO} into "", leaving a broken
// path that surfaces only as an empty inventory later. A variable set to the
// empty string is honored (the user chose it); only undefined ones fail.
func expandPath(p string) (string, error) {
	if p == "" {
		return p, nil
	}
	var missing []string
	p = os.Expand(p, func(name string) string {
		if v, ok := os.LookupEnv(name); ok {
			return v
		}
		missing = append(missing, name)
		return ""
	})
	if len(missing) > 0 {
		return "", fmt.Errorf("unset variable(s): %s", strings.Join(missing, ", "))
	}
	if p == "~" || (len(p) >= 2 && p[:2] == "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("expanding ~: %w", err)
		}
		if p == "~" {
			return home, nil
		}
		return filepath.Join(home, p[2:]), nil
	}
	return p, nil
}
