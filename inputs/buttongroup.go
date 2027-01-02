package inputs

import (
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/dnd"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// DesignerHooks is the optional bundle a host installs on list widgets
// (ButtonGroup, TabView) so they surface authoring affordances — an "add a
// row" slot, a per-row context menu — without bleeding host-only chrome
// into production renders. The zero value renders the widget normally.
//
//   - InDesigner is a coarse "rendered inside the canvas" flag.
//   - The affordance events (add, row-menu) are published by the host
//     widget: ButtonGroup through SubscribeAddButton and
//     SubscribeDesignerRowMenu, TabView through its own add / row-menu pair.
//     A host subscribes instead of assigning a callback field, so
//     several tools can listen without clobbering each other.
type DesignerHooks struct {
	InDesigner bool
}

// RowMenuEvent is what a row-menu signal publishes: the
// row index and the cursor position so the host can anchor a context
// menu there.
type RowMenuEvent struct {
	Index int
	Pos   render.Point
}

// addButtonExtent() is the strip-end reservation (width when horizontal,
// height when vertical) for the host "+" affordance.
const addButtonExtentMult = 10

// switchTrackBorderWidth is the pill track's Primary hairline: a 2px ring
// so the accent reads at a glance against the quiet track, matching the
// Material 3 focus-indicator weight. A named const, not a literal, per the
// no-magic-geometry rule.
const switchTrackBorderWidth = 2

// ButtonActionEvent is the payload of the ActionPressed signal — one of the
// group's action entries (see AddActionButton) was clicked. Index is the
// entry's slot in the group, ID and Label identify which button fired so a
// single wire can switch over several actions without one wire per button.
type ButtonActionEvent struct {
	Index int
	ID    string
	Label string
}

// ButtonGroup lays out a set of buttons as a connected unit: outer corners are
// rounded, inner corners are square, and adjacent borders share a pixel so
// there is no visual double-line. Supports horizontal (default) or vertical
// orientation. Variant + Color + Size are applied to every button in the group.
//
// Look selects which of the three looks the group wears (see
// buttongroup_look.go): Actions (the default: an action bar or toolbar whose
// members wear Variant, connected when Gap == 0), Segmented (the
// pick-one-or-several strip: one outlined strip, the chosen option filled),
// or Switch (the pill track + thumb). A group that selects among options
// wears Segmented or Switch; a group that acts wears Actions. (seg-nav-look
// later extends the set with Navigation for shell rails.)
//
// Set Gap > 0 to add spacing between buttons; a positive gap disables
// connected-corner styling (each button gets full independent rounding).
//
// Mirrors MUI's ButtonGroup props (variant / color / size / orientation /
// disabled (SetEnabled) / fullWidth via individual button SetFullWidth).
//
// Three entry kinds share the same index space (sparse indexing):
//   - Destination (AddButton): a selectable, checkable button. Clicking
//     it sets active and publishes via SubscribeChanged. The default kind.
//   - Spacer (AddSpacer): a nil entry that consumes leftover main-axis
//     space and is not interactive.
//   - Divider (AddDivider): a nil entry that paints a fixed-width vertical
//     (horizontal rail) divider line. Unlike a spacer it never flexes and
//     never folds: it is chrome with a fixed measure, not space.
//   - Action (AddActionButton): a clickable button that fires a per-entry
//     callback instead of selecting. Never becomes active; doesn't show
//     the checked / underline indicator. Useful for "settings" or "menu"
//     buttons at the end of a tab rail (the VS Code / Slack / Figma
//     pattern).
//
// Indices stay stable across kind changes: a destination at index 3 keeps
// that index whether or not entries before it are spacers or actions.
//
// Shipped structural presets (see buttongroup_presets.go) pre-populate the
// heterogeneous rails a catalog field-variant cannot express (mixed per-button
// emphasis + spacer + action-kind entries): DialogActions (Cancel + confirm)
// and StackedActions (vertical DialogActions). The catalog also carries
// the DialogActions / StackedActions field shapes for host-built groups.
// The rail-with-trailing-action pattern needs no preset: AddButton /
// AddSpacer / AddActionButton already compose it.
//
// Set CollapseToMenu on a horizontal group to fold trailing entries that
// don't fit into a "⋮" menu instead of painting past the edge (an action
// bar that degrades gracefully in a narrow band). Every action click —
// visible or folded — also publishes via SubscribeActionPressed, so one
// wire can serve the whole bar.
//
// **invariant:** entryKind is parallel to buttons (same length); a nil
// entry has kind kindSpacer, and every non-nil entry has its parent
// pointer set to this group. active is -1 when no destination is
// selected, or a valid index of a kindButton entry otherwise. When
// AllowNone is false the rail is 1-hot once anything was selected
// (re-click heals); when true re-click clears to -1. A Switch-look
// rail with AllowNone false is never at none once it holds a
// destination: attaching the first destination selects it silently.
// **invariant:** Look names the group's look: Actions paints the members'
// own chrome (connected when Gap == 0); Segmented paints the one-outline
// strip with per-segment fills; Switch paints the pill track + thumb.
// Segmented and Switch ignore CollapseToMenu, spacers and divider entries;
// an action entry in a Segmented strip is a segment that never checks.
// (Navigation lists get their own look in seg-nav-look.) Split paints one
// pill: entry 0 is the label segment and entries 1..n are the chevron's menu
// rows; every entry acts and none checks, and Gap, Vertical, CollapseToMenu,
// PinnedCount, spacers and dividers are ignored.
// **invariant:** every entry in variantOverride is a current member of
// buttons; removing a button drops its override in the same step.
// **invariant:** overflowHidden only names valid buttons indices, and the
// overflow button (when built) is parented to the group but never a
// member of buttons — destination indices are stable across collapse.
type ButtonGroup struct {
	*core.BaseWidget
	buttons  []*Button
	Variant  theme.ButtonVariant
	Vertical bool
	Gap      int // pixels between buttons; 0 = flush + connected styling

	// Fill and TextColor are the tone the group layers onto its buttons, each
	// zero for "follow SetColor, or the theme's Primary pair". A group paints
	// almost nothing itself — the buttons are its chrome — so this pair IS its
	// appearance, and giving it fields is what lets a variant or the host
	// restyle a whole rail without reaching into every button.
	Fill      theme.ColorValue
	TextColor theme.ColorValue

	// Elevation, when set, paints the rail as a bar: a rounded fill (the
	// Fill override, else the tonal-elevation tone for the level, so a
	// raised bar reads lighter) plus a discrete drop shadow — the
	// Container pattern (one value drives tone AND shadow). Zero (the
	// default) keeps the historical transparent rail: every existing
	// group renders exactly as before. This is what makes a group read
	// as a floating toolbar rather than a strip of buttons.
	Elevation theme.DimValue

	// MemberVariant names the Button variant every member wears, picked by
	// the group instead of styling each button imperatively (corner
	// snapshots, tone layering). Empty (the default) keeps the legacy path:
	// members follow the group's typed Variant plus tones. A per-button Material 3
	// pin (see variantOverride) wins over MemberVariant when both name a
	// member; an unknown name falls back to the legacy path for every
	// member. Set via SetMemberVariant, which restyles immediately.
	MemberVariant string

	// dragPayloadFor, when non-nil, makes the group a drag source (see
	// SetDragSource). dropMimes/onDropEvent make it a drop target (see
	// SetDropTarget). All zero by default: the group neither drags nor
	// accepts.
	dragPayloadFor func(memberIdx int) *dnd.Payload
	dropMimes      []string
	onDropEvent    func(*core.DropEvent) bool

	// Designer, when a host subscribes (see SubscribeAddButton and
	// friends), surfaces "add button" / delete button" affordances.
	// Zero-value: the group renders normally.
	Designer DesignerHooks

	// designerAddPub broadcasts the strip-end "+" click; designerRowMenuPub
	// the member right-click.
	designerAddPub     core.Publisher[struct{}]
	designerRowMenuPub core.Publisher[DesignerRowMenuEvent]

	// MultiToggle, when true, makes destination-button clicks toggle that
	// entry's checked state instead of single-selecting it. Active() stays
	// -1 (there is no single selection); read each button's Checked() or
	// CheckedIndices(). Action buttons are unaffected (they never check).
	// Editor toolbars need this for independent Bold / Italic toggles
	// sharing one rail; single-select rails leave it false. Destinations
	// stay non-checkable while this is set (the group owns the one flip per
	// click): set it through the catalog "Multiple" feature or before
	// adding buttons — a direct field write after AddButton must also flip
	// each destination's Checkable off.
	MultiToggle bool

	// AllowNone, when true, lets a single-select rail hold no selection:
	// re-clicking the active destination clears Active() to -1 and unchecks
	// every member (publishing -1) instead of healing the press. False keeps
	// the 1-hot contract menu toolbars need (re-click stays pressed). No
	// builtin sets it: an author who wants a rail that can rest at none
	// sets it before adding buttons.
	AllowNone bool

	// Look selects which look the group paints: an action bar whose members
	// wear Variant (Actions, the default, connected when Gap == 0), the
	// pick-one-or-several strip (Segmented: one outlined strip, the chosen
	// option filled), or the pill track + thumb (Switch). A group that
	// selects among options wears Segmented or Switch; a group that acts
	// wears Actions. Segmented and Switch ignore CollapseToMenu, spacers
	// and divider entries; an action entry in a Segmented strip is a
	// segment that never checks. Split is one pill: a label segment (entry 0)
	// plus a chevron segment opening a menu of entries 1..n; see
	// buttongroup_split.go. (Navigation lists get their own look in
	// seg-nav-look.) The "Switch" builtin pins ButtonGroupSwitch and
	// "Segmented" pins ButtonGroupSegmented; every action-bar builtin pins
	// ButtonGroupActions. It is the drawing half of the variant — the
	// property panel surfaces it so a rail can flip looks without
	// changing variant.
	Look     ButtonGroupLook
	color    WidgetColor
	colorSet bool
	size     theme.ButtonSize
	enabled  bool

	// entryKind classifies each slot (parallel to buttons). nil entries in
	// buttons are either kindSpacer (flexible leftover space) or
	// kindDivider (a fixed-width painted line); non-nil entries are either
	// kindButton (default destination) or kindAction (fires a callback,
	// not selectable).
	entryKind []entryKind

	// variantOverride pins an explicit per-button Material 3 variant (see
	// SetButtonVariant) so heterogeneous rails survive the connected-style
	// rebuild. Absent entries follow the group's Variant.
	variantOverride map[*Button]theme.ButtonVariant

	active  int // index of currently selected destination; -1 = none
	changed core.Publisher[int]

	// stylesStale is set by the theme hook and cleared by
	// rebuildConnectedStyles. **invariant:** while it is set, the member
	// buttons' styles belong to the previous theme and must not be read
	// without flushStyles; Measure, layoutWithin, Draw and Button(idx) flush
	// first.
	stylesStale bool

	// styledGapped is whether Gap was non-zero when rebuildConnectedStyles
	// last ran. Gap is a plain field that decides whether members join into
	// one strip, so flushStyles rebuilds when the two disagree.
	styledGapped bool

	// actionPub broadcasts a ButtonActionEvent every time an action entry
	// (see AddActionButton) fires — including when the entry fires from
	// the overflow menu. It is the wireable counterpart to the per-entry
	// onClick closure, so a host connection and a hand-written hook
	// can coexist on the same button.
	actionPub core.Publisher[ButtonActionEvent]

	// CollapseToMenu, when true on a horizontal group, collapses trailing
	// entries that don't fit the granted width into a "⋮" menu instead of
	// painting past the edge. The fit is content-driven (leading entries
	// plus the ⋮ slot against the granted width), not tier-driven: for the
	// named viewport tiers and whole-subtree swaps see
	// docs/kb/breakpoints.md and layout.Responsive. The overflow button
	// stays out of buttons / entryKind so destination indices never
	// renumber when it appears. Ignored on vertical groups (a vertical
	// rail scrolls; it doesn't narrow). Opt-in so existing rails are
	// unchanged.
	CollapseToMenu bool

	// PinnedCount is the number of leading entries that never fold into
	// the ⋮ menu, however narrow the grant — the fixed head of a command
	// bar (Undo / Zoom / style controls) while the tail folds first.
	// Features, not Style: it gates a layout contract, so it fails the
	// paint/no-behavior tests in docs/kb/variants-and-styles.md. Counts
	// entry indices (dividers and spacers included — neither folds
	// anyway); 0 means everything foldable.
	PinnedCount int

	// overflow* implement CollapseToMenu. overflowHidden marks the tail
	// entries currently folded into the menu (recomputed every Measure /
	// Layout); overflowActive reports whether the ⋮ affordance is showing.
	overflowBtn    *Button
	overflowMenu   *Menu
	overflowHidden map[int]bool
	overflowActive bool

	// slotBounds is the most recent per-entry layout slot — captured by
	// Layout so callers can hit-test a spacer (which owns no button widget
	// of its own). nil entries in buttons have a non-empty slotBounds
	// reflecting the leftover space the spacer consumed.
	slotBounds []render.Rect

	// source, when non-nil, drives the destination entries: each item becomes
	// one destination button label, rebuilt on every Changes delta. Spacers
	// and action entries are chrome, not data, so they survive a rebuild in
	// place. Selection is widget state, preserved across a rebuild by matching
	// the active label. Nil (the default) leaves authored members alone.
	source data.PagedSource[string]
	// sourceUnsub drops the Changes subscription on detach or rebind, so a
	// stale source can never rewrite a group that moved on.
	sourceUnsub func()
	fetch       data.FetchState
	dataTick    int
	dataErr     *DataError
}

// entryKind is the per-slot classification carried in ButtonGroup.entryKind.
type entryKind uint8

const (
	kindButton  entryKind = iota // selectable destination
	kindSpacer                   // non-interactive layout slot
	kindAction                   // clickable action button (fires callback, not selectable)
	kindDivider                  // fixed-width painted divider line (never flexes, never folds)
)

// NewButtonGroup builds a button group. At read access (core.AccessRead,
// own or inherited) the selected segment shows at full strength, but member
// clicks and keys change nothing and fire no change event, and members show
// no hover or press layer; a disabled group that is also read looks disabled.
func NewButtonGroup(id string, variant theme.ButtonVariant) *ButtonGroup {
	bg := &ButtonGroup{
		BaseWidget: core.NewBaseWidget(id),
		Variant:    variant,
		active:     -1,
		enabled:    true,
	}
	bg.AddUnmountCancel(theme.SubscribeThemeChange(func() {
		// Deferred: a detached group stays O(1) per theme switch; the
		// restyle happens at the next Measure / Layout / Draw / Button.
		if bg.stylesStale {
			return
		}
		bg.stylesStale = true
		bg.Repaint()
	}))
	bg.OnMouseDown = func(ev *core.MouseEvent) {
		if !bg.designerAddPub.HasSubscribers() || ev.Button != core.MouseButtonLeft {
			return
		}
		if !bg.addButtonRect().ContainsPoint(ev.Pos) {
			return
		}
		bg.designerAddPub.Publish(struct{}{})
		ev.Handled = true
	}
	bg.OnContextMenu = func(ev *core.MouseEvent) {
		if !bg.designerRowMenuPub.HasSubscribers() {
			return
		}
		for i, btn := range bg.buttons {
			if btn == nil {
				continue
			}
			if btn.Bounds().ContainsPoint(ev.Pos) {
				bg.designerRowMenuPub.Publish(DesignerRowMenuEvent{Index: i, Pos: ev.Pos})
				ev.Handled = true
				return
			}
		}
	}
	return bg
}

// SubscribeAddButton registers fn to fire on the strip-end "+" click
// (the host's add-button entry point). Returns a handle that
// unsubscribes fn when called.
func (bg *ButtonGroup) SubscribeAddButton(fn func()) func() {
	return bg.designerAddPub.Subscribe(func(struct{}) { fn() })
}

// SubscribeDesignerRowMenu registers fn to fire on right-click of a member
// button. Returns a handle that unsubscribes fn when called.
func (bg *ButtonGroup) SubscribeDesignerRowMenu(fn func(DesignerRowMenuEvent)) func() {
	return bg.designerRowMenuPub.Subscribe(fn)
}

// addButtonRect returns the strip-end "+" hit rect when a add
// subscriber exists (an empty rect otherwise): the rightmost
// addButtonExtent() px when horizontal, the bottom addButtonExtent() px when
// vertical.
func (bg *ButtonGroup) addButtonRect() render.Rect {
	if !bg.designerAddPub.HasSubscribers() {
		return render.Rect{}
	}
	b := bg.Bounds()
	if bg.Vertical {
		return render.Rect{X: b.X, Y: b.Bottom() - addButtonExtent(), W: b.W, H: addButtonExtent()}
	}
	return render.Rect{X: b.Right() - addButtonExtent(), Y: b.Y, W: addButtonExtent(), H: b.H}
}

// addButtonGeom returns the strip-end "+" hit rect (empty when no
// add subscriber) plus the centered origin for its glyph. Geometry
// lives here so Draw stays paint-only: it positions the affordance from
// these values without measuring text itself.
func (bg *ButtonGroup) addButtonGeom() (rect render.Rect, gx, gy int) {
	rect = bg.addButtonRect()
	if rect.IsEmpty() {
		return rect, 0, 0
	}
	const glyph = "+"
	gx = rect.X + (rect.W-render.MeasureUITextWidth(glyph))/2
	gy = rect.Y + (rect.H+render.UITextHeight)/2 - 2
	return rect, gx, gy
}

// SetColor switches the group's Material 3 colour role and re-applies it to every
// button. Mirrors MUI's `color` prop on ButtonGroup. Once set, calling
// AddButton will inherit the same colour.
func (bg *ButtonGroup) SetColor(c WidgetColor) {
	bg.color = c
	bg.colorSet = true
	bg.rebuildConnectedStyles()
	bg.Repaint()
}

// SetMemberVariant names the Button variant every member wears instead of
// the group's imperative styling, and restyles immediately. Empty restores
// the legacy path (typed Variant plus tones).
func (bg *ButtonGroup) SetMemberVariant(name string) {
	bg.MemberVariant = name
	bg.rebuildConnectedStyles()
	bg.Repaint()
}

// SetSize sets the Material 3 button density on every member of the group,
// including the internal ⋮ overflow button. Existing and future buttons
// inherit it.
func (bg *ButtonGroup) SetSize(s theme.ButtonSize) {
	bg.size = s
	for _, btn := range bg.buttons {
		if btn == nil {
			continue
		}
		btn.SetSize(s)
	}
	if bg.overflowBtn != nil {
		bg.overflowBtn.SetSize(s)
	}
	bg.Repaint()
}

// UseCellVariant shrinks the group when the Tree mounts it as a cell: a
// Medium group fills the default row and touches both dividers, so the
// in-cell density contract renders controls Small (owner decision
// 2026-12-07). An explicit Small or Large is the author's choice and is
// kept — Medium is the zero value and reads as unset.
//
// **invariant:** UseCellVariant is idempotent — Small stays Small, Large
// stays Large.
func (bg *ButtonGroup) UseCellVariant() {
	if bg.size == theme.ButtonSizeMedium {
		bg.SetSize(theme.ButtonSizeSmall)
	}
}

// SetEnabled flips the enabled state on every button, including the
// internal ⋮ overflow button. Single-button disabling should still go
// through Button.SetEnabled directly.
func (bg *ButtonGroup) SetEnabled(v bool) {
	bg.enabled = v
	for _, btn := range bg.buttons {
		if btn == nil {
			continue
		}
		btn.SetEnabled(v)
	}
	if bg.overflowBtn != nil {
		bg.overflowBtn.SetEnabled(v)
	}
	bg.Repaint()
}

// isRead reports whether effective access is AccessRead: the selected
// segment shows at full strength, but member clicks and keys change nothing
// and fire no change event.
func (bg *ButtonGroup) isRead() bool { return core.EffectiveAccess(bg) == core.AccessRead }

// Enabled reports the group's enabled state (true unless SetEnabled(false)
// was called).
func (bg *ButtonGroup) Enabled() bool { return bg.enabled }

// Size returns the current density applied to every button in the group.
func (bg *ButtonGroup) Size() theme.ButtonSize { return bg.size }

// inheritGroupProps copies the group's Size, enabled state, and (when set)
// Color/Variant onto a freshly-added button so callers don't need to set
// each on every button individually.
func (bg *ButtonGroup) inheritGroupProps(btn *Button) {
	btn.SetVariant(bg.Variant)
	btn.SetSize(bg.size)
	btn.SetEnabled(bg.enabled)
	// A vertical group is a list: member labels stay left-aligned.
	if bg.Vertical {
		btn.Label.Align = TextAlignLeft
	}
}

// applyVerticalAlign re-stamps the list alignment on every member, so setting
// Vertical after AddButton takes effect at the next measure/layout.
func (bg *ButtonGroup) applyVerticalAlign() {
	if !bg.Vertical {
		return
	}
	for _, btn := range bg.buttons {
		if btn == nil {
			continue
		}
		btn.Label.Align = TextAlignLeft
	}
}

// AddButton creates a labelled destination button, adds it to the group,
// and returns it. Clicking the button makes it the active selection.
func (bg *ButtonGroup) AddButton(id, label string) *Button {
	btn := NewButton(id, label)
	bg.attachDestination(btn, len(bg.buttons))
	return btn
}

// attachDestination wires btn in as a selectable destination at slot idx.
// Shared by AddButton, AddChild, and InsertChild so all three produce the same
// wiring — the click handler resolves the slot by identity rather than closing
// over idx, because an insert or a removal renumbers every slot after it and a
// captured index would then select a neighbour.
func (bg *ButtonGroup) attachDestination(btn *Button, idx int) {
	// In MultiToggle rails the group owns toggling (exactly one flip per
	// click in selectButton), so members stay non-checkable: a checkable
	// member would pre-toggle in TriggerClick and cancel the group's
	// toggle out. Everywhere else destinations stay checkable.
	btn.Checkable = !bg.MultiToggle
	btn.SetParent(bg)
	bg.gateMemberRead(btn)
	btn.SubscribeClicked(func() { bg.selectButton(bg.IndexOf(btn)) })
	bg.insertEntry(idx, btn, kindButton)
	bg.inheritGroupProps(btn)
	if bg.Look == ButtonGroupSwitch && !bg.AllowNone && !bg.MultiToggle && bg.active < 0 {
		bg.selectButtonSilent(bg.IndexOf(btn))
	}
	bg.rebuildConnectedStyles()
	bg.Repaint()
}

// insertEntry splices w and its kind into the parallel buttons / entryKind
// slices at idx (clamped to the end), keeping them the same length — the
// group's invariant — and shifting the active slot along when the insert lands
// at or before it.
func (bg *ButtonGroup) insertEntry(idx int, w *Button, kind entryKind) {
	if idx < 0 || idx > len(bg.buttons) {
		idx = len(bg.buttons)
	}
	bg.buttons = append(bg.buttons, nil)
	copy(bg.buttons[idx+1:], bg.buttons[idx:])
	bg.buttons[idx] = w
	bg.entryKind = append(bg.entryKind, kindButton)
	copy(bg.entryKind[idx+1:], bg.entryKind[idx:])
	bg.entryKind[idx] = kind
	if idx <= bg.active && len(bg.buttons) > 1 {
		bg.active++
	}
}

// IndexOf returns btn's slot in the group, or -1 when it is not a member.
func (bg *ButtonGroup) IndexOf(btn *Button) int {
	for i, b := range bg.buttons {
		if b == btn {
			return i
		}
	}
	return -1
}

// SubscribeActionPressed registers fn to fire on every action-entry click,
// delivering which entry fired. Destination selections do not fire it (see
// SubscribeChanged); the ⋮ overflow button itself does not fire it either —
// a menu pick re-fires the hidden entry's own event. Returns a handle that
// unsubscribes fn when called.
func (bg *ButtonGroup) SubscribeActionPressed(fn func(ButtonActionEvent)) func() {
	return bg.actionPub.Subscribe(fn)
}

// AddActionButton appends an action button — visually a tab but its click
// fires onClick (a no-op if nil) instead of selecting the entry. Action
// buttons never become active and never show the checked / underline
// indicator. Useful for "settings" / "menu" buttons trailing a tab rail
// (the VS Code / Slack pattern). Returns the underlying *Button so callers
// can still set icons, tooltips, etc.
func (bg *ButtonGroup) AddActionButton(id, label string, onClick func()) *Button {
	btn := NewButton(id, label)
	btn.Checkable = false
	btn.SetParent(bg)
	bg.gateMemberRead(btn)
	btn.SubscribeClicked(func() {
		if onClick != nil {
			onClick()
		}
		bg.actionPub.Publish(ButtonActionEvent{Index: bg.IndexOf(btn), ID: btn.ID(), Label: btn.Text})
	})
	bg.buttons = append(bg.buttons, btn)
	bg.entryKind = append(bg.entryKind, kindAction)
	bg.inheritGroupProps(btn)
	btn.Checkable = false // inheritGroupProps doesn't touch Checkable; reassert.
	bg.rebuildConnectedStyles()
	bg.Repaint()
	return btn
}

// AddChild accepts *Button children (e.g. from drag-drop) as destinations;
// non-Button widgets are silently ignored.
func (bg *ButtonGroup) AddChild(w core.Widget) { bg.InsertChild(w, len(bg.buttons)) }

// InsertChild accepts a *Button child at slot index, shifting the entries after
// it along; non-Button widgets are silently ignored, as with AddChild. The
// override matters even for an append: the group's children live in its own
// buttons slice, so BaseWidget's promoted InsertChild would file the button
// where Children() never looks.
func (bg *ButtonGroup) InsertChild(w core.Widget, index int) {
	btn, ok := w.(*Button)
	if !ok {
		return
	}
	bg.attachDestination(btn, index)
}

// RemoveChild drops the entry holding w. Without this override the promoted
// BaseWidget.RemoveChild would search a list the group never fills, leaving the
// button in the rail permanently.
func (bg *ButtonGroup) RemoveChild(w core.Widget) {
	btn, ok := w.(*Button)
	if !ok {
		return
	}
	idx := bg.IndexOf(btn)
	if idx < 0 {
		return
	}
	btn.SetParent(nil)
	delete(bg.variantOverride, btn)
	bg.buttons = append(bg.buttons[:idx], bg.buttons[idx+1:]...)
	if idx < len(bg.entryKind) {
		bg.entryKind = append(bg.entryKind[:idx], bg.entryKind[idx+1:]...)
	}
	// Indices renumbered: drop the folded set (the next Measure / Layout
	// recomputes it) so a stale key can't hide the wrong entry.
	bg.clearOverflow()
	if bg.active >= len(bg.buttons) {
		bg.active = len(bg.buttons) - 1
	}
	if bg.active < 0 && !bg.AllowNone {
		bg.active = 0
	}
	bg.rebuildConnectedStyles()
	bg.Repaint()
}

// HonorsChildIndex reports true: the group's entries are an ordered rail
// addressed by slot. Satisfies [core.ChildHost].
func (bg *ButtonGroup) HonorsChildIndex() bool { return true }
