package inputs

import (
	"strings"

	"github.com/ricochet2200/glimmer/core"
)

// PaletteItem is one pickable row: the command id, its display label, an
// optional hint (key chord, context note), and whether it is skill-backed
// (thinks before acting — its row carries a bolt icon, never silent).
//
// **invariant:** none — see CommandPalette.
type PaletteItem struct {
	ID    string
	Label string
	Hint  string
	Skill bool
}

// CommandPalette is a filter-as-you-type command picker: a text field
// over a single-select row list. Arrow keys move the highlight, Enter
// picks, Escape dismisses, clicking a row picks it immediately. Rows are
// SelectableIndicatorCard tiles (title + hint line) so a skill row's bolt
// icon and the hints render without bespoke chrome.
//
// The palette knows no registry: the consumer sets items (already
// context-filtered and recent-first) and runs the picked id. Filtering
// is case-insensitive substring over label, hint, and id, in input
// order — ranking stays the caller's business.
//
// **invariant:** filtered indexes items; highlight is in
// [0, len(filtered)) or -1 when filtered is empty. Every mutation
// (SetItems, setFilter, MoveHighlight) re-establishes it.
// **invariant:** the list's selected row always mirrors highlight, so
// paint and Pick agree on what Enter means.
type CommandPalette struct {
	*core.BaseWidget

	filter *TextInput
	list   *SelectableList

	items     []PaletteItem
	filtered  []int
	highlight int

	picked    core.Publisher[string]
	dismissed core.Publisher[struct{}]
}

// NewCommandPalette builds an empty palette with a filter field from
// Build() (the command_palette.glimmer.go declaration) and wires its
// behaviour.
func NewCommandPalette(id string) *CommandPalette {
	p := &CommandPalette{
		BaseWidget: core.NewBaseWidget(id),
		highlight:  -1,
	}
	p.Build()
	p.wire()
	return p
}

// wire resolves the widgets Build() declared — by their fixed ids — into
// the struct's fields and attaches the behaviour: refiltering, picking,
// and the navigation key handling. It runs once from NewCommandPalette.
func (p *CommandPalette) wire() {
	id := p.ID()
	p.filter = core.FindByID(p, id+".filter").(*TextInput)
	p.list = core.FindByID(p, id+".list").(*SelectableList)
	p.filter.SubscribeChanged(func(string) { p.refilter() })
	p.list.SubscribeChanged(func(ix []int) {
		if len(ix) == 0 {
			return
		}
		p.highlight = ix[0]
		p.Pick()
	})
	p.OnKeyDown = func(ev *core.KeyEvent) {
		switch ev.Key {
		case core.KeyArrowDown:
			p.MoveHighlight(1)
			ev.Handled = true
		case core.KeyArrowUp:
			p.MoveHighlight(-1)
			ev.Handled = true
		case core.KeyEnter:
			p.Pick()
			ev.Handled = true
		case core.KeyEscape:
			p.Dismiss()
			ev.Handled = true
		}
	}
}

// SetItems replaces the pickable rows and refilters.
func (p *CommandPalette) SetItems(items []PaletteItem) {
	p.items = append([]PaletteItem(nil), items...)
	p.refilter()
}

// Items returns a copy of the full item list.
func (p *CommandPalette) Items() []PaletteItem {
	return append([]PaletteItem(nil), p.items...)
}

// Filtered returns the currently visible items in order.
func (p *CommandPalette) Filtered() []PaletteItem {
	out := make([]PaletteItem, 0, len(p.filtered))
	for _, i := range p.filtered {
		out = append(out, p.items[i])
	}
	return out
}

// Highlighted returns the highlighted item's id, or "" when none.
func (p *CommandPalette) Highlighted() string {
	if p.highlight < 0 || p.highlight >= len(p.filtered) {
		return ""
	}
	return p.items[p.filtered[p.highlight]].ID
}

// SetFilter replaces the filter text (typing does this live).
func (p *CommandPalette) SetFilter(s string) {
	p.filter.SetText(s)
	p.refilter()
}

// MoveHighlight steps the highlight, clamping at the ends. No-op when
// the filtered list is empty.
func (p *CommandPalette) MoveHighlight(delta int) {
	if len(p.filtered) == 0 {
		p.highlight = -1
		return
	}
	p.highlight += delta
	if p.highlight < 0 {
		p.highlight = 0
	}
	if p.highlight >= len(p.filtered) {
		p.highlight = len(p.filtered) - 1
	}
	p.syncSelection()
}

// Pick publishes the highlighted item's id. No-op with no highlight.
func (p *CommandPalette) Pick() {
	if id := p.Highlighted(); id != "" {
		p.picked.Publish(id)
	}
}

// Dismiss publishes the dismiss signal (the host closes the dialog).
func (p *CommandPalette) Dismiss() {
	p.dismissed.Publish(struct{}{})
}

// SubscribePicked registers fn for picks (item id).
func (p *CommandPalette) SubscribePicked(fn func(string)) func() {
	return p.picked.Subscribe(fn)
}

// SubscribeDismissed registers fn for dismissals.
func (p *CommandPalette) SubscribeDismissed(fn func()) func() {
	return p.dismissed.Subscribe(func(struct{}) { fn() })
}

// refilter recomputes the visible rows from the filter text, resets the
// highlight to the top, and syncs the list.
func (p *CommandPalette) refilter() {
	q := strings.ToLower(p.filter.Text())
	p.filtered = p.filtered[:0]
	for i, it := range p.items {
		if q == "" || strings.Contains(strings.ToLower(it.Label), q) ||
			strings.Contains(strings.ToLower(it.Hint), q) ||
			strings.Contains(strings.ToLower(it.ID), q) {
			p.filtered = append(p.filtered, i)
		}
	}
	if len(p.filtered) == 0 {
		p.highlight = -1
	} else {
		p.highlight = 0
	}
	p.syncList()
}

// syncList rebuilds the list rows from the filter and mirrors the highlight.
func (p *CommandPalette) syncList() {
	opts := make([]string, 0, len(p.filtered))
	descs := make([]string, 0, len(p.filtered))
	icons := make([]string, 0, len(p.filtered))
	for _, i := range p.filtered {
		it := p.items[i]
		opts = append(opts, it.Label)
		descs = append(descs, it.Hint)
		if it.Skill {
			icons = append(icons, "bolt")
		} else {
			icons = append(icons, "")
		}
	}
	p.list.Options = opts
	p.list.Descriptions = descs
	p.list.OptionIcons = icons
	p.syncSelection()
	p.Repaint()
}

// syncSelection mirrors highlight into the list's selected row.
func (p *CommandPalette) syncSelection() {
	p.list.Selected = map[int]bool{}
	if p.highlight >= 0 && p.highlight < len(p.filtered) {
		p.list.Selected[p.highlight] = true
		p.list.SelectedIndex = p.highlight
	} else {
		p.list.SelectedIndex = -1
	}
	p.list.Repaint()
	p.Repaint()
}
