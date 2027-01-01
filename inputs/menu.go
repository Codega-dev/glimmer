package inputs

import (
	"context"

	"github.com/ricochet2200/glimmer/action"
	"github.com/ricochet2200/glimmer/theme"
	"strconv"
	"strings"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/menus"
	"github.com/ricochet2200/glimmer/render"
)

// Menu is a popup list of MenuItems hosted in a Popover on the
// hit-tested popup layer — the List-based successor to menus.Menu. Items
// render as List rows (label + leading icon + Disabled dimming + blank-label
// separators); row hover, single-click activation, and scrolling come from the
// List, and anchoring / flip / click-outside-dismiss come from the Popover.
// This replaces the older overlay-layer + dispatch.CaptureMouse mechanism with
// the same popup-layer model the dropdowns and pickers use.
//
// **invariant:** pop is non-nil exactly while the menu is open; the popover's
// OnDismiss hook (click-outside) and Hide both clear it.
//
// **invariant:** the error line (SetErrorText) is never a List row: it never
// enters rows, VisibleNodes, visibleIndexes, activate, indexOfKey or Complete
// highlighting, so it has no hover wash, no selection, no activation, no
// disabled dimming and no keyboard highlight.
type Menu struct {
	*core.BaseWidget
	Items []menus.MenuItem
	// Size selects the row density: Regular (28px rows) or Dense (22px rows,
	// MUI dense MenuList). Zero value MenuRegular.
	Size MenuSize
	// MenuBarTitle is the strip label used when this menu is added to a
	// MenuBar (the top-level menu name). Unused for standalone popup menus.
	MenuBarTitle string
	// Complete turns the menu into a filter-as-you-type completion popup:
	// SetFilter narrows the rows by substring, MoveHighlight steps the
	// highlight, and PickHighlighted runs the highlighted item. Hosts
	// (chat slash-commands) drive it from their own text field. Zero
	// value is the plain popup menu.
	Complete bool

	// errorText is the error supporting line shown beneath the rows ("" = none).
	errorText string

	content *dropdownList
	pop     *Popover

	// reg is the action registry action items resolve against, set via
	// SetActions. Nil keeps every item literal, exactly as before.
	reg *action.Registry
	// openStart is the widget the current open menu resolved its action
	// items from (the ShowAnchored anchor, or the focused widget for a
	// Show-at-point open); action picks run from it. openRows is the
	// effective row list while open: authored items with resolved action
	// labels/icons/chords applied, unresolvable rows omitted, stray
	// separators collapsed. Both are valid only while pop != nil.
	openStart core.Widget
	openRows  []menus.MenuItem

	// filter is the Complete-mode query; highlight is the selected
	// visible-row index (-1 when nothing matches).
	filter    string
	highlight int

	// parent is the menu that opened this one as a submenu (nil for a
	// root menu). A leaf pick closes the whole chain through it.
	parent *Menu
	// isSub marks a submenu open: it anchors to the parent row with
	// Placement PopoverEnd instead of dropping below an anchor.
	isSub bool
	// sub is the currently open submenu (at most one per menu level)
	// and subRow its row index in openRows (-1 when none).
	sub    *Menu
	subRow int
	// hoverRow is the visible row index under the pointer (-1 when none)
	// and hoverFrames how many consecutive Updates it has stayed there —
	// the hover-intent delay before a submenu opens or closes.
	hoverRow    int
	hoverFrames int
	// rowAnchor is the submenu's anchor: a zero-content widget spanning
	// the parent paper's full row width, kept in sync every Update the
	// way Menu.Show anchors at a point.
	rowAnchor *core.BaseWidget
	// prevFocus is the widget that held keyboard focus when a plain menu
	// opened; Hide restores it.
	prevFocus core.Widget
}

// MenuSize selects the menu row density. Mirrors MUI's dense MenuList:
// Regular is the default 28px row; Dense shrinks rows to 22px.
type MenuSize int

const (
	// MenuRegular is the default 28px row height.
	MenuRegular MenuSize = iota
	// MenuDense shrinks rows to 22px (MUI dense MenuList).
	MenuDense
)

// NewMenu builds a popup menu over items. Call ShowAnchored (drop beneath a
// widget) or Show (open at a point) to reveal it; click-outside or Hide closes.
func NewMenu(id string, items []menus.MenuItem) *Menu {
	m := &Menu{BaseWidget: core.NewBaseWidget(id), Items: append([]menus.MenuItem(nil), items...), subRow: -1, hoverRow: -1}
	m.SetSelf(m)
	return m
}

