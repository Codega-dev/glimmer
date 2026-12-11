package overlay

import (
	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
)

// Overlay is implemented by widgets that paint above the main widget tree.
// Overlays draw in MainWindow's deferred pass, in registration order, after
// Root.Draw finishes — so they appear on top regardless of where the widget
// sits in the tree. Use PushOverlay to register and PopOverlay to remove.
//
// Hit-testing is unchanged: overlays that need input grab it via CaptureMouse.
// The overlay system is purely about paint ordering.
//
// **invariant:** DrawOverlay must not modify the widget tree or dispatcher
// state — it is called in the deferred draw pass after layout and input
// have settled for the frame.
type Overlay interface {
	DrawOverlay(s canvas.Surface)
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
