package dnd

import (
	"image"
	"time"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/popup"
	"github.com/ricochet2200/glimmer/render"
)

// dragThreshold is how far the cursor must travel after a left-button press
// before a drag starts. 8 pixels matches typical desktop conventions.
const dragThreshold = 8

// PastThreshold reports whether the cursor has travelled far enough from the
// press point to promote a press into a drag: more than dragThreshold pixels
// on either axis (Chebyshev distance), so a sloppy click never becomes a
// drag. Both the palette-drag controller and canvas-style move engines share
// it, so the press→drag boundary reads the same everywhere.
//
// **invariant:** PastThreshold(from, to) is false when from == to.
func PastThreshold(from, to render.Point) bool {
	return intAbs(to.X-from.X) > dragThreshold || intAbs(to.Y-from.Y) > dragThreshold
}

// Payload is the data that flows from a DragSource to a DropTarget. Type is a
// MIME-style identifier so targets can declare which payload kinds they accept
// without reflection. Data is opaque to the framework. Ghost, when non-nil,
// overrides the source widget's CacheImage as the drag ghost.
// SuppressCursorGhost asks DragController.DrawOverlay to skip the cursor-
// following preview — for sources whose drop target paints its own
// destination preview (e.g. the host's inline palette ghost), the
// cursor-side overlay would be redundant.
//
// **invariant:** Type is non-empty for every Payload produced by StartDrag.
type Payload struct {
	Type                string
	Data                interface{}
	Ghost               canvas.Surface
	SuppressCursorGhost bool
}

// DragSource is implemented by widgets that can originate a drag. StartDrag
// is called once when the cursor has moved past dragThreshold after a
// left-button press. Returning nil cancels the drag.
//
// A press arms the NEAREST DragSource in the hit widget's parent chain —
// the deepest widget under the cursor is usually a child of the draggable
// widget (a Tree row's cell Label). A source whose draggability depends on
// where the press landed gates in StartDrag: its own OnMouseDown stashes
// the pressed region (the Tree's pressHandleNode) and StartDrag returns
// nil when nothing relevant was pressed.
//
// **invariant:** StartDrag either returns nil (cancels the drag) or returns
// a Payload whose Type is non-empty.
type DragSource interface {
	StartDrag(at render.Point) *Payload
}

// DropTarget is implemented by widgets that can receive a drop.
//
//   - AcceptedTypes returns the MIME-style payload types this target wants.
//   - OnDragEnter / OnDragLeave fire as the cursor moves onto/off the target.
//   - OnDragOver fires on every cursor move inside the target; set ev.Accept=true
//     to signal acceptance.
//   - OnDrop fires on mouse-up when OnDragOver last set Accept=true.
//
// **invariant:** AcceptedTypes returns a non-empty slice; an empty slice
// means no payload type can ever match and the target never receives drops.
type DropTarget interface {
	AcceptedTypes() []string
	OnDragEnter(*core.DragEvent)
	OnDragOver(*core.DragEvent)
	OnDragLeave(*core.DragEvent)
	OnDrop(*core.DropEvent) bool
}

// DragHoverObserver is implemented by widgets that want drag-hover
// notifications without becoming the DropTarget — a TabView that
// auto-switches tabs when a drag dwells on a header, while the actual
// drop still resolves to whatever target owns the payload (an outer
// container, the design canvas, another widget's page).
//
// The controller calls OnDragHover on every cursor move during an
// active drag for each observer on the hit widget's parent chain,
// regardless of which DropTarget (if any) owns the cursor. at is the
// raw screen-space cursor, matching widget Bounds; when is the move's
// timestamp, which observers use for dwell timing.
//
// **invariant:** OnDragHover never mutates drop-target resolution and is
// idempotent across repeated calls with the same cursor position, so a
// drag sweeping across many frames behaves like one hovering in place.
type DragHoverObserver interface {
	OnDragHover(at render.Point, payloadType string, when time.Time)
}

// dragState tracks the press → drag → drop cycle.
type dragState int

const (
	dragIdle     dragState = iota
	dragPressing           // left button down on a candidate source; below threshold
	dragActive             // moved past threshold, source produced a payload
)

