package ui

import (
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/cozybadgerde/peek/internal/connect"
)

// handleKey routes a key press to the handler for the current mode. Each mode
// owns a distinct key map, so the dispatch is the only shared part.
func (m Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch m.mode {
	case modeFilter:
		return m.handleFilterKey(msg)
	case modeMenu:
		return m.handleMenuKey(msg)
	default:
		return m.handleNormalKey(msg)
	}
}

// handleFilterKey handles keys while the filter input is focused: Enter commits,
// Esc clears and exits, anything else edits the query and re-filters live.
func (m Model) handleFilterKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "enter":
		m.mode = modeNormal
		m.filter.Blur()
		return m, nil
	case "esc":
		m.mode = modeNormal
		m.filter.Blur()
		m.filter.SetValue("")
		m.refresh()
		return m, nil
	default:
		var cmd tea.Cmd
		m.filter, cmd = m.filter.Update(msg)
		m.refresh()
		return m, cmd
	}
}

// handleMenuKey handles keys in the connection-method menu: move the selection,
// Enter connects, Esc/c/q dismiss it.
func (m Model) handleMenuKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc", "c", "q":
		m.mode = modeNormal
	case "left", "h":
		if m.menuCursor > 0 {
			m.menuCursor--
		}
	case "right", "l":
		if m.menuCursor < len(m.menu)-1 {
			m.menuCursor++
		}
	case "enter":
		if len(m.menu) > 0 {
			method := m.menu[m.menuCursor]
			m.mode = modeNormal
			cmd := m.connect(method)
			return m, cmd
		}
	}
	return m, nil
}

// handleNormalKey handles keys in the default browsing mode: list navigation,
// filtering, reload, and connecting to the selected host.
func (m Model) handleNormalKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "ctrl+c":
		return m, tea.Quit
	case "up", "k":
		m.moveCursor(-1)
	case "down", "j":
		m.moveCursor(1)
	case "pgdown", "ctrl+f":
		m.moveCursor(m.pageStep())
	case "pgup", "ctrl+b":
		m.moveCursor(-m.pageStep())
	case "ctrl+d":
		m.moveCursor(m.halfPageStep())
	case "ctrl+u":
		m.moveCursor(-m.halfPageStep())
	case "g", "home":
		m.cursor = 0
		m.fixScroll()
	case "G", "end":
		m.cursor = len(m.visible) - 1
		m.fixScroll()
	case "/":
		m.mode = modeFilter
		m.filter.Focus()
		return m, textinput.Blink
	case "esc":
		if m.filter.Value() != "" {
			m.filter.SetValue("")
			m.refresh()
		}
	case "r":
		cmd := m.reload()
		return m, cmd
	case "c":
		if s := m.selected(); s != nil {
			m.menu = connect.Available(s, m.cfg.Connections, m.cfg.ConnectionOrder)
			if len(m.menu) > 0 {
				// Snapshot the target with the methods: a source result arriving
				// while the menu is open can reorder the list, so the title must
				// track the host the menu was opened for, not the live selection.
				m.menuTarget = s.Name
				m.menuCursor = 0
				m.mode = modeMenu
			} else {
				m.status = "no connection method for " + s.Name
			}
		}
	case "enter":
		if s := m.selected(); s != nil {
			methods := connect.Available(s, m.cfg.Connections, m.cfg.ConnectionOrder)
			if len(methods) > 0 {
				cmd := m.connect(methods[0])
				return m, cmd
			}
			m.status = "no connection method for " + s.Name
		}
	}
	m.syncDetail()
	return m, nil
}
