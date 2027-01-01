package inputs

import (
	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/popup"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// PopoverPlacement selects which edge of the anchor the paper opens on:
// PopoverBelow (zero value, today) drops the paper beneath the trigger,
// flipping above when there is no room; PopoverEnd opens it beside the
// trigger, for menus whose item opens a submenu.
type PopoverPlacement int

const (
	// PopoverBelow drops the paper beneath the anchor (flipping above when
	// there is no room below). The default for dropdowns, menus and pickers.
	PopoverBelow PopoverPlacement = iota
	// PopoverEnd opens the paper beside the anchor's trailing edge: the
	// submenu placement. The paper sits a Space(1) gap past the anchor's
	// trailing edge with its top offset by DropdownPaperPadY so the
	// submenu's first row lines up with the anchor row; it flips to the
	// anchor's leading edge at the screen's trailing edge and shifts up
	// at the bottom until it fits (never above 0).
	PopoverEnd
)

// Popover is a reusable anchored, dismissible floating surface: it hosts a
// single content widget in a "paper" anchored to a trigger widget, lives on the
// hit-tested popup layer (so clicks route into the content and outside-clicks
// dismiss it), follows the trigger every frame, and flips above when there
// isn't room below. It is the one primitive every dropdown/menu/picker composes
// instead of re-implementing popup.Popup + anchor math + dismissal.
//
// The content owns its own body rendering (a List/Tree clips, scrolls, and
// paints its own rows), so Popover only paints the menu paper chrome and lays
// the content into the body region — it does NOT hand-draw rows or a scrollbar.
//
// Keyboard (arrow nav, Enter, Escape) is the owner's concern: a popover has no
// keyboard focus of its own. The owner forwards keys to the content and calls
// Dismiss on Escape (see SetOnDismiss for the close hook).
//
// **invariant:** Bounds() is in SCREEN coordinates (the popover is not parented
// under any CursorTransformer); it is recomputed from the anchor's screen rect
// every Layout/Draw so the paper stays glued to the trigger across scroll/
// resize. Hit-testing reads Bounds() each event, so click coverage tracks the
// drawn paper.
//
// **invariant:** OnDismiss is the single close path; both system-driven
// dismissal (click-outside) and the owner's Dismiss route through it.
type Popover struct {
	*core.BaseWidget
	anchor  core.Widget
	content core.Widget

	// Placement selects which edge of the anchor the paper opens on:
	// PopoverBelow drops beneath (flipping above), PopoverEnd opens
	// beside (flipping to the leading edge). Zero value PopoverBelow.
	Placement PopoverPlacement

	// MatchAnchorWidth pins the paper width to the anchor's width (the
	// dropdown/select shape). When false the paper takes the content's
	// natural width (menus, pickers), or the screen's width where that is
	// less and the content can take it.
	MatchAnchorWidth bool
	// PreferAbove forces the paper above the anchor when there is room.
	PreferAbove bool
	// MinWidth floors the paper width (0 = no floor).
	MinWidth int
	// Fixed pins the paper to the content's natural height — it never shrinks
	// to the room below the anchor (the dropdown default), because a picker
	// (calendar, clock) must not crop. It still flips above when there is no
	// room below, and clamps horizontally so it stays on screen.
	Fixed bool

	onDismiss func()
	screenH   int
	screenW   int
}

// NewPopover builds a popover hosting content, anchored to anchor. Call Show to
// register it on the popup layer and Dismiss (or click-outside) to close it.
func NewPopover(id string, anchor, content core.Widget) *Popover {
	p := &Popover{BaseWidget: core.NewBaseWidget(id), anchor: anchor, content: content}
	p.SetSelf(p)
	if content != nil {
		p.AddChild(content) // Children() → content, so the dispatcher hit-tests into it
	}
	return p
}

// SetOnDismiss registers a callback fired once when the popover is dismissed
// (click-outside or Dismiss). The owner uses it to clear its "open" pointer. An
// owner that builds new content for each open also unmounts the popover there
// ([core.FireUnmount]): it is in no tree, so nothing else does.
func (p *Popover) SetOnDismiss(fn func()) { p.onDismiss = fn }

// PopoverClosedByPress reports whether the press being handled has closed the
// popover called id of anchor. The press that closes a popover by missing it goes
// on to what it hit, and a control that opened the popover would open it again: a
// control that opens one from a click asks first, and leaves it closed on true.
// [Menu] and [ComboBox] ask by themselves.
//
// The anchor is the control that was pressed. Where one widget, a list say, is
// the anchor for many things to click, a click on the next of them is taken for a
// second click on the first.
func PopoverClosedByPress(id string, anchor core.Widget) bool {
	for _, p := range popup.ClosedByPress() {
		if p, ok := p.(*Popover); ok && p.anchor == anchor && p.ID() == id {
			return true
		}
	}
	return false
}

// Content returns the hosted content widget.
func (p *Popover) Content() core.Widget { return p.content }

// ScreenSize reports the screen the popover was last drawn on, zero before that.
// A dialog opened from its content is sized to it; see [dialogs.ScreenOf].
func (p *Popover) ScreenSize() (w, h int) { return p.screenW, p.screenH }

// Show registers the popover on the popup layer at its anchored rect.
func (p *Popover) Show() {
	p.SetBounds(p.paperRect())
	popup.ShowPopup(p)
}

// Dismiss removes the popover from the popup layer (idempotent); OnDismiss runs.
func (p *Popover) Dismiss() { popup.DismissPopup(p) }

// OnDismiss is the dispatcher-driven close path (popup.Popup). Fires the owner
// hook once; the popover instance is discarded by the owner afterwards.
func (p *Popover) OnDismiss() {
	if p.onDismiss != nil {
		p.onDismiss()
	}
}

// paperRect computes the screen-space paper anchored to the trigger, sized to
// the content, flipping above when it doesn't fit below.
func (p *Popover) paperRect() render.Rect {
	if p.anchor == nil {
		return p.Bounds()
	}
	anchorRect := dispatch.WidgetToScreenRect(p.anchor, p.anchor.Bounds()).Rect()
	var cn render.Size
	if p.content != nil {
		cn = p.content.Measure(render.Constraints{})
		if p.screenW > 0 && cn.W > p.screenW {
			// Wider than the screen: content that can wrap or shrink is asked
			// again for that width, so a phone shows all of it.
			cn = p.content.Measure(render.Constraints{MaxW: p.screenW})
		}
	}
	if p.Placement == PopoverEnd {
		return p.paperRectEnd(anchorRect, cn)
	}
	w := cn.W
	if p.MatchAnchorWidth {
		w = anchorRect.W
	}
	if w < p.MinWidth {
		w = p.MinWidth
	}
	naturalH := cn.H + 2*DropdownPaperPadY()

	// Above vs below: below by default; flip above when below is too tight and
	// there's more room on top (or PreferAbove). screenH == 0 (first frame, no
	// screen info) stays below without flipping.
	above := p.PreferAbove
	if p.screenH > 0 && !above {
		belowRoom := p.screenH - anchorRect.Bottom()
		if belowRoom < naturalH && anchorRect.Y > belowRoom {
			above = true
		}
	}
	if above {
		h := naturalH
		if p.screenH > 0 && h > anchorRect.Y && !p.Fixed {
			h = anchorRect.Y // shrink to the room above (dropdowns scroll; pickers don't)
		}
		return p.clampX(render.Rect{X: anchorRect.X, Y: anchorRect.Y - h, W: w, H: h})
	}
	h := naturalH
	if p.screenH > 0 && !p.Fixed {
		if avail := p.screenH - anchorRect.Bottom() - 4; avail > 0 && h > avail {
			h = avail // shrink to the room below (the content scrolls)
		}
	}
	return p.clampX(render.Rect{X: anchorRect.X, Y: anchorRect.Bottom(), W: w, H: h})
}

// paperRectEnd computes the PopoverEnd paper: beside the anchor row, which
// spans the parent paper's full width, so the submenu opens exactly one
// Space(1) gap past it. The top is offset by DropdownPaperPadY so the
// submenu's first row lines up with the anchor row (the submenu paper has
// the same top pad the parent row sits under). At the screen's trailing
// edge the paper flips to the anchor's leading edge with the same gap;
// at the bottom it shifts up until it fits, never above 0. Width and
// height follow the menu rules (content measure, MinWidth floor,
// scrollable shrink when not Fixed).
func (p *Popover) paperRectEnd(anchorRect render.Rect, cn render.Size) render.Rect {
	gap := theme.Active().Tokens.Space(1)
	w := cn.W
	if p.MatchAnchorWidth {
		w = anchorRect.W
	}
	if w < p.MinWidth {
		w = p.MinWidth
	}
	h := cn.H + 2*DropdownPaperPadY()
	if p.screenH > 0 && !p.Fixed && h > p.screenH {
		h = p.screenH // cap so the shift below can fit it (the content scrolls)
	}
	x := anchorRect.Right() + gap
	y := anchorRect.Y - DropdownPaperPadY()
	if p.screenW > 0 && x+w > p.screenW {
		x = anchorRect.X - gap - w // flip to the start side
	}
	if p.screenH > 0 && y+h > p.screenH {
		y = p.screenH - h // shift up until it fits
	}
	if y < 0 {
		y = 0
	}
	if x < 0 {
		x = 0
	}
	return render.Rect{X: x, Y: y, W: w, H: h}
}

// clampX keeps a popover's paper inside the screen horizontally — a menu or
// picker anchored near the right edge (or at a right-side cursor) would
// otherwise paint off-screen. Applies to every popover: a MatchAnchorWidth
// dropdown whose on-screen anchor already sits inside the viewport is
// unaffected, since its paper is placed at the anchor's X.
func (p *Popover) clampX(r render.Rect) render.Rect {
	if p.screenW <= 0 {
		return r
	}
	if r.X+r.W > p.screenW {
		r.X = p.screenW - r.W
	}
	if r.X < 0 {
		r.X = 0
	}
	return r
}

// bodyRect is the content region inside the paper (paper minus the menu
// paddingY at top and bottom).
func (p *Popover) bodyRect(paper render.Rect) render.Rect {
	return render.Rect{
		X: paper.X,
		Y: paper.Y + DropdownPaperPadY(),
		W: paper.W,
		H: paper.H - 2*DropdownPaperPadY(),
	}
}

// Measure reports the popover's natural paper size. Popups are drawn at their
// explicit Bounds, so this is only for layout-driven callers (tests, catalog).
func (p *Popover) Measure(render.Constraints) render.Size {
	r := p.paperRect()
	return render.Size{W: r.W, H: r.H}
}

// Layout self-positions: the popover ignores the rect the dispatcher passes
// (it has no parent layout) and snaps to the anchor's screen rect, laying the
// content into the body region. Draw refreshes this too, so even a skipped
// Layout still draws + hit-tests in lockstep.
func (p *Popover) Layout(render.Rect) {
	paper := p.paperRect()
	p.SetBounds(paper)
	if p.content != nil {
		p.content.Layout(p.bodyRect(paper))
	}
}

// paperRadiusFor resolves the paper's corner radius: the anchor's shape
// role and size, so a control's popup carries the same corner radius as
// the control (a ComboBox dropdown matches its trigger). An anchor whose
// shape resolves to a zero radius (Sharp) falls back to the theme's
// default shape role resolved from the paper, exactly like an
// unanchored popover; a theme whose Shape is Sharp still gives a square
// paper. Anchors with a non-zero radius (Menu, ComboBox, pickers) keep
// their radius.
func (p *Popover) paperRadiusFor(paper render.Rect) int {
	role := theme.Active().Tokens.Shape
	sizeR := paper
	if p.anchor != nil {
		role = p.anchor.Base().Shape()
		sizeR = p.anchor.Bounds()
		if theme.ShapeRadius(role, sizeR.W, sizeR.H) == 0 {
			role = theme.Active().Tokens.Shape
			sizeR = paper
		}
	}
	return theme.ShapeRadius(role, sizeR.W, sizeR.H)
}

// setPopupPaper records the paper's rounded shape on the content's row
// painters: the dropdownList's embedded List, a comboDropdown's option list
// and footer list, or a Tree used directly as content. Other content
// widgets ignore the shape.
func setPopupPaper(content core.Widget, paper render.Rect, radius int) {
	set := func(t *Tree) {
		t.popupPaperRadius, t.popupPaperY, t.popupPaperH, t.popupPaperPad =
			radius, paper.Y, paper.H, DropdownPaperPadY()
	}
	switch c := content.(type) {
	case *dropdownList:
		set(c.list)
	case *menuBody:
		set(c.list.list)
	case *comboDropdown:
		set(c.list)
		if c.footer != nil {
			set(c.footer)
		}
	case *Tree:
		set(c)
	}
}

// paperRadius is paperRadiusFor over the popover's current Bounds.
func (p *Popover) paperRadius() int { return p.paperRadiusFor(p.Bounds()) }

// Draw paints the menu paper chrome (shadow + surface + border) and the content
// on top. Recomputes the rect each frame so the paper follows the trigger.
func (p *Popover) Draw(s canvas.Surface) {
	if h := s.Bounds().Dy(); h != p.screenH {
		p.screenH = h
	}
	if w := s.Bounds().Dx(); w != p.screenW {
		p.screenW = w
	}
	paper := p.paperRect()
	p.SetBounds(paper)
	if paper.W <= 0 || paper.H <= 0 {
		return
	}
	// The paper's corners follow the ANCHOR's shape and size, not the paper's
	// own, so a control's popup carries the same corner radius as the control (a
	// ComboBox dropdown matches its trigger) instead of curving more just because
	// the paper is taller. Unanchored, it falls back to the theme's default shape
	// resolved from the paper. Neither role is a hardcoded literal, so both stay
	// theme-overridable.
	radius := p.paperRadiusFor(paper)
	DrawDropdownChrome(s, paper, radius)
	if p.content != nil {
		p.content.Layout(p.bodyRect(paper))
		// Hand the paper's rounded shape to the content's row painters so
		// first and last row washes clip to the paper's corners. A
		// dropdownList hands it to its embedded List; other content
		// ignores it.
		setPopupPaper(p.content, paper, radius)
		p.content.Draw(s)
	}
}

// Compile-time guard: Popover satisfies popup.Popup.
var _ popup.Popup = (*Popover)(nil)
