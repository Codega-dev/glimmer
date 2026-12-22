package action

import (
	"context"
	"fmt"

	"github.com/ricochet2200/glimmer/core"
)

// Chord binds a key plus modifiers to one action id.
type Chord struct {
	Key  core.Key
	Mods core.Modifiers
}

// String gives the display text for a chord: core.ChordText writes the
// platform's own convention — macOS symbols (⇧⌘S) on a Mac, "Ctrl+Shift+S"
// elsewhere — so menus and the command palette show what the keyboard
// actually says. The text follows core.CurrentPlatform().
func (c Chord) String() string {
	return core.ChordText(c.Key, c.Mods)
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
// resolved from from. It uses context.Background and an empty Args. When the
// run returns an error it is published through SubscribeFailed as one
// Failure and the key still counts as handled.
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
		return r.runKey(from, id, args)
	}
	return r.runKey(from, id, EmptyArgs())
}

// runKey runs id from from for a key chord and publishes one Failure when the
// run returned an error. It reports the walk's found.
func (r *Registry) runKey(from core.Widget, id string, args Args) bool {
	_, found, err := r.runWalk(context.Background(), from, id, args)
	if err != nil {
		r.failed.Publish(Failure{ID: id, Err: err})
	}
	return found
}