const (
	popupMenuRowHMult      = theme.RowUnitDense
	popupMenuRowHDenseMult = 5.5
	popupMenuMinWidthMult  = 28
	// popupMenuMaxWidth() caps how wide a menu grows for a long label. Past this
	// the row ellipsises (…) and a hover tooltip carries the full text — the
	// Material 3 / MUI / Ant Design pattern. 280dp ≈ Space(70); a menu that needs more
	// than that is nearly always a data value that belongs in a tooltip, not a
	// paper wide enough to crowd the trigger.
	popupMenuMaxWidthMult = 70
)

func (m *Menu) rowHeight() int {
	if m.effectiveSize() == MenuDense {
		return popupMenuRowHDense()
	}
	return popupMenuRowH()
}

// effectiveSize returns the density layout paints.
func (m *Menu) effectiveSize() MenuSize {
	return m.Size
}

// SetSize switches the row density.
func (m *Menu) SetSize(s MenuSize) {
	m.Size = s
	m.Repaint()
}

// SetErrorText sets the error supporting line: a wrapped error-coloured
// message with an error icon beneath the rows, like TextInput.SetErrorText.
// It is not a row (see the Menu invariant). It takes effect on the next open;
// on an open menu it is a no-op until then — the host closes and reopens the
// menu when the error changes. "" removes the line.
func (m *Menu) SetErrorText(s string) { m.errorText = s }

// ErrorText returns the error supporting line text ("" = none).
func (m *Menu) ErrorText() string { return m.errorText }

// SetActions installs the action registry action items resolve against.
// Each time the menu opens, an item with an ActionID resolves from the
// menu's anchor widget (the focused widget for a Show-at-point open): a
// resolved item shows the action's Label and Icon with the bound chord's
// text in the detail position and runs through the registry when picked;
// an unresolved item, or one whose action needs a required parameter, is
// omitted. An explicit Label, IconName or Detail on the item wins over the
// action's. Nil restores plain literal rows.
func (m *Menu) SetActions(reg *action.Registry) {
	m.reg = reg
}

// rows returns the effective row list: the resolved rows once an open has
// computed them, the authored Items otherwise. It must not gate on pop:
// buildContent reads the rows before the popover exists.
func (m *Menu) rows() []menus.MenuItem {
	if m.openRows != nil {
		return m.openRows
	}
	return m.Items
}

// resolveRows builds the effective row list for an open starting at start.
// Without a registry every ActionID item stays a literal row, exactly as
// before. Otherwise every ActionID item looks up the registry's Available
// actions from start: an unresolved action (no enabled handler from here,
// so a sealed scope hides application-wide actions too) or one with a
// required parameter drops the row; a resolved one fills Label/Icon from
// the action and Detail from the bound chord's text unless the item sets
// them explicitly. Children resolve recursively from the same start
// widget: a submenu row whose children all resolve away is dropped (its
// OnClick and ActionID are ignored — picking it opens the submenu).
// Leading, trailing and doubled blank-label separators left behind by
// omissions collapse away, so the popup never opens on a rule or a gap.
func (m *Menu) resolveRows(start core.Widget) []menus.MenuItem {
	var avail map[string]action.Action
	if m.reg != nil {
		avail = map[string]action.Action{}
		for _, a := range m.reg.Available(start) {
			avail[a.ID] = a
		}
	}
	dropped := false
	out := m.resolveChildren(m.Items, avail, &dropped)
	if m.reg != nil || dropped {
		return collapseSeparators(out)
	}
	return out
}

// resolveChildren resolves one item list against the registry snapshot:
// separators pass through, submenu rows resolve their children (dropping
// the row when none survive), ActionID rows resolve like before. out is
// freshly built, so callers may collapse it in place.
func (m *Menu) resolveChildren(items []menus.MenuItem, avail map[string]action.Action, dropped *bool) []menus.MenuItem {
	out := make([]menus.MenuItem, 0, len(items))
	for _, it := range items {
		if it.Label == "" && it.ActionID == "" {
			// Blank label and no action = separator (no children). An
			// ActionID row with no Label is not one: it takes the action's
			// Label below.
			out = append(out, it)
			continue
		}
		if len(it.Items) > 0 {
			kids := collapseSeparators(m.resolveChildren(it.Items, avail, dropped))
			if len(kids) == 0 {
				*dropped = true
				continue // every child resolved away: drop the submenu row
			}
			eff := it
			eff.Items = kids
			out = append(out, eff)
			continue
		}
		if it.ActionID == "" || m.reg == nil {
			out = append(out, it)
			continue
		}
		a, ok := avail[it.ActionID]
		if !ok || hasRequiredParam(a) {
			*dropped = true
			continue
		}
		eff := it
		if eff.Label == "" {
			eff.Label = a.Label
		}
		if eff.IconName == "" {
			eff.IconName = a.Icon
		}
		if eff.Detail == "" {
			if c, ok := m.reg.ChordFor(a.ID); ok {
				eff.Detail = c.String()
			}
		}
		out = append(out, eff)
	}
	return out
}

