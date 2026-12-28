package inputs

import (
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// EffectiveOverflowX is the mode the horizontal axis runs in: OverflowX when
// it is set to anything but OverflowDefault; else OverflowAuto — a derived
// axis fits the columns to their minimums first and scrolls sideways only
// when they still do not fit. Measure, Layout and the scroll paths read
// this, never the raw field.
//
// **invariant:** never returns OverflowDefault.
func (tt *Tree) EffectiveOverflowX() Overflow {
	if tt.OverflowX != OverflowDefault {
		return tt.OverflowX
	}
	return OverflowAuto
}

// derivedX reports whether the horizontal axis's Auto came from
// OverflowDefault rather than from the author. A derived axis fits before it
// scrolls: Measure reserves the horizontal gutter only when the columns
// cannot fit the width being asked about. Mirrors Container.derivedX, which
// additionally requires the axis size to be fixed; a Tree's X axis has no
// such requirement — the columns' floors decide.
func (tt *Tree) derivedX() bool { return tt.OverflowX == OverflowDefault }

// EffectiveOverflowY is the mode the vertical axis runs in: OverflowY when it
// is set to anything but OverflowDefault; else OverflowAuto when the author
// bounded the Tree's height — a vertical stretch weight above zero, or a max
// height hint above zero (a fixed height is a max height equal to the min
// height, so it is covered) — and OverflowVisible otherwise. Read at call
// time, not cached, because SetStretch, SetFixedSize and SetMaxSize are
// called after NewTree.
//
// **invariant:** never returns OverflowDefault.
func (tt *Tree) EffectiveOverflowY() Overflow {
	if tt.OverflowY != OverflowDefault {
		return tt.OverflowY
	}
	if tt.Hints.StretchV > 0 || tt.Hints.Max.H > 0 {
		return OverflowAuto
	}
	return OverflowVisible
}

// scrollsAny / absorbsAny report whether either axis is interactively
// scrollable / clips-and-absorbs its overflow.
func (tt *Tree) scrollsAny() bool {
	return tt.EffectiveOverflowX().scrolls() || tt.EffectiveOverflowY().scrolls()
}

// ScrollsX reports whether horizontal overflow is interactively scrollable
// (Auto/Scroll): content past the viewport's left/right edge is reachable by
// scrolling, not clipped away. Exported so layout checkers (pagecheck) can
// tell a scrollable overflow from a real containment violation.
func (tt *Tree) ScrollsX() bool { return tt.EffectiveOverflowX().scrolls() }

// ScrollsY reports whether vertical overflow is interactively scrollable
// (Auto/Scroll): content past the viewport's top/bottom edge is reachable by
// scrolling, not clipped away.
func (tt *Tree) ScrollsY() bool { return tt.EffectiveOverflowY().scrolls() }

// scrollBarW is the thickness of the Tree's own scrollbar bar, matching what
// Container hands ScrollState so the two read alike side by side. The space the
// bar claims out of the content beside it is
// Tokens.ScrollbarGutter(scrollBarW()): the bar plus a tight gap.
func (tt *Tree) scrollBarW() int {
	w := theme.Active().Tokens.Space(theme.ScrollbarUnits)
	return w
}

// gutterW / gutterH are the widths/heights the Tree's own scrollbars claim out
// of coreBounds — Tokens.ScrollbarGutter(scrollBarW()), the bar plus a tight
// gap — or 0 when the Tree isn't scrolling itself. Reading the cached
// visibility flags (rather than recomputing overflow) is what keeps column
// resolution from recursing — see the showVBar comment on the struct.
func (tt *Tree) gutterW() int {
	if !tt.showVBar {
		return 0
	}
	return theme.Active().Tokens.ScrollbarGutter(tt.scrollBarW())
}

func (tt *Tree) gutterH() int {
	if !tt.showHBar {
		return 0
	}
	return theme.Active().Tokens.ScrollbarGutter(tt.scrollBarW())
}

// bodyViewport is the rect the rows actually scroll within: coreBounds below the
// header and the RowOffset reservation, above the sticky insert-draft footer,
// and inside whatever gutters the scrollbars claim (coreBounds already removed
// those). This is the viewport handed to ScrollState.
func (tt *Tree) bodyViewport() render.Rect {
	core := tt.coreBounds()
	top := core.Y + tt.headerH() + tt.RowOffset
	h := core.Bottom() - tt.bottomChromeH() - top
	if h < 0 {
		h = 0
	}
	return render.Rect{X: core.X, Y: top, W: core.W, H: h}
}

// updateScrollMetrics decides which of the Tree's own scrollbars are showing,
// then feeds ScrollState the viewport + content extent and mirrors the resolved
// offsets back onto ScrollY / ScrollX — the fields every other geometry path
// already reads, so internal scrolling reuses all of it rather than forking it.
// The axes are independent: an axis whose effective mode does not scroll gets
// a content extent equal to the viewport (no range for wheel or drag, so the
// event bubbles to the owner) and its field (ScrollY or ScrollX) is never
// written here — an owner driving it by hand keeps its value.
//
// The visibility decision runs in two passes because reserving the vertical
// gutter narrows the columns, which can only make content TALLER (cells wrap
// into more lines) and the viewport NARROWER. Both effects push toward more
// overflow, never less, so a second pass is enough to settle: a bar that showed
// on the un-reserved measurement still shows on the reserved one.
func (tt *Tree) updateScrollMetrics() {
	if !tt.scrollsAny() {
		tt.showVBar, tt.showHBar = false, false
		tt.hBarWasShown = false
		return
	}
	tt.showVBar, tt.showHBar = false, false

	// Pass 1 — vertical, measured with no gutter reserved.
	if ey := tt.EffectiveOverflowY(); ey.scrolls() {
		vp := tt.bodyViewport()
		tt.showVBar = ey == OverflowScroll ||
			(ey == OverflowAuto && tt.TotalRowsHeight() > vp.H)
	}
	// Pass 2 — horizontal, measured against the width the vertical gutter left.
	// Row heights were measured at the old column widths, so drop the cache
	// first or the content extent describes a layout that no longer exists.
	if tt.showVBar {
		tt.invalidateCellMetrics()
		tt.ensureRowYs()
	}
	if ex := tt.EffectiveOverflowX(); ex.scrolls() {
		vp := tt.bodyViewport()
		tt.showHBar = ex == OverflowScroll ||
			(ex == OverflowAuto && tt.TotalColumnsWidth()+tt.trailingReserveW() > vp.W)
	}
	if tt.showHBar {
		tt.invalidateCellMetrics()
		tt.ensureRowYs()
	}

	vp := tt.bodyViewport()
	contentW, contentH := tt.TotalColumnsWidth()+tt.trailingReserveW(), tt.TotalRowsHeight()
	// An axis that does not scroll has no range: give it a content extent
	// equal to the viewport so wheel, drag and Clamp leave its offset at 0
	// and the event bubbles to the owner. Only a scrolling axis's field is
	// mirrored onto ScrollY / ScrollX.
	if !tt.EffectiveOverflowX().scrolls() {
		contentW = vp.W
	}
	if !tt.EffectiveOverflowY().scrolls() {
		contentH = vp.H
	}
	tt.scroll.SetMetrics(
		vp,
		// The trailing slot stays put at the right edge, so the columns scroll
		// past it: nothing in the last one ends under it.
		render.Size{W: contentW, H: contentH},
		tt.scrollBarW(), tt.showHBar, tt.showVBar)
	if tt.EffectiveOverflowY().scrolls() {
		tt.ScrollY = tt.scroll.OffsetY
	}
	if tt.EffectiveOverflowX().scrolls() {
		tt.ScrollX = tt.scroll.OffsetX
	}
	// A derived X axis can flip its bar on here when Layout is narrower than
	// the Measure that sized the Tree: the height Measure reported had no
	// room for the bar. Ask for another pass from the root, the same way
	// setDropGap does, so the next pass measures with the gutter. Only the
	// flip on matters — the flip off needs no extra room.
	wasShown := tt.hBarWasShown
	tt.hBarWasShown = tt.showHBar
	if tt.derivedX() && tt.showHBar && !wasShown {
		// Re-entrancy guard: the nested Layout below re-enters this function
		// with the same bounds; hBarWasShown already records the flip, so
		// that pass does not recurse again.
		tt.relayoutFromRoot()
	}
}

// relayoutFromRoot re-runs layout from the top of the Tree's subtree, the
// same mechanism setDropGap uses: every ancestor's Layout re-Measures its
// children (Container.Layout → arrange/layoutScrolled → child.Measure), so
// the next pass measures the Tree with the gutter this pass just revealed
// instead of the no-gutter size the previous pass handed down. The Tree
// itself is never laid out directly, so its stale bounds cannot freeze the
// pass. No new relayout channel: this is setDropGap's walk, factored out.
func (tt *Tree) relayoutFromRoot() {
	top := core.RootOf(tt)
	if top == nil || top == core.Widget(tt) {
		return
	}
	if b := top.Bounds(); b.W > 0 && b.H > 0 {
		top.Layout(b)
	}
}

// applyScrollOffset mirrors the ScrollState offsets onto ScrollY / ScrollX and
// re-lays the rows at the new position. Every interactive scroll path (wheel,
// thumb drag, track jump) funnels through here so the two representations never
// drift apart. Only a scrolling axis's field is written.
func (tt *Tree) applyScrollOffset() {
	if tt.EffectiveOverflowY().scrolls() {
		tt.ScrollY = tt.scroll.OffsetY
	}
	if tt.EffectiveOverflowX().scrolls() {
		tt.ScrollX = tt.scroll.OffsetX
	}
	tt.Layout(tt.Bounds())
	tt.Repaint()
}

// ScrollOffset reports the Tree's own scroll offsets. Meaningful only while an
// axis is Auto/Scroll; an OverflowVisible axis leaves ScrollY/ScrollX to the
// caller and this reports 0.
func (tt *Tree) ScrollOffset() (x, y int) { return tt.scroll.OffsetX, tt.scroll.OffsetY }

// SetScrollOffset moves the Tree's own scroll position, clamps it, and
// repositions the rows. Components for an axis whose effective mode does not
// scroll are no-ops: that axis's field is left to its owner.
func (tt *Tree) SetScrollOffset(x, y int) {
	// Only a scrolling axis takes the requested offset; a non-scrolling
	// axis's field stays with its owner.
	if tt.EffectiveOverflowX().scrolls() {
		tt.scroll.OffsetX = x
	}
	if tt.EffectiveOverflowY().scrolls() {
		tt.scroll.OffsetY = y
	}
	tt.scroll.Clamp()
	if tt.EffectiveOverflowY().scrolls() {
		tt.ScrollY = tt.scroll.OffsetY
	}
	if tt.EffectiveOverflowX().scrolls() {
		tt.ScrollX = tt.scroll.OffsetX
	}
	tt.Layout(tt.Bounds())
	tt.Repaint()
}

// ScrollBy implements core.Scroller through the Tree's ScrollState: it applies
// what it can of (dx, dy), relayouts only when an offset moved, and returns the
// unapplied remainder for outward chaining.
func (tt *Tree) ScrollBy(dx, dy int) (restX, restY int) {
	if dx == 0 && dy == 0 {
		return 0, 0
	}
	if !tt.scrollsAny() {
		return dx, dy
	}
	// A non-scrolling axis keeps its whole delta as remainder: ScrollState
	// has no range there, so the event bubbles to the owner.
	origX, origY := dx, dy
	if !tt.EffectiveOverflowX().scrolls() {
		dx = 0
	}
	if !tt.EffectiveOverflowY().scrolls() {
		dy = 0
	}
	if dx == 0 && dy == 0 {
		return origX, origY
	}
	beforeX, beforeY := tt.scroll.OffsetX, tt.scroll.OffsetY
	restX, restY = tt.scroll.ScrollBy(dx, dy)
	if tt.scroll.OffsetX != beforeX || tt.scroll.OffsetY != beforeY {
		tt.applyScrollOffset()
	}
	return restX, restY
}

// CanScroll implements core.Scroller. A Tree scrolls at any point in its area,
// so at is ignored; the ScrollState answers by axis and direction.
func (tt *Tree) CanScroll(_ render.Point, dx, dy int) bool {
	if !tt.scrollsAny() {
		return false
	}
	return tt.scroll.CanScroll(dx, dy)
}

// InScrollbar implements core.ScrollbarHit: p is in a visible scrollbar gutter
// of a Tree that scrolls on at least one axis.
func (tt *Tree) InScrollbar(p render.Point) bool {
	return tt.scrollsAny() && tt.scroll.InGutter(p)
}

var (
	_ core.Scroller     = (*Tree)(nil)
	_ core.ScrollbarHit = (*Tree)(nil)
)

// coreBounds is the Tree rect minus the top filter-bar band: the region the
// header, rows, columns, dividers, and reorder feedback live in. Bottom(), X,
// W, and Right() match Bounds(); only Y (→ headerTop) and H shrink, so
// full-height column geometry spans header→bottom without covering the band.
// Equal to Bounds() whenever the Tree isn't filtering.
func (tt *Tree) coreBounds() render.Rect {
	b := tt.Bounds()
	fb := tt.topBandH()
	b.Y += fb
	b.H -= fb
	// The Tree's own scrollbars live inside the frame, so the header strip,
	// columns, dividers and rows all stop short of them. Zero unless this Tree
	// scrolls itself (OverflowX/OverflowY).
	b.W -= tt.gutterW()
	b.H -= tt.gutterH()
	return b
}

// frameInner returns the box the outer border encloses: Bounds() inset by the
// border width. Draw clips ALL interior painting to it (the `inner` sub-
// surface), so no band — header strip, rule, rows, scrollbars, footer — can
// paint over the frame's straight runs; the frame itself is then painted last
// (render.DrawRoundedFrame) to settle the corner arcs the rectangular clip
// can't protect. Before this, each band painted edge-to-edge and a
// half-coverage repair stroke tried to restore the border after the fact —
// which left it visibly washed for exactly each band's height.
func (tt *Tree) frameInner(st *render.Style) render.Rect {
	b := tt.Bounds()
	if st == nil || st.BorderWidth <= 0 || st.BorderColor == nil {
		return b
	}
	bw := st.BorderWidth
	if 2*bw >= b.W || 2*bw >= b.H {
		return b
	}
	return render.Rect{X: b.X + bw, Y: b.Y + bw, W: b.W - 2*bw, H: b.H - 2*bw}
}

// HeaderTop reports the absolute Y of the column-header strip's top edge:
// Bounds().Y for most trees, shifted down past the filter-bar band when
// ShowFilter is on. Exposed for widget-shots tooling that simulates header
// clicks; a live app hit-tests the header through the dispatcher.
func (tt *Tree) HeaderTop() int { return tt.headerTop() }

// handleWheel scrolls the rows on wheel events, consuming the
// event only when the offset moved so an outer scroll takes over at
// either end of the range.
func (tt *Tree) handleWheel(ev *core.WheelEvent) {
	if !tt.scrollsAny() {
		return
	}
	step := theme.Active().Tokens.Space(theme.ScrollStepUnits)
	if tt.scroll.Wheel(ev.DX, ev.DY, step) {
		tt.applyScrollOffset()
		ev.Handled = true
	}
}

// handleMouseMove drives scrollbar dragging, resize/reorder drags,
// the resize cursor, header hover state, and row hover tracking.
func (tt *Tree) handleMouseMove(ev *core.MouseMoveEvent) {
	if tt.scroll.Dragging() {
		// A release that arrived as a move (no routed MouseUp) still has to
		// end the drag AND release capture, or every later event keeps
		// routing here and the rest of the UI freezes.
		if !ev.Buttons.IsPressed(core.MouseButtonLeft) {
			tt.scroll.EndDrag()
			dispatch.ReleaseMouseFor(tt)
			return
		}
		if tt.scroll.DragTo(ev.Pos) {
			tt.applyScrollOffset()
		}
		return
	}
	if tt.scrollsAny() && tt.scroll.Hover(ev.Pos) {
		tt.RepaintSelf()
	}
	if tt.resizingCol >= 0 {
		tt.updateResize(ev.Pos.X)
		return
	}
	if tt.reorderCol >= 0 {
		tt.updateReorder(ev.Pos.X)
		return
	}
	// Surface the resize cursor whenever the pointer sits in a
	// resizable column-divider hot zone (header strip only — divider
	// hits below the header are a row click). Reverts to default the
	// moment the pointer leaves the strip, so other widgets that
	// set their own cursors aren't fighting a stale shape.
	tt.updateResizeCursor(ev.Pos)
	// Header-column hover drives the hover-revealed "⋮" column-menu
	// button. -1 when the pointer isn't over the header strip.
	newHeaderCol := -1
	overHeader := !tt.SuppressHeader && ev.Pos.Y >= tt.headerTop() && ev.Pos.Y < tt.headerTop()+tt.headerH()
	if overHeader {
		newHeaderCol = tt.headerColAt(ev.Pos.X)
	}
	if newHeaderCol != tt.hotHeaderCol {
		tt.hotHeaderCol = newHeaderCol
		tt.RepaintSelf()
	}
	// The header-strip flag is its own state (hotHeaderCol is -1 over parts
	// of the strip); it repaints only when it flips the header box's reveal.
	if overHeader != tt.hotHeader {
		wasShown := tt.headerSelectBoxShown()
		tt.hotHeader = overHeader
		if tt.headerSelectBoxShown() != wasShown {
			tt.RepaintSelf()
		}
	}
	row, _ := tt.rowColAt(ev.Pos)
	var hot *TreeNode
	if row >= 0 && row < len(tt.visible) {
		hot = tt.visible[row]
	}
	if tt.RowPointer != nil && !overHeader {
		shape := core.CursorShapeDefault
		if hot != nil && tt.RowPointer(tt.RowKeyOf(hot)) {
			shape = core.CursorShapePointer
		}
		core.SetCursorShape(shape)
	}
	if hot != tt.hot {
		tt.hot = hot
		// Re-position the delete affordance for the new hot row
		// before the next paint. RepaintSelf doesn't trigger Layout,
		// so without this the icon button would draw (and hit-test)
		// at the previously-hot row's bounds — or at (0,0) when this
		// is its first appearance — which is the alignment bug the
		// user reported.
		tt.layoutDeleteBtn()
		// Under ActionsRevealOnHover the new hot row's floating group (its
		// trash included) is placed the same way.
		tt.layoutRowActions(hot)
		tt.RepaintSelf()
	}
}

// handleMouseUp ends scrollbar, resize, and reorder drags.
func (tt *Tree) handleMouseUp(ev *core.MouseEvent) {
	if ev.Button != core.MouseButtonLeft {
		return
	}
	if tt.scroll.Dragging() {
		tt.scroll.EndDrag()
		dispatch.ReleaseMouseFor(tt)
		return
	}
	if tt.resizingCol >= 0 {
		col := tt.resizingCol
		tt.resizingCol = -1
		if col < len(tt.columns) {
			tt.designerColumnResizedPub.Publish(DesignerColumnResizedEvent{Col: col, Width: tt.columns[col].Width})
		}
		ev.Handled = true
		return
	}
	if tt.reorderCol >= 0 {
		tt.endReorder()
		ev.Handled = true
	}
}
