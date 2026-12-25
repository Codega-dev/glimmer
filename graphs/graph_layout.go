package graphs

import (
	"math"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

func (g *Graph) Measure(c render.Constraints) render.Size {
	g.syncAccess()
	if g.FitWidth {
		return g.measureFit(c)
	}
	return g.ClampToHints(render.Size{W: 400, H: 300}, c)
}

// Layout positions every node's frame. Walks top-level nodes first, then
// recurses depth-first so descendants are positioned before their parent's
// chrome auto-expands to enclose them. Each parent's frame.Bounds() becomes
// the union of its declared header rect plus every descendant's frame plus
// GraphContainerPadding (world units (scaled by zoom).
func (g *Graph) Layout(r render.Rect) {
	g.syncAccess()
	g.SetBounds(r)
	if g.FitWidth {
		g.applyFit(r)
	}
	if g.layoutVisited == nil {
		g.layoutVisited = make(map[string]bool, len(g.nodes))
	} else {
		clear(g.layoutVisited)
	}
	visited := g.layoutVisited
	changed := false
	for _, n := range g.nodes {
		if n.ParentID == "" {
			changed = g.layoutNode(n.NodeID, visited) || changed
		}
	}
	// Defensive: any node whose ParentID points at something not yet visited
	// (e.g. test fixtures with manual children setup) still needs a layout.
	for _, n := range g.nodes {
		if !visited[n.NodeID] {
			changed = g.layoutNode(n.NodeID, visited) || changed
		}
	}
	if changed {
		g.drawGen++
	}
}

func (g *Graph) layoutNode(id string, visited map[string]bool) bool {
	if visited[id] {
		return false
	}
	visited[id] = true
	changed := false
	for _, cid := range g.childrenOf[id] {
		changed = g.layoutNode(cid, visited) || changed
	}
	n := g.nodeIdx[id]
	f := g.frames[id]
	if n == nil || f == nil {
		return changed
	}
	// Reuse the previously-measured native size when available —
	// nodeSize calls Widget.Measure for nodes without explicit
	// W/H, which for a Card recursively measures every row
	// and cell. Doing that on every pan-frame redraw is the
	// dominant cost for graphs with many complex node widgets.
	// The first layout pass populates f.nativeW/H from nodeSize;
	// subsequent passes reuse them. Call Graph.InvalidateNodeSize
	// when a node's widget's natural size changes (e.g. a row was
	// added to a Card) so the next layout re-measures.
	nw, nh := f.scaled.nativeW, f.scaled.nativeH
	if nw <= 0 || nh <= 0 {
		nw, nh = nodeSize(n)
	}
	screenW := int(math.Round(float64(nw) * g.Zoom))
	screenH := int(math.Round(float64(nh) * g.Zoom))
	if screenW < 1 {
		screenW = 1
	}
	if screenH < 1 {
		screenH = 1
	}
	sp := g.WorldToScreen(render.Point{X: n.X, Y: n.Y})
	headerRect := render.Rect{X: sp.X, Y: sp.Y, W: screenW, H: screenH}
	bounds := headerRect
	oldExpanded, oldHeaderH := f.containmentExpanded, f.headerH
	oldInset, oldHeaderX := f.headerInset, f.headerX

	if n.FixedChrome {
		// Fixed chrome: keep declared W×H, never expand for children.
		// containmentExpanded=true so the chrome background is painted,
		// making the node visually appear as a container even when empty.
		f.containmentExpanded = true
		f.headerH = screenH
		f.headerInset = 0
	} else if g.isGroup(n) {
		// Union with every descendant's already-laid-out frame. A frameless
		// group's header is a point with no meaning of its own, so its chrome
		// is its members alone.
		headerX := int(math.Round(float64(n.HeaderX) * g.Zoom))
		bounds.X, bounds.W = bounds.X-headerX, bounds.W+headerX
		seen := false
		for _, did := range g.allDescendants(id) {
			df := g.frames[did]
			if df == nil || g.nodeIdx[did].Phantom {
				continue
			}
			if n.Frameless && !seen {
				bounds, seen = df.Bounds(), true
				continue
			}
			bounds = bounds.Union(df.Bounds())
		}
		pad := int(math.Round(float64(theme.Active().Tokens.Space(g.containerPaddingMult)) * g.Zoom))
		bounds.X -= pad
		bounds.Y -= pad
		bounds.W += 2 * pad
		bounds.H += 2 * pad
		bounds.W = max(bounds.W, int(math.Round(float64(n.ChromeW)*g.Zoom)))
		bounds.H = max(bounds.H, int(math.Round(float64(n.ChromeH)*g.Zoom)))
		f.containmentExpanded = true
		f.headerH = screenH
		f.headerInset, f.headerX = pad, headerX
	} else {
		f.containmentExpanded = false
		f.headerH = screenH
		f.headerInset = 0
	}
	// SetBounds dirties on a move. No blanket repaint: the frame's own flag
	// is never read (the scaled cache keys on its inner subtree), and
	// marking it on every layout kept a graph page from ever going idle.
	if f.Bounds() != bounds {
		changed = true
	}
	if oldExpanded != f.containmentExpanded || oldHeaderH != f.headerH ||
		oldInset != f.headerInset || oldHeaderX != f.headerX {
		changed = true
	}
	f.SetBounds(bounds)
	rs := n.RenderScale
	if rs < 1 {
		rs = 1
	}
	// Skip the inner widget's Layout call when its layout dimensions
	// (native size × RenderScale) are unchanged — pan and zoom never
	// alter the inner rect (it lives in node-local 0,0 space; pan
	// only shifts the FRAME's screen position and zoom only changes
	// the composite transform), so re-running Layout would just
	// thrash a deep widget tree (Card → Tree → N
	// rows × M cells) for no behavioural change. For 24 ER tables
	// that's the difference between a smooth pan and a jittery one.
	//
	// Resize, RenderScale change, and first layout still hit the
	// inner.Layout path because nativeW/nativeH/renderScale differ
	// from their previous values (or are zero on first call).
	innerChanged := f.scaled.noteSize(nw, nh, rs)
	changed = changed || innerChanged
	if f.scaled.inner != nil && innerChanged {
		// Lay out the inner widget at NATIVE (zoom=1) dimensions in
		// private node-local space rooted at (0,0). The frame composites
		// the inner subtree to screen with the zoom transform so contents
		// render identically regardless of zoom — text and padding don't
		// reflow into a smaller box when the user zooms out. When
		// RenderScale > 1, layout dimensions multiply by the scale and the
		// frame composites at Zoom/scale, putting more cache pixels behind
		// each on-screen pixel at high zoom.
		f.scaled.layoutInner()
	}
	return changed
}

func (g *Graph) relayout() {
	if g.Bounds().W > 0 && g.Bounds().H > 0 {
		g.Layout(g.Bounds())
	}
	g.Repaint()
}
