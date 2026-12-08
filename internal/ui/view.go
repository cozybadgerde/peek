package ui

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/mattn/go-runewidth"

	tea "charm.land/bubbletea/v2"

	"github.com/cozybadgerde/peek/internal/connect"
	"github.com/cozybadgerde/peek/internal/inventory"
)

// Minimum terminal size the two-pane layout needs to render without the
// borders wrapping. These are usability floors, not the mechanical pane
// minimums in layout: below them View shows a notice instead of spilling.
const (
	minTwoPaneWidth  = 55
	minTwoPaneHeight = 15
)

// View renders the two-pane layout with the header and footer.
func (m Model) View() tea.View {
	var content string
	if !m.ready {
		content = "starting Peek…"
	} else if m.width < minTwoPaneWidth || m.height < minTwoPaneHeight {
		content = m.tooSmallView()
	} else {
		body := lipgloss.JoinHorizontal(lipgloss.Top, m.listView(), m.detailView())
		content = lipgloss.JoinVertical(lipgloss.Left, m.headerView(), body, m.footerView())
	}
	view := tea.NewView(content)
	view.AltScreen = true
	return view
}

// tooSmallView renders a centered notice clamped to the real terminal size, so
// a window below the two-pane minimum degrades to a message instead of letting
// the layout overflow and wrap its borders.
func (m Model) tooSmallView() string {
	msg := fmt.Sprintf("terminal too small\nneed %dx%d, have %dx%d",
		minTwoPaneWidth, minTwoPaneHeight, m.width, m.height)
	return lipgloss.NewStyle().
		Width(m.width).
		Height(m.height).
		MaxWidth(m.width).
		MaxHeight(m.height).
		Align(lipgloss.Center, lipgloss.Center).
		Render(msg)
}

func (m Model) headerView() string {
	left := m.styles.title.Render("peek")
	count := m.styles.count.Render(fmt.Sprintf("%d/%d", len(m.visible), len(m.all)))
	var right string
	switch {
	case m.anyLoading():
		right = m.spin.View() + m.styles.help.Render(" loading "+strings.Join(m.loadingNames(), ", "))
	case len(m.errs) > 0:
		right = m.styles.errMsg.Render("⚠ " + strings.Join(m.errs, "; "))
	case m.status != "":
		right = m.styles.status.Render(m.status)
	}
	line := left + "  " + count
	if right != "" {
		line += "  " + right
	}
	return lipgloss.NewStyle().MaxWidth(m.width).Render(line)
}

func (m Model) listView() string {
	innerW := m.listWidth - 2
	innerH := m.listInnerHeight()
	var lines []string
	end := m.offset + innerH
	if end > len(m.visible) {
		end = len(m.visible)
	}
	for i := m.offset; i < end; i++ {
		name := m.visible[i].Name
		if i == m.cursor {
			lines = append(lines, m.styles.itemSel.Width(innerW).Render("▸ "+truncate(name, innerW-2)))
		} else {
			lines = append(lines, m.styles.item.Render("  "+truncate(name, innerW-2)))
		}
	}
	content := strings.Join(lines, "\n")
	return m.styles.border.Width(innerW).Height(innerH).Render(content)
}

func (m Model) detailView() string {
	return m.styles.border.Render(m.detail.View())
}

func (m Model) emptyDetail() string {
	if m.anyLoading() {
		return m.styles.sources.Render("gathering servers…")
	}
	return m.styles.sources.Render("no servers — check your sources or config")
}

func (m Model) renderDetail(s *inventory.Server) string {
	var b strings.Builder
	b.WriteString(m.styles.detailTitle.Render(s.Name) + "\n")
	srcs := s.Sources()
	label := "sources"
	if len(srcs) == 1 {
		label = "source"
	}
	b.WriteString(m.styles.sources.Render(label+": "+strings.Join(srcs, " · ")) + "\n\n")

	fields := s.Fields()
	keyW := 2 // gap between key and value
	for _, f := range fields {
		if n := runewidth.StringWidth(f) + 2; n > keyW {
			keyW = n
		}
	}
	for _, f := range fields {
		a := s.Attributes[f]
		b.WriteString(m.styles.fieldKey.Render(padRight(f, keyW)))
		b.WriteString(m.styles.fieldVal.Render(a.Value))
		b.WriteString("\n")
		for _, c := range s.Conflicts(f) {
			b.WriteString(m.styles.conflict.Render(fmt.Sprintf("%salso: %s (%s)", strings.Repeat(" ", keyW), c.Value, c.Source)))
			b.WriteString("\n")
		}
	}

	methods := connect.Available(s, m.cfg.Connections, m.cfg.ConnectionOrder)
	if len(methods) > 0 {
		b.WriteString("\n" + m.styles.fieldKey.Render("connect") + "\n")
		for i, mth := range methods {
			marker := "  "
			if i == 0 {
				marker = "↵ "
			}
			b.WriteString(m.styles.connectCmd.Render(fmt.Sprintf("%s%-5s %s", marker, mth.Name, mth.Command)))
			b.WriteString("\n")
		}
	}
	return b.String()
}

// helpTiers lists the footer hint from fullest to barest; footerHelp picks the
// widest that fits so a narrow terminal drops the least useful keys first.
// Arrow/hjkl movement is intentionally omitted -- it needs no telling.
var helpTiers = []string{
	"/ filter · ↵ connect · c connect method · r refresh · q quit",
	"/ filter · ↵ connect · q quit",
	"↵ connect · q quit",
}

func (m Model) footerHelp() string {
	for _, h := range helpTiers {
		if runewidth.StringWidth(h) <= m.width {
			return h
		}
	}
	return helpTiers[len(helpTiers)-1]
}

func (m Model) footerView() string {
	var s string
	switch m.mode {
	case modeFilter:
		s = m.filter.View()
	case modeMenu:
		s = m.menuView()
	default:
		s = m.styles.help.Render(m.footerHelp())
	}
	return lipgloss.NewStyle().MaxWidth(m.width).Render(s)
}

func (m Model) menuView() string {
	parts := []string{m.styles.help.Render("connect " + m.menuTarget + ":")}
	for i, mth := range m.menu {
		if i == m.menuCursor {
			parts = append(parts, m.styles.itemSel.Render(" "+mth.Name+" "))
		} else {
			parts = append(parts, m.styles.item.Render(" "+mth.Name+" "))
		}
	}
	parts = append(parts, m.styles.help.Render("· ←/→ pick · ↵ run · esc cancel"))
	return lipgloss.NewStyle().MaxWidth(m.width).Render(strings.Join(parts, " "))
}

// truncate shortens s to fit within w terminal cells, measuring by display
// width so a wide (CJK, emoji) or zero-width combining rune is counted by the
// cells it actually occupies. An overlong string is cut with a trailing "…".
func truncate(s string, w int) string {
	if w <= 0 {
		return ""
	}
	if runewidth.StringWidth(s) <= w {
		return s
	}
	return runewidth.Truncate(s, w, "…")
}

// padRight right-pads s with spaces to a display width of w, keeping at least
// one trailing space. Padding is computed by display width so wide or
// combining runes do not throw off the value column.
func padRight(s string, w int) string {
	sw := runewidth.StringWidth(s)
	if sw >= w {
		return s + " "
	}
	return s + strings.Repeat(" ", w-sw)
}
