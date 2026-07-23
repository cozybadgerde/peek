package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/mattn/go-runewidth"

	"github.com/cozybadgerde/peek/internal/config"
	"github.com/cozybadgerde/peek/internal/inventory"
	"github.com/cozybadgerde/peek/internal/theme"
)

// The detail pane shows the union of fields, the contributing sources, and the
// muted "also:" line for a field two sources disagree on. The per-field "←"
// source arrow is intentionally not rendered (provenance shows only on
// conflict, plus the sources line).
func TestDetailShowsMergeAndProvenance(t *testing.T) {
	m := sized()
	// Same host from two sources merges into one server; the ip values conflict.
	m = feed(m, providerResultMsg{name: "ssh_config", priority: 10, records: []inventory.Record{
		{Fields: map[string]string{"host": "web01.example.com", "ip": "10.0.0.9", "user": "deploy"}},
	}})
	m = feed(m, providerResultMsg{name: "api", priority: 50, records: []inventory.Record{
		{Fields: map[string]string{"host": "web01.example.com", "ip": "10.0.0.4", "rack": "B12"}},
	}})

	view := m.View()
	for _, want := range []string{"web01.example.com", "10.0.0.4", "deploy", "rack", "B12", "10.0.0.9"} {
		if !strings.Contains(view, want) {
			t.Errorf("view missing %q\n---\n%s", want, view)
		}
	}
	if strings.Contains(view, "←") {
		t.Errorf("per-field source arrow should not be rendered\n---\n%s", view)
	}
	// Two sources contribute, so the line is labeled "sources:".
	if !strings.Contains(view, "sources:") {
		t.Errorf("the provenance line should be labeled\n---\n%s", view)
	}
}

// Connection presets surface in the detail pane based on which fields exist.
func TestConnectionPresetsByField(t *testing.T) {
	m := sized()
	m = feed(m, providerResultMsg{name: "yaml", priority: 10, records: []inventory.Record{
		{Fields: map[string]string{"url": "https://grafana.example"}},
	}})
	view := m.View()
	if !strings.Contains(view, "web") {
		t.Errorf("url-only server should offer the web preset\n%s", view)
	}
	if strings.Contains(view, "ssh https") {
		t.Errorf("url-only server should not offer an ssh command\n%s", view)
	}
}

// Field values align in one column regardless of key length: the column is
// sized to the widest key plus a gap, so a long key like "identityfile" lines
// up with short ones like "url".
func TestDetailAlignsValueColumn(t *testing.T) {
	inv := inventory.New()
	inv.Add(inventory.Record{Fields: map[string]string{
		"identityfile": "~/.ssh/id_web",
		"url":          "https://x",
	}}, "src", 1)
	s := inv.Servers()[0]

	out := sized().renderDetail(s)

	idCol, urlCol := -1, -1
	for _, line := range strings.Split(out, "\n") {
		if strings.HasPrefix(line, "identityfile") {
			idCol = strings.Index(line, "~/.ssh/id_web")
		}
		if strings.HasPrefix(line, "url") {
			urlCol = strings.Index(line, "https://x")
		}
	}
	if idCol < 1 || urlCol < 1 {
		t.Fatalf("could not locate both value columns (id=%d url=%d)\n%s", idCol, urlCol, out)
	}
	if idCol != urlCol {
		t.Errorf("value columns not aligned: identityfile@%d, url@%d\n%s", idCol, urlCol, out)
	}
}

// Opening the connect menu and then receiving a source result that reorders the
// list must not change which host the menu names: the title tracks the host the
// menu was opened for, not the live selection.
func TestMenuTitleStaysOnOpenedHost(t *testing.T) {
	m := sized()
	m = feed(m, providerResultMsg{name: "yaml", priority: 10, records: []inventory.Record{
		{Fields: map[string]string{"host": "m-host", "url": "https://m"}},
	}})

	m = feed(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("c")})
	if m.mode != modeMenu {
		t.Fatal("c should open the connect menu")
	}

	// A late source result adds a host that sorts first, shifting the selection
	// under the open menu.
	m = feed(m, providerResultMsg{name: "ssh_config", priority: 5, records: []inventory.Record{
		{Fields: map[string]string{"host": "a-host"}},
	}})
	if sel := m.selected(); sel == nil || sel.Name != "a-host" {
		t.Fatalf("precondition: selection should shift to a-host, got %v", sel)
	}

	got := m.menuView()
	if !strings.Contains(got, "m-host") || strings.Contains(got, "a-host") {
		t.Errorf("menu title should stay on m-host, got %q", got)
	}
}

// An empty inventory must render without panicking: the list is empty, the
// detail shows the empty hint, and navigation/connect keys are no-ops.
func TestEmptyInventoryRenders(t *testing.T) {
	m := sized() // no records fed: empty inventory, no providers loading

	if m.selected() != nil {
		t.Error("selected() should be nil on an empty inventory")
	}
	out := m.View()
	if !strings.Contains(out, "0/0") {
		t.Errorf("header should show a 0/0 count\n--- got ---\n%s", out)
	}
	if !strings.Contains(out, "no servers") {
		t.Errorf("detail should show the empty hint\n--- got ---\n%s", out)
	}

	// Navigation and connect keys on an empty list must not panic.
	for _, k := range []tea.KeyMsg{
		{Type: tea.KeyDown}, {Type: tea.KeyUp},
		{Type: tea.KeyRunes, Runes: []rune("G")},
		{Type: tea.KeyRunes, Runes: []rune("g")},
		{Type: tea.KeyEnter},
		{Type: tea.KeyRunes, Runes: []rune("c")},
	} {
		m = feed(m, k)
		_ = m.View()
	}
}