// DragController is the drag state machine that implements dispatch.DragLayer.
// Events are pushed in by the Dispatcher's mouse handlers. The controller
// decides when a drag starts, who the current target is, and when to fire
// OnDrop or cancel.
//
// **invariant:** when State() == dragIdle, Source(), CurrentTarget(), and
// Payload() all return nil.
type DragController struct {
	state              dragState
	source             core.Widget
	pressTarget        core.Widget
	pressAt            render.Point
	cursor             render.Point
	payload            *Payload
	target             core.Widget
	lastAccept         bool
	lastPreviewPainted bool
	ghost              canvas.Surface
	// ghostSrc is a drag source that held no cached layer when the drag
	// started (its style paints no background or border, so it keeps none).
	// DrawOverlay renders it, children included, into ghost on the first
	// active frame, where a backend-matched layer can be made from s.
	ghostSrc core.Widget
}

// NewController returns a new DragController ready for attachment to a
// Dispatcher via dispatch.AttachDragLayer.
func NewController() *DragController { return &DragController{} }

// State exposes the controller's current state for tests and debugging.
func (c *DragController) State() dragState { return c.state }

// Active reports whether a drag is in progress (post-threshold).
func (c *DragController) Active() bool { return c.state == dragActive }

// Source returns the widget that originated the active drag, or nil.
func (c *DragController) Source() core.Widget { return c.source }

// CurrentTarget returns the drop target the cursor is over right now, or nil.
func (c *DragController) CurrentTarget() core.Widget { return c.target }

// PayloadVal returns the payload of the active drag, or nil.
func (c *DragController) PayloadVal() *Payload { return c.payload }

// DragFeedbackVisible reports whether the active drag currently shows ANY
// affordance the user can see: the current drop target painting its own
// inline preview (PreviewPainted), or a cursor ghost the overlay will
// paint. False during an active drag means the gesture is invisible — it
// reads as "nothing is happening" even when the drop would land. The
// gesture harness asserts this on every active-drag frame.
func (c *DragController) DragFeedbackVisible() bool {
	if c.state != dragActive {
		return false
	}
	if c.lastPreviewPainted {
		return true
	}
	if c.payload != nil && c.payload.SuppressCursorGhost {
		return false
	}
	return c.ghost != nil || c.ghostSrc != nil
}

// OnMouseDown implements dispatch.DragLayer. Called by the Dispatcher's
// left-button-down handler with the deepest widget under the press; the
// controller arms the nearest DragSource in its parent chain.
func (c *DragController) OnMouseDown(target core.Widget, at render.Point) {
	c.reset()
	src := findDragSource(target)
	if src == nil {
		tracef("press %v on %s: no DragSource in parent chain", at, target)
		return
	}
	tracef("press %v on %s: armed %s", at, target, src)
	c.state = dragPressing
	c.pressTarget = src
	c.pressAt = at
	c.cursor = at
}

// findDragSource walks up from the hit widget to the nearest DragSource —
// the deepest widget under a press is usually a child of the draggable
// widget (a Tree row's cell Label), mirroring findAcceptingTarget on the
// drop side. Arming an ancestor is safe for press-gated sources: their own
// OnMouseDown stashes where the press landed (the Tree's pressHandleNode),
// an interactive child that consumes the press prevents that stash, and the
// threshold-cross StartDrag returns nil, cancelling the drag.
func findDragSource(start core.Widget) core.Widget {
	for w := start; w != nil; w = w.Parent() {
		if _, ok := w.(DragSource); ok {
			return w
		}
	}
	return nil
}

// OnMouseMove implements dispatch.DragLayer. Called by the Dispatcher on
// cursor movement; transitions pressing→dragging and routes enter/leave/over
// events to drop targets.
func (c *DragController) OnMouseMove(root core.Widget, at render.Point, when time.Time) {
	c.cursor = at
	switch c.state {
	case dragPressing:
		if !PastThreshold(c.pressAt, at) {
			return
		}
		src, ok := c.pressTarget.(DragSource)
		if !ok {
			c.reset()
			return
		}
		payload := src.StartDrag(c.pressAt)
		if payload == nil {
			tracef("threshold crossed at %v: %s.StartDrag returned nil — drag cancelled", at, c.pressTarget)
			c.reset()
			return
		}
		tracef("threshold crossed at %v: %s.StartDrag → payload %q", at, c.pressTarget, payload.Type)
		c.state = dragActive
		c.source = c.pressTarget
		c.payload = payload
		c.captureGhost(c.source)
		c.updateTarget(root, at, when)
	case dragActive:
		c.updateTarget(root, at, when)
	}
}

