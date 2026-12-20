package mainwindow

import (
	"testing"

	"github.com/ricochet2200/glimmer/action"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
)

// browserChord is one listed pass-through shortcut: the key and the modifiers
// beyond the platform primary key.
type browserChord struct {
	name string
	key  core.Key
	mods core.Modifiers
}

// browserChords is the pass-through list the docs and passToBrowser share.
var browserChords = []browserChord{
	{"reload", core.KeyR, 0},
	{"reload shift", core.KeyR, core.ModShift},
	{"address bar", core.KeyL, 0},
	{"zoom in equal", core.KeyEqual, 0},
	{"zoom in shift equal", core.KeyEqual, core.ModShift},
	{"zoom in numpad", core.KeyKPAdd, 0},
	{"zoom out minus", core.KeyMinus, 0},
	{"zoom out numpad", core.KeyKPSubtract, 0},
	{"zoom reset 0", core.Key0, 0},
	{"zoom reset numpad 0", core.KeyKP0, 0},
	{"print", core.KeyP, 0},
	{"find", core.KeyF, 0},
	{"find next", core.KeyG, 0},
	{"find prev", core.KeyG, core.ModShift},
}

// TestPassToBrowser pins, per platform, which chords pass to the browser: only
// the listed ones, only with the platform's primary key, and never when
// claimed or when Alt is held.
func TestPassToBrowser(t *testing.T) {
	platforms := []struct {
		name    string
		p       core.Platform
		primary core.Modifiers
		other   core.Modifiers
	}{
		{"PlatformOther", core.PlatformOther, core.ModCtrl, core.ModMeta},
		{"PlatformMac", core.PlatformMac, core.ModMeta, core.ModCtrl},
	}
	for _, pf := range platforms {
		restore := core.SetPlatformForTest(pf.p)
		defer restore()
		for _, c := range browserChords {
			mods := pf.primary | c.mods
			if !passToBrowser(c.key, mods, false) {
				t.Errorf("%s %s: passToBrowser(%v, %v) = false, want true", pf.name, c.name, c.key, mods)
			}
			if passToBrowser(c.key, mods, true) {
				t.Errorf("%s %s: claimed chord passed", pf.name, c.name)
			}
			if passToBrowser(c.key, mods|core.ModAlt, false) {
				t.Errorf("%s %s: chord with Alt passed", pf.name, c.name)
			}
			if passToBrowser(c.key, pf.other|c.mods, false) {
				t.Errorf("%s %s: chord with the non-primary modifier passed", pf.name, c.name)
			}
		}
		if !passToBrowser(core.KeyF5, 0, false) {
			t.Errorf("%s: F5 did not pass", pf.name)
		}
		if passToBrowser(core.KeyF5, pf.primary, false) {
			t.Errorf("%s: F5 with the primary key passed", pf.name)
		}
		for _, c := range []struct {
			key  core.Key
			mods core.Modifiers
		}{
			{core.KeyC, pf.primary},
			{core.KeyV, pf.primary},
			{core.KeyS, pf.primary},
			{core.KeyZ, pf.primary},
			{core.KeyTab, 0},
			{core.KeyArrowLeft, 0},
			{core.KeyA, 0},
		} {
			if passToBrowser(c.key, c.mods, false) {
				t.Errorf("%s: passToBrowser(%v, %v) = true, want false", pf.name, c.key, c.mods)
			}
		}
	}
}

// claimingWidget is a widget that declares one chord, standing in for an
// editor that binds find.
type claimingWidget struct {
	*core.BaseWidget
	key  core.Key
	mods core.Modifiers
}

func (w *claimingWidget) ClaimsChord(key core.Key, mods core.Modifiers) bool {
	return key == w.key && mods == w.mods
}

