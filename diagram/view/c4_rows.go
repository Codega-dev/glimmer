package view

import (
	"strconv"

	"github.com/ricochet2200/glimmer/diagram"
	"github.com/ricochet2200/glimmer/graphs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// Mermaid's defaults for UpdateLayoutConfig.
const (
	c4DefaultShapesPerRow     = 4
	c4DefaultBoundariesPerRow = 2
)

// c4PerRow reads the document's shapes and boundaries per row.
func c4PerRow(d *diagram.Doc) (shapes, bounds int) {
	shapes, bounds = c4DefaultShapesPerRow, c4DefaultBoundariesPerRow
	if v, ok := d.Extras.Get(diagram.C4Namespace, diagram.C4ShapesPerRowKey); ok {
		if n, err := strconv.Atoi(v); err == nil && n >= 1 {
			shapes = n
		}
	}
	if v, ok := d.Extras.Get(diagram.C4Namespace, diagram.C4BoundariesPerRowKey); ok {
		if n, err := strconv.Atoi(v); err == nil && n >= 1 {
			bounds = n
		}
	}
	return
}

// c4Seps are the distances of a C4 diagram, from the theme's spacing.
func c4Seps() routeSep {
	tk := theme.Active().Tokens
	s := routeSeps(tk)
	s.pad, s.head, s.gx, s.gy = tk.Space(3), tk.Space(2), tk.Space(16), tk.Space(24)
	return s
}

// c4Tree reads the boxes of d, sized by their widgets in g, into Mermaid's
// rows: the shapes of a boundary in lined rows, then its boundaries in rows of
// their own. It returns the page.
func c4Tree(g *graphs.Graph, d *diagram.Doc, sep routeSep) *routeBox {
	shapes, bounds := c4PerRow(d)
	members, kids := map[string][]*routeBox{}, map[string][]*routeBox{}
	for _, n := range d.Graph.Nodes {
		members[n.Group] = append(members[n.Group], &routeBox{id: n.ID})
	}
	for _, gr := range d.Graph.Groups {
		kids[gr.Parent] = append(kids[gr.Parent], &routeBox{id: gr.ID})
	}
	var fill func(k *routeBox)
	fill = func(k *routeBox) {
		add := func(items []*routeBox, per int, lined bool) {
			for i := 0; i < len(items); i += per {
				r := &routeRow{lined: lined, items: items[i:min(i+per, len(items))]}
				r.cols = make([]int, len(r.items))
				k.rows = append(k.rows, r)
			}
		}
		add(members[k.id], shapes, true)
		add(kids[k.id], bounds, false)
		k.cols = make([]int, min(shapes, len(members[k.id])))
		for _, r := range k.rows {
			for _, it := range r.items {
				it.parent = k
				n := g.Node(it.id)
				sz := n.Widget.Measure(render.Constraints{MaxW: uiInt(1024), MaxH: uiInt(1024)})
				it.w, it.h = sz.W, sz.H
				it.group = !r.lined && len(members[it.id])+len(kids[it.id]) > 0
				if it.group {
					fill(it)
				} else {
					it.spans = portsOfWidget(n.Widget, sep)(it.w, it.h)
				}
			}
		}
	}
	page := &routeBox{}
	fill(page)
	return page
}

// c4Arrange places every box of g in Mermaid's rows and routes every relation,
// setting each edge's Route and LabelAt. Boxes in pinned keep their place, and
// then the gaps are not fitted to the relations.
func c4Arrange(g *graphs.Graph, d *diagram.Doc, pinned map[string]bool) {
	in := routeInput{sep: c4Seps(), pinned: map[*routeBox]render.Point{}}
	in.page = c4Tree(g, d, in.sep)
	byID := boxesByID(in.page)
	for id := range pinned {
		n := g.Node(id)
		in.pinned[byID[id]] = render.Point{X: n.X, Y: n.Y}
	}
	var edges []*graphs.GraphEdge
	in.lines, edges = graphLines(g, byID)
	routeDiagram(in)
	in.page.each(func(it *routeBox) {
		n := g.Node(it.id)
		if !it.group {
			n.X, n.Y = it.rect.X, it.rect.Y
			return
		}
		n.X, n.Y = it.title.X, it.title.Y
		n.ChromeW, n.ChromeH = it.rect.W, it.rect.H
	})
	takeRoutes(in.lines, edges)
}