// OnMouseUp implements dispatch.DragLayer. Called by the Dispatcher when the
// left button is released. Returns true if the controller consumed the event
// (suppresses synthesized click).
func (c *DragController) OnMouseUp(at render.Point, when time.Time) bool {
	switch c.state {
	case dragPressing:
		c.reset()
		return false
	case dragActive:
		if c.target != nil && c.lastAccept {
			tracef("release %v: drop %q on %s", at, c.payload.Type, c.target)
			ev := &core.DropEvent{
				ID:          core.NextEventID(),
				Pos:         targetPos(c.target, at),
				ScreenPos:   at,
				PayloadType: c.payload.Type,
				Payload:     c.payload.Data,
				When:        when,
			}
			if dt, ok := c.target.(DropTarget); ok {
				dt.OnDrop(ev)
			}
		} else if c.target != nil {
			tracef("release %v: target %s never accepted — drag dies", at, c.target)
			c.fireLeave(at, when)
		} else {
			tracef("release %v: no drop target — drag dies", at)
		}
		c.reset()
		return true
	}
	return false
}

// ghostAlpha is the cursor follower's opacity — half-transparent so it reads as
// a preview the user is holding, not a solid pasted copy.
const ghostAlpha = 0.5

// DrawOverlay implements dispatch.DragLayer. Paints the drag ghost at
// the current cursor with 50 % alpha so the user feels like they're
// holding the dragged widget. Skipped under two conditions:
//
//  1. The payload sets SuppressCursorGhost — full opt-out, used by
//     sources whose drop UX never wants a cursor follower.
//  2. The current drop target's last OnDragOver set
//     ev.PreviewPainted=true — the target is rendering its own inline
//     preview of the destination and a second cursor-side ghost would
//     just be redundant. When the cursor moves off any container that
//     paints a preview, the next OnDragOver leaves PreviewPainted
//     false and the cursor ghost reappears, keeping the drag visually
//     continuous between "in-target" and "between-targets" states.
func (c *DragController) DrawOverlay(s canvas.Surface) {
	if c.state != dragActive {
		return
	}
	if c.payload != nil && c.payload.SuppressCursorGhost {
		return
	}
	if c.lastPreviewPainted {
		return
	}
	if c.ghost == nil && c.ghostSrc != nil {
		c.ghost = renderGhost(s, c.ghostSrc)
		c.ghostSrc = nil
	}
	if c.ghost != nil {
		b := c.ghost.Bounds()
		at := image.Pt(c.cursor.X-b.Dx()/2, c.cursor.Y-b.Dy()/2)
		s.DrawSurfaceAlpha(c.ghost, at, ghostAlpha)
	}
}

// targetPos localizes the screen-space drag point at into target's own
// coordinate space, so a DropTarget nested under a CursorTransformer (a graph
// node laid out in node-local coords, a scrolled overlay) computes drop
// positions and inline-preview ghosts against its own Bounds. It is the
// identity for a target with no transform ancestor (the common case), so
// top-level drop targets are unaffected.
func targetPos(target core.Widget, at render.Point) render.Point {
	if target == nil {
		return at
	}
	return dispatch.CursorInWidgetSpace(target, render.ScreenPoint(at))
}

func (c *DragController) updateTarget(root core.Widget, at render.Point, when time.Time) {
	if c.payload == nil {
		return
	}
	newTarget := c.resolveTarget(root, at)
	if newTarget != c.target {
		tracef("target %s → %s (cursor %v)", c.target, newTarget, at)
		if c.target != nil {
			c.fireLeave(at, when)
		}
		c.target = newTarget
		c.lastAccept = false
		c.lastPreviewPainted = false
		if newTarget != nil {
			ev := &core.DragEvent{
				ID:          core.NextEventID(),
				Pos:         targetPos(newTarget, at),
				ScreenPos:   at,
				PayloadType: c.payload.Type,
				Payload:     c.payload.Data,
				When:        when,
			}
			if dt, ok := newTarget.(DropTarget); ok {
				dt.OnDragEnter(ev)
			}
		}
	}
	if c.target != nil {
		ev := &core.DragEvent{
			ID:          core.NextEventID(),
			Pos:         targetPos(c.target, at),
			ScreenPos:   at,
			PayloadType: c.payload.Type,
			Payload:     c.payload.Data,
			When:        when,
		}
		if dt, ok := c.target.(DropTarget); ok {
			dt.OnDragOver(ev)
		}
		if ev.Accept != c.lastAccept {
			tracef("over %s: accept %v → %v", c.target, c.lastAccept, ev.Accept)
		}
		c.lastAccept = ev.Accept
		c.lastPreviewPainted = ev.PreviewPainted
	}
	c.notifyHoverObservers(root, at, when)
}

