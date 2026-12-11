package inputs

import (
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/icons/material"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// EmptyState defaults and its fixed gaps, in Space multiples. The pad and
// the icon size are per-instance Style fields (PadUnits, IconUnits); the
// three gaps are the widget's own rhythm and are not exposed.
const (
	// emptyStateDefaultIconUnits is the 32dp glyph.
	emptyStateDefaultIconUnits = 8
	// emptyStateDefaultPadUnits is the 24dp inset on all four sides.
	emptyStateDefaultPadUnits = theme.InsetUnitXL
	// emptyStateIconTitleGapUnits is the 12dp gap from the icon to the title.
	emptyStateIconTitleGapUnits = theme.GapUnitLoose
	// emptyStateTitleHintGapUnits is the 4dp gap from the title to the hint.
	emptyStateTitleHintGapUnits = theme.GapUnitTight
	// emptyStateHintActionGapUnits is the 16dp gap above the action button.
	emptyStateHintActionGapUnits = 4
	// emptyStateDefaultTitle is the title a new EmptyState shows.
	emptyStateDefaultTitle = "Nothing here yet"
)

// EmptyState fills a body that has nothing to show — an empty table, list or
// panel — with a centred block: an icon, a bold title, a muted hint and one
// call-to-action button.
//
// Content is data: Icon (an icon name, default "inbox"), Title (default
// "Nothing here yet"), Hint (default empty), ActionText (default empty) and
// ActionIcon (the button's start icon, default theme.IconAdd). Write them
// through SetIcon, SetTitle, SetHint and SetAction, or directly: Measure and
// Layout reconcile the children with the fields, so a direct write (as
// generated Build() code makes) converges on the same tree.
//
// Show/hide rule (no dead controls): the icon is hidden while Icon is empty,
// the hint while Hint is empty, and the action button while ActionText is
// empty. A hidden part takes no space and no gap.
//
// Geometry, in Space multiples: PadUnits (default 6, 24dp) is the inset on
// all four sides; IconUnits (default 8, 32dp) the glyph size. Each part
// carries a fixed gap above it, taken only when something visible sits above:
// 3 (12dp) above the title, 1 (4dp) above the hint, 4 (16dp) above the
// action. When the widget is laid out taller than its measure, the block
// centres vertically, so the space above the icon always equals the space
// below the button.
//
// The action is a Filled button: an empty state's action is the screen's
// call to action. Use it only where nothing else on the page is Filled (the
// single-primary rule). Clicking it publishes ActionClicked.
//
// **invariant:** the children are exactly the four Build declares, in order:
// the icon Label ("<id>-icon"), the title Label ("<id>-title"), the hint
// Label ("<id>-hint") and the action Button ("<id>-action"); nothing else is
// a child.
// **invariant:** the icon is visible iff Icon != "", the hint iff Hint != "",
// the action iff ActionText != ""; the title is always visible.
// **invariant:** the padding is Space(PadUnits) on all four sides, and the
// block is centred in the laid-out height, so the distance from the widget's
// top to its first visible part equals the distance from its last visible
// part to the widget's bottom (±1px for an odd leftover).
// **invariant:** Hints.Min is the measured height and the widest visible
// non-wrapping part (icon, title, action) plus the side padding, unless the
// owner set a minimum of their own.
type EmptyState struct {
	*core.BaseWidget

	// Icon is the icon name shown above the title; "" hides it.
	Icon string
	// Title is the bold headline.
	Title string
	// Hint is the muted supporting sentence; "" hides it. It wraps.
	Hint string
	// ActionText is the action button's label; "" hides the button.
	ActionText string
	// ActionIcon is the action button's start icon; "" shows none.
	ActionIcon string

	// IconUnits is the glyph size and PadUnits the four-sided inset, as Space
	// multiples.
	IconUnits float64
	PadUnits  float64

	// The children Build declares, resolved by wire, and the layout wire
	// installs to stack them.
	icon   *Label
	title  *Label
	hint   *Label
	action *Button
	stack  *emptyStateLayout

	// actionPub re-publishes the action button's click.
	actionPub core.Publisher[struct{}]

	// applied is the field state the children were last reconciled with.
	applied emptyStateApplied

	// autoMin is the Hints.Min this widget set for itself last, so an
	// owner's own SetMinSize is never overwritten.
	autoMin render.Size
}

// emptyStateApplied is what the children depend on.
type emptyStateApplied struct {
	icon, title, hint, actionText, actionIcon string
	iconPx                                    int
	synced                                    bool
}

// NewEmptyState builds an EmptyState with the default inbox icon and the
// "Nothing here yet" title, no hint and no action (both hidden until set).
// Its Build declares the four parts; wire resolves them and installs the
// stacking layout.
func NewEmptyState(id string) *EmptyState {
	e := &EmptyState{
		BaseWidget: core.NewBaseWidget(id),
		Icon:       material.Inbox,
		Title:      emptyStateDefaultTitle,
		ActionIcon: theme.IconAdd,
		IconUnits:  emptyStateDefaultIconUnits,
		PadUnits:   emptyStateDefaultPadUnits,
	}
	e.Build()
	e.wire()
	e.sync()
	return e
}

// wire resolves the parts Build declared, re-publishes the button's click as
// ActionClicked, and installs the layout that stacks the parts with their
// gaps inside the four-sided pad.
func (e *EmptyState) wire() {
	e.icon, _ = core.FindByID(e, e.ID()+"-icon").(*Label)
	e.title, _ = core.FindByID(e, e.ID()+"-title").(*Label)
	if e.title != nil {
		e.title.Typography = theme.UITextStyleStrong
	}
	e.hint, _ = core.FindByID(e, e.ID()+"-hint").(*Label)
	e.action, _ = core.FindByID(e, e.ID()+"-action").(*Button)
	if e.action != nil {
		e.action.SubscribeClicked(func() { e.actionPub.Publish(struct{}{}) })
	}
	e.stack = &emptyStateLayout{es: e}
	e.SetLayout(e.stack)
}

// SetIcon sets the icon name shown above the title; "" hides the icon.
func (e *EmptyState) SetIcon(name string) {
	e.Icon = name
	e.sync()
}

// SetTitle sets the bold headline.
func (e *EmptyState) SetTitle(s string) {
	e.Title = s
	e.sync()
}

// SetHint sets the muted supporting sentence; "" hides it.
func (e *EmptyState) SetHint(s string) {
	e.Hint = s
	e.sync()
}

// SetAction sets the action button's label and start icon; an empty text
// hides the button, an empty icon leaves it without one.
func (e *EmptyState) SetAction(text, icon string) {
	e.ActionText = text
	e.ActionIcon = icon
	e.sync()
}

// SubscribeActionClicked registers fn to run each time the action button is
// clicked. Returns a handle that unsubscribes fn when called.
func (e *EmptyState) SubscribeActionClicked(fn func()) func() {
	return e.actionPub.Subscribe(func(struct{}) { fn() })
}

// restyle re-applies the fields to the children after a direct write (the
// catalog setters call it) and repaints.
func (e *EmptyState) restyle() {
	e.sync()
	e.Repaint()
}

// sync reconciles the children with the fields. It is cheap when nothing
// moved, so Measure and Layout call it on every pass.
func (e *EmptyState) sync() {
	if e.icon == nil || e.title == nil || e.hint == nil || e.action == nil {
		return
	}
	want := emptyStateApplied{
		icon: e.Icon, title: e.Title, hint: e.Hint,
		actionText: e.ActionText, actionIcon: e.ActionIcon,
		iconPx: theme.Active().Tokens.Space(e.IconUnits),
		synced: true,
	}
	if want == e.applied {
		return
	}
	e.icon.IconName = want.icon
	e.icon.IconSize = want.iconPx
	e.icon.SetVisible(want.icon != "")
	e.icon.Repaint()
	e.title.SetText(want.title)
	e.hint.SetText(want.hint)
	e.hint.SetVisible(want.hint != "")
	e.action.SetText(want.actionText)
	if want.actionIcon != e.applied.actionIcon || !e.applied.synced {
		e.action.SetStartIcon(want.actionIcon)
	}
	e.action.SetVisible(want.actionText != "")
	e.applied = want
	e.Repaint()
}

// pad is the four-sided inset in pixels.
func (e *EmptyState) pad() int { return theme.Active().Tokens.Space(e.PadUnits) }

// gapAbove is the fixed gap a part carries above it when something visible
// sits above it: 3 units above the title, 1 above the hint, 4 above the
// action. The icon, always first, carries none.
func (e *EmptyState) gapAbove(w core.Widget) int {
	units := 0.0
	switch w {
	case core.Widget(e.title):
		units = emptyStateIconTitleGapUnits
	case core.Widget(e.hint):
		units = emptyStateTitleHintGapUnits
	case core.Widget(e.action):
		units = emptyStateHintActionGapUnits
	}
	return theme.Active().Tokens.Space(units)
}

// Measure reports the pad plus the visible parts and the gaps between them,
// and floors the intrinsic minimum to that height and to the widest
// non-wrapping part plus the side pad (the hint wraps inside it).
func (e *EmptyState) Measure(c render.Constraints) render.Size {
	e.sync()
	e.syncMin(c)
	return e.BaseWidget.Measure(c)
}

// Layout reconciles the parts with the fields, then stacks them through the
// layout installed by wire.
func (e *EmptyState) Layout(r render.Rect) {
	e.sync()
	e.BaseWidget.Layout(r)
}

// syncMin keeps the intrinsic minimum at the measured block, unless an owner
// set a minimum of their own (a Hints.Min this widget did not write).
func (e *EmptyState) syncMin(c render.Constraints) {
	if e.stack == nil || (e.Hints.Min != (render.Size{}) && e.Hints.Min != e.autoMin) {
		return
	}
	parts := e.LayoutInputs()
	nat := e.stack.Measure(parts, render.Constraints{MaxW: c.MaxW})
	p := e.pad()
	w := 0
	for _, ch := range parts {
		if ch == core.Widget(e.hint) {
			continue
		}
		w = max(w, ch.Measure(render.Constraints{}).W)
	}
	m := render.Size{W: w + 2*p, H: nat.H}
	e.Hints.Min = m
	e.autoMin = m
}

// emptyStateLayout stacks an EmptyState's visible parts top to bottom, each
// centred on the cross axis at its natural width (capped to the inner width),
// with the gap each part carries above it, inside a Space(PadUnits) pad on
// all four sides. Leftover height splits equally above and below the block.
//
// **invariant:** Padding is the same on all four sides; Arrange places the
// block's top and bottom the same distance (±1px) from the area's edges.
type emptyStateLayout struct {
	es *EmptyState
}

// Padding is Space(PadUnits) on all four sides.
func (l *emptyStateLayout) Padding() render.Box {
	p := l.es.pad()
	return render.Box{Left: p, Top: p, Right: p, Bottom: p}
}

// innerW is the width the parts measure against: the constraint less the
// side pad, or unbounded.
func (l *emptyStateLayout) innerW(maxW int) int {
	if maxW <= 0 {
		return 0
	}
	pad := l.Padding()
	return max(0, maxW-pad.Left-pad.Right)
}

// stack measures the parts at innerW and reports each size, the gap above
// each, and the block's width and height (gaps included, pad excluded).
func (l *emptyStateLayout) stack(children []core.Widget, innerW int) (sizes []render.Size, gaps []int, w, h int) {
	sizes = make([]render.Size, len(children))
	gaps = make([]int, len(children))
	for i, ch := range children {
		sz := ch.Measure(render.Constraints{MaxW: innerW})
		if innerW > 0 && sz.W > innerW {
			sz.W = innerW
		}
		sizes[i] = sz
		if i > 0 {
			gaps[i] = l.es.gapAbove(ch)
		}
		w = max(w, sz.W)
		h += gaps[i] + sz.H
	}
	return sizes, gaps, w, h
}

// Measure is the block plus the pad on every side.
func (l *emptyStateLayout) Measure(children []core.Widget, c render.Constraints) render.Size {
	pad := l.Padding()
	_, _, w, h := l.stack(children, l.innerW(c.MaxW))
	return render.Size{W: w + pad.Left + pad.Right, H: h + pad.Top + pad.Bottom}
}

// MinSize sums the parts' own minimum heights and the gaps between them and
// takes the widest minimum width, plus the pad.
func (l *emptyStateLayout) MinSize(children []core.Widget) render.Size {
	pad := l.Padding()
	w, h := 0, 0
	for i, ch := range children {
		mn := ch.Base().Hints.Min
		w = max(w, mn.W)
		if i > 0 {
			h += l.es.gapAbove(ch)
		}
		h += mn.H
	}
	return render.Size{W: w + pad.Left + pad.Right, H: h + pad.Top + pad.Bottom}
}

// Arrange places the block inside the pad, centred vertically in any
// leftover height and each part centred horizontally.
func (l *emptyStateLayout) Arrange(children []core.Widget, area render.Rect) {
	if len(children) == 0 {
		return
	}
	pad := l.Padding()
	inner := render.Rect{
		X: area.X + pad.Left,
		Y: area.Y + pad.Top,
		W: max(0, area.W-pad.Left-pad.Right),
		H: max(0, area.H-pad.Top-pad.Bottom),
	}
	sizes, gaps, _, h := l.stack(children, inner.W)
	y := inner.Y + max(0, inner.H-h)/2
	for i, ch := range children {
		y += gaps[i]
		sz := sizes[i]
		ch.Layout(render.Rect{X: inner.X + (inner.W-sz.W)/2, Y: y, W: sz.W, H: sz.H})
		y += sz.H
	}
}