// A filter that matches nothing leaves the selection nil and still renders.
func TestEmptyFilterResultRenders(t *testing.T) {
	m := sized()
	m = feed(m, providerResultMsg{name: "yaml", priority: 10, records: []inventory.Record{
		{Fields: map[string]string{"host": "web01"}},
	}})

	m = feed(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("/")})
	m = feed(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("z")}) // "web01" has no z

	if len(m.visible) != 0 {
		t.Fatalf("filter should match nothing, got %d visible", len(m.visible))
	}
	if m.selected() != nil {
		t.Error("selected() should be nil when the filter matches nothing")
	}
	if out := m.View(); !strings.Contains(out, "0/1") {
		t.Errorf("header should show 0/1 (none of one)\n--- got ---\n%s", out)
	}
}

func TestViewTooSmall(t *testing.T) {
	tooSmall := []struct {
		name          string
		width, height int
	}{
		{"narrow and short", 30, 6},
		{"below width only", minTwoPaneWidth - 1, minTwoPaneHeight},
		{"below height only", minTwoPaneWidth, minTwoPaneHeight - 1},
		{"tiny", 10, 3},
	}
	for _, c := range tooSmall {
		t.Run(c.name, func(t *testing.T) {
			m := New(config.Default(), nil, theme.Default())
			m = feed(m, tea.WindowSizeMsg{Width: c.width, Height: c.height})
			out := m.View()
			// The notice must read intact whenever the line fits; a terminal too
			// narrow even for that just degrades further, but must never overflow.
			if c.width >= runewidth.StringWidth("terminal too small") && !strings.Contains(out, "terminal too small") {
				t.Errorf("expected too-small notice at %dx%d, got:\n%s", c.width, c.height, out)
			}
			for _, line := range strings.Split(out, "\n") {
				if w := runewidth.StringWidth(line); w > c.width {
					t.Errorf("line %q has width %d, exceeds terminal width %d", line, w, c.width)
				}
			}
			if h := strings.Count(out, "\n") + 1; h > c.height {
				t.Errorf("output has %d lines, exceeds terminal height %d", h, c.height)
			}
		})
	}
}

func TestViewTwoPaneAtMinimum(t *testing.T) {
	m := New(config.Default(), nil, theme.Default())
	m = feed(m, tea.WindowSizeMsg{Width: minTwoPaneWidth, Height: minTwoPaneHeight})
	out := m.View()
	if strings.Contains(out, "terminal too small") {
		t.Errorf("two-pane layout expected at %dx%d, got too-small notice:\n%s", minTwoPaneWidth, minTwoPaneHeight, out)
	}
	for _, line := range strings.Split(out, "\n") {
		if w := runewidth.StringWidth(line); w > minTwoPaneWidth {
			t.Errorf("line %q has width %d, exceeds terminal width %d", line, w, minTwoPaneWidth)
		}
	}
}

func TestFooterHelp(t *testing.T) {
	full, medium, bare := helpTiers[0], helpTiers[1], helpTiers[2]
	cases := []struct {
		name  string
		width int
		want  string
	}{
		{"wide shows full", 120, full},
		{"exact full width", runewidth.StringWidth(full), full},
		{"one below full drops to medium", runewidth.StringWidth(full) - 1, medium},
		{"one below medium drops to bare", runewidth.StringWidth(medium) - 1, bare},
		{"narrower than bare still returns bare", 1, bare},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			m := New(config.Default(), nil, theme.Default())
			m.width = c.width
			if got := m.footerHelp(); got != c.want {
				t.Errorf("footerHelp() at width %d = %q, want %q", c.width, got, c.want)
			}
		})
	}
}

func TestTruncate(t *testing.T) {
	cases := []struct {
		name string
		s    string
		w    int
		want string
	}{
		{"shorter than width", "hello", 10, "hello"},
		{"exact width", "hello", 5, "hello"},
		{"cut with ellipsis", "hello", 4, "hel…"},
		{"single cell", "hello", 1, "…"},
		{"zero width", "hello", 0, ""},
		{"negative width", "hello", -3, ""},
		{"empty string", "", 5, ""},
		// Wide (2-cell) runes are measured by the cells they occupy, not by
		// rune count, so they fit the budget exactly and cut on a cell edge.
		{"wide fits exactly", "東京", 4, "東京"},
		{"wide cut", "東京リージョン", 4, "東…"},
		{"wide single cell budget", "東京", 1, "…"},
		// A zero-width combining mark adds no cells.
		{"combining mark fits", "éllo", 5, "éllo"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := truncate(c.s, c.w)
			if got != c.want {
				t.Errorf("truncate(%q, %d) = %q, want %q", c.s, c.w, got, c.want)
			}
			if w := runewidth.StringWidth(got); c.w >= 0 && w > c.w {
				t.Errorf("truncate(%q, %d) result %q has width %d, exceeds %d", c.s, c.w, got, w, c.w)
			}
		})
	}
}

func TestPadRight(t *testing.T) {
	cases := []struct {
		name string
		s    string
		w    int
		want string
	}{
		{"pads to width", "id", 5, "id   "},
		{"at width keeps one space", "stage", 5, "stage "},
		{"over width keeps one space", "location", 5, "location "},
		// A wide value is padded by display width, so the column still lines up.
		{"wide value padded by cells", "東", 5, "東   "},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := padRight(c.s, c.w); got != c.want {
				t.Errorf("padRight(%q, %d) = %q, want %q", c.s, c.w, got, c.want)
			}
		})
	}
}
