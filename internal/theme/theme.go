// Package theme holds peek's color themes: a mapping of UI element to hex
// color. Themes are embedded TOML files; the ui package builds its lipgloss
// styles from a resolved Theme. Keeping this package lipgloss-free makes the
// themes pure data, reusable by the `theme` subcommand without the renderer.
package theme

import (
	"embed"
	"fmt"
	"io/fs"
	"sort"
	"strings"

	"github.com/BurntSushi/toml"
)

// DefaultName is the theme used when none is configured, and the dark side of
// an adaptive choice when its dark member is empty.
const DefaultName = "catppuccin-mocha"

// DefaultLightName is the light side of an adaptive choice when its light
// member is empty.
const DefaultLightName = "catppuccin-latte"

// AdaptiveName is the theme value that follows the terminal background,
// switching between an adaptive Choice's dark and light members.
const AdaptiveName = "adaptive"

//go:embed themes/*.toml
var themesFS embed.FS

// Theme assigns a hex color to each peek UI element. Every field must be set;
// Load rejects a theme with a missing key.
type Theme struct {
	Name string `toml:"-"`

	Title              string `toml:"title"`
	Count              string `toml:"count"`
	Status             string `toml:"status"`
	Error              string `toml:"error"`
	Help               string `toml:"help"`
	Border             string `toml:"border"`
	ListItem           string `toml:"list_item"`
	ListItemSelectedFg string `toml:"list_item_selected_fg"`
	ListItemSelectedBg string `toml:"list_item_selected_bg"`
	InfoTitle          string `toml:"info_title"`
	InfoSources        string `toml:"info_sources"`
	InfoKey            string `toml:"info_key"`
	InfoValue          string `toml:"info_value"`
	InfoConflict       string `toml:"info_conflict"`
	ConnectCommand     string `toml:"connect_command"`
}

// Load parses an embedded theme by name. An unknown name is an error listing
// the available themes; a theme missing any key is an error too.
func Load(name string) (*Theme, error) {
	raw, err := themesFS.ReadFile("themes/" + name + ".toml")
	if err != nil {
		return nil, fmt.Errorf("unknown theme %q (available: %s)", name, strings.Join(List(), ", "))
	}
	var t Theme
	if err := toml.Unmarshal(raw, &t); err != nil {
		return nil, fmt.Errorf("parsing theme %q: %w", name, err)
	}
	if missing := t.missingKeys(); len(missing) > 0 {
		return nil, fmt.Errorf("theme %q missing keys: %s", name, strings.Join(missing, ", "))
	}
	t.Name = name
	return &t, nil
}

// Resolve returns the theme for name, or the default when name is empty.
func Resolve(name string) (*Theme, error) {
	if name == "" {
		name = DefaultName
	}
	return Load(name)
}

// Choice is the configured theme selection: a fixed theme name, or "adaptive"
// with a dark/light pair to switch between by terminal background. It carries no
// terminal I/O; the caller detects the background and passes the result to
// Resolve, keeping this package pure data.
type Choice struct {
	Name  string // theme:       "" → default, "adaptive" → use Dark/Light
	Dark  string // theme_dark:  "" → DefaultName      (adaptive only)
	Light string // theme_light: "" → DefaultLightName (adaptive only)
}

// Resolve loads the concrete theme for the Choice. isDark is the detected
// terminal background; it is consulted only in adaptive mode. A non-adaptive
// Choice defers to the package Resolve (empty Name → default).
func (c Choice) Resolve(isDark bool) (*Theme, error) {
	if c.Name != AdaptiveName {
		return Resolve(c.Name)
	}
	name := c.Light
	if isDark {
		name = c.Dark
	}
	if name == "" {
		if isDark {
			name = DefaultName
		} else {
			name = DefaultLightName
		}
	}
	return Load(name)
}

// Default returns the default theme. A missing or malformed default builtin is
// a build-time bug (covered by TestThemesComplete), so it panics.
func Default() *Theme {
	t, err := Load(DefaultName)
	if err != nil {
		panic("theme: " + err.Error())
	}
	return t
}

// List returns the available theme names, sorted.
func List() []string {
	entries, _ := fs.ReadDir(themesFS, "themes")
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		names = append(names, strings.TrimSuffix(e.Name(), ".toml"))
	}
	sort.Strings(names)
	return names
}

// Entry is one UI element key and its hex color.
type Entry struct {
	Key string
	Hex string
}

// Entries returns the theme's element/color pairs in display order. It is the
// single source of the key list, used for both rendering and validation.
func (t *Theme) Entries() []Entry {
	return []Entry{
		{"title", t.Title},
		{"count", t.Count},
		{"status", t.Status},
		{"error", t.Error},
		{"help", t.Help},
		{"border", t.Border},
		{"list_item", t.ListItem},
		{"list_item_selected_fg", t.ListItemSelectedFg},
		{"list_item_selected_bg", t.ListItemSelectedBg},
		{"info_title", t.InfoTitle},
		{"info_sources", t.InfoSources},
		{"info_key", t.InfoKey},
		{"info_value", t.InfoValue},
		{"info_conflict", t.InfoConflict},
		{"connect_command", t.ConnectCommand},
	}
}

func (t *Theme) missingKeys() []string {
	var missing []string
	for _, e := range t.Entries() {
		if e.Hex == "" {
			missing = append(missing, e.Key)
		}
	}
	return missing
}
