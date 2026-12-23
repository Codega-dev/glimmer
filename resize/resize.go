package resize

import (
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// cursorTransformer mirrors dispatch.CursorTransformer. resize deliberately
// does not import dispatch, so the interface is redeclared here and probed
// structurally: widgets that implement it are found by assertion, not by name.
type cursorTransformer interface {
	TransformCursor(render.ScreenPoint) render.Point
}

// cursorInWidgetSpace maps a screen-space cursor point into w's own coordinate
// space — the space w.Bounds() and its children's Bounds live in — by applying
// the TransformCursor of every cursorTransformer that is a strict ancestor of
// w, starting from the outermost one and working inwards. w itself is excluded:
// its own transform does not apply to its own bounds. A w with no transforming
// ancestor gets the point unchanged.
func cursorInWidgetSpace(w core.Widget, p render.Point) render.Point {
	var ancestors []core.Widget
	for a := w.Parent(); a != nil; a = a.Parent() {
		ancestors = append(ancestors, a)
	}
	for i := len(ancestors) - 1; i >= 0; i-- {
		if t, ok := ancestors[i].(cursorTransformer); ok {
			p = t.TransformCursor(render.ScreenPoint(p))
		}
	}
	return p
}

// runtimeResizeState holds in-flight drag data for a Resizable widget.
// Snapshot of startMouse (the press position converted into the target's own
// coordinate space) plus startW/H lets ApplyDelta compute deltas from the
// cursor's position in that same space rather than accumulating per-frame.
type runtimeResizeState struct {
	target     core.Widget
	startMouse render.Point
	startW     int
	startH     int
}

// ResizeHandler implements dispatch.ResizeLayer. It tracks the in-flight
// runtime resize drag and delegates mouse-capture management to injected
// callbacks so it can remain import-cycle-free from dispatch.
//
// **invariant:** when Active() is false, TryStart is safe to call and
// ApplyDelta/Finish are no-ops.
type ResizeHandler struct {
	current      *runtimeResizeState
	captureMouse func(core.Widget)
	releaseMouse func()
}

// NewHandler returns a ResizeHandler wired with the dispatcher's CaptureMouse
// and ReleaseMouse callbacks. Call dispatch.AttachResizeLayer with the
// returned handler from mainwindow.
func NewHandler(captureMouse func(core.Widget), releaseMouse func()) *ResizeHandler {
	return &ResizeHandler{
		captureMouse: captureMouse,
		releaseMouse: releaseMouse,
	}
}

// Active reports whether a runtime resize drag is in progress.
func (h *ResizeHandler) Active() bool { return h.current != nil }

// HandleRect returns the SE handle rect for w in w's own coordinate space —
// the space of w.Bounds(). Lives inside bounds — unlike the host's handle it
// never overhangs.
func HandleRect(w core.Widget) render.Rect {
	b := w.Bounds()
	if b.W < render.RuntimeResizeHandleSize || b.H < render.RuntimeResizeHandleSize {
		return render.Rect{}
	}
	return render.Rect{
		X: b.X + b.W - render.RuntimeResizeHandleSize,
		Y: b.Y + b.H - render.RuntimeResizeHandleSize,
		W: render.RuntimeResizeHandleSize,
		H: render.RuntimeResizeHandleSize,
	}
}

// TryStart implements dispatch.ResizeLayer. Walks up from target looking for
// the nearest Resizable ancestor whose SE handle contains ev.Pos. ev.Pos is a
// screen-space cursor, so it is first converted into each candidate's own
// coordinate space with cursorInWidgetSpace — inside a transformed subtree a
// painted handle and a screen click only meet there. Calls captureMouse on the
// matching widget and returns true if a drag started.
func (h *ResizeHandler) TryStart(target core.Widget, ev *core.MouseEvent) bool {
	if target == nil || ev == nil || ev.Button != core.MouseButtonLeft {
		return false
	}
	for w := target; w != nil; w = w.Parent() {
		base := w.Base()
		if base == nil || !base.Resizable {
			continue
		}
		// w's own transform does not apply to w.Bounds(), so convert against
		// w's strict ancestors only.
		press := cursorInWidgetSpace(w, render.Point(ev.Pos))
		rect := HandleRect(w)
		if rect.W <= 0 || rect.H <= 0 || !rect.ContainsPoint(press) {
			continue
		}
		s := &runtimeResizeState{
			target:     w,
			startMouse: press,
			startW:     base.Hints.Preferred.W,
			startH:     base.Hints.Preferred.H,
		}
		// Zero is the "unset" sentinel; seed from rendered bounds so the
		// first cursor move computes a delta from where the widget actually is.
		if s.startW == 0 {
			s.startW = base.Bounds().W
		}
		if s.startH == 0 {
			s.startH = base.Bounds().H
		}
		h.current = s
		if h.captureMouse != nil {
			h.captureMouse(w)
		}
		return true
	}
	return false
}

// ApplyDelta implements dispatch.ResizeLayer. Updates Hints.Preferred from
// the cursor position — converted into the drag target's own coordinate space,
// the same space startMouse was taken in — and re-layouts the root to
// propagate the change.
func (h *ResizeHandler) ApplyDelta(pos render.Point) {
	d := h.current
	if d == nil || d.target == nil {
		return
	}
	base := d.target.Base()
	if base == nil {
		return
	}
	local := cursorInWidgetSpace(d.target, pos)
	dx := local.X - d.startMouse.X
	dy := local.Y - d.startMouse.Y
	newW := d.startW + dx
	newH := d.startH + dy

	floorW := base.Hints.Min.W
	if floorW < 1 {
		floorW = 1
	}
	floorH := base.Hints.Min.H
	if floorH < 1 {
		floorH = 1
	}
	if newW < floorW {
		newW = floorW
	}
	if newH < floorH {
		newH = floorH
	}
	if base.Hints.Max.W > 0 && newW > base.Hints.Max.W {
		newW = base.Hints.Max.W
	}
	if base.Hints.Max.H > 0 && newH > base.Hints.Max.H {
		newH = base.Hints.Max.H
	}
	base.Hints.Preferred.W = newW
	base.Hints.Preferred.H = newH

	root := core.RootOf(d.target)
	if rb := root.Bounds(); rb.W > 0 && rb.H > 0 {
		root.Layout(rb)
	}
	root.Repaint()
}

// Finish implements dispatch.ResizeLayer. Releases mouse capture and clears
// the active drag state. Idempotent — safe to call when no drag is active.
func (h *ResizeHandler) Finish() {
	if h.current == nil {
		return
	}
	h.current = nil
	if h.releaseMouse != nil {
		h.releaseMouse()
	}
}