// collapseSeparators drops blank-label rows that end up first, last or
// doubled, keeping a single rule between visible rows.
func collapseSeparators(items []menus.MenuItem) []menus.MenuItem {
	out := items[:0]
	for _, it := range items {
		if it.Label == "" {
			if len(out) == 0 || out[len(out)-1].Label == "" {
				continue
			}
		}
		out = append(out, it)
	}
	for len(out) > 0 && out[len(out)-1].Label == "" {
		out = out[:len(out)-1]
	}
	return out
}

// IsOpen reports whether the menu is currently shown.
func (m *Menu) IsOpen() bool { return m.pop != nil }

// measuredWidth is the paper width: the content's natural width (measured
// through the real row geometry, so it never clips its labels), floored to
// popupMenuMinWidth() so a one-short-item menu still presents a comfortable
// target and capped at popupMenuMaxWidth() so one long value can't stretch the
// paper across the screen — past the cap rows ellipsise and a tooltip carries
// the full text. Requires buildContent to have run.
func (m *Menu) measuredWidth() int {
	w := m.content.naturalWidth()
	if w < popupMenuMinWidth() {
		w = popupMenuMinWidth()
	}
	// The error line wraps, so it should wrap at the widest paper a menu ever
	// gets rather than at the one-short-item minimum.
	if m.errorText != "" {
		w = popupMenuMaxWidth()
	}
	if w > popupMenuMaxWidth() {
		w = popupMenuMaxWidth()
	}
	return w
}

// visibleIndexes lists the item indexes the popup shows, in order: every
// item normally, or the substring matches when Complete has a filter.
func (m *Menu) visibleIndexes() []int {
	if !m.Complete || strings.TrimSpace(m.filter) == "" {
		out := make([]int, 0, len(m.rows()))
		for i := range m.rows() {
			out = append(out, i)
		}
		return out
	}
	q := strings.ToLower(m.filter)
	out := []int{}
	for i, it := range m.rows() {
		if strings.Contains(strings.ToLower(it.Label), q) {
			out = append(out, i)
		}
	}
	return out
}

// buildContent builds the dropdown List the popup shows and fills it with the
// current rows, with OnNodeActivate wired to run a picked item's OnClick.
func (m *Menu) buildContent() {
	m.content = newDropdownList(m.ID() + "_content")
	l := m.content.list
	// A label wider than the capped paper (popupMenuMaxWidth()) reads as
	// "Configure lo…" rather than a hard cut; a hover tooltip carries the full
	// text (the MUI / Ant Design truncation pattern).
	l.CellTruncate = TruncateEllipsis
	m.content.rowTooltips = true
	l.activateOnClick = true // single-click a row runs the item
	l.SubscribeActivated(func(ev RowActivated) { m.activate(ev.Node) })
	// Plain menus own their keys: the wrapper handles submenu Left /
	// Right / Enter / Space / Escape first and falls through to the
	// List's own Up / Down / Home / End / Enter handling for the rest.
	// Complete mode keeps its host-driven keys, untouched.
	prevKey := l.OnKeyDown
	l.OnKeyDown = func(ev *core.KeyEvent) {
		if !m.Complete && m.HandleKey(ev) {
			ev.Handled = true
			return
		}
		if prevKey != nil {
			prevKey(ev)
		}
	}
	m.fillContent()
}

