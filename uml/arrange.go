package uml

import (
	"strings"

	"github.com/ricochet2200/ariadne/layered"
	"github.com/ricochet2200/glimmer/graphs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// Layout spacing as Space multiples: the same 50 px node and rank spacing the
// diagram view's flowcharts start from (twelve grid units), and the margins an
// edge's label and markers keep from each other.
const (
	arrangeSepMult  = 12
	arrangeGapMult  = 1
	arrangeEdgeMult = 2
)

// Arrange lays the diagram out in dir: every class, package and note placed by
// the Graph's nested layered layout, with room between the boxes for what is
// drawn between them. Call it once, after adding the elements.
//
// The gap between layers is the longest stretch any edge needs: the markers at
// both its ends, a cardinality at each end that has one, and its label on the
// line, each with a margin. The gap within a layer is the widest of those
// labels, so two edges leaving side by side keep their labels apart. A diagram
// with no labels and no markers gets the defaults.
//
// **Ensures:** LayerSep and NodeSep are never below twelve grid units; the
// positions of nodes pinned by the caller are not special-cased (none are
// pinned).
func (d *Diagram) Arrange(dir graphs.ArrangeDirection) {
	d.graph.AutoArrangeNested(graphs.NestedArrange{Base: d.arrangeSpacing(dir), Direction: dir})
}

// arrangeSpacing is the layered tuning Arrange uses.
func (d *Diagram) arrangeSpacing(dir graphs.ArrangeDirection) layered.Options {
	tk := theme.Active().Tokens
	o := layered.Options{NodeSep: tk.Space(arrangeSepMult), LayerSep: tk.Space(arrangeSepMult)}
	gap := tk.Space(arrangeGapMult)
	lineH, _ := theme.UITextMetrics(theme.UITextStyleBody)
	sideways := dir == graphs.ArrangeLR || dir == graphs.ArrangeRL
	// extent is a label's size along the flow and across it.
	extent := func(s string) (along, across int) {
		lines := strings.Split(s, "\n")
		w := 0
		for _, ln := range lines {
			w = max(w, render.MeasureUITextWidth(ln))
		}
		h := lineH * len(lines)
		if sideways {
			return w, h
		}
		return h, w
	}
	for _, e := range d.graph.Edges() {
		if e.Hidden || e.FromID == e.ToID {
			continue
		}
		need := 0
		for _, end := range [2]struct {
			kind  graphs.EdgeMarker
			label string
		}{{e.SourceMarker, e.SourceLabel}, {e.TargetMarker, e.TargetLabel}} {
			inset, _ := graphs.MarkerExtent(end.kind, e.Width)
			need += int(inset+0.5) + gap
			if end.label != "" {
				along, across := extent(end.label)
				need += along + gap
				o.NodeSep = max(o.NodeSep, across+2*gap)
			}
		}
		if e.Label != "" {
			along, across := extent(e.Label)
			need += along + 2*gap
			o.NodeSep = max(o.NodeSep, across/2+gap)
		}
		o.LayerSep = max(o.LayerSep, need+2*tk.Space(arrangeEdgeMult))
	}
	return o
}
