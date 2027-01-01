package inputs

import (
	"slices"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// The Board settings tab names, in the order the tabs show.
const (
	kanbanSettingsLanes = "Lanes"
	kanbanSettingsCards = "Cards"
)

// kanbanSettings is Board settings, the popover the band's gear opens: the
// title, the tabs, and Done. The Lanes tab is the lane editor
// (kanbanLaneEditor) and the Cards tab the card settings
// (kanbanCardSettings). A tab shows only while it has something to edit —
// Lanes while the board's value vocabulary is not empty, Cards while card
// fields are declared — and with one tab the tab strip is hidden and that
// tab's content shows alone. Every edit applies at once; Done, Esc or a
// click outside closes it. Its fixed part is declared in
// kanban_settings.glimmer.go.
//
// **invariant:** shown lists the available tabs (Kanban.settingsTabs) as of
// the last sync. With two, the TabView holds one tab per entry, in order,
// and the single slot is hidden and empty; with one, the TabView is hidden
// and empty and the single slot holds that tab's content; with none both
// are hidden. lanes and cards are the shown tabs' contents, nil while their
// tab is not shown.
// **invariant:** sync is idempotent: the tab contents are rebuilt only when
// the set of available tabs changes, and otherwise each re-syncs in place,
// keeping its widgets and focus.
type kanbanSettings struct {
	*Container

	board *Kanban

	tabs   *TabView
	single *Container
	done   *Button

	shown []string
	lanes *kanbanLaneEditor
	cards *kanbanCardSettings
}

// newKanbanSettings builds Board settings <id> bound to board.
func newKanbanSettings(id string, board *Kanban) *kanbanSettings {
	s := &kanbanSettings{Container: NewContainer(id), board: board}
	s.SetSelf(s)
	s.Build()
	s.wire()
	s.sync()
	return s
}

// part is the id of the settings' named part: <settings>.<name>.
func (s *kanbanSettings) part(name string) string { return s.ID() + "." + name }

// wire resolves the parts Build declared and subscribes Done and Esc.
func (s *kanbanSettings) wire() {
	s.tabs = core.FindByID(s, s.part("tabs")).(*TabView)
	s.single = core.FindByID(s, s.part("single")).(*Container)
	s.done = core.FindByID(s, s.part("done")).(*Button)
	s.done.SubscribeClicked(func() { s.board.CloseSettings() })
	s.OnKeyDown = func(ev *core.KeyEvent) {
		if ev.Key == core.KeyEscape {
			s.board.CloseSettings()
			ev.Handled = true
		}
	}
}

// Measure reports the settings' natural size, capped to the board's laid-out
// width and height (less the popover paper's padding), so the popover never
// outgrows the board; the Lanes tab's row scrolls instead.
func (s *kanbanSettings) Measure(c render.Constraints) render.Size {
	b := s.board.Bounds()
	if b.W > 0 && (c.MaxW <= 0 || c.MaxW > b.W) {
		c.MaxW = b.W
	}
	sz := s.Container.Measure(c)
	if b.W > 0 && sz.W > b.W {
		sz.W = b.W
	}
	if maxH := b.H - 2*DropdownPaperPadY(); b.H > 0 && sz.H > maxH {
		sz.H = max(0, maxH)
	}
	return sz
}

// sync re-arranges the tabs when the set the board offers changed, then
// brings each shown tab in line with the board.
func (s *kanbanSettings) sync() {
	if want := s.board.settingsTabs(); !slices.Equal(want, s.shown) {
		s.arrange(want)
	}
	if s.lanes != nil {
		s.lanes.sync()
	}
	if s.cards != nil {
		s.cards.sync()
	}
}

// arrange rebuilds the tab contents for want: in the TabView when there are
// two, alone in the single slot when there is one. The tab that was active
// stays active when it is still offered. Inside the TabView a tab's content
// is inset Space(2) on every side from the TabView's content surface; alone
// it takes no padding, so it shares the title's left edge.
func (s *kanbanSettings) arrange(want []string) {
	active := s.ActiveTab()
	for s.tabs.RailLen() > 0 {
		s.tabs.RemoveTab(0)
	}
	for _, ch := range slices.Clone(s.single.Children()) {
		s.single.RemoveChild(ch)
	}
	s.lanes, s.cards = nil, nil
	// Each pane is the tab's widget and the Container it embeds.
	type pane struct {
		w core.Widget
		c *Container
	}
	panes := make([]pane, 0, len(want))
	for _, name := range want {
		switch name {
		case kanbanSettingsLanes:
			s.lanes = newKanbanLaneEditor(s.part("lanes"), s.board)
			panes = append(panes, pane{s.lanes, s.lanes.Container})
		case kanbanSettingsCards:
			s.cards = newKanbanCardSettings(s.part("cards"), s.board)
			panes = append(panes, pane{s.cards, s.cards.Container})
		}
	}
	s.shown = want
	setVisibleIfChanged(s.tabs, len(want) > 1)
	setVisibleIfChanged(s.single, len(want) == 1)
	switch len(want) {
	case 0:
	case 1:
		panes[0].c.SetStretch(1, 1)
		s.single.AddChild(panes[0].w)
	default:
		in := theme.Active().Tokens.Space(theme.InsetUnitSm)
		for i, name := range want {
			panes[i].c.SetStyle(&render.Style{Padding: render.Box{Left: in, Top: in, Right: in, Bottom: in}})
			panes[i].c.SetStretch(1, 1)
			s.tabs.AddTab(name, panes[i].w)
		}
		s.selectTab(active)
	}
	s.Repaint()
}

// ActiveTab is the name of the tab showing, "" with none.
func (s *kanbanSettings) ActiveTab() string {
	switch len(s.shown) {
	case 0:
		return ""
	case 1:
		return s.shown[0]
	}
	if i := s.tabs.Active(); i >= 0 && i < len(s.shown) {
		return s.shown[i]
	}
	return s.shown[0]
}

// selectTab shows tab name when it is offered; otherwise it leaves the
// active tab as it is.
func (s *kanbanSettings) selectTab(name string) {
	i := slices.Index(s.shown, name)
	if i < 0 || len(s.shown) < 2 || s.tabs.Active() == i {
		return
	}
	s.tabs.Select(i)
}

// settingsTabs lists the Board settings tabs that have something to edit,
// in tab order: Lanes while the value vocabulary is not empty, Cards while
// card fields are declared.
func (kb *Kanban) settingsTabs() []string {
	var out []string
	if len(kb.values) > 0 {
		out = append(out, kanbanSettingsLanes)
	}
	if len(kb.cardFields) > 0 {
		out = append(out, kanbanSettingsCards)
	}
	return out
}

// SettingsAvailable reports whether Board settings can be offered: true
// exactly while the value vocabulary is not empty or card fields are
// declared, so at least one tab has something to edit.
func (kb *Kanban) SettingsAvailable() bool { return len(kb.settingsTabs()) > 0 }

// syncSettings brings the band's gear and open Board settings in line with
// the vocabularies, the shown lanes and the card layout. The gear shows only
// while SettingsAvailable; when nothing is left to edit Board settings
// closes.
func (kb *Kanban) syncSettings() {
	setVisibleIfChanged(kb.settingsBtn, kb.SettingsAvailable())
	if !kb.SettingsAvailable() {
		kb.CloseSettings()
	}
	if kb.settings != nil {
		kb.settings.sync()
	}
	kb.Repaint()
}

// OpenSettings opens Board settings in a Popover anchored to the band's
// gear, on the first available tab. No-op while nothing can be edited or
// while it is open, and in the click whose press on the gear closed it.
// Exported for tests and the widget-shots tooling; the gear calls it. Opening
// edits nothing and saves nothing.
func (kb *Kanban) OpenSettings() {
	kb.drainLayout()
	id := kb.ID() + ".settings.pop"
	if !kb.SettingsAvailable() || kb.settingsPop != nil || PopoverClosedByPress(id, kb.settingsBtn) {
		return
	}
	st := newKanbanSettings(kb.ID()+".settings", kb)
	pop := NewPopover(id, kb.settingsBtn, st)
	pop.Fixed = true
	pop.SetOnDismiss(func() {
		kb.settingsPop = nil
		kb.settings = nil
		core.FireUnmount(pop)
	})
	kb.settings, kb.settingsPop = st, pop
	pop.Show()
}

// OpenSettingsTab opens Board settings (when it is closed) and shows tab
// name ("Lanes" or "Cards") when that tab is offered; otherwise the tab
// showing stays. For tests and shots.
func (kb *Kanban) OpenSettingsTab(name string) {
	kb.OpenSettings()
	if kb.settings != nil {
		kb.settings.selectTab(name)
	}
}

// CloseSettings closes Board settings, if it is open.
func (kb *Kanban) CloseSettings() {
	if kb.settingsPop == nil {
		return
	}
	pop := kb.settingsPop
	kb.settingsPop, kb.settings = nil, nil
	pop.Dismiss()
}

// DrawSettingsOverlay paints the open Board settings popover. In a live app
// the popup layer paints it, so this exists only for render paths with no
// popup layer (cmd/widget-shots), the way Tree.DrawSavedFilterOverlay does.
// A no-op while it is closed.
func (kb *Kanban) DrawSettingsOverlay(s canvas.Surface) {
	if kb.settingsPop != nil {
		kb.settingsPop.Draw(s)
	}
}