// notifyHoverObservers calls OnDragHover on every DragHoverObserver on
// the hit widget's parent chain, independent of drop-target resolution.
// A TabView nested inside another DropTarget (the design canvas, an
// outer container) still sees the hover and can auto-switch tabs, while
// the resolved target keeps owning the eventual drop.
func (c *DragController) notifyHoverObservers(root core.Widget, at render.Point, when time.Time) {
	if c.payload == nil {
		return
	}
	for w := c.resolveHit(root, at); w != nil; w = w.Parent() {
		if ho, ok := w.(DragHoverObserver); ok {
			ho.OnDragHover(at, c.payload.Type, when)
		}
	}
}

// resolveHit returns the raw widget under the cursor using the same
// popup → capture → root priority as resolveTarget, but without the
// DropTarget-acceptance walk — hover observers care where the cursor
// is, not who owns the drop.
func (c *DragController) resolveHit(root core.Widget, at render.Point) core.Widget {
	if hit := popup.HitTest(render.ScreenPoint{X: at.X, Y: at.Y}); hit != nil {
		return hit
	}
	if captured := dispatch.Captured(); captured != nil {
		if h := dispatch.HitTest(captured, at); h != nil {
			return h
		}
		return captured
	}
	return dispatch.HitTest(root, at)
}

func (c *DragController) fireLeave(at render.Point, when time.Time) {
	if c.target == nil || c.payload == nil {
		return
	}
	ev := &core.DragEvent{
		ID:          core.NextEventID(),
		Pos:         targetPos(c.target, at),
		ScreenPos:   at,
		PayloadType: c.payload.Type,
		Payload:     c.payload.Data,
		When:        when,
	}
	if dt, ok := c.target.(DropTarget); ok {
		dt.OnDragLeave(ev)
	}
	c.target = nil
	c.lastAccept = false
	c.lastPreviewPainted = false
}

func (c *DragController) reset() {
	c.state = dragIdle
	c.source = nil
	c.pressTarget = nil
	c.pressAt = render.Point{}
	c.payload = nil
	c.target = nil
	c.lastAccept = false
	c.lastPreviewPainted = false
	c.ghost = nil
	c.ghostSrc = nil
}

func (c *DragController) captureGhost(src core.Widget) {
	if c.payload != nil && c.payload.Ghost != nil {
		c.ghost = c.payload.Ghost
		return
	}
	if src == nil {
		return
	}
	bw := src.Base()
	if bw.CacheImage() == nil {
		// No cached layer to borrow: render the source on the first overlay.
		c.ghostSrc = src
		return
	}
	c.ghost = bw.CacheImage()
}

// renderGhost draws src (its own paint and its children) into a layer the
// size of its bounds, made from s so it matches s's backend. src draws at its
// window position, so it is drawn into a window-sized scratch layer and its
// rectangle copied out. It returns nil for a source with no area.
func renderGhost(s canvas.Surface, src core.Widget) canvas.Surface {
	b := src.Bounds()
	if b.W <= 0 || b.H <= 0 {
		return nil
	}
	sb := s.Bounds()
	if sb.Dx() <= 0 || sb.Dy() <= 0 {
		return nil
	}
	full := s.NewLayer(sb.Dx(), sb.Dy())
	src.Draw(full)
	g := s.NewLayer(b.W, b.H)
	g.DrawSurface(full, image.Pt(-b.X, -b.Y))
	return g
}

