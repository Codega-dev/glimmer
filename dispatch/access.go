package dispatch

import "github.com/ricochet2200/glimmer/core"

// dropFocusForHidden drops keyboard focus when the focused widget is w or
// a descendant of w, now that w's own access is AccessHidden. The focused
// widget's EffectiveAccess is hidden, so focus goes even if the focused
// widget itself is still AccessWrite.
func (d *Dispatcher) dropFocusForHidden(w core.Widget) {
	if d.focused == nil || !isSelfOrDescendant(w, d.focused) {
		return
	}
	d.SetFocus(nil)
}

// closePopupsForHidden closes popups belonging to the hidden widget's
// subtree. A popup is closed when its widget (or the widget that opened
// it, its parent) is w or a descendant of w. Popup layers expose no
// dismissal by owner, so this asks the attached layer for the
// DismissFor extension the popup package implements; without it, only
// focus is dropped.
func (d *Dispatcher) closePopupsForHidden(w core.Widget) {
	if d.popupLayer == nil {
		return
	}
	type closer interface{ DismissFor(core.Widget) }
	if c, ok := d.popupLayer.(closer); ok {
		c.DismissFor(w)
	}
}

func isSelfOrDescendant(ancestor, w core.Widget) bool {
	for x := w; x != nil; x = x.Parent() {
		if sameWidget(x, ancestor) {
			return true
		}
	}
	return false
}
