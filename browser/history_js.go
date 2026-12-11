//go:build js

package browser

import (
	"strings"
	"syscall/js"
)

// jsHistory implements History on location.hash. Hash routing is
// deliberate: the wasm shell is a static index.html and must keep working
// from any host without server rewrites. A route always starts with "#/",
// while the sign-in token travels as "#token=…" and is stripped before the
// first frame — so Current returns "" for any fragment that is not a route
// and the two never collide.
//
// **invariant:** Push adds a history entry; Replace rewrites the current
// one, so router Back/Forward and hashchange arrivals never loop.
type jsHistory struct {
	subs []func(string)
}

func (h *jsHistory) Current() string {
	hash := js.Global().Get("location").Get("hash").String()
	if strings.HasPrefix(hash, "#/") {
		return hash
	}
	return ""
}

func (h *jsHistory) Push(url string) {
	if url == "" {
		return
	}
	js.Global().Get("location").Set("hash", url)
}

func (h *jsHistory) Replace(url string) {
	if url == "" {
		return
	}
	// location.replace swaps the fragment without adding an entry, so a
	// Restore or an OnChange arrival never forks the Back chain.
	js.Global().Get("location").Call("replace", url)
}

func (h *jsHistory) OnChange(fn func(url string)) func() {
	idx := len(h.subs)
	h.subs = append(h.subs, fn)
	return func() { h.subs[idx] = nil }
}

func (h *jsHistory) fire() {
	cur := h.Current()
	for _, fn := range h.subs {
		if fn != nil {
			fn(cur)
		}
	}
}

// hashListener is retained at package scope so the runtime never collects
// the hashchange callback.
var hashListener js.Func

func init() {
	h := &jsHistory{}
	hashListener = js.FuncOf(func(js.Value, []js.Value) any {
		h.fire()
		return nil
	})
	js.Global().Get("window").Call("addEventListener", "hashchange", hashListener)
	SetHistory(h)
}
