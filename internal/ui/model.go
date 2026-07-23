// Package ui is peek's Bubble Tea program: a two-pane browser (server list on
// the left, merged detail on the right) that loads every data source
// concurrently and lets you connect to the selected machine.
//
// The package follows Bubble Tea's Model-Update-View shape, split across files
// by role: model.go (state + construction), update.go (message dispatch),
// keys.go (per-mode key handling), commands.go (async tea.Cmd factories),
// nav.go (selection, scrolling, filtering, layout), view.go (rendering), and
// styles.go (lipgloss styling).
package ui

import (
	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/cozybadgerde/peek/internal/config"
	"github.com/cozybadgerde/peek/internal/connect"
	"github.com/cozybadgerde/peek/internal/inventory"
	"github.com/cozybadgerde/peek/internal/source"
	"github.com/cozybadgerde/peek/internal/theme"
)

type uiMode int

const (
	modeNormal uiMode = iota
	modeFilter
	modeMenu
)

// Model is the root Bubble Tea model.
type Model struct {
	cfg       *config.Config
	providers []source.Provider

	inv     *inventory.Inventory
	all     []*inventory.Server
	visible []*inventory.Server

	cursor int
	offset int
	mode   uiMode

	filter textinput.Model
	spin   spinner.Model
	detail viewport.Model

	loading map[string]bool
	errs    []string

	menu       []connect.Method
	menuTarget string // display name of the host the menu was opened for
	menuCursor int
	status     string

	width, height int
	listWidth     int
	detailWidth   int
	bodyHeight    int
	ready         bool

	styles styles
}

// New builds the model from the loaded config, constructed providers, and the
// resolved theme.
func New(cfg *config.Config, ps []source.Provider, thm *theme.Theme) Model {
	sts := newStyles(thm)

	ti := textinput.New()
	ti.Placeholder = "filter…"
	ti.Prompt = "/ "

	sp := spinner.New()
	sp.Spinner = spinner.Dot
	sp.Style = sts.spinner

	loading := make(map[string]bool, len(ps))
	for _, p := range ps {
		loading[p.Name()] = true
	}

	return Model{
		cfg:       cfg,
		providers: ps,
		inv:       inventory.New(),
		filter:    ti,
		spin:      sp,
		detail:    viewport.New(0, 0),
		loading:   loading,
		styles:    sts,
	}
}

// Init starts the spinner and kicks off the initial fetch of every source.
func (m Model) Init() tea.Cmd {
	cmds := []tea.Cmd{m.spin.Tick}
	for _, p := range m.providers {
		cmds = append(cmds, fetchCmd(p))
	}
	return tea.Batch(cmds...)
}