// TestChordClaimedWalksFocusAndActions pins that a chord is claimed by a
// declaration anywhere on the focused widget's parent chain, or by a host
// action binding, and not otherwise.
func TestChordClaimedWalksFocusAndActions(t *testing.T) {
	for _, pf := range []struct {
		name    string
		p       core.Platform
		primary core.Modifiers
	}{
		{"PlatformOther", core.PlatformOther, core.ModCtrl},
		{"PlatformMac", core.PlatformMac, core.ModMeta},
	} {
		restore := core.SetPlatformForTest(pf.p)
		parent := &claimingWidget{BaseWidget: core.NewBaseWidget("parent"), key: core.KeyF, mods: pf.primary}
		parent.SetSelf(parent)
		child := core.NewBaseWidget("child")
		parent.AddChild(child)

		d := dispatch.NewDispatcher()
		prevActive := dispatch.SetActiveDispatcher(d)
		d.SetFocus(child)

		if !chordClaimed(core.KeyF, pf.primary) {
			t.Errorf("%s: parent's claim of the find chord was not seen from the focused child", pf.name)
		}
		if chordClaimed(core.KeyR, pf.primary) {
			t.Errorf("%s: unclaimed reload chord reported claimed", pf.name)
		}

		reg := action.New()
		if err := reg.Bind(action.Chord{Key: core.KeyF5}, "refresh"); err != nil {
			t.Fatal(err)
		}
		dispatch.SetActions(reg)
		if !chordClaimed(core.KeyF5, 0) {
			t.Errorf("%s: bound F5 action not reported claimed", pf.name)
		}
		dispatch.SetActions(nil)
		dispatch.SetActiveDispatcher(prevActive)

		if chordClaimed(core.KeyF5, 0) {
			t.Errorf("%s: F5 reported claimed with no action registry", pf.name)
		}
		restore()
	}
}

// TestBrowserKeyCodesMapToCore guards that every listed shortcut's key has a
// KeyboardEvent code, so a key added to the list without one silently stops
// passing.
func TestBrowserKeyCodesMapToCore(t *testing.T) {
	mapped := map[core.Key]bool{}
	for _, k := range browserKeyCodes {
		mapped[k] = true
	}
	keys := []core.Key{core.KeyF5}
	for _, c := range browserChords {
		keys = append(keys, c.key)
	}
	for _, k := range keys {
		if !mapped[k] {
			t.Errorf("key %v of a listed chord is not reachable through browserKeyCodes", k)
		}
	}
}

// TestBrowserModifierHeld pins the tracker's answers, including that it is
// unknown until the browser reports an event. Kept for the web build's
// behaviour on the desktop, where the tracker is never filled.
func TestBrowserModifierHeld(t *testing.T) {
	defer func() { browserModifierState = browserModifiers{} }()
	browserModifierState = browserModifiers{}
	if _, known := browserModifierHeld(core.KeyShift); known {
		t.Error("fresh tracker reported known")
	}
	browserModifierState.set(true, false, true, false)
	for _, c := range []struct {
		key  core.Key
		want bool
	}{
		{core.KeyShift, true},
		{core.KeyControl, false},
		{core.KeyAlt, true},
		{core.KeyMeta, false},
	} {
		held, known := browserModifierHeld(c.key)
		if !known || held != c.want {
			t.Errorf("browserModifierHeld(%v) = %v, %v; want %v, true", c.key, held, known, c.want)
		}
	}
	browserModifierState.clear()
	if held, known := browserModifierHeld(core.KeyShift); !known || held {
		t.Errorf("after clear, browserModifierHeld(KeyShift) = %v, %v; want false, true", held, known)
	}
}

// TestEbitenInputKeepsEbitenOffTheWeb pins that off the web the tracker never
// reports known, so ebitenInput keeps reading Ebiten's key state.
func TestEbitenInputKeepsEbitenOffTheWeb(t *testing.T) {
	if _, known := browserModifierHeld(core.KeyControl); known {
		t.Error("desktop tracker reported known")
	}
}
