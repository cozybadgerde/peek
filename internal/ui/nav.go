package ui

import (
	"sort"
	"strings"

	"github.com/cozybadgerde/peek/internal/inventory"
)

func (m *Model) refresh() {
	m.all = m.inv.Servers()
	m.applyFilter()
	m.syncDetail()
}

func (m *Model) applyFilter() {
	q := strings.ToLower(strings.TrimSpace(m.filter.Value()))
	if q == "" {
		m.visible = m.all
	} else {
		var v []*inventory.Server
		for _, s := range m.all {
			if matches(s, q) {
				v = append(v, s)
			}
		}
		m.visible = v
	}
	if m.cursor >= len(m.visible) {
		m.cursor = len(m.visible) - 1
	}
	if m.cursor < 0 {
		m.cursor = 0
	}
	m.fixScroll()
}

func matches(s *inventory.Server, q string) bool {
	if strings.Contains(strings.ToLower(s.Name), q) {
		return true
	}
	for _, a := range s.Attributes {
		if strings.Contains(strings.ToLower(a.Value), q) {
			return true
		}
	}
	return false
}

func (m *Model) selected() *inventory.Server {
	if m.cursor < 0 || m.cursor >= len(m.visible) {
		return nil
	}
	return m.visible[m.cursor]
}

func (m *Model) moveCursor(d int) {
	m.cursor += d
	if m.cursor < 0 {
		m.cursor = 0
	}
	if m.cursor >= len(m.visible) {
		m.cursor = len(m.visible) - 1
	}
	if m.cursor < 0 {
		m.cursor = 0
	}
	m.fixScroll()
}

func (m *Model) fixScroll() {
	h := m.listInnerHeight()
	if h <= 0 {
		return
	}
	if m.cursor < m.offset {
		m.offset = m.cursor
	}
	if m.cursor >= m.offset+h {
		m.offset = m.cursor - h + 1
	}
	if m.offset < 0 {
		m.offset = 0
	}
}

func (m *Model) layout() {
	if m.width == 0 || m.height == 0 {
		return
	}
	bodyH := m.height - 2 // header + footer
	if bodyH < 5 {
		bodyH = 5
	}
	listW := m.width / 3
	if listW < 24 {
		listW = 24
	}
	if listW > 48 {
		listW = 48
	}
	detailW := m.width - listW - 1
	if detailW < 20 {
		detailW = 20
	}
	m.listWidth = listW
	m.detailWidth = detailW
	m.bodyHeight = bodyH
	m.detail.SetWidth(detailW - 2)
	m.detail.SetHeight(bodyH - 2)
	m.syncDetail()
}

func (m *Model) listInnerHeight() int { return m.bodyHeight - 2 }

// pageStep is how far a page-wise jump moves: one visible page, at least one
// row so a jump is never a no-op before the first layout.
func (m *Model) pageStep() int {
	if h := m.listInnerHeight(); h > 1 {
		return h
	}
	return 1
}

// halfPageStep is the step for a half-page jump, at least one row.
func (m *Model) halfPageStep() int {
	if h := m.pageStep() / 2; h > 1 {
		return h
	}
	return 1
}

func (m *Model) syncDetail() {
	s := m.selected()
	if s == nil {
		m.detail.SetContent(m.emptyDetail())
		return
	}
	m.detail.SetContent(m.renderDetail(s))
}

func (m Model) anyLoading() bool {
	for _, v := range m.loading {
		if v {
			return true
		}
	}
	return false
}

func (m Model) loadingNames() []string {
	var n []string
	for name, v := range m.loading {
		if v {
			n = append(n, name)
		}
	}
	sort.Strings(n)
	return n
}
