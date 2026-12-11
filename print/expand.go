package print

import (
	"github.com/ricochet2200/glimmer/core"
)

// ExpandForPrint walks root depth-first; every core.PrintExpander switches
// to its full-content print form (unclipped, unscrolled to the top, no
// scrollbars, viewport sizing lifted). It returns a restore func
// reinstating every screen form leaf-first (reverse of expansion order).
//
// RenderPages calls this internally, so manual Paginate users are the
// audience: expand, paginate and draw, then restore — typically deferred.
// Nil-safe, and restore is idempotent.
func ExpandForPrint(root core.Widget) (restore func()) {
	noop := func() {}
	if root == nil {
		return noop
	}
	var restores []func()
	var walk func(w core.Widget)
	walk = func(w core.Widget) {
		if w == nil {
			return
		}
		if ex, ok := w.(core.PrintExpander); ok {
			if r := ex.ExpandForPrint(); r != nil {
				restores = append(restores, r)
			}
		}
		for _, ch := range w.Children() {
			walk(ch)
		}
	}
	walk(root)
	done := false
	return func() {
		if done {
			return
		}
		done = true
		for i := len(restores) - 1; i >= 0; i-- {
			restores[i]()
		}
	}
}
