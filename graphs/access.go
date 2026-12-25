package graphs

import "github.com/ricochet2200/glimmer/core"

// readOnlyNow reports whether the graph is effectively read-only: its own
// ReadOnly flag, or an ancestor's AccessRead. Access never writes ReadOnly.
func (g *Graph) readOnlyNow() bool {
	return g.ReadOnly || core.EffectiveAccess(g) == core.AccessRead
}

// syncAccess acts on a change in the effective read state since the last
// frame. It is called first by Measure, Layout, Draw and every pointer and
// key handler. Turning read cancels any in-progress gesture without
// committing it, clears the selection and drops focusability; turning back
// to write restores focusability (unless the graph's own ReadOnly is set).
func (g *Graph) syncAccess() {
	eff := g.readOnlyNow()
	if eff == g.lastReadOnly {
		return
	}
	g.lastReadOnly = eff
	if !eff {
		g.Focusable = !g.ReadOnly
		return
	}
	// Cancel the gesture in progress, restoring what it had moved.
	restored := false
	for id, start := range g.dragSnapshot {
		if n := g.nodeIdx[id]; n != nil && (n.X != start.X || n.Y != start.Y) {
			n.X, n.Y = start.X, start.Y
			restored = true
		}
	}
	if g.interaction == isResizingNode {
		if n := g.nodeIdx[g.resizeNodeID]; n != nil &&
			(n.W != g.resizeNodeOrigW || n.H != g.resizeNodeOrigH) {
			n.W, n.H = g.resizeNodeOrigW, g.resizeNodeOrigH
			restored = true
		}
	}
	g.resetInteraction()
	g.clearSelectionInternal()
	g.Focusable = false
	if restored {
		g.invalidateRoutes()
		g.relayout()
	} else {
		g.Repaint()
	}
}
