package inputs

import (
	"image"
	"image/color"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// SplitterOrientation is horizontal (children stacked top/bottom) or
// vertical (children side by side).
type SplitterOrientation int

const (
	SplitterVertical   SplitterOrientation = iota // left | right
	SplitterHorizontal                            // top / bottom
)

// SplitterVariant is an alias for SplitterOrientation, kept so the Splitter
// family has its own Variant vocabulary while sharing the single axis scale
// (Vertical / Horizontal): an identical type, so Splitter* names keep
// compiling wherever they are used today (dock, openfiledialog, host
// pages). Fronted by the
// Variant()/SetVariant() pair below over the Orientation field — a Variant
// *field* would collide with the method and duplicate the live axis.
type SplitterVariant = SplitterOrientation

// Splitter divides its area between two children with a draggable handle.
//
// Sizing honors the children's own size hints, like every other glimmer
// layout: a pane pinned to a fixed extent on the split axis (Hints.Min ==
// Hints.Max) keeps that size and the other pane flexes to fill the rest.
// When neither pane is fixed, Ratio (the fraction given to First) governs the
// split; a Ratio of 0 means "auto" — the initial split is derived from the
// children's Preferred sizes (content-driven) rather than a forced 50/50. An
// under-filled splitter (one pane still nil) has no second size to derive from,
// so auto holds the empty pane's half open instead of letting the lone pane
// swallow the area — the empty slot stays visible and hit-testable
// (PaneRects / PaneIndexAt).
//
// The handle stays draggable in every mode: dragging a fixed pane rewrites
// that pane's fixed extent; dragging two flexible panes rewrites Ratio.
//
// **invariant:** Ratio is 0 (auto: size from the children's hints / content,
// or an even split while a pane is nil) or in (0, 1) (an explicit split
// fraction). A both-flexible drag writes an explicit Ratio in [0.05, 0.95];
// a drag with a fixed pane rewrites that pane's fixed extent instead.
// **invariant:** Hints.Min on the split axis is at least two MinPaneMult panes
// plus the handle, unless the splitter is pinned to an explicit fixed size on
// that axis.
// **invariant:** neither pane is laid out below MinPaneMult while the area
// affords two of them, whatever Ratio asks for — except a pane pinned to a
// fixed extent, which keeps exactly that extent.
// **invariant:** dragging is true only while the left button is held over the
// handle.
// **invariant:** resized publishes once per handle drag that moved the
// boundary, on release — never per mouse move, never for a click that did not
// move it.
type Splitter struct {
	*core.BaseWidget
	First, Second core.Widget
	Orientation   SplitterOrientation
	Ratio         float64
	// HandleMult is the handle's thickness as a Space multiple; 1.5 is the
	// 6px handle at the default 4px SpacingBase.
	HandleMult float64
	// MinPaneMult floors how small a pane may be squeezed, as a Space multiple.
	// Measure carries the resulting minimum onto Hints.Min along the split axis
	// (two panes plus the handle), so a parent short of room shrinks its other
	// children instead of crushing the panes past the point of being usable —
	// or, on a design surface, of being aimable as drop targets. 12 x the 4dp
	// grid is 48dp, the Material 3 minimum target size.
	MinPaneMult float64
	// HandleColor overlays the derived handle fill; zero follows the theme.
	HandleColor theme.ColorValue
	dragging    bool
	dragMoved   bool
	hovered     bool

	// resized broadcasts a finished handle drag; see SubscribeResized.
	resized core.Publisher[struct{}]
}

func NewSplitter(id string, orientation SplitterOrientation) *Splitter {
	s := &Splitter{
		BaseWidget:  core.NewBaseWidget(id),
		Orientation: orientation,
		Ratio:       0, // 0 = auto: derive the split from the children's sizes
		HandleMult:  1.5,
		MinPaneMult: 12,
	}
	s.SetStretch(1, 1)
	// Establish the floor up front, not only from Measure: a stretch child is
	// sized from the space its parent hands out and never gets measured, so a
	// minimum that only appears during Measure is invisible to the layout that
	// decides how far to squeeze it. Measure and Layout re-floor it so a later
	// Orientation / HandleMult / MinPaneMult change lands on the right axis.
	s.floorIntrinsicMin()
	s.OnMouseDown = func(ev *core.MouseEvent) {
		if ev.Button == core.MouseButtonLeft && s.handleRect().ContainsPoint(ev.Pos) {
			s.dragging = true
			s.dragMoved = false
			dispatch.CaptureMouse(s)
		}
	}
	s.OnMouseUp = func(ev *core.MouseEvent) {
		if ev.Button == core.MouseButtonLeft && s.dragging {
			s.dragging = false
			if dispatch.ActiveDispatcher() != nil && dispatch.ActiveDispatcher().Captured() == core.Widget(s) {
				dispatch.ReleaseMouse()
			}
			if s.dragMoved {
				s.dragMoved = false
				s.resized.Publish(struct{}{})
			}
		}
	}
	s.OnHover = func(ev *core.HoverEvent) {
		wasHovered := s.hovered
		s.hovered = ev.Entered && s.handleRect().ContainsPoint(ev.Pos)
		if s.hovered != wasHovered {
			s.RepaintSelf()
		}
	}
	s.OnMouseMove = func(ev *core.MouseMoveEvent) {
		if !s.dragging || !ev.Buttons.IsPressed(core.MouseButtonLeft) {
			return
		}
		s.dragBoundaryTo(ev.Pos)
		s.dragMoved = true
		s.Layout(s.Bounds())
		s.Repaint()
	}
	return s
}

// SubscribeResized registers fn to fire when a handle drag that moved the
// boundary ends (Ratio or the fixed pane's extent already rewritten). Returns
// a handle that unsubscribes fn when called.
func (s *Splitter) SubscribeResized(fn func()) func() {
	return s.resized.Subscribe(func(struct{}) { fn() })
}

// Variant returns the split axis (Vertical / Horizontal) under the
// framework's Variant name. Delegates to the Orientation field — the single
// source of truth, set at construction and writable after (Measure and
// Layout re-floor the minimums when it changes).
func (s *Splitter) Variant() SplitterVariant { return s.Orientation }

// SetVariant switches the split axis and repaints. Equivalent to writing the
// Orientation field; prefer it in new code. Measure/Layout pick up the new
// axis (including the intrinsic minimum floor) on the next pass.
func (s *Splitter) SetVariant(v SplitterVariant) {
	if s.Orientation == SplitterOrientation(v) {
		return
	}
	s.Orientation = v
	s.Repaint()
}

// dragBoundaryTo moves the split boundary so the handle centre tracks pos.
// When a pane is pinned to a fixed extent, that pane's fixed size is rewritten
// (so a fixed sidebar stays drag-resizable); otherwise the both-flexible Ratio
// is updated. Coordinates are along the split axis.
func (s *Splitter) dragBoundaryTo(pos render.Point) {
	var origin, extent, cursor int
	if s.Orientation == SplitterVertical {
		origin, extent, cursor = s.Bounds().X, s.Bounds().W, pos.X
	} else {
		origin, extent, cursor = s.Bounds().Y, s.Bounds().H, pos.Y
	}
	if extent <= 0 {
		return
	}
	// firstExtent is the first pane's size implied by the handle centre at
	// cursor (the handle straddles the boundary, half on each side).
	hi := extent - s.handleExtent()
	if hi < 0 {
		hi = 0
	}
	firstExtent := render.ClampInt((cursor-origin)-s.handleExtent()/2, 0, hi)
	secondExtent := extent - s.handleExtent() - firstExtent
	if secondExtent < 0 {
		secondExtent = 0
	}

	switch {
	case s.isFixedPane(s.First):
		s.setFixedExtent(s.First, firstExtent)
	case s.isFixedPane(s.Second):
		s.setFixedExtent(s.Second, secondExtent)
	default:
		avail := extent - s.handleExtent()
		if avail <= 0 {
			return
		}
		ratio := float64(firstExtent) / float64(avail)
		if ratio < 0.05 {
			ratio = 0.05
		}
		if ratio > 0.95 {
			ratio = 0.95
		}
		s.Ratio = ratio
	}
}

// SetChildren replaces the two children. Either may be nil.
func (s *Splitter) SetChildren(first, second core.Widget) {
	s.First = first
	s.Second = second
	if first != nil {
		first.SetParent(s)
	}
	if second != nil {
		second.SetParent(s)
	}
	s.Repaint()
}

// AddChild fills First, then Second. Lets the standard widget-tree builder
// (used by the host's goread/gowrite round-trip) populate the splitter via
// the same AddChild call it uses for every other container.
func (s *Splitter) AddChild(w core.Widget) {
	if w == nil {
		return
	}
	switch {
	case s.First == nil:
		s.First = w
	case s.Second == nil:
		s.Second = w
	default:
		return
	}
	w.SetParent(s)
	s.Repaint()
}

// InsertChild places w at pane position index, mirroring the indexed insert
// every other container offers: 0 puts it in the leading pane and shifts a
// sitting pane across, 1 puts it after the sitting one, and anything further
// clamps to the end. A full splitter is a no-op — there is no third pane, the
// same answer AddChild gives.
//
// The index counts the panes that are OCCUPIED, not the First/Second fields, so
// it survives a lone child sitting in Second (SetChildren(nil, w), or the state
// left behind when a transient child — the host's drop preview — is
// inserted at 0 and then removed again). Reading it as a field name instead
// made "insert at 1" fill First whenever First happened to be empty, so a drop
// aimed at the trailing pane previewed in the leading one.
func (s *Splitter) InsertChild(w core.Widget, index int) {
	if w == nil {
		return
	}
	kids := s.Children()
	if len(kids) >= 2 {
		return
	}
	index = render.ClampInt(index, 0, len(kids))
	kids = append(kids[:index:index], append([]core.Widget{w}, kids[index:]...)...)
	s.First, s.Second = kids[0], nil
	if len(kids) > 1 {
		s.Second = kids[1]
	}
	w.SetParent(s)
	s.Repaint()
}

// RemoveChild clears First or Second when it matches w, mirroring AddChild.
func (s *Splitter) RemoveChild(w core.Widget) {
	if w == nil {
		return
	}
	switch w {
	case s.First:
		s.First = nil
		w.SetParent(nil)
		s.Repaint()
	case s.Second:
		s.Second = nil
		w.SetParent(nil)
		s.Repaint()
	}
}

// HonorsChildIndex reports true: InsertChild addresses the panes by slot, so
// index 0 really is the leading pane. Satisfies [core.ChildHost].
func (s *Splitter) HonorsChildIndex() bool { return true }

func (s *Splitter) Children() []core.Widget {
	out := make([]core.Widget, 0, 2)
	if s.First != nil {
		out = append(out, s.First)
	}
	if s.Second != nil {
		out = append(out, s.Second)
	}
	return out
}

func (s *Splitter) Measure(c render.Constraints) render.Size {
	s.floorIntrinsicMin()
	return s.ClampToHints(render.Size{W: 200, H: 200}, c)
}

// floorIntrinsicMin raises Hints.Min on the split axis to two MinPaneMult panes
// plus the handle. The constructor calls it so the floor exists before anything
// measures or arranges the splitter — a stretch child is sized from the space
// its parent hands out and never gets measured at all, so a floor that only
// appeared during Measure would be invisible to the layout deciding how far to
// squeeze it. Measure and Layout call it again so a later change to
// Orientation, HandleMult or MinPaneMult lands on the right axis.
//
// A pane pinned to an explicit fixed size on that axis (Min == Max, what
// SetFixedSize writes) is left alone: a hard override is the caller saying they
// mean it, and raising Min would silently break the Min == Max pairing that
// marks the pane fixed.
func (s *Splitter) floorIntrinsicMin() {
	b := s.Base()
	if b == nil {
		return
	}
	min := 2*theme.Active().Tokens.Space(s.MinPaneMult) + s.handleExtent()
	if s.Orientation == SplitterVertical {
		if b.Hints.Max.W > 0 && b.Hints.Min.W == b.Hints.Max.W {
			return
		}
		if b.Hints.Min.W < min {
			b.Hints.Min.W = min
		}
		return
	}
	if b.Hints.Max.H > 0 && b.Hints.Min.H == b.Hints.Max.H {
		return
	}
	if b.Hints.Min.H < min {
		b.Hints.Min.H = min
	}
}

// axisExtent returns sz's size along the split axis (width for a vertical
// split, height for a horizontal one).
func (s *Splitter) axisExtent(sz render.Size) int {
	if s.Orientation == SplitterVertical {
		return sz.W
	}
	return sz.H
}

// isFixedPane reports whether w is pinned to a fixed extent on the split axis
// (Hints.Min == Hints.Max > 0) — the "Fixed" sizing mode. fixedExtent returns
// that pinned size.
func (s *Splitter) isFixedPane(w core.Widget) bool {
	_, ok := s.fixedExtent(w)
	return ok
}

func (s *Splitter) fixedExtent(w core.Widget) (int, bool) {
	if w == nil {
		return 0, false
	}
	h := w.Base().Hints
	mn, mx := s.axisExtent(h.Min), s.axisExtent(h.Max)
	if mn > 0 && mn == mx {
		return mn, true
	}
	return 0, false
}

// setFixedExtent pins w to size on the split axis, leaving the cross axis
// untouched. Used by the handle drag to resize a fixed pane.
func (s *Splitter) setFixedExtent(w core.Widget, size int) {
	if w == nil {
		return
	}
	if size < 0 {
		size = 0
	}
	b := w.Base()
	if s.Orientation == SplitterVertical {
		b.Hints.Min.W, b.Hints.Max.W = size, size
	} else {
		b.Hints.Min.H, b.Hints.Max.H = size, size
	}
}

// preferredExtent returns w's natural size along the split axis — its
// Preferred hint, or a Measure when unset. Used to seed an auto (Ratio==0)
// split from the panes' content rather than a fixed 50/50.
func (s *Splitter) preferredExtent(w core.Widget) int {
	if w == nil {
		return 0
	}
	if p := s.axisExtent(w.Base().Hints.Preferred); p > 0 {
		return p
	}
	return s.axisExtent(w.Measure(render.Constraints{}))
}

// paneExtents resolves the first and second pane sizes along the split axis for
// an area of the given extent, with the handle excluded from both. A fixed pane
// keeps its exact pinned size (no float rounding) and the other takes the rest;
// otherwise an explicit Ratio splits the space, and a zero Ratio derives the
// split from the children's preferred sizes. Layout and handleRect both read
// this so the drawn handle and the laid-out panes never disagree.
// first + handle + second == areaExtent (each clamped to >= 0).
func (s *Splitter) paneExtents(areaExtent int) (first, second int) {
	avail := areaExtent - s.handleExtent()
	if avail < 0 {
		avail = 0
	}
	if f, ok := s.fixedExtent(s.First); ok {
		first = render.ClampInt(f, 0, avail)
		return first, avail - first
	}
	if sec, ok := s.fixedExtent(s.Second); ok {
		second = render.ClampInt(sec, 0, avail)
		return avail - second, second
	}
	ratio := s.Ratio
	if ratio <= 0 {
		switch {
		case s.First == nil || s.Second == nil:
			// Auto derives the split from the *children's* sizes; with only one
			// child there is nothing to derive from, so an under-filled splitter
			// holds the empty pane's half open rather than letting the lone pane
			// swallow the whole area. Without this a splitter mid-authoring
			// (one pane filled) renders as if it had no second slot at all.
			ratio = 0.5
		case s.preferredExtent(s.First)+s.preferredExtent(s.Second) > 0:
			pf, ps := s.preferredExtent(s.First), s.preferredExtent(s.Second)
			ratio = float64(pf) / float64(pf+ps)
		default:
			ratio = 0.5
		}
	}
	ratio = clamp01(ratio)
	first = render.ClampInt(int(float64(avail)*ratio), 0, avail)
	return s.floorPanes(first, avail)
}

// floorPanes holds both panes at MinPaneMult whenever the area affords it. An
// auto split is derived from the panes' PREFERRED sizes, so a pane whose
// content is naturally small next to a naturally wide one (a Label beside a
// Tree) is handed a sliver — too thin to read, to click, or to aim a drop at,
// which is the size MinPaneMult exists to rule out. Below two floors' worth of
// room there is nothing to honour, so the requested split stands rather than
// pinning both panes to a size that no longer fits.
//
// A pane pinned to a fixed extent never reaches here: paneExtents returns that
// pane's exact size first, because a hard override is the caller saying they
// mean it.
func (s *Splitter) floorPanes(first, avail int) (int, int) {
	min := theme.Active().Tokens.Space(s.MinPaneMult)
	if avail < 2*min {
		return first, avail - first
	}
	first = render.ClampInt(first, min, avail-min)
	return first, avail - first
}

// CurrentRatio returns the effective split fraction over the splitter's current
// bounds — what the panes actually show, whether driven by a fixed pane, an
// explicit Ratio, or an auto content split. The property panel seeds its slider from
// this so an auto/fixed splitter reads its real split, not a stale 0.
func (s *Splitter) CurrentRatio() float64 {
	first, second := s.paneExtents(s.axisExtent(render.Size{W: s.Bounds().W, H: s.Bounds().H}))
	if first+second <= 0 {
		return 0.5
	}
	return float64(first) / float64(first+second)
}

// PaneRects returns the two pane rects over the splitter's current bounds. A
// pane's rect is its slot, whether or not the slot currently holds a widget —
// so a caller can hit-test "which half is the cursor over" on an empty or
// half-filled splitter, where First/Second carry no bounds of their own. The
// handle gap sits between the two and belongs to neither.
func (s *Splitter) PaneRects() (first, second render.Rect) {
	r := s.Bounds()
	if s.Orientation == SplitterVertical {
		fw, sw := s.paneExtents(r.W)
		return render.Rect{X: r.X, Y: r.Y, W: fw, H: r.H},
			render.Rect{X: r.X + fw + s.handleExtent(), Y: r.Y, W: sw, H: r.H}
	}
	fh, sh := s.paneExtents(r.H)
	return render.Rect{X: r.X, Y: r.Y, W: r.W, H: fh},
		render.Rect{X: r.X, Y: r.Y + fh + s.handleExtent(), W: r.W, H: sh}
}

// PaneIndexAt reports which pane slot contains pos: 0 for First, 1 for Second.
// The handle gap and any point outside the splitter resolve by which side of
// the boundary they fall on, so every point yields a slot.
func (s *Splitter) PaneIndexAt(pos render.Point) int {
	f, _ := s.PaneRects()
	if s.Orientation == SplitterVertical {
		if pos.X < f.X+f.W {
			return 0
		}
		return 1
	}
	if pos.Y < f.Y+f.H {
		return 0
	}
	return 1
}

// HasFixedPane reports whether either pane is pinned to a fixed extent on the
// split axis. The property panel hides the (then-inert) ratio slider in that case.
func (s *Splitter) HasFixedPane() bool {
	return s.isFixedPane(s.First) || s.isFixedPane(s.Second)
}

func (s *Splitter) Layout(r render.Rect) {
	s.floorIntrinsicMin()
	// No blanket repaint: SetBounds dirties on geometry change and the
	// drag handler repaints explicitly while dragging. An unconditional
	// repaint here re-rasterised the splitter at the frame rate.
	s.SetBounds(r)
	if s.First == nil && s.Second == nil {
		return
	}
	// Normalize negative area dimensions so child layouts never receive
	// negative W or H (e.g. when the splitter is placed in a zero-size area).
	areaW, areaH := r.W, r.H
	if areaW < 0 {
		areaW = 0
	}
	if areaH < 0 {
		areaH = 0
	}
	if s.Orientation == SplitterVertical {
		firstW, secondW := s.paneExtents(areaW)
		if s.First != nil {
			s.First.Layout(render.Rect{X: r.X, Y: r.Y, W: firstW, H: areaH})
		}
		if s.Second != nil {
			s.Second.Layout(render.Rect{X: r.X + firstW + s.handleExtent(), Y: r.Y, W: secondW, H: areaH})
		}
	} else {
		firstH, secondH := s.paneExtents(areaH)
		if s.First != nil {
			s.First.Layout(render.Rect{X: r.X, Y: r.Y, W: areaW, H: firstH})
		}
		if s.Second != nil {
			s.Second.Layout(render.Rect{X: r.X, Y: r.Y + firstH + s.handleExtent(), W: areaW, H: secondH})
		}
	}
}

// handleRect returns the draggable handle rect in screen coordinates — it sits
// in the gap between the two panes, derived from the same paneExtents Layout
// uses so the handle never drifts from the boundary it represents.
func (s *Splitter) handleRect() render.Rect {
	if s.Orientation == SplitterVertical {
		first, _ := s.paneExtents(s.Bounds().W)
		return render.Rect{X: s.Bounds().X + first, Y: s.Bounds().Y, W: s.handleExtent(), H: s.Bounds().H}
	}
	first, _ := s.paneExtents(s.Bounds().H)
	return render.Rect{X: s.Bounds().X, Y: s.Bounds().Y + first, W: s.Bounds().W, H: s.handleExtent()}
}

// splitterHandleFill is the handle's resting colour: the hairline tone that
// separates two panes. It reproduces what themes/build.go put in the old
// SplitterStyles.Handle table, read live so a theme edit cascades.
func splitterHandleFill(t theme.Tokens) color.RGBA { return t.OutlineVariant }

// effHandleColor reports the handle colour the property panel should show: the
// override when set, else the derived default recovered to its theme token.
func (s *Splitter) effHandleColor() theme.ColorValue {
	if !s.HandleColor.IsZero() {
		return s.HandleColor
	}
	return theme.ColorValueForColor(splitterHandleFill(theme.Active().Tokens))
}

func (s *Splitter) Draw(surf canvas.Surface) {
	if s.First != nil {
		s.First.Draw(surf)
	}
	if s.Second != nil {
		s.Second.Draw(surf)
	}
	fill := s.HandleColor.Or(splitterHandleFill(theme.Active().Tokens))
	render.DrawBackgroundBorder(surf, &render.Style{BackgroundColor: &fill}, s.handleRect())

	// Material 3 hover indicator: 1dp Primary line along the center of the handle.
	if s.hovered || s.dragging {
		hr := s.handleRect()
		tok := theme.Active().Tokens
		indCol := render.WithOpacity(tok.Primary, render.ActiveIndicatorOpacity)
		if s.Orientation == SplitterVertical {
			cx := hr.X + hr.W/2
			surf.FillRect(image.Rect(cx, hr.Y, cx+1, hr.Y+hr.H), indCol)
		} else {
			cy := hr.Y + hr.H/2
			surf.FillRect(image.Rect(hr.X, cy, hr.X+hr.W, cy+1), indCol)
		}
	}
}

// handleExtent is the handle's thickness in pixels: HandleMult resolved through
// the active theme's Space grid.
func (s *Splitter) handleExtent() int {
	return theme.Active().Tokens.Space(s.HandleMult)
}
