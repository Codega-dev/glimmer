package graphs

import (
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// isGroup reports whether n draws as a group: a node with members, or a
// Container, whose chrome auto-expands around them. A FixedChrome node keeps its declared box
// and is routed as an ordinary node.
func (g *Graph) isGroup(n *GraphNode) bool {
	return n != nil && !n.FixedChrome && (n.Container || len(g.childrenOf[n.NodeID]) > 0)
}

// endpointRect is the world rectangle an edge attaches to for n: the chrome
// of a group, so an edge into or out of a group meets the group's outline, and
// the node's own box otherwise.
//
// **Requires:** n is a node of g.
// **Ensures:** a node with no members yields exactly its header rect, so an
// ungrouped graph routes as it always did.
func (g *Graph) endpointRect(n *GraphNode) render.Rect {
	w, h := nodeSize(n)
	r := render.Rect{X: n.X, Y: n.Y, W: w, H: h}
	if !g.isGroup(n) {
		return r
	}
	r.X, r.W = r.X-n.HeaderX, r.W+n.HeaderX
	seen := false
	for _, cid := range g.childrenOf[n.NodeID] {
		c := g.nodeIdx[cid]
		if c == nil || c.Phantom {
			continue
		}
		if n.Frameless && !seen {
			// A frameless group's header is a point, not part of its extent.
			r, seen = g.endpointRect(c), true
			continue
		}
		r = r.Union(g.endpointRect(c))
	}
	pad := theme.Active().Tokens.Space(g.containerPaddingMult)
	return render.Rect{X: r.X - pad, Y: r.Y - pad, W: max(r.W+2*pad, n.ChromeW), H: max(r.H+2*pad, n.ChromeH)}
}

// groupChromeStyle is the frame around a group: the graph's default chrome
// with the node's ChromeFill and ChromeStroke laid over it. A dashed group
// leaves the border off the style, because the frame draws it as a dashed
// outline (see drawDashedChrome).
func groupChromeStyle(t theme.Tokens, n *GraphNode) *render.Style {
	st := graphContainerChrome(t)
	if n == nil {
		return st
	}
	if !n.ChromeFill.IsZero() {
		c := n.ChromeFill.Resolve(t)
		st.BackgroundColor = &c
	}
	if !n.ChromeStroke.IsZero() {
		c := n.ChromeStroke.Resolve(t)
		st.BorderColor = &c
	}
	return st
}

// groupTitleRect is the world rectangle a group's title is drawn in: its
// header widget, at the top left of the chrome, inside the padding. ok is false
// for a node that draws no title there: a node that is no group, a frameless
// group, a fixed-chrome one or one with no widget.
//
// **Ensures:** the rectangle lies inside endpointRect(n), clear of its border.
func (g *Graph) groupTitleRect(n *GraphNode) (r render.Rect, ok bool) {
	if !g.isGroup(n) || n.Frameless || n.Widget == nil || n.Hidden {
		return render.Rect{}, false
	}
	w, h := nodeSize(n)
	if w <= 0 || h <= 0 {
		return render.Rect{}, false
	}
	chrome := g.endpointRect(n)
	pad := theme.Active().Tokens.Space(g.containerPaddingMult)
	return render.Rect{X: chrome.X + pad + n.HeaderX, Y: chrome.Y + pad, W: w, H: h}, true
}
