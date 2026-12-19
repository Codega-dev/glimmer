package view

import (
	"math"

	"github.com/ricochet2200/glimmer/graphs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// graphLines are the lines of g between the boxes of byID, for the router, with
// the edge of each. An edge that draws nothing, or that joins something with no
// box, has none.
func graphLines(g *graphs.Graph, byID map[string]*routeBox) (lines []*routeLine, edges []*graphs.GraphEdge) {
	lineH, _ := theme.UITextMetrics(theme.UITextStyleBody)
	for _, e := range g.Edges() {
		l := &routeLine{from: byID[e.FromID], to: byID[e.ToID],
			head:  [2]bool{e.SourceMarker != graphs.MarkerNone, e.TargetMarker != graphs.MarkerNone},
			leave: [2]routeSides{graphSides(e.FromSide), graphSides(e.ToSide)}}
		if l.from == nil || l.to == nil || e.Hidden {
			continue
		}
		for end, m := range [2]graphs.EdgeMarker{e.SourceMarker, e.TargetMarker} {
			reach, _ := graphs.MarkerExtent(m, e.Width)
			l.reach[end] = int(math.Ceil(reach))
		}
		for end, text := range [2]string{e.SourceLabel, e.TargetLabel} {
			if text != "" {
				l.near[end][0], l.near[end][1] = labelRoomFor(text, lineH)
			}
		}
		if e.Label != "" {
			l.w, l.h = labelRoomFor(e.Label, lineH)
		}
		lines, edges = append(lines, l), append(edges, e)
	}
	return lines, edges
}

// graphSides is the side an edge names, as the sides its line may use: every one
// when it names none.
func graphSides(s graphs.EdgeSide) routeSides {
	switch s {
	case graphs.EdgeSideLeft:
		return sidesOf(sideLeft)
	case graphs.EdgeSideRight:
		return sidesOf(sideRight)
	case graphs.EdgeSideTop:
		return sidesOf(sideTop)
	case graphs.EdgeSideBottom:
		return sidesOf(sideBottom)
	}
	return 0
}

// boxesByID finds the boxes under page by their ids.
func boxesByID(page *routeBox) map[string]*routeBox {
	byID := map[string]*routeBox{}
	page.each(func(it *routeBox) { byID[it.id] = it })
	return byID
}

// takeRoutes gives each edge the route and the place of the label its line got.
func takeRoutes(lines []*routeLine, edges []*graphs.GraphEdge) {
	for i, l := range lines {
		if len(l.pts) < 2 {
			continue
		}
		edges[i].Route = l.pts
		if l.seg >= 0 {
			at := l.label
			edges[i].LabelAt = &at
		}
	}
}

// porter is a widget that says itself where a line may meet each side of it, at a
// size.
type porter interface {
	ports(w, h int, sep routeSep) [4][]routeSpan
}

// portsOfWidget is where a line may meet w, a box of any size: where it says, or
// by the outline it draws in it.
func portsOfWidget(w any, sep routeSep) func(w, h int) [4][]routeSpan {
	if p, ok := w.(porter); ok {
		return func(w, h int) [4][]routeSpan { return p.ports(w, h, sep) }
	}
	o, ok := w.(graphs.Outliner)
	return func(w, h int) [4][]routeSpan {
		if !ok {
			return outlinePorts(nil, w, h, sep)
		}
		return outlinePorts(o.Outline(render.Rect{W: w, H: h}), w, h, sep)
	}
}

// cachedPorts is ports that works out each size once: a grid asks for the same
// few sizes again and again.
func cachedPorts(ports func(w, h int) [4][]routeSpan) func(w, h int) [4][]routeSpan {
	known := map[[2]int][4][]routeSpan{}
	return func(w, h int) [4][]routeSpan {
		at := [2]int{w, h}
		p, ok := known[at]
		if !ok {
			p = ports(w, h)
			known[at] = p
		}
		return p
	}
}
