package dispatch

import (
	"github.com/ricochet2200/glimmer/action"
	"github.com/ricochet2200/glimmer/core"
)

// actionsReg is the action registry key-downs offer to after the bubble
// leaves them unhandled. Set via SetActions; nil disables the shortcut
// path entirely.
var actionsReg *action.Registry

// SetActions installs the registry an unhandled key-down fires through:
// after the bubble leaves the event unhandled (so a widget that handles
// the key first still wins — typing in a text field is unaffected) and
// before the built-in Tab and Escape handling, the dispatcher offers the
// event to reg.HandleKey from the focused widget, or the root when nothing
// is focused. Repeat events never fire actions. Nil removes the registry.
func SetActions(reg *action.Registry) {
	actionsReg = reg
}

// Actions returns the action registry SetActions installed, or nil when none
// is installed.
func Actions() *action.Registry {
	return actionsReg
}

// fireActionKey offers ev to the action registry from the focused widget
// (or root when nothing is focused) and marks it handled when it ran.
// No-op false when no registry is set, the event is a repeat, or nothing
// bound the chord.
func (d *Dispatcher) fireActionKey(root core.Widget, ev *core.KeyEvent) bool {
	if actionsReg == nil || ev == nil || ev.Repeat {
		return false
	}
	from := d.focused
	if from == nil {
		from = root
	}
	if from == nil {
		return false
	}
	if actionsReg.HandleKey(ev, from) {
		ev.Handled = true
		return true
	}
	return false
}
