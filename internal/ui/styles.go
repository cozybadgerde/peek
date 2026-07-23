package ui

import (
	"github.com/charmbracelet/lipgloss"

	"github.com/cozybadgerde/peek/internal/theme"
)

// styles holds the lipgloss styles peek renders with, built from a Theme. The
// structure of each style (bold, italic, borders) is fixed here; only the
// colors come from the theme.
type styles struct {
	title  lipgloss.Style
	count  lipgloss.Style
	status lipgloss.Style
	errMsg lipgloss.Style
	help   lipgloss.Style

	border  lipgloss.Style
	item    lipgloss.Style
	itemSel lipgloss.Style

	detailTitle lipgloss.Style
	sources     lipgloss.Style
	fieldKey    lipgloss.Style
	fieldVal    lipgloss.Style
	conflict    lipgloss.Style
	connectCmd  lipgloss.Style

	spinner lipgloss.Style
}

func newStyles(t *theme.Theme) styles {
	c := func(hex string) lipgloss.Color { return lipgloss.Color(hex) }
	return styles{
		title:  lipgloss.NewStyle().Foreground(c(t.Title)).Bold(true),
		count:  lipgloss.NewStyle().Foreground(c(t.Count)),
		status: lipgloss.NewStyle().Foreground(c(t.Status)),
		errMsg: lipgloss.NewStyle().Foreground(c(t.Error)),
		help:   lipgloss.NewStyle().Foreground(c(t.Help)),

		border: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(c(t.Border)),
		item: lipgloss.NewStyle().Foreground(c(t.ListItem)),
		itemSel: lipgloss.NewStyle().
			Foreground(c(t.ListItemSelectedFg)).
			Background(c(t.ListItemSelectedBg)).
			Bold(true),

		detailTitle: lipgloss.NewStyle().Foreground(c(t.InfoTitle)).Bold(true),
		sources:     lipgloss.NewStyle().Foreground(c(t.InfoSources)).Italic(true),
		fieldKey:    lipgloss.NewStyle().Foreground(c(t.InfoKey)).Bold(true),
		fieldVal:    lipgloss.NewStyle().Foreground(c(t.InfoValue)),
		conflict:    lipgloss.NewStyle().Foreground(c(t.InfoConflict)),
		connectCmd:  lipgloss.NewStyle().Foreground(c(t.ConnectCommand)),

		spinner: lipgloss.NewStyle().Foreground(c(t.Status)),
	}
}