// fillContent gives the dropdown List the rows of the current Items: a
// blank-label item becomes a non-interactive separator row; every other item
// becomes a row carrying its label, leading icon, and Disabled state. Rows are
// keyed by item index ("item#i"); separators take keys too so order is stable —
// activate resolves the live node back to its index through the key.
//
// **invariant:** an open popup is refilled in place, never given another List:
// the List it was opened with is the one on screen, under the pointer and, in a
// plain menu, in focus.
func (m *Menu) fillContent() {
	// Refresh the effective rows from the live Items every time the popup
	// is (re)filled: SetItems replaces Items while open, and resolution must
	// follow. The start widget stays the open-time anchor.
	m.openRows = m.resolveRows(m.openStart)
	m.content.SetRowHeight(m.rowHeight())
	l := m.content.list
	idx := m.visibleIndexes()
	// When any visible non-separator item carries an icon, rows without one
	// reserve an empty slot of the same width so every label shares one left
	// edge. Recomputed on every rebuild, so the flag follows the current
	// items; a menu with no icons anywhere keeps today's exact layout.
	anyIcon := false
	for _, i := range idx {
		if it := m.rows()[i]; it.Label != "" && it.IconName != "" {
			anyIcon = true
			break
		}
	}
	l.alignLeadingIcons = anyIcon
	items := make([]Row, 0, len(idx))
	for _, i := range idx {
		it := m.rows()[i]
		if it.Label == "" { // blank label = separator (Disabled so it's non-interactive)
			items = append(items, Row{Key: RowKey("item#" + strconv.Itoa(i)), Separator: true, Disabled: true})
			continue
		}
		row := Row{Key: RowKey("item#" + strconv.Itoa(i)), Label: it.Label, Icon: it.IconName, Detail: it.Detail, Disabled: it.Disabled}
		if !m.Complete && len(it.Items) > 0 {
			// A submenu row paints the trailing chevron cell; picking
			// it opens the submenu (activate) instead of running a click.
			// A control cell sizes its row from the cell alone (no row
			// padding is added), so floor it at the single-line row
			// height: the chevron row then matches plain rows exactly,
			// while a two-line (Detail) submenu row still grows past it.
			subCell := newMenuSubmenuCell(m.ID()+"_sub"+strconv.Itoa(i), it, l.alignLeadingIcons)
			subCell.Base().Hints.Min.H = l.RowHeightPx()
			row.Cells = []core.Widget{subCell}
			row.Detail = "" // the chevron cell paints its own lines
		} else if it.Initials != "" && it.IconName == "" {
			// A control cell sizes its row from the cell alone, so floor
			// it at the single-line row height (as the submenu branch
			// does): a one-line Initials row then matches plain rows
			// exactly, while a two-line (Detail) avatar row still grows
			// past it.
			avCell := newMenuAvatarCell(m.ID()+"_av"+strconv.Itoa(i), it)
			avCell.Base().Hints.Min.H = l.RowHeightPx()
			row.Cells = []core.Widget{avCell}
			row.Detail = "" // the avatar cell paints its own second line
		}
		items = append(items, row)
	}
	l.SetSource(&SliceSource[Row]{
		Items: items,
		Key:   func(r Row) RowKey { return r.Key },
		Row:   func(r Row) Row { return r },
	})
	if m.Complete {
		m.syncHighlight()
	}
}

// syncHighlight selects the highlighted visible row so paint and Pick agree.
// Complete mode only: plain popups keep no selection. No-op with no content
// (pre-open) or no matches.
func (m *Menu) syncHighlight() {
	if m.content == nil {
		return
	}
	m.content.list.ClearSelection()
	if m.highlight < 0 {
		return
	}
	if vis := m.content.list.VisibleNodes(); m.highlight < len(vis) {
		m.content.list.Select(vis[m.highlight])
	}
}

// activate runs the activated row: a submenu row opens its submenu at
// once (its OnClick and ActionID are ignored, and a Disabled submenu row
// never reaches here through the List's guard — the check keeps the
// contract local); an action row runs through the registry from the
// widget the menu opened for; a literal row runs its OnClick. A leaf pick
// closes the whole chain, submenu first, then every parent. Disabled
// items keep the menu open (MUI behaviour).
func (m *Menu) activate(n *TreeNode) {
	i, ok := m.indexOfKey(m.content.list.RowKeyOf(n))
	if !ok {
		return
	}
	it := m.rows()[i]
	if it.Disabled {
		return
	}
	if !m.Complete && len(it.Items) > 0 {
		m.openSubmenu(i, false)
		return
	}
	if it.ActionID != "" && m.reg != nil {
		_, _ = m.reg.Run(context.Background(), m.openStart, it.ActionID, action.EmptyArgs())
		m.closeChain()
		return
	}
	if it.OnClick != nil {
		it.OnClick()
	}
	m.closeChain()
}

