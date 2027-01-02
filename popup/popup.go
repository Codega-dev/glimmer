package popup

import (
	"slices"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/render"
)

// Popup is a widget that floats above the main widget tree:
// dropdown menus, autocomplete suggestion lists, modal dialogs — any
// surface that has its own bounds and needs to receive clicks. Unlike
// a plain visual Overlay (drag image, tooltip glyph), a Popup
// PARTICIPATES IN HIT-TESTING: clicks inside its bounds route to it
// (or one of its descendants) through the normal dispatcher path, and
// clicks outside dismiss it.
//
// **invariant:** popup.Bounds() is in SCREEN coordinates. A popup is
// not parented under any normal widget — it lives on the dispatcher's
// popup layer, so no CursorTransformer applies. The widget that owns
// the popup is responsible for computing the popup's screen rect (use
// dispatch.WidgetToScreenRect on the trigger's bounds, then offset).
//
// **invariant:** the popup is dismissable. Click-outside dismisses it
// in LIFO order; OnDismiss runs once per dismissal even if the popup
// triggered it from inside (via popup.DismissPopup(self)).
type Popup interface {
	core.Widget
	// OnDismiss is invoked by the dispatcher when the popup is being
	// closed (any cause: click outside, programmatic DismissPopup,
	// dispatcher tear-down). The implementation should reset any
	// internal state (selection cursor, scroll offset) and notify
	// listeners. It is NOT responsible for removing itself from the
	// dispatcher — that already happened by the time this fires.
	OnDismiss()
}

// popupLayer manages the popup list and implements dispatch.PopupLayer.
type popupLayer struct {
	popups []Popup
	// pressClosed is what the press being handled closed; see ClosedByPress.
	pressClosed []Popup
}

// NewLayer creates a popup layer for attachment to a dispatcher with
// AttachPopupLayer. The package-level helpers (ShowPopup, DismissPopup,
// Widgets, HitTest) find the layer through the active dispatcher, so the
// dispatcher is the one place the live layer lives.
func NewLayer() dispatch.PopupLayer {
	return &popupLayer{}
}

// active returns the popup layer attached to the active dispatcher, or nil.
func active() *popupLayer {
	d := dispatch.ActiveDispatcher()
	if d == nil {
		return nil
	}
	l, _ := d.PopupLayer().(*popupLayer)
	return l
}

func (l *popupLayer) HitTest(cursor render.ScreenPoint) core.Widget {
	for i := len(l.popups) - 1; i >= 0; i-- {
		if hit := dispatch.HitTest(l.popups[i], render.Point(cursor)); hit != nil {
			return hit
		}
	}
	return nil
}

func (l *popupLayer) DismissMissed(cursor render.ScreenPoint) {
	l.pressClosed = nil
	if len(l.popups) == 0 {
		return
	}
	// Walk a copy so callbacks that themselves call DismissPopup
	// (e.g. a popup that closes itself in its OnDismiss) don't
	// disturb our iteration.
	snapshot := append([]Popup(nil), l.popups...)
	// LIFO from the top: dismiss popups the cursor misses until reaching
	// the first one containing it, then stop — a click inside a stacked
	// popup (a combo dropdown over its popover) belongs to that stack,
	// so the popups below it stay open. Only a click outside every popup
	// walks the whole stack.
	for i := len(snapshot) - 1; i >= 0; i-- {
		p := snapshot[i]
		if p.Bounds().ContainsPoint(render.Point(cursor)) {
			return
		}
		l.pressClosed = append(l.pressClosed, p)
		l.dismiss(p)
	}
}

// PressEnded tells the layer that the press which last called DismissMissed is
// over: its release, and the click that came of it, have been delivered.
func (l *popupLayer) PressEnded() { l.pressClosed = nil }

// IsRegistered reports whether w is one of the popups currently registered on
// the layer. The dispatcher asks this instead of hit-testing a popup's centre
// to decide whether a focused widget inside a popup is still attached: a
// second popup covering that point must not read as the first being closed.
func (l *popupLayer) IsRegistered(w core.Widget) bool {
	for _, p := range l.popups {
		if core.Widget(p) == w {
			return true
		}
	}
	return false
}

func (l *popupLayer) Draw(s canvas.Surface) {
	for _, p := range l.popups {
		p.Draw(s)
	}
}

func (l *popupLayer) show(p Popup) {
	if p == nil {
		return
	}
	l.popups = append(l.popups, p)
	core.MarkFrameDirty()
}

func (l *popupLayer) dismiss(p Popup) {
	if p == nil {
		return
	}
	for i, q := range l.popups {
		if q == p {
			l.popups = append(l.popups[:i], l.popups[i+1:]...)
			core.MarkFrameDirty()
			p.OnDismiss()
			return
		}
	}
}

// Depth reports how many popups are currently registered on the layer.
func (l *popupLayer) Depth() int {
	return len(l.popups)
}

// DismissAbove dismisses every popup at index n or above (index 0 is the
// outermost popup), newest first, through dismiss so each popup's OnDismiss
// runs exactly once. n <= 0 dismisses the whole stack; n >= Depth does
// nothing. Like DismissMissed it walks a snapshot, so callbacks that show or
// dismiss popups themselves don't disturb the walk.
func (l *popupLayer) DismissAbove(n int) {
	if n <= 0 {
		n = 0
	}
	if n >= len(l.popups) {
		return
	}
	snapshot := append([]Popup(nil), l.popups...)
	for i := len(snapshot) - 1; i >= n; i-- {
		l.dismiss(snapshot[i])
	}
}

// ShowPopup registers p on the active popup layer. The popup is
// hit-tested before the main tree and painted after it.
func ShowPopup(p Popup) {
	if l := active(); l != nil {
		l.show(p)
	}
}

// DismissPopup removes p from the popup layer and fires its OnDismiss.
// Safe to call when p is already absent.
func DismissPopup(p Popup) {
	if l := active(); l != nil {
		l.dismiss(p)
	}
}

// ClosedByPress returns the popups that the press of the mouse or a finger now
// being handled has closed because it missed them, newest first. They count until
// the release and its click have been delivered, or until a key is pressed: what a
// key opens is meant to open. Outside a press there are none.
//
// A control that opens a popup asks it before it does: the press that closed the
// popup may have been on that control, and then it was meant to close it. By the
// time the control hears of the press the popup is gone, so it cannot tell that
// from a press that is to open it.
func ClosedByPress() []Popup {
	if l := active(); l != nil {
		return slices.Clone(l.pressClosed)
	}
	return nil
}

// Widgets returns the registered popups as widgets, outermost first, so a host
// can walk them for per-frame work. A popup is detached from the app root (it
// lives on this layer instead), so MainWindow's Update walk cannot reach it
// through the tree — without this, an animating control inside a popup (a
// progress ripple, a caret) never advances and reads as dead.
func Widgets() []core.Widget {
	l := active()
	if l == nil {
		return nil
	}
	out := make([]core.Widget, 0, len(l.popups))
	for _, p := range l.popups {
		if w, ok := p.(core.Widget); ok {
			out = append(out, w)
		}
	}
	return out
}

// HitTest returns the deepest widget under cursor in the topmost popup
// containing it, or nil when the cursor is outside every popup. It is the
// package-level query behind the dispatcher's popup-first click routing,
// exposed so the drag controller can resolve drop targets the same way:
// a drag over a popover (an option-list reorder, a dialog's rows) must
// find the popup's drop targets, not the main-tree widgets underneath.
func HitTest(cursor render.ScreenPoint) core.Widget {
	if l := active(); l != nil {
		return l.HitTest(cursor)
	}
	return nil
}
