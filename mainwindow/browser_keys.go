package mainwindow

import (
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
)

// This file decides which browser shortcuts the web build lets through to the
// browser. Ebiten's canvas keydown listener calls preventDefault on every key
// it sees, so reload, the address bar, zoom, print and find do nothing while
// glimmer has focus unless glimmer stops the event before Ebiten's listener
// runs. It is deliberately untagged: the decision is plain Go and is tested on
// the desktop.

// passToBrowser reports whether the browser, rather than glimmer, should act
// on a keydown. Only a fixed list of browser shortcuts ever passes: many
// widgets handle chords in code without a declared binding (a TextInput's
// copy, a grid's paste), so letting every unclaimed chord through would hand
// Primary+C inside a text field to the browser. Alt excludes everything
// because AltGr arrives as Ctrl+Alt.
func passToBrowser(key core.Key, mods core.Modifiers, claimed bool) bool {
	if claimed || mods.Has(core.ModAlt) {
		return false
	}
	if key == core.KeyF5 {
		return mods == 0
	}
	if !mods.Primary() {
		return false
	}
	// Primary alone (plus the platform's own primary bit) for these keys.
	rest := mods &^ core.PrimaryModifier()
	switch key {
	case core.KeyR, core.KeyL, core.KeyP, core.KeyF, core.KeyG,
		core.KeyEqual, core.KeyMinus, core.Key0,
		core.KeyKPAdd, core.KeyKPSubtract, core.KeyKP0:
		if rest == 0 {
			return true
		}
	}
	switch key {
	case core.KeyR, core.KeyEqual, core.KeyG:
		return rest == core.ModShift
	}
	return false
}

// chordClaimed reports whether anything in glimmer claims the chord, so a
// listed browser shortcut stays with glimmer when a widget declares it. It asks
// the focused widget's parent chain for a declared binding and the host action
// registry for a chord; both answers are side-effect free, so this is safe to
// call from inside a browser event callback between frames. A nil registry
// reports no host chord.
func chordClaimed(key core.Key, mods core.Modifiers) bool {
	for w := dispatch.Focused(); w != nil; w = w.Parent() {
		if cc, ok := w.(core.ChordClaimer); ok && cc.ClaimsChord(key, mods) {
			return true
		}
	}
	return dispatch.Actions().Bound(key, mods)
}

// browserKeyCodes maps a KeyboardEvent code to the core key it stands for.
// Codes name the physical key, so the mapping holds on every layout, and only
// the keys in the pass-through list need an entry.
var browserKeyCodes = map[string]core.Key{
	"KeyR":           core.KeyR,
	"KeyL":           core.KeyL,
	"KeyP":           core.KeyP,
	"KeyF":           core.KeyF,
	"KeyG":           core.KeyG,
	"Equal":          core.KeyEqual,
	"Minus":          core.KeyMinus,
	"Digit0":         core.Key0,
	"NumpadAdd":      core.KeyKPAdd,
	"NumpadSubtract": core.KeyKPSubtract,
	"Numpad0":        core.KeyKP0,
	"F5":             core.KeyF5,
}

// browserModifiers is the latest modifier flags the browser reported on a
// keyboard or mouse event.
//
// **invariant:** the fields are written only from browser event callbacks and
// read on the UI goroutine; known is false until the browser reports one, so a
// reader can tell "all up" from "nothing heard yet".
type browserModifiers struct {
	shift, ctrl, alt, meta bool
	known                  bool
}

// browserModifierState is the process-wide tracker the web build's listeners
// fill and ebitenInput reads.
var browserModifierState browserModifiers

func (m *browserModifiers) set(shift, ctrl, alt, meta bool) {
	m.shift, m.ctrl, m.alt, m.meta = shift, ctrl, alt, meta
	m.known = true
}

// clear forgets the flags, reporting every modifier up: the page lost focus, so
// no later keyup will arrive for keys still held.
func (m *browserModifiers) clear() {
	m.shift, m.ctrl, m.alt, m.meta = false, false, false, false
	m.known = true
}

// browserModifierHeld reports whether modifier key k is down according to the
// browser's latest event flags, and whether the browser has reported anything
// yet. Only the four modifier keys are answered; any other key reports not
// held, unknown.
func browserModifierHeld(k core.Key) (held, known bool) {
	m := &browserModifierState
	switch k {
	case core.KeyShift:
		return m.shift, m.known
	case core.KeyControl:
		return m.ctrl, m.known
	case core.KeyAlt:
		return m.alt, m.known
	case core.KeyMeta:
		return m.meta, m.known
	}
	return false, false
}
