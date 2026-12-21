package graphs

import (
	"github.com/ricochet2200/glimmer/render"
)

// nodeSize returns the effective W/H of a node, falling back to the wrapped
// widget's measured size when the node didn't declare one. Used by both
// auto-layout and the renderer.
func nodeSize(n *GraphNode) (int, int) {
	if n.Frameless {
		return 1, 1
	}
	w, h := n.W, n.H
	if (w <= 0 || h <= 0) && n.Widget != nil {
		sz := n.Widget.Measure(render.Constraints{MaxW: uiInt(1024), MaxH: uiInt(1024)})
		if w <= 0 {
			w = sz.W
		}
		if h <= 0 {
			h = sz.H
		}
	}
	if w <= 0 {
		w = 80
	}
	if h <= 0 {
		h = 40
	}
	return w, h
}
