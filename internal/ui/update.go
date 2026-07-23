package ui

import (
	"fmt"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
)

// Update handles key, resize, and source-result messages, returning the next
// model and any command to run.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.layout()
		m.ready = true
		return m, nil

	case spinner.TickMsg:
		if m.anyLoading() {
			var cmd tea.Cmd
			m.spin, cmd = m.spin.Update(msg)
			return m, cmd
		}
		return m, nil

	case providerResultMsg:
		m.loading[msg.name] = false
		if msg.err != nil {
			m.errs = append(m.errs, fmt.Sprintf("%s: %v", msg.name, msg.err))
		} else {
			for _, r := range msg.records {
				m.inv.Add(r, msg.name, msg.priority)
			}
		}
		m.refresh()
		return m, nil

	case connectDoneMsg:
		if msg.err != nil {
			m.status = fmt.Sprintf("✘ %s exited: %v", msg.name, msg.err)
		} else {
			m.status = fmt.Sprintf("✓ back from %s", msg.name)
		}
		return m, nil

	case tea.KeyMsg:
		return m.handleKey(msg)
	}
	return m, nil
}
