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
	// arrangeLaneMult is the width of one lane of lines crossing the gap
	// between two layers: a router that finds no free lane runs a line
	// through a box instead.
	arrangeLaneMult = 4
	// arrangeLoopClearMult is the clear stretch kept beside a loop's label for
	// the lines and markers of the class next to it.
	arrangeLoopClearMult = 8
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

// ArrangeCompact lays the diagram out as Arrange does, with the parts that no
// relation joins as close as the classes in one part are. The layout's own gap
// between such parts is wide, to keep unrelated parts of a canvas apart; the
// classes of a figure belong to one picture, where a long stack of lone classes
// reads worse than a close one.
func (d *Diagram) ArrangeCompact(dir graphs.ArrangeDirection) {
	o := d.arrangeSpacing(dir)
	o.ComponentSep = theme.Active().Tokens.Space(arrangeSepMult)
	d.graph.AutoArrangeNested(graphs.NestedArrange{Base: o, Direction: dir})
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
	// A node with many lines needs a lane for each in the gap beside it.
	degree := map[string]int{}
	for _, e := range d.graph.Edges() {
		if !e.Hidden && e.FromID != e.ToID {
			degree[e.FromID]++
			degree[e.ToID]++
		}
	}
	busiest := 0
	for _, n := range degree {
		busiest = max(busiest, n)
	}
	o.LayerSep = max(o.LayerSep, (busiest+1)*tk.Space(arrangeLaneMult))
	for _, e := range d.graph.Edges() {
		if e.Hidden {
			continue
		}
		if e.FromID == e.ToID {
			// A loop leaves the right side of its node and its label sits
			// beside the loop's outer leg, so it needs room across the layer in
			// a top-down diagram and along the flow in a sideways one.
			reach := int(graphs.SelfLoopExtent()+0.5) + gap
			if e.Label != "" {
				along, across := extent(e.Label)
				labelW := across
				if sideways {
					labelW = along
				}
				reach += labelW
			}
			// The neighbour's own lines and markers stand beside the label too.
			reach += 2*tk.Space(arrangeEdgeMult) + tk.Space(arrangeLoopClearMult)
			if sideways {
				o.LayerSep = max(o.LayerSep, reach)
			} else {
				o.NodeSep = max(o.NodeSep, reach)
			}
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
