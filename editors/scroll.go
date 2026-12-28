package editors

import (
	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// ScrollOffset returns the current vertical scroll offset in pixels.
func (e *Editor) ScrollOffset() int { return e.offsetY }

// SetScrollOffset sets the vertical scroll offset in pixels and clamps
// it into the valid range. Use this from external callers (tests, host
// apps) instead of mutating offsetY directly.
func (e *Editor) SetScrollOffset(y int) {
	e.offsetY = y
	e.clampScrollOffset()
}

// scrollbarW is the width of the scroll thumb track, in the theme's
// scrollbar units. The track is hidden when content fits in the viewport.
func scrollbarW() int {
	return theme.Active().Tokens.Space(theme.ScrollbarUnits)
}

// scrollTrack is the bounds-local rect the thumb runs in. A Field's bar stays
// inside its padding, clear of the border. A Page has no border, so its bar runs
// down the edge of the surface, as the bar of any other scrolled surface does,
// and not through the middle of the reading margin.
func (e *Editor) scrollTrack() render.Rect {
	w := scrollbarW()
	if e.variant == theme.EditorPage {
		return render.Rect{X: e.Bounds().W - w, W: w, H: max(1, e.viewportHeight())}
	}
	pad := e.themedStyle().Padding
	return render.Rect{
		X: e.Bounds().W - pad.Right - w, Y: pad.Top,
		W: w, H: max(1, e.viewportHeight()-pad.Top-pad.Bottom),
	}
}

// scrollGutter is the width the text gives up while the bar shows. On a Page the
// margin holds the bar, so the text gives up only what the margin lacks.
func (e *Editor) scrollGutter() int {
	gutter := theme.Active().Tokens.ScrollbarGutter(scrollbarW())
	if e.variant == theme.EditorPage {
		return max(0, gutter-e.themedStyle().Padding.Right)
	}
	return gutter
}

// contentHeight returns the natural pixel height of the document — the
// sum of every block's measured height. Reads layoutCache, which is
// populated by populateLayoutCache, so it's only valid post-Layout.
func (e *Editor) contentHeight() int {
	st := e.themedStyle()
	max := 0
	for _, ch := range e.Doc.Children() {
		lo, ok := e.layoutCache[ch.NodeID()]
		if !ok {
			continue
		}
		bottom := lo.Origin.Y + lo.Size.H
		if bottom > max {
			max = bottom
		}
	}
	if max == 0 {
		return 0
	}
	return max + st.Padding.Bottom
}

// viewportHeight returns the editor's bounds height — the visible
// portion of the document.
func (e *Editor) viewportHeight() int {
	return e.Bounds().H
}

// maxScrollOffset returns the largest valid value for OffsetY. Negative
// when the document fits inside the viewport.
func (e *Editor) maxScrollOffset() int {
	d := e.contentHeight() - e.viewportHeight()
	if d < 0 {
		return 0
	}
	return d
}

// clampScrollOffset clips OffsetY to the legal range. Called after any
// state change that might invalidate it (mutation, layout, viewport
// resize).
func (e *Editor) clampScrollOffset() {
	if e.offsetY < 0 {
		e.offsetY = 0
	}
	if m := e.maxScrollOffset(); e.offsetY > m {
		e.offsetY = m
	}
}

// revealCaret adjusts OffsetY so the caret's line lies inside the
// viewport. No-op when the caret is already visible. Called after
// keymap-driven caret moves so arrow keys / Page navigation never lose
// the cursor.
func (e *Editor) revealCaret() {
	leaf := FindNode(e.Doc, e.Selection.Focus.NodeID)
	if leaf == nil {
		return
	}
	block := BlockOf(e.Doc, leaf.NodeID())
	if block == nil {
		return
	}
	lo, ok := e.layoutCache[block.NodeID()]
	if !ok {
		return
	}
	// One row of headroom so the caret never sits flush against the
	// edge after auto-scroll.
	margin := render.BasicTextHeight
	top := lo.Origin.Y - margin
	bottom := lo.Origin.Y + render.BasicTextHeight + margin
	if top < e.offsetY {
		e.offsetY = top
	}
	if bottom > e.offsetY+e.viewportHeight() {
		e.offsetY = bottom - e.viewportHeight()
	}
	e.clampScrollOffset()
}

// scrollbarVisible reports whether the editor should render its
// scrollbar — only when content overflows the viewport.
func (e *Editor) scrollbarVisible() bool {
	return e.maxScrollOffset() > 0
}

// scrollbarThumbRect returns the bounds-local rect of the scrollbar
// thumb. Only meaningful when scrollbarVisible() is true.
func (e *Editor) scrollbarThumbRect() render.Rect {
	track := e.scrollTrack()
	trackH := track.H
	contentH := e.contentHeight()
	viewportH := e.viewportHeight()
	// Thumb proportional to viewport / content, with a minimum height
	// so it stays grabbable on long files.
	thumbH := trackH * viewportH / contentH
	if thumbH < 24 {
		thumbH = 24
	}
	if thumbH > trackH {
		thumbH = trackH
	}
	max := e.maxScrollOffset()
	thumbY := track.Y
	if max > 0 {
		thumbY += (trackH - thumbH) * e.offsetY / max
	}
	return render.Rect{X: track.X, Y: thumbY, W: track.W, H: thumbH}
}

// paintScrollbar draws the track and thumb in the editor's right strip.
// No-op when content fits.
func (e *Editor) paintScrollbar(layer canvas.Surface) {
	if !e.scrollbarVisible() {
		return
	}
	trackCol, thumbCol, _ := theme.Active().ScrollbarColors()
	track := e.scrollTrack()
	fillRect(layer, float64(track.X), float64(track.Y), float64(track.W), float64(track.H), trackCol)
	thumb := e.scrollbarThumbRect()
	render.DrawRoundedFilled(layer, thumb, theme.ScrollbarThumbRadius(thumb.W, thumb.H), thumbCol)
}

// pointInScrollbar reports whether a bounds-local point sits over the
// scrollbar thumb.
func (e *Editor) pointInScrollbar(local render.Point) bool {
	if !e.scrollbarVisible() {
		return false
	}
	r := e.scrollbarThumbRect()
	return local.X >= r.X && local.X < r.X+r.W &&
		local.Y >= r.Y && local.Y < r.Y+r.H
}

// scrollByWheelDelta is the OnWheel handler body. dy is the ebiten
// wheel delta; positive delta scrolls down (reveals later lines).
// Scrolling dismisses any hover popup: it is anchored to pre-scroll
// content and would otherwise float over the wrong text.
func (e *Editor) scrollByWheelDelta(dy float64) {
	step := theme.Active().Tokens.Space(theme.ScrollStepUnits)
	if step <= 0 {
		step = 32
	}
	e.pointAt("", render.Point{}) // the text moves away under the pointer
	e.offsetY, _ = e.wheel.Scroll(e.offsetY, e.maxScrollOffset(), -dy*float64(step))
	e.dismissHover()
	e.Repaint()
}

// ScrollBy applies a scroll delta to the editor's offsetY.
// Positive dy moves the offset down (reveals later content).
// Horizontal delta dx is returned as restX (whole delta),
// vertical delta dy is applied to offsetY with clamping.
// Scrolling dismisses any hover popup and repaints when the offset moved.
// ScrollBy(0, 0) returns (0, 0) and changes nothing.
func (e *Editor) ScrollBy(dx, dy int) (restX, restY int) {
	if dx == 0 && dy == 0 {
		return 0, 0
	}
	before := e.offsetY
	if dy != 0 {
		e.offsetY += dy
		e.clampScrollOffset()
	}
	if e.offsetY != before {
		e.dismissHover()
		e.Repaint()
	}
	// Horizontal delta is returned whole; vertical reports what the clamp
	// refused so an enclosing Scroller can take the remainder.
	return dx, dy - (e.offsetY - before)
}

// CanScroll reports whether a vertical delta would move the editor's offset.
// The editor has no horizontal scrolling, so dx-only deltas are false, and at
// is ignored because it scrolls at any point in its bounds. CanScroll(at, 0, 0)
// is always false.
func (e *Editor) CanScroll(_ render.Point, dx, dy int) bool {
	if dx == 0 && dy == 0 {
		return false
	}
	if dy == 0 {
		return false
	}
	return render.ClampInt(e.offsetY+dy, 0, e.maxScrollOffset()) != e.offsetY
}

// The editor participates in touch panning and scrollbar thumb dragging.
var (
	_ core.Scroller     = (*Editor)(nil)
	_ core.ScrollbarHit = (*Editor)(nil)
)

// InScrollbar reports whether a point p (in the widget's own coordinate space)
// sits over the scrollbar thumb. It converts p to bounds-local coordinates
// the way the editor's mouse-down handler does.
func (e *Editor) InScrollbar(p render.Point) bool {
	local := render.Point{X: p.X - e.Bounds().X, Y: p.Y - e.Bounds().Y}
	return e.pointInScrollbar(local)
}
