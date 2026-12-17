package dispatch

import (
	"time"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// PopupLayer is implemented by the popup subsystem and plugged into the
// Dispatcher by mainwindow. The dispatcher calls these methods to route
// hit-testing, click-outside dismissal, and painting for the popup layer.
//
// **invariant:** HitTest returns nil when the cursor falls outside every
// registered popup, allowing the dispatcher to fall through to main-tree
// hit-testing.
type PopupLayer interface {
	HitTest(cursor render.ScreenPoint) core.Widget
	DismissMissed(cursor render.ScreenPoint)
	Draw(s canvas.Surface)
}

// OverlayLayer is implemented by the overlay subsystem and plugged into the
// Dispatcher by mainwindow. The dispatcher calls Draw once per frame after
// the main tree to paint registered overlays, and HitTest to route input to
// hit-testable overlays.
//
// **invariant:** HitTest returns nil when no registered HitTestable overlay
// has content under the cursor, allowing the dispatcher to fall through to
// the next layer.
type OverlayLayer interface {
	Draw(s canvas.Surface)
	HitTest(cursor render.ScreenPoint) core.Widget
}

// DragLayer is implemented by the dnd subsystem and plugged into the
// Dispatcher by mainwindow. The dispatcher forwards mouse events so the
// drag state machine can track press→drag→drop transitions.
//
// **invariant:** OnMouseUp returns true only when a drag was active and
// consumed the up event; false means the up event should be handled normally.
// Active reports whether a drag is in progress; Cancel aborts it without a
// drop (the dispatcher calls it for an unhandled Escape, only while Active).
type DragLayer interface {
	Active() bool
	Cancel()
	OnMouseDown(target core.Widget, at render.Point)
	OnMouseMove(root core.Widget, at render.Point, when time.Time)
	OnMouseUp(at render.Point, when time.Time) bool
	DrawOverlay(s canvas.Surface)
}

// ResizeLayer is implemented by the resize subsystem and plugged into the
// Dispatcher by mainwindow. The dispatcher delegates runtime resize-handle
// tracking to this interface.
//
// **invariant:** Active returns true only while a resize drag is in progress;
// when true the dispatcher routes move/up events to the resize layer instead
// of normal hover/click logic.
type ResizeLayer interface {
	Active() bool
	TryStart(target core.Widget, ev *core.MouseEvent) bool
	ApplyDelta(pos render.Point)
	Finish()
}

// AttachPopupLayer plugs a PopupLayer implementation into the dispatcher.
// Called by mainwindow after creating the popup subsystem.
func (d *Dispatcher) AttachPopupLayer(p PopupLayer) { d.popupLayer = p }

// AttachOverlayLayer plugs an OverlayLayer implementation into the dispatcher.
func (d *Dispatcher) AttachOverlayLayer(o OverlayLayer) { d.overlayLayer = o }

// AttachDragLayer plugs a DragLayer implementation into the dispatcher.
func (d *Dispatcher) AttachDragLayer(dl DragLayer) { d.dragLayer = dl }

// AttachResizeLayer plugs a ResizeLayer implementation into the dispatcher.
func (d *Dispatcher) AttachResizeLayer(r ResizeLayer) { d.resizeLayer = r }

// DragLayer returns the attached DragLayer, or nil.
func (d *Dispatcher) DragLayer() DragLayer { return d.dragLayer }

// ResizeLayer returns the attached ResizeLayer, or nil.
func (d *Dispatcher) ResizeLayer() ResizeLayer { return d.resizeLayer }

// PopupLayer returns the attached PopupLayer, or nil. The popup package's
// helpers resolve their live layer through this getter on the active
// dispatcher, so the dispatcher is the one place that layer lives.
func (d *Dispatcher) PopupLayer() PopupLayer { return d.popupLayer }

// OverlayLayer returns the attached OverlayLayer, or nil. The overlay
// package's helpers resolve their live layer through this getter on the
// active dispatcher, so the dispatcher is the one place that layer lives.
func (d *Dispatcher) OverlayLayer() OverlayLayer { return d.overlayLayer }

// overlayIsRegistered reports whether w is a registered overlay, if the
// attached layer can answer; false otherwise.
func (d *Dispatcher) overlayIsRegistered(w core.Widget) bool {
	type ext interface {
		IsRegistered(core.Widget) bool
	}
	if e, ok := d.overlayLayer.(ext); ok {
		return e.IsRegistered(w)
	}
	return false
}

// overlayHitTestAfter asks the layer for overlays pushed after `after`, if it
// supports that; otherwise falls back to the full HitTest.
func (d *Dispatcher) overlayHitTestAfter(cursor render.ScreenPoint, after core.Widget) core.Widget {
	type ext interface {
		HitTestAfter(render.ScreenPoint, core.Widget) core.Widget
	}
	if e, ok := d.overlayLayer.(ext); ok {
		return e.HitTestAfter(cursor, after)
	}
	return nil
}

// overlayStopSet snapshots the set of registered HitTestable overlay widgets
// once, for use as the bubble-stop set during a single dispatch.
func (d *Dispatcher) overlayStopSet() map[core.Widget]bool {
	set := map[core.Widget]bool{}
	type ext interface {
		HitTestableWidgets() []core.Widget
	}
	if e, ok := d.overlayLayer.(ext); ok {
		for _, w := range e.HitTestableWidgets() {
			set[w] = true
		}
	}
	return set
}
