package inputs

import (
	"image"
	"math"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// dropdownList is the shared row body for the dropdown family (ComboBox /
// Autocomplete / menu-button): a *List that renders the rows, selection,
// checkbox cells, group subheaders, and keyboard navigation natively, plus the
// one thing the List itself lacks — vertical scrolling (wheel, clamp, and a
// slim scrollbar) for option sets taller than the dropdown body.
//
// It is the content child of a Popover: the Popover owns the floating
// paper (anchor, flip, dismiss, menu chrome) and lays this widget into the
// paper's body region; dropdownList lays the List into that same region with
// the current scroll offset and paints the scrollbar on top. Owners configure
// the embedded List directly (SetRoot, Selection, OnNodeActivate, RenderRow
// cell, …) and read selection back from it.
//
// **invariant:** Bounds() is the paper's body region, in screen pixels (the
// Popover is on the popup layer with no CursorTransformer). The List is laid
// into the same region; scrollY is clamped to [0, maxScroll] every Draw, and
// the List clips its rows to Bounds via the sub-image passed to its Draw.
type dropdownList struct {
	*core.BaseWidget
	list    *Tree // a TreeList-variant Tree (single-column flat list)
	scrollY int
	wheel   core.WheelSteps // the part of a pixel the wheel has asked for so far

	// rowTooltips shows the full label in a hover tooltip when the hovered
	// row's column-0 content is ellipsised (wider than the row gives it). Menu
	// enables it so a capped-width menu still exposes a long value. The tip is
	// painted here, inside the popup-layer draw, so it lands above the paper.
	rowTooltips bool
	rowTip      *ToolTip
}

// dropdownList is the body's Scroller: the dispatcher's touch pan finds it as
// the nearest Scroller above the list Tree, which declines because this list
// is pinned to OverflowY Visible — the dropdown scrolls it. The body sits on
// the popup layer with no scrolling ancestor.
var _ core.Scroller = (*dropdownList)(nil)

func newDropdownList(id string) *dropdownList {
	d := &dropdownList{
		BaseWidget: core.NewBaseWidget(id),
		list:       NewList(id + "_list"),
	}
	d.SetSelf(d)
	d.list.OverflowX = OverflowVisible     // pinned to Visible: the dropdown owns sideways scrolling too
	d.list.OverflowY = OverflowVisible     // this list is pinned to Visible because the dropdown scrolls it
	d.list.MinimalChrome = true            // clean menu chrome (no row dividers / grid)
	d.list.flatSurface = true              // the Popover paper is the surface; don't paint our own box
	d.list.CellTruncate = TruncateEllipsis // menu rows are single-line; a long item ellipsises, never wraps
	d.list.SetDense(true)
	d.list.Selection = SelectionSingle
	d.AddChild(d.list) // Children() -> list, so the dispatcher hit-tests into it
	// Wheel scrolls the body. The List is the hit target (a child), so the
	// handler lives on it; the Tree is pinned to Visible and has no native
	// wheel handling of its own.
	d.list.OnWheel = func(ev *core.WheelEvent) {
		d.scrollBy(d.wheel.Take(-ev.DY * float64(d.rowHeight())))
		ev.Handled = true
	}
	return d
}

// rowHeight is the per-row pixel height (the List's dense row height, or
// whatever the owner set via SetRowHeight).
func (d *dropdownList) rowHeight() int {
	return d.list.RowHeightPx()
}

// SetRowHeight targets a single-line row height (ComboBox asks for 36). There is
// no absolute row-height knob any more, so it picks the vertical-padding multiple
// whose single-line row lands closest to h. 0 leaves the current height.
func (d *dropdownList) SetRowHeight(h int) {
	if h <= 0 {
		return
	}
	base := theme.Active().Tokens.SpacingBase
	if base == 0 {
		base = 4
	}
	pad := int(math.Round(float64(h-d.list.textLineH()) / 2 / float64(base)))
	if pad < 0 {
		pad = 0
	}
	d.list.RowPadV = pad
}

// naturalWidth is the paper width at which every visible row's column-0 content
// renders without clipping: the widest measured cell (label + leading icon,
// through the List's own cell path) plus the row's leading offset and the L/R
// cell padding. Menu sizes its popover to this so a long label ("Configure
// data") isn't cut off; ComboBox matches its trigger's width but floors the
// paper at this, so a narrow bare trigger still opens a readable menu. Measures through the real cell geometry
// rather than re-deriving it, so it can't drift out of sync with how rows draw.
func (d *dropdownList) naturalWidth() int {
	l := d.list
	pad := l.cellPad()
	// Flat single-column list: no checkbox lead, no caret indent. The offset is
	// just the (usually zero) drag-handle gutter, but read it per node so a
	// reorderable list still reserves the gutter.
	lead := 0
	for _, n := range l.visible {
		if off := l.col0LeadOffset(n, false, false); off > lead {
			lead = off
		}
	}
	return lead + pad + l.measureColumnCellWidth(0) + pad
}

// contentHeight is the total pixel height of every visible row — the natural
// (unscrolled, unclamped) body height.
func (d *dropdownList) contentHeight() int {
	return d.list.rowYOf(len(d.list.VisibleNodes()))
}

// maxScroll is how far the body can scroll before its last row reaches the
// bottom edge (0 when everything fits in the current Bounds).
func (d *dropdownList) maxScroll() int {
	over := d.contentHeight() - d.Bounds().H
	if over < 0 {
		return 0
	}
	return over
}

// scrollBy adjusts the scroll offset by dy pixels, clamped to [0, maxScroll].
func (d *dropdownList) scrollBy(dy int) {
	maxS := d.maxScroll()
	ns := d.scrollY + dy
	if ns < 0 {
		ns = 0
	}
	if ns > maxS {
		ns = maxS
	}
	if ns != d.scrollY {
		d.scrollY = ns
		d.list.ScrollY = ns
		d.RepaintSelf()
	}
}

// ScrollBy implements core.Scroller: dy moves the body offset through
// scrollBy — clamped to [0, maxScroll], mirrored into the Tree, repainted —
// and returns exactly the part it could not apply, for outward chaining.
// There is no horizontal offset here, so dx always comes back unapplied.
// ScrollBy(0, 0) returns (0, 0) and changes nothing.
func (d *dropdownList) ScrollBy(dx, dy int) (restX, restY int) {
	if dx == 0 && dy == 0 {
		return 0, 0
	}
	before := d.scrollY
	d.scrollBy(dy)
	return dx, dy - (d.scrollY - before)
}

// CanScroll implements core.Scroller. The body scrolls on the vertical axis
// only, so at is ignored; true only when ScrollBy would move the offset, and
// CanScroll(at, 0, 0) is false.
func (d *dropdownList) CanScroll(_ render.Point, dx, dy int) bool {
	if dy == 0 {
		return false
	}
	return render.ClampInt(d.scrollY+dy, 0, d.maxScroll()) != d.scrollY
}

// scrollToRow nudges the scroll offset so the visible row at index row is fully
// in view (the keyboard "hot row into view" path).
func (d *dropdownList) scrollToRow(row int) {
	if row < 0 {
		return
	}
	top := d.list.rowYOf(row)
	bottom := d.list.rowYOf(row + 1)
	bodyH := d.Bounds().H
	switch {
	case top < d.scrollY:
		d.scrollY = top
	case bottom > d.scrollY+bodyH:
		d.scrollY = bottom - bodyH
	}
	if m := d.maxScroll(); d.scrollY > m {
		d.scrollY = m
	}
	if d.scrollY < 0 {
		d.scrollY = 0
	}
	d.list.ScrollY = d.scrollY
}

// Measure reports the natural body size: the owner's anchor width is supplied
// by the Popover (MatchAnchorWidth), so only the content height matters here.
func (d *dropdownList) Measure(render.Constraints) render.Size {
	return render.Size{H: d.contentHeight()}
}

// Layout positions the List over the same body region and syncs the scroll
// offset into it. An overflowing list leaves the scrollbar's gutter free.
func (d *dropdownList) Layout(r render.Rect) {
	d.SetBounds(r)
	if m := d.maxScroll(); d.scrollY > m {
		d.scrollY = m
	}
	d.list.ScrollY = d.scrollY
	body := r
	if d.contentHeight() > r.H {
		body.W -= theme.Active().Tokens.ScrollbarGutter(dropdownScrollbarW())
	}
	d.list.Layout(body)
}

func (d *dropdownList) Draw(s canvas.Surface) {
	b := d.Bounds()
	if b.W <= 0 || b.H <= 0 {
		return
	}
	if m := d.maxScroll(); d.scrollY > m {
		d.scrollY = m
	}
	d.list.ScrollY = d.scrollY
	// Clip the List's rows to the body so scrolled-out rows can't bleed past
	// the paper (the Popover passes the full screen, not a clipped sub-image).
	clip := image.Rect(b.X, b.Y, b.X+b.W, b.Y+b.H)
	d.list.Draw(s.SubSurface(clip))
	// Scrollbar, when the content overflows. Reconstruct the enclosing paper
	// (body ± paddingY) so the shared helper places the track over the body.
	contentH := d.contentHeight()
	if contentH > b.H {
		paper := render.Rect{X: b.X, Y: b.Y - DropdownPaperPadY(), W: b.W, H: b.H + 2*DropdownPaperPadY()}
		DrawDropdownScrollbar(s, paper, d.scrollY, contentH, b.H)
	}
	if d.rowTooltips {
		d.drawHotRowTooltip(s)
	}
}

// drawHotRowTooltip paints a tooltip carrying the hovered row's full column-0
// label when that label is ellipsised (its natural width exceeds the space the
// row gives it). No-op when nothing is hovered or the label fits. Painted last,
// inside the popup-layer draw, so the chip sits above the menu paper — a plain
// tooltip registered on the overlay layer would draw under it.
func (d *dropdownList) drawHotRowTooltip(s canvas.Surface) {
	l := d.list
	node := l.hot
	if node == nil || node.Label == "" {
		return
	}
	idx := l.indexOf(node)
	if idx < 0 {
		return
	}
	cell := l.cellFor(node, 0)
	if cell == nil {
		return
	}
	lead := l.col0LeadOffset(node, false, false)
	avail := d.Bounds().W - lead - 2*l.cellPad()
	if cell.Measure(render.Constraints{MaxW: 4096, MaxH: 4096}).W <= avail {
		return // fits — nothing to reveal
	}
	top := l.bodyTop() + l.rowYOf(idx)
	rowRect := render.Rect{X: d.Bounds().X, Y: top, W: d.Bounds().W, H: l.rowHOf(idx)}
	if d.rowTip == nil {
		d.rowTip = NewToolTip(d.ID()+"_rowtip", node.Label)
		// Beside the row (submenu-style) so it never masks the neighbouring items.
		d.rowTip.Placement = PlacementRight
	}
	d.rowTip.DrawAnchored(s, rowRect, node.Label)
}