// closeChain closes the whole menu chain from a leaf pick: the submenu,
// then every parent. Closing the root cascades (Hide closes the open
// submenu first), so one call shuts every paper.
func (m *Menu) closeChain() {
	root := m
	for root.parent != nil {
		root = root.parent
	}
	root.Hide()
}

// indexOfKey resolves a row key ("item#i" as issued by buildContent) back
// to its effective row index. Anything else is a foreign row and misses.
func (m *Menu) indexOfKey(key RowKey) (int, bool) {
	s, ok := strings.CutPrefix(string(key), "item#")
	if !ok {
		return 0, false
	}
	i, err := strconv.Atoi(s)
	if err != nil || i < 0 || i >= len(m.rows()) {
		return 0, false
	}
	return i, true
}

// ShowAnchored opens the menu beneath anchor on the popup layer (the button /
// kebab that triggered it). Action items resolve from anchor. No-op when
// anchor is nil, and when the press being handled has just closed this menu
// under the same anchor: a second press on the control that opened a menu closes
// it. Completion popups (Complete) are not opened by a press and do open again.
func (m *Menu) ShowAnchored(anchor core.Widget) {
	if anchor == nil {
		return
	}
	m.openWith(anchor, anchor)
}

// Show opens the menu with its top-left at p — the right-click / MenuBar path.
// A point is modelled as a zero-size anchor so the shared Popover placement
// (anchor-bottom, flip-above, clamp) applies uniformly. With no anchor widget
// to resolve from, action items resolve from the focused widget instead.
func (m *Menu) Show(p render.Point) {
	a := core.NewBaseWidget(m.ID() + "_anchor")
	a.SetBounds(render.Rect{X: p.X, Y: p.Y, W: 0, H: 0})
	m.openWith(a, nil)
}

// popID names the menu's popover. Some hosts build a menu anew for each opening;
// its name is what stays.
func (m *Menu) popID() string { return m.ID() + "_pop" }

func (m *Menu) openWith(anchor core.Widget, start core.Widget) {
	if m.pop != nil {
		return
	}
	// Not for a submenu: all rows of a menu share one anchor, and a click on a
	// row opens its submenu whichever was open.
	if !m.Complete && !m.isSub && PopoverClosedByPress(m.popID(), anchor) {
		return
	}
	if start == nil {
		start = dispatch.Focused()
	}
	m.openStart = start
	m.sub = nil
	m.subRow = -1
	m.hoverRow = -1
	m.hoverFrames = 0
	m.buildContent()
	var body core.Widget = m.content
	if m.errorText != "" {
		body = newMenuBody(m.ID()+"_body", m.content, newMenuErrorLine(m.ID()+"_error", m.errorText, m.content.list.cellPad()), m.measuredWidth())
	}
	pop := NewPopover(m.popID(), anchor, body)
	if m.isSub {
		pop.Placement = PopoverEnd
	}
	// A menu is a scrollable List: when it's too tall to fit below the anchor
	// the Popover flips it above (the roomier side) and, if it still overflows,
	// caps it to the available height so the List scrolls — instead of running
	// off-screen. (Fixed is for genuinely fixed-size pickers like the calendar,
	// which must not crop; a long field/action list is not one.)
	pop.MinWidth = m.measuredWidth()
	pop.SetOnDismiss(func() { m.handleDismiss() })
	m.pop = pop
	// The Menu floats beside the popup layer rather than in it, so the
	// per-frame Update walk (which reaches popups through popup.Widgets)
	// cannot see it — the popover's OnUpdate hook carries it there for
	// the hover-intent delay.
	pop.OnUpdate = func() { m.Update() }
	pop.Show()
	pop.Layout(render.Rect{}) // lay content+List into the body before the first Draw
	if !m.Complete {
		// A plain menu takes keyboard focus on open (the List's Up /
		// Down / Home / End / Enter keys drive it from here); Hide
		// restores what was focused. Complete mode leaves focus to
		// its host field.
		m.prevFocus = dispatch.Focused()
		dispatch.SetFocus(m.content.list)
	}
}

// OpenForShot opens the menu for a picture tool at the resting open
// frame, anchored at a point that keeps the whole menu inside the shot
// box. It uses Show, the same call live code uses.
func (m *Menu) OpenForShot(screenW, screenH int) {
	if m.pop != nil {
		return
	}
	// Anchor at the top-left with room below: the Popover flips above
	// only when there is no room below, so a 12px anchor keeps the menu
	// in the shot box for ordinary row counts.
	m.Show(render.Point{X: 12, Y: 12})
	if m.pop != nil {
		m.pop.screenW, m.pop.screenH = screenW, screenH
	}
}

