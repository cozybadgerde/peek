package ui

import (
	tea "github.com/charmbracelet/bubbletea"

	"github.com/cozybadgerde/peek/internal/config"
	"github.com/cozybadgerde/peek/internal/theme"
)

// sized returns a model with a window size applied so layout/detail are ready.
func sized() Model {
	m := New(config.Default(), nil, theme.Default())
	mm, _ := m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	return mm.(Model)
}

func feed(m Model, msg tea.Msg) Model {
	mm, _ := m.Update(msg)
	return mm.(Model)
}
