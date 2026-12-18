//go:build js

package mainwindow

import (
	"syscall/js"

	"github.com/ricochet2200/glimmer/core"
)

// installBrowserKeys lets the listed browser shortcuts through in the web
// build. Ebiten's canvas listeners call preventDefault on every keydown and
// keyup they receive, so nothing reaches the browser while the canvas has
// focus. Ebiten listens on the canvas, the event's target, and this listens on
// window in the capture phase, which runs first: stopping propagation there
// keeps Ebiten's listener from running, so no preventDefault happens and the
// browser acts. It never calls preventDefault itself, so every other key keeps
// its default (text input, Tab, the arrows) and stays with glimmer.
//
// The decision runs synchronously inside the browser's event callback. Go in
// wasm is single-threaded and Ebiten updates from animation-frame callbacks, so
// the callback never runs in the middle of a frame and may read the
// dispatcher's focus and the bindings.
func installBrowserKeys() {
	win := js.Global().Get("window")
	record := func(ev js.Value) {
		browserModifierState.set(
			ev.Get("shiftKey").Bool(),
			ev.Get("ctrlKey").Bool(),
			ev.Get("altKey").Bool(),
			ev.Get("metaKey").Bool(),
		)
	}
	keydown := js.FuncOf(func(this js.Value, args []js.Value) interface{} {
		if len(args) == 0 {
			return nil
		}
		ev := args[0]
		record(ev)
		key, ok := browserKeyCodes[ev.Get("code").String()]
		if !ok {
			return nil
		}
		var mods core.Modifiers
		if ev.Get("shiftKey").Bool() {
			mods |= core.ModShift
		}
		if ev.Get("ctrlKey").Bool() {
			mods |= core.ModCtrl
		}
		if ev.Get("altKey").Bool() {
			mods |= core.ModAlt
		}
		if ev.Get("metaKey").Bool() {
			mods |= core.ModMeta
		}
		if passToBrowser(key, mods, chordClaimed(key, mods)) {
			ev.Call("stopPropagation")
		}
		return nil
	})
	keyup := js.FuncOf(func(this js.Value, args []js.Value) interface{} {
		if len(args) > 0 {
			record(args[0])
		}
		return nil
	})
	mouse := js.FuncOf(func(this js.Value, args []js.Value) interface{} {
		if len(args) > 0 {
			record(args[0])
		}
		return nil
	})
	blur := js.FuncOf(func(this js.Value, args []js.Value) interface{} {
		browserModifierState.clear()
		return nil
	})
	win.Call("addEventListener", "keydown", keydown, true)
	win.Call("addEventListener", "keyup", keyup, true)
	win.Call("addEventListener", "mousedown", mouse, true)
	win.Call("addEventListener", "mouseup", mouse, true)
	win.Call("addEventListener", "mousemove", mouse, true)
	win.Call("addEventListener", "blur", blur, true)
}
