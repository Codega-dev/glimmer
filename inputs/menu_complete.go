package inputs

import (
	"github.com/ricochet2200/glimmer/menus"
	"github.com/ricochet2200/glimmer/render"
)

// Complete mode turns the menu into a filter-as-you-type completion popup:
// the host feeds keystrokes to SetFilter, steps the highlight with
// MoveHighlight, and commits with PickHighlighted. It backs chat
// slash-command completion and anywhere else a popup completes the text
// the user is typing.
//
// **invariant:** highlight is a valid visible-row index, or -1 when the
// filter matches nothing. SetFilter, SetItems and MoveHighlight re-establish
// it; the list's selection mirrors it after every mutation.

// SetComplete switches complete mode. Best set before opening (the
// "Complete" catalog variant pins it); flipping while open rebuilds the
// rows in place.
func (m *Menu) SetComplete(v bool) {
	if m.Complete == v {
		return
	}
	m.Complete = v
	m.filter = ""
	m.highlight = 0
	if m.pop != nil {
		m.rebuildOpen()
	}
	m.Repaint()
}

// SetItems replaces the items, refilters, and rebuilds an open popup.
func (m *Menu) SetItems(items []menus.MenuItem) {
	m.Items = append([]menus.MenuItem(nil), items...)
	m.resetHighlight()
	if m.pop != nil {
		m.rebuildOpen()
	}
}

// SetFilter narrows the popup to labels containing q (case-insensitive),
// resets the highlight to the top match, and rebuilds an open popup. The
// empty query matches everything.
func (m *Menu) SetFilter(q string) {
	m.filter = q
	m.resetHighlight()
	if m.pop != nil {
		m.rebuildOpen()
	}
}

// MatchCount reports how many rows the current filter shows.
func (m *Menu) MatchCount() int {
	return len(m.visibleIndexes())
}

// MoveHighlight steps the highlight, clamped to the matches, and scrolls an
// open popup so that the highlighted row is in view. No-op with no matches.
func (m *Menu) MoveHighlight(delta int) {
	n := len(m.visibleIndexes())
	if n == 0 {
		m.highlight = -1
		return
	}
	m.highlight += delta
	if m.highlight < 0 {
		m.highlight = 0
	}
	if m.highlight >= n {
		m.highlight = n - 1
	}
	m.syncHighlight()
	if m.pop != nil {
		m.content.scrollToRow(m.highlight)
	}
}

// PickHighlighted runs the highlighted row's OnClick (which closes the
// menu). No-op with no highlight — the host hides the popup instead.
func (m *Menu) PickHighlighted() {
	if m.highlight < 0 || m.content == nil {
		return
	}
	vis := m.content.list.VisibleNodes()
	if m.highlight >= len(vis) {
		return
	}
	m.activate(vis[m.highlight])
}

// resetHighlight parks the highlight on the top match, or -1 when empty.
func (m *Menu) resetHighlight() {
	if len(m.visibleIndexes()) == 0 {
		m.highlight = -1
		return
	}
	m.highlight = 0
}

// rebuildOpen gives an open popup its rows anew after a filter or item change
// and reflows the paper around them. The rows start at the top, and a submenu,
// which belongs to a row that may be gone, closes.
func (m *Menu) rebuildOpen() {
	m.closeSubmenu()
	m.fillContent()
	m.content.scrollY = 0
	m.pop.MinWidth = m.measuredWidth()
	m.pop.Layout(render.Rect{})
}
