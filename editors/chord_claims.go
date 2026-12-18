package editors

import "github.com/ricochet2200/glimmer/core"

// ClaimsChord reports whether the editor declares a binding for the given
// chord. It consults the Mac-only keymap only on macOS, then the active
// flavor's keymap, then the default keymap, and also claims the find chord
// (Primary+F). It has no side effects.
func (e *Editor) ClaimsChord(key core.Key, mods core.Modifiers) bool {
	if core.CurrentPlatform() == core.PlatformMac {
		if keymapHasBinding(macEditorKeymap, key, mods) {
			return true
		}
	}
	if e != nil && e.Flavor != nil {
		if keymapHasBinding(e.Flavor.Keymap(), key, mods) {
			return true
		}
	}
	if keymapHasBinding(defaultEditorKeymap, key, mods) {
		return true
	}
	if key == core.KeyF && mods.Matches(core.ModPrimary) {
		return true
	}
	return false
}

func keymapHasBinding(k Keymap, key core.Key, mods core.Modifiers) bool {
	for _, b := range k {
		if b.Key == key && mods.Matches(b.Mods) {
			return true
		}
	}
	return false
}

var _ core.ChordClaimer = (*Editor)(nil)
