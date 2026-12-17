package action

import (
	"context"
	"fmt"
	"strings"

	"github.com/ricochet2200/glimmer/core"
)

// Chord binds a key plus modifiers to one action id.
type Chord struct {
	Key  core.Key
	Mods core.Modifiers
}

// String gives the display text for a chord, such as "Ctrl+Shift+S".
// Modifiers order as Ctrl, Shift, Alt, Meta; the key name follows.
func (c Chord) String() string {
	var parts []string
	if c.Mods&core.ModCtrl != 0 {
		parts = append(parts, "Ctrl")
	}
	if c.Mods&core.ModShift != 0 {
		parts = append(parts, "Shift")
	}
	if c.Mods&core.ModAlt != 0 {
		parts = append(parts, "Alt")
	}
	if c.Mods&core.ModMeta != 0 {
		parts = append(parts, "Meta")
	}
	if name := keyName(c.Key); name != "" {
		parts = append(parts, name)
	}
	return strings.Join(parts, "+")
}

// keyName maps a core.Key to its display name.
func keyName(k core.Key) string {
	if k >= core.KeyA && k <= core.KeyZ {
		return string(rune('A' + int(k-core.KeyA)))
	}
	if k >= core.Key0 && k <= core.Key9 {
		return string(rune('0' + int(k-core.Key0)))
	}
	switch k {
	case core.KeyArrowLeft:
		return "Left"
	case core.KeyArrowRight:
		return "Right"
	case core.KeyArrowUp:
		return "Up"
	case core.KeyArrowDown:
		return "Down"
	case core.KeyEnter, core.KeyKPEnter:
		return "Enter"
	case core.KeyEscape:
		return "Esc"
	case core.KeyBackspace:
		return "Backspace"
	case core.KeyDelete:
		return "Delete"
	case core.KeyTab:
		return "Tab"
	case core.KeySpace:
		return "Space"
	case core.KeyHome:
		return "Home"
	case core.KeyEnd:
		return "End"
	case core.KeySlash:
		return "/"
	case core.KeyPeriod:
		return "."
	case core.KeyMinus:
		return "-"
	case core.KeyEqual:
		return "="
	case core.KeyShift, core.KeyShiftLeft, core.KeyShiftRight:
		return "Shift"
	case core.KeyControl:
		return "Ctrl"
	case core.KeyAlt:
		return "Alt"
	case core.KeyMeta:
		return "Meta"
	case core.KeyF1:
		return "F1"
	case core.KeyF2:
		return "F2"
	case core.KeyF3:
		return "F3"
	case core.KeyF4:
		return "F4"
	case core.KeyF5:
		return "F5"
	case core.KeyF6:
		return "F6"
	case core.KeyF7:
		return "F7"
	case core.KeyF8:
		return "F8"
	case core.KeyF9:
		return "F9"
	case core.KeyF10:
		return "F10"
	case core.KeyF11:
		return "F11"
	case core.KeyF12:
		return "F12"
	case core.KeyKP0:
		return "KP0"
	case core.KeyKP1:
		return "KP1"
	case core.KeyKP2:
		return "KP2"
	case core.KeyKP3:
		return "KP3"
	case core.KeyKP4:
		return "KP4"
	case core.KeyKP5:
		return "KP5"
	case core.KeyKP6:
		return "KP6"
	case core.KeyKP7:
		return "KP7"
	case core.KeyKP8:
		return "KP8"
	case core.KeyKP9:
		return "KP9"
	case core.KeyKPAdd:
		return "KP+"
	case core.KeyKPSubtract:
		return "KP-"
	case core.KeyKPMultiply:
		return "KP*"
	case core.KeyKPDivide:
		return "KP/"
	case core.KeyKPDecimal:
		return "KP."
	case core.KeyKPEqual:
		return "KP="
	case core.KeyNone:
		return ""
	}
	if k == core.KeyPageUp {
		return "PageUp"
	}
	if k == core.KeyPageDown {
		return "PageDown"
	}
	return fmt.Sprintf("Key%d", int(k))
}

// Bind maps chord c to action id. One action per chord: rebinding a chord
// replaces its old id, and binding an id already on another chord moves it.
// An empty id or a chord with no key is an error.
func (r *Registry) Bind(c Chord, id string) error {
	if id == "" {
		return fmt.Errorf("action: empty bind id")
	}
	if c.Key == core.KeyNone {
		return fmt.Errorf("action: empty chord")
	}
	if old, ok := r.chordToID[c]; ok && old != id {
		delete(r.idToChord, old)
	}
	if old, ok := r.idToChord[id]; ok && old != c {
		delete(r.chordToID, old)
	}
	r.chordToID[c] = id
	r.idToChord[id] = c
	r.notify()
	return nil
}

// Unbind removes the binding for chord c, reporting whether one existed.
func (r *Registry) Unbind(c Chord) bool {
	id, ok := r.chordToID[c]
	if !ok {
		return false
	}
	delete(r.chordToID, c)
	if cur, ok := r.idToChord[id]; ok && cur == c {
		delete(r.idToChord, id)
	}
	r.notify()
	return true
}

// ChordFor returns the chord bound to id.
func (r *Registry) ChordFor(id string) (Chord, bool) {
	c, ok := r.idToChord[id]
	return c, ok
}

// idForChord returns the action id bound to key with event modifiers mods.
// An exact chord wins; otherwise a ModPrimary binding matches when mods
// satisfies it, so a host can bind "the platform's primary key" once.
func (r *Registry) idForChord(key core.Key, mods core.Modifiers) (string, bool) {
	if id, ok := r.chordToID[Chord{Key: key, Mods: mods}]; ok {
		return id, true
	}
	primary := Chord{Key: key, Mods: (mods &^ (core.ModCtrl | core.ModMeta)) | core.ModPrimary}
	if !mods.Matches(primary.Mods) {
		return "", false
	}
	id, ok := r.chordToID[primary]
	return id, ok
}

// Bound reports whether key with mods matches any bound chord, whether or not
// its action would run now. A nil receiver reports false.
func (r *Registry) Bound(key core.Key, mods core.Modifiers) bool {
	if r == nil {
		return false
	}
	_, ok := r.idForChord(key, mods)
	return ok
}

// HandleKey runs the action bound to ev's chord when it resolves from widget
// from and needs no arguments. It reports whether it ran anything: false
// means no chord matched, the action needs a required parameter, or nothing
// resolved from from. It uses context.Background and an empty Args.
func (r *Registry) HandleKey(ev *core.KeyEvent, from core.Widget) bool {
	if ev == nil {
		return false
	}
	id, ok := r.idForChord(ev.Key, ev.Modifiers)
	if !ok {
		return false
	}
	if a, declared := r.lookup(id); declared {
		for _, p := range a.Params {
			if p.Required {
				return false
			}
		}
		args, err := NewArgs(a, nil)
		if err != nil {
			return false
		}
		_, found, _ := r.runWalk(context.Background(), from, id, args)
		return found
	}
	_, found, _ := r.runWalk(context.Background(), from, id, EmptyArgs())
	return found
}
