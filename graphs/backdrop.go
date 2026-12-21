package graphs

import (
	"image/color"
	"sort"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// backdropAt is the colour a point of the diagram shows: the canvas, then the
// chrome of every framed group that contains the point, the outermost first,
// each laid over what is below it as it is painted. A label's backing and the
// contrast of a line are judged against it, so they match what the reader sees
// inside a group, not the canvas around it.
//
// **Requires:** p is a screen point and the graph has been laid out.
// **Ensures:** the result is opaque; a point in no framed group is the canvas
// colour.
func (g *Graph) backdropAt(p render.Point) color.RGBA {
	tk := theme.Active().Tokens
	out := render.Opaque(g.effFill().Resolve(tk))
	var chain []*GraphNode
	for _, n := range g.nodes {
		f := g.frames[n.NodeID]
		if f == nil || n.Frameless || n.Hidden || !f.containmentExpanded || !f.Bounds().ContainsPoint(p) {
			continue
		}
		chain = append(chain, n)
	}
	// Outer groups paint first: fewer ancestors means further out.
	sort.SliceStable(chain, func(i, j int) bool { return g.depthOf(chain[i].NodeID) < g.depthOf(chain[j].NodeID) })
	for _, n := range chain {
		if c := groupChromeStyle(tk, n).BackgroundColor; c != nil {
			out = render.Opaque(render.MixRGB(out, render.Opaque(*c), float64(c.A)/255))
		}
	}
	return out
}

// customFillAbove reports whether a group that holds both ends of e, outside
// them, has a fill the document set.
func (g *Graph) customFillAbove(e *GraphEdge) bool {
	a, b := g.nodeIdx[e.FromID], g.nodeIdx[e.ToID]
	if a == nil || b == nil {
		return false
	}
	above := map[string]bool{}
	for p := a.ParentID; p != ""; p = g.nodeIdx[p].ParentID {
		above[p] = true
	}
	for p := b.ParentID; p != ""; p = g.nodeIdx[p].ParentID {
		if above[p] && !g.nodeIdx[p].ChromeFill.IsZero() {
			return true
		}
	}
	return false
}

// readableOn returns c if it reads on bg at least min, else the theme's text
// or surface tone that reads better, pushed to black or white when neither
// reaches min.
func readableOn(c, bg color.RGBA, min float64) color.RGBA {
	if render.ContrastRatio(c, bg) >= min {
		return c
	}
	tk := theme.Active().Tokens
	ink := render.BestInk(bg, tk.OnSurface, tk.Surface)
	if render.ContrastRatio(ink, bg) >= min {
		return ink
	}
	// Neither tone reads: go toward black on a light fill, white on a dark one.
	extreme := render.Darken(ink, 1)
	if render.Luma(bg) < 0.5 {
		extreme = render.Lighten(ink, 1)
	}
	return render.TowardContrast(ink, extreme, min, bg)
}

// inkInGroup is the line, arrowhead and label colours of an unstyled edge that
// lies inside a group with a custom fill: the theme's colour where it reads on
// that fill, else the readable tone. A colour the document set is never
// changed, and an edge that crosses the group's border (one end outside it)
// keeps the theme's colour.
func (g *Graph) inkInGroup(e *GraphEdge, pts []pointF, line, arrow, label color.RGBA) (color.RGBA, color.RGBA, color.RGBA) {
	if len(pts) < 2 || !g.customFillAbove(e) {
		return line, arrow, label
	}
	mid, _ := pointAtArcLength(pts, polylineLength(pts)/2)
	bg := g.backdropAt(render.Point{X: int(mid.X), Y: int(mid.Y)})
	if e.Color == nil {
		line = readableOn(line, bg, render.MarkContrastMin)
		arrow = readableOn(arrow, bg, render.MarkContrastMin)
	}
	if e.LabelColor.IsZero() {
		label = readableOn(label, bg, render.TextContrastMin)
	}
	return line, arrow, label
}