// resolveTarget picks the drop target for the cursor, mirroring the
// dispatcher's capturedOrHitTest routing so drags resolve targets in the
// same places clicks do:
//
//  0. Walk the popup layer (newest first). Popups paint above everything
//     except the drag ghost, so they hit-test above everything too — a
//     drag over an option-list popover must find its rows, not the
//     main-tree widgets underneath. Falls through when nothing in the
//     popups accepts the payload.
//  1. With mouse capture active, hit-test INTO the captured subtree. A
//     modal Dialog detaches from the tree on Show and captures the mouse,
//     so drop targets inside it (two trees in a wizard dialog) are
//     reachable only through the captured widget — the root hit-test
//     below can never see them.
//  2. Still captured but nothing under the cursor accepts: fall back to
//     the captured widget's own chain. A widget that captured for this
//     drag (the design canvas mid node-move) stays the target even when
//     the live hit-test drifts off it — its inline drop preview reflows
//     the layout under the cursor, and a transient off-target hit would
//     otherwise fire a spurious OnDragLeave that cancels the move.
//     Capture is exclusive either way: a modal's drag never leaks to
//     targets underneath it.
//  3. No capture (palette drags): plain hit-test from the root.
func (c *DragController) resolveTarget(root core.Widget, at render.Point) core.Widget {
	if hit := popup.HitTest(render.ScreenPoint{X: at.X, Y: at.Y}); hit != nil {
		if t := findAcceptingTarget(hit, c.payload.Type); t != nil {
			return t
		}
	}
	if captured := dispatch.Captured(); captured != nil {
		if t := findAcceptingTarget(dispatch.HitTest(captured, at), c.payload.Type); t != nil {
			return t
		}
		return findAcceptingTarget(captured, c.payload.Type)
	}
	return findAcceptingTarget(dispatch.HitTest(root, at), c.payload.Type)
}

// findAcceptingTarget walks up from start through parents looking for the
// nearest widget that implements DropTarget and lists a pattern matching
// the payload type in AcceptedTypes (see mimeMatch — parameterized
// patterns constrain by instance, so same-state rules need no hooks).
// Returns nil if nothing in the chain accepts.
func findAcceptingTarget(start core.Widget, payloadType string) core.Widget {
	for w := start; w != nil; w = w.Parent() {
		dt, ok := w.(DropTarget)
		if !ok {
			continue
		}
		for _, t := range dt.AcceptedTypes() {
			if mimeMatch(t, payloadType) {
				return w
			}
		}
	}
	return nil
}

// NewDraggable attaches DragSource behaviour to an existing core.BaseWidget.
func NewDraggable(w *core.BaseWidget, mime string, dataFn func() interface{}) *DraggableWidget {
	return &DraggableWidget{BaseWidget: w, mime: mime, dataFn: dataFn}
}

// DraggableWidget wraps a core.BaseWidget to implement DragSource using a
// caller-supplied data function.
//
// **invariant:** mime is non-empty; dataFn may be nil (produces a Payload with
// no Data).
type DraggableWidget struct {
	*core.BaseWidget
	mime   string
	dataFn func() interface{}
}

func (d *DraggableWidget) StartDrag(_ render.Point) *Payload {
	if d.dataFn == nil {
		return &Payload{Type: d.mime}
	}
	return &Payload{Type: d.mime, Data: d.dataFn()}
}

// NewDropTarget wraps a core.BaseWidget to implement DropTarget for the
// given MIME types, calling onDrop when something compatible lands on it.
// The drop is auto-accepted (Accept=true on every OnDragOver).
func NewDropTarget(w *core.BaseWidget, mimes []string, onDrop func(*core.DropEvent) bool) *DropTargetWidget {
	return &DropTargetWidget{BaseWidget: w, mimes: append([]string(nil), mimes...), onDrop: onDrop}
}

// DropTargetWidget wraps a core.BaseWidget to implement DropTarget with
// auto-accept behaviour and a single drop callback.
//
// **invariant:** mimes is non-empty (otherwise no payload type would match).
type DropTargetWidget struct {
	*core.BaseWidget
	mimes  []string
	onDrop func(*core.DropEvent) bool
}

func (d *DropTargetWidget) AcceptedTypes() []string       { return d.mimes }
func (d *DropTargetWidget) OnDragEnter(_ *core.DragEvent) {}
func (d *DropTargetWidget) OnDragOver(ev *core.DragEvent) { ev.Accept = true }
func (d *DropTargetWidget) OnDragLeave(_ *core.DragEvent) {}
func (d *DropTargetWidget) OnDrop(ev *core.DropEvent) bool {
	if d.onDrop == nil {
		return false
	}
	return d.onDrop(ev)
}

// Compile-time proofs that the wrap helpers honour the contracts they
// advertise.
var _ DragSource = (*DraggableWidget)(nil)
var _ DropTarget = (*DropTargetWidget)(nil)

// Cancel aborts an active drag without firing OnDrop. The current drop
// target receives OnDragLeave before state is cleared. Called by the
// dispatcher when Esc is pressed while a drag is in progress.
func (c *DragController) Cancel() {
	if c.state == dragActive && c.target != nil {
		c.fireLeave(c.cursor, time.Now())
	}
	c.reset()
}

func intAbs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