var _ catalog.ShotOpener = (*Menu)(nil)

// Hide closes the menu (idempotent), its open submenu first, and restores
// the focus the open stole (plain menus only — Complete never took it).
// Click-outside dismissal runs handleDismiss directly instead of Hide;
// both paths share the same cleanup.
func (m *Menu) Hide() {
	m.closeSubmenu()
	if m.pop == nil {
		return
	}
	m.pop.Dismiss() // fires handleDismiss synchronously: clears + restores focus
	if m.pop != nil {
		// No popup layer held the popover (headless harnesses, shots), so
		// Dismiss never called back: run the shared cleanup here, so Hide
		// always leaves the menu closed.
		m.handleDismiss()
	}
}

// handleDismiss is the popover's OnDismiss path: the single close cleanup
// for system-driven dismissal (click-outside) and Hide alike. It drops the
// open state and gives keyboard focus back to the widget that held it when
// a plain menu opened — unless focus has since moved elsewhere (a click
// that dismissed the menu focuses its own target), in which case it leaves
// the new focus alone. Complete mode never took focus, so it keeps it.
func (m *Menu) handleDismiss() {
	m.pop = nil
	m.openRows = nil
	m.openStart = nil
	if m.Complete {
		return
	}
	f := dispatch.Focused()
	if f == nil || m.ownsFocus(f) {
		dispatch.SetFocus(m.prevFocus)
	}
	m.prevFocus = nil
}

// ownsFocus reports whether f is in one of the menu chain's content lists —
// the root's and any open submenu's: the list itself, or the label of a row, which
// a press focuses. So a dismiss only steals focus back when it never left the
// menu.
func (m *Menu) ownsFocus(f core.Widget) bool {
	for mm := m; mm != nil; mm = mm.sub {
		if mm.content == nil {
			continue
		}
		for w := f; w != nil; w = w.Parent() {
			if w == core.Widget(mm.content.list) {
				return true
			}
		}
	}
	return false
}

// Update counts the hover-intent delay: while the pointer rests on a
// submenu row for MotionDurationMedium frames the submenu opens; when the
// hot row moves to another parent row and stays there for the same delay
// while the pointer is not over the submenu paper, the submenu closes
// (and the new row's opens if it is a submenu row). Runs every frame via
// the popover's OnUpdate hook; tests drive it directly. Complete menus
// never carry submenus, so they return at once.
func (m *Menu) Update() {
	m.BaseWidget.Update()
	if m.Complete || m.pop == nil || m.content == nil {
		return
	}
	if m.sub != nil {
		m.syncRowAnchor(m.subRow)
	}
	l := m.content.list
	hot := -1
	if n := l.hot; n != nil {
		hot = l.indexOf(n)
	}
	if hot != m.hoverRow {
		m.hoverRow = hot
		m.hoverFrames = 1 // the sighting itself counts as the first frame
	} else if hot >= 0 {
		m.hoverFrames++
	}
	delay := theme.Active().Tokens.MotionDurationMedium
	if delay <= 0 {
		delay = 15 // the M3 medium value, in frames at 60fps
	}
	if hot >= 0 && hot < len(m.openRows) && m.hoverFrames >= delay {
		if it := m.openRows[hot]; len(it.Items) > 0 && !it.Disabled {
			if m.sub == nil || m.subRow != hot {
				m.openSubmenu(hot, false)
			}
			return
		}
	}
	if m.sub != nil && hot >= 0 && hot != m.subRow && m.hoverFrames >= delay {
		if m.sub.content == nil || m.sub.content.list.hot == nil {
			m.closeSubmenu()
		}
	}
}

