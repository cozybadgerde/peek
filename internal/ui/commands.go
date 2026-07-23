package ui

import (
	"context"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/cozybadgerde/peek/internal/connect"
	"github.com/cozybadgerde/peek/internal/inventory"
	"github.com/cozybadgerde/peek/internal/source"
)

// providerResultMsg carries one source's fetch result back to the update loop.
type providerResultMsg struct {
	name     string
	priority int
	records  []inventory.Record
	err      error
}

// connectDoneMsg reports the outcome of a connection attempt.
type connectDoneMsg struct {
	name string
	err  error
}

func fetchCmd(p source.Provider) tea.Cmd {
	return func() tea.Msg {
		recs, err := p.Fetch(context.Background())
		return providerResultMsg{name: p.Name(), priority: p.Priority(), records: recs, err: err}
	}
}

// connect runs a connection method, suspending the TUI for terminal commands
// (ssh) and shelling out for browser methods.
func (m Model) connect(method connect.Method) tea.Cmd {
	cmd := method.Cmd()
	if method.Browser {
		return func() tea.Msg {
			err := cmd.Run()
			return connectDoneMsg{name: method.Name, err: err}
		}
	}
	return tea.ExecProcess(cmd, func(err error) tea.Msg {
		return connectDoneMsg{name: method.Name, err: err}
	})
}

// reload discards the inventory and re-fetches every source.
func (m *Model) reload() tea.Cmd {
	m.inv = inventory.New()
	for _, p := range m.providers {
		m.loading[p.Name()] = true
	}
	m.errs = nil
	m.status = ""
	m.refresh()
	cmds := []tea.Cmd{m.spin.Tick}
	for _, p := range m.providers {
		cmds = append(cmds, fetchCmd(p))
	}
	return tea.Batch(cmds...)
}
