package ui

import (
	"fmt"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/cozybadgerde/peek/internal/inventory"
)

func TestFilterNarrowsList(t *testing.T) {
	m := sized()
	m = feed(m, providerResultMsg{name: "yaml", priority: 10, records: []inventory.Record{
		{Fields: map[string]string{"host": "web01"}},
		{Fields: map[string]string{"host": "db01"}},
	}})
	m = feed(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("/")})
	for _, r := range "db" {
		m = feed(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
	if len(m.visible) != 1 || m.visible[0].Name != "db01" {
		t.Fatalf("filter %q should leave only db01, got %d visible", "db", len(m.visible))
	}
}

// The connect menu is a horizontal strip, so it navigates with left/right.
func TestMenuNavigatesHorizontally(t *testing.T) {
	m := sized()
	m = feed(m, providerResultMsg{name: "yaml", priority: 10, records: []inventory.Record{
		{Fields: map[string]string{"host": "10.0.0.4", "url": "https://x"}},
	}})

	m = feed(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("c")})
	if m.mode != modeMenu {
		t.Fatal("c should open the connect menu")
	}
	if len(m.menu) < 2 {
		t.Fatalf("want >=2 methods to navigate, got %d", len(m.menu))
	}

	if m = feed(m, tea.KeyMsg{Type: tea.KeyRight}); m.menuCursor != 1 {
		t.Errorf("right should advance the cursor to 1, got %d", m.menuCursor)
	}
	if m = feed(m, tea.KeyMsg{Type: tea.KeyLeft}); m.menuCursor != 0 {
		t.Errorf("left should move the cursor back to 0, got %d", m.menuCursor)
	}
}

func TestPageNavigation(t *testing.T) {
	m := sized()
	recs := make([]inventory.Record, 60)
	for i := range recs {
		recs[i] = inventory.Record{Fields: map[string]string{"host": fmt.Sprintf("host%02d", i)}}
	}
	m = feed(m, providerResultMsg{name: "yaml", priority: 10, records: recs})
	if len(m.visible) != 60 {
		t.Fatalf("want 60 hosts, got %d", len(m.visible))
	}

	page := m.pageStep()
	if page < 2 {
		t.Fatalf("page step too small to exercise paging: %d", page)
	}

	if m = feed(m, tea.KeyMsg{Type: tea.KeyPgDown}); m.cursor != page {
		t.Errorf("PageDown should move one page (%d), cursor = %d", page, m.cursor)
	}
	if m = feed(m, tea.KeyMsg{Type: tea.KeyPgUp}); m.cursor != 0 {
		t.Errorf("PageUp should return to the top, cursor = %d", m.cursor)
	}

	half := m.halfPageStep()
	if m = feed(m, tea.KeyMsg{Type: tea.KeyCtrlD}); m.cursor != half {
		t.Errorf("Ctrl+D should move a half page (%d), cursor = %d", half, m.cursor)
	}
}

func TestQuitKey(t *testing.T) {
	m := sized()
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("q")})
	if cmd == nil {
		t.Fatal("q should produce a quit command")
	}
}