// openSubmenu opens the submenu for openRows[row] beside the parent row.
// In non-Complete menus visible indexes are open-row indexes, so row
// addresses both. byKeyboard moves focus into the submenu and parks the
// cursor on its first row. No-op when Complete, closed, out of range, or
// for a leaf or Disabled row — and when that row is already open (a
// repeated click or hover tick keeps it, it does not rebuild it).
func (m *Menu) openSubmenu(row int, byKeyboard bool) {
	if m.Complete || m.pop == nil || row < 0 || row >= len(m.openRows) {
		return
	}
	if it := m.openRows[row]; len(it.Items) == 0 || it.Disabled {
		return
	}
	if m.sub != nil {
		if m.subRow == row {
			if byKeyboard {
				m.sub.focusFirstRow()
			}
			return
		}
		m.closeSubmenu()
	}
	sub := NewMenu(m.ID()+"_sub", m.openRows[row].Items)
	sub.parent = m
	sub.isSub = true
	sub.Size = m.Size
	sub.reg = m.reg
	if m.rowAnchor == nil {
		m.rowAnchor = core.NewBaseWidget(m.ID() + "_rowanchor")
	}
	m.syncRowAnchor(row)
	sub.openWith(m.rowAnchor, m.openStart)
	if sub.pop != nil {
		prev := sub.pop.onDismiss
		sub.pop.SetOnDismiss(func() {
			if prev != nil {
				prev()
			}
			if m.sub == sub {
				m.sub = nil
				m.subRow = -1
			}
		})
	}
	m.sub = sub
	m.subRow = row
	if byKeyboard {
		sub.focusFirstRow()
	}
}

// closeSubmenu closes the open submenu, if any.
func (m *Menu) closeSubmenu() {
	if m.sub == nil {
		return
	}
	sub := m.sub
	m.sub = nil
	m.subRow = -1
	sub.Hide()
}

// syncRowAnchor keeps the submenu anchor on the visible row: the full
// parent-paper width at the row's top, row tall. The PopoverEnd paper sits
// one gap past it, so the submenu's first row lines up with this row.
func (m *Menu) syncRowAnchor(row int) {
	if m.rowAnchor == nil || m.pop == nil || m.content == nil {
		return
	}
	l := m.content.list
	if row < 0 || row >= len(l.VisibleNodes()) {
		return
	}
	paper := m.pop.Bounds()
	top := l.bodyTop() + l.rowYOf(row)
	m.rowAnchor.SetBounds(render.Rect{X: paper.X, Y: top, W: paper.W, H: l.rowHOf(row)})
}

// selectRow parks the keyboard cursor on the visible row (a submenu close
// returning to its parent row, Left / Escape below). No-op for a
// non-selectable or out-of-range row.
func (m *Menu) selectRow(row int) {
	if m.content == nil || row < 0 {
		return
	}
	l := m.content.list
	vis := l.VisibleNodes()
	if row >= len(vis) || !l.canSelect(vis[row]) {
		return
	}
	l.Select(vis[row])
	m.content.scrollToRow(row)
}

// focusFirstRow moves keyboard focus into the menu and parks the cursor
// on its first enabled row (a submenu opening by keyboard). When no row
// can carry selection it only moves focus.
func (m *Menu) focusFirstRow() {
	if m.content == nil {
		return
	}
	l := m.content.list
	dispatch.SetFocus(l)
	for i, n := range l.VisibleNodes() {
		if l.canSelect(n) {
			l.Select(n)
			m.content.scrollToRow(i)
			return
		}
	}
}

// HandleKey is the exported submenu key entry a host that owns focus (a
// MenuBar later) forwards keys through; the List OnKeyDown wrapper calls
// it first for plain menus. Right on a submenu row — or Enter / Space on
// one — opens the submenu, moves focus into it and parks the cursor on
// its first row; Left or Escape inside a submenu closes it and returns
// focus and cursor to the parent row; Escape at the root closes the menu.
// Every other key (Up / Down / Home / End, Enter on a leaf) falls through
// to the List. Complete mode never reaches here (the wrapper guards it).
func (m *Menu) HandleKey(ev *core.KeyEvent) bool {
	if m.Complete || m.pop == nil || m.content == nil || ev == nil {
		return false
	}
	l := m.content.list
	idx := l.firstSelected()
	isSubRow := func() (int, bool) {
		// Plain menus show every open row in order, so the visible
		// index is the open-row index.
		if idx < 0 || idx >= len(m.openRows) {
			return 0, false
		}
		it := m.openRows[idx]
		if len(it.Items) == 0 || it.Disabled {
			return 0, false
		}
		return idx, true
	}
	switch ev.Key {
	case core.KeyArrowRight:
		if row, ok := isSubRow(); ok {
			m.openSubmenu(row, true)
			return true
		}
		return false
	case core.KeyEnter, core.KeySpace:
		if row, ok := isSubRow(); ok {
			m.openSubmenu(row, true)
			return true
		}
		return false
	case core.KeyArrowLeft, core.KeyEscape:
		if m.parent != nil {
			p := m.parent
			row := p.subRow
			p.closeSubmenu()
			p.selectRow(row)
			if p.content != nil {
				dispatch.SetFocus(p.content.list)
			}
			return true
		}
		if ev.Key == core.KeyEscape {
			m.Hide()
			return true
		}
		return false
	}
	return false
}

