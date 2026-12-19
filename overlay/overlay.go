package overlay

import (
	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/render"
)

// Overlay is implemented by widgets that paint above the main widget tree.
// Overlays draw in MainWindow's deferred pass, in registration order, after
// Root.Draw finishes — so they appear on top regardless of where the widget
// sits in the tree. Use PushOverlay to register and PopOverlay to remove.
//
// An overlay is paint-only by default: it takes no input. To make an overlay
// receive clicks, hover and wheel, implement HitTestable as well — the
// dispatcher hit-tests HitTestable overlays above the main tree. Overlays
// that need exclusive input for a gesture can still grab it via CaptureMouse.
//
// **invariant:** DrawOverlay must not modify the widget tree or dispatcher
// state — it is called in the deferred draw pass after layout and input
// have settled for the frame.
type Overlay interface {
	DrawOverlay(s canvas.Surface)
}

// HitTestable is implemented by overlays that participate in input routing.
// HitTestOverlay returns the deepest widget of the overlay under p, or nil
// when the overlay has nothing there. An overlay that does not implement
// this interface stays paint-only, as before.
//
// **invariant:** the returned widget, if non-nil, is a descendant of (or
// equal to) the overlay widget.
type HitTestable interface {
	Overlay
	HitTestOverlay(p render.ScreenPoint) core.Widget
}

// DismissibleOverlay is implemented by transient overlays (dropdowns, menus,
// tooltips) that should auto-close when any other overlay is pushed. When
// PushOverlay registers a new entry, it first calls DismissOverlay on every
// currently-registered entry that implements this interface.
//
// Implementations should perform their normal close logic — including
// PopOverlay(self) — so that one close path serves both user dismissal and
// auto-dismiss-on-push.
//
// Persistent overlays (e.g. Dialog) intentionally do not implement this
// interface; they stack with each other and stay visible while transient
// overlays open above them.
//
// **invariant:** DismissOverlay must call PopOverlay(self) so the entry is
// removed from the stack; failing to do so leaks the overlay registration.
type DismissibleOverlay interface {
	Overlay
	DismissOverlay()
}

// overlayLayer manages the registered overlay list and implements
// dispatch.OverlayLayer so the dispatcher can call Draw without knowing
// about overlay types.
type overlayLayer struct {
	overlays []Overlay
}

// NewLayer creates an overlay layer for attachment to a dispatcher with
// AttachOverlayLayer. The package-level helpers (PushOverlay, PopOverlay,
// Widgets) find the layer through the active dispatcher, so the dispatcher
// is the one place the live layer lives.
func NewLayer() dispatch.OverlayLayer {
	return &overlayLayer{}
}

// active returns the overlay layer attached to the active dispatcher, or nil.
func active() *overlayLayer {
	d := dispatch.ActiveDispatcher()
	if d == nil {
		return nil
	}
	l, _ := d.OverlayLayer().(*overlayLayer)
	return l
}

func (l *overlayLayer) Draw(s canvas.Surface) {
	for _, o := range l.overlays {
		o.DrawOverlay(s)
	}
}

// HitTest returns the deepest widget under cursor among the HitTestable
// overlays, the last one pushed first. Paint-only overlays are skipped.
func (l *overlayLayer) HitTest(cursor render.ScreenPoint) core.Widget {
	for i := len(l.overlays) - 1; i >= 0; i-- {
		if ht, ok := l.overlays[i].(HitTestable); ok {
			if hit := ht.HitTestOverlay(cursor); hit != nil {
				return hit
			}
		}
	}
	return nil
}

// HitTestableWidgets returns the registered overlays that implement HitTestable,
// as widgets, in registration order.
func (l *overlayLayer) HitTestableWidgets() []core.Widget {
	out := make([]core.Widget, 0)
	for _, o := range l.overlays {
		if _, ok := o.(HitTestable); !ok {
			continue
		}
		if w, ok := o.(core.Widget); ok {
			out = append(out, w)
		}
	}
	return out
}

// IsRegistered reports whether w is one of the registered overlays.
func (l *overlayLayer) IsRegistered(w core.Widget) bool {
	if w == nil {
		return false
	}
	for _, o := range l.overlays {
		if ow, ok := o.(core.Widget); ok && ow == w {
			return true
		}
	}
	return false
}

// HitTestAfter is like HitTest but only considers overlays pushed after
// `after` (which must be a registered overlay). Used by the dispatcher to
// honour the capture limit for an overlay that holds the mouse capture.
func (l *overlayLayer) HitTestAfter(cursor render.ScreenPoint, after core.Widget) core.Widget {
	start := -1
	for i, o := range l.overlays {
		if ow, ok := o.(core.Widget); ok && ow == after {
			start = i
			break
		}
	}
	if start < 0 {
		return l.HitTest(cursor)
	}
	for i := len(l.overlays) - 1; i > start; i-- {
		if ht, ok := l.overlays[i].(HitTestable); ok {
			if hit := ht.HitTestOverlay(cursor); hit != nil {
				return hit
			}
		}
	}
	return nil
}

// PushOverlay registers o on the active overlay layer. Any currently-registered
// DismissibleOverlay entries are dismissed first so transient popups
// (dropdowns, menus, tooltips) don't bleed through new overlays.
func PushOverlay(o Overlay) {
	l := active()
	if l == nil {
		return
	}
	if len(l.overlays) > 0 {
		toDismiss := append([]Overlay(nil), l.overlays...)
		for _, existing := range toDismiss {
			if dis, ok := existing.(DismissibleOverlay); ok {
				dis.DismissOverlay()
			}
		}
	}
	l.overlays = append(l.overlays, o)
	core.MarkFrameDirty()
}

// PopOverlay removes o from the active overlay layer. Safe to call when o
// is not registered.
func PopOverlay(o Overlay) {
	l := active()
	if l == nil {
		return
	}
	for i, e := range l.overlays {
		if e == o {
			l.overlays = append(l.overlays[:i], l.overlays[i+1:]...)
			core.MarkFrameDirty()
			return
		}
	}
}

// Widgets returns the registered overlays that are widgets, in registration
// order, so a host can walk them for per-frame work. An overlay detaches from
// the app root when it is shown (Dialog.Show sets no parent), so MainWindow's
// Update walk cannot reach its content through the tree.
func Widgets() []core.Widget {
	l := active()
	if l == nil {
		return nil
	}
	out := make([]core.Widget, 0, len(l.overlays))
	for _, o := range l.overlays {
		if w, ok := o.(core.Widget); ok {
			out = append(out, w)
		}
	}
	return out
}