// OpenSubmenu opens the submenu for Items[row] beside its parent row, the
// way hovering it with intent (or clicking, or Right) would. Exported for
// hosts that open a submenu without pointer hover — and for the headless
// shot harness, which cannot synthesize hover. No-op unless the menu is
// open and row carries a submenu.
func (m *Menu) OpenSubmenu(row int) { m.openSubmenu(row, false) }

// Submenu returns the currently open submenu, or nil when none is open.
func (m *Menu) Submenu() *Menu { return m.sub }

// PaperBounds returns the menu paper's screen rect (zero when closed).
func (m *Menu) PaperBounds() render.Rect {
	if m.pop == nil {
		return render.Rect{}
	}
	return m.pop.Bounds()
}

// RowBounds returns the screen rect of the visible row (zero when closed
// or out of range): the full body width at the row's top, row tall.
func (m *Menu) RowBounds(row int) render.Rect {
	if m.pop == nil || m.content == nil {
		return render.Rect{}
	}
	l := m.content.list
	vis := l.VisibleNodes()
	if row < 0 || row >= len(vis) {
		return render.Rect{}
	}
	b := l.Bounds()
	return render.Rect{X: b.X, Y: l.bodyTop() + l.rowYOf(row), W: b.W, H: l.rowHOf(row)}
}

// Measure / Draw: the menu has no in-tree footprint — it floats on the popup
// layer, registered by Show*(). DrawOverlay lets the headless widget-shots
// harness paint an open menu without a live dispatcher.
func (m *Menu) Measure(render.Constraints) render.Size { return render.Size{} }
func (m *Menu) Draw(s canvas.Surface)                  {}
func (m *Menu) DrawOverlay(s canvas.Surface) {
	if m.pop != nil {
		m.pop.Draw(s)
		if m.sub != nil {
			m.sub.DrawOverlay(s)
		}
	}
}

func popupMenuRowH() int      { return theme.Active().Tokens.Space(popupMenuRowHMult) }
func popupMenuRowHDense() int { return theme.Active().Tokens.Space(popupMenuRowHDenseMult) }
func popupMenuMinWidth() int  { return theme.Active().Tokens.Space(popupMenuMinWidthMult) }
func popupMenuMaxWidth() int  { return theme.Active().Tokens.Space(popupMenuMaxWidthMult) }

// menuBody is the popover content of a menu with an error line: the List on
// top and the error line beneath it.
//
// **invariant:** Bounds() is the paper body; the error line keeps its measured
// height at the bottom and the list always gets Bounds().H - lineH (clamped at
// zero), so a height-capped paper scrolls its rows and never hides the error.
// Measure and Layout wrap the line at the same width (w, the paper width Menu
// supplies, since Popover.paperRect measures with empty constraints).
type menuBody struct {
	*core.BaseWidget
	list *dropdownList
	line *menuErrorLine
	w    int
}

func newMenuBody(id string, list *dropdownList, line *menuErrorLine, w int) *menuBody {
	b := &menuBody{BaseWidget: core.NewBaseWidget(id), list: list, line: line, w: w}
	b.SetSelf(b)
	b.AddChild(list)
	b.AddChild(line)
	return b
}

// lineH is the error line's height wrapped at width w.
func (b *menuBody) lineH(w int) int {
	return b.line.Measure(render.Constraints{MaxW: w}).H
}

func (b *menuBody) Measure(render.Constraints) render.Size {
	return render.Size{W: b.w, H: b.list.contentHeight() + b.lineH(b.w)}
}

func (b *menuBody) Layout(r render.Rect) {
	b.SetBounds(r)
	lh := b.lineH(r.W)
	listH := max(0, r.H-lh)
	b.list.Layout(render.Rect{X: r.X, Y: r.Y, W: r.W, H: listH})
	b.line.Layout(render.Rect{X: r.X, Y: r.Y + listH, W: r.W, H: min(lh, r.H)})
}

func (b *menuBody) Draw(s canvas.Surface) {
	b.list.Draw(s)
	b.line.Draw(s)
}
