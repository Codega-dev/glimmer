package view

import (
	"strings"

	"github.com/ricochet2200/ariadne/layered"
	"github.com/ricochet2200/glimmer/diagram"
	"github.com/ricochet2200/glimmer/graphs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// Layout spacing, as Space multiples: Mermaid's nodeSpacing and rankSpacing
// are both 50 px, which is twelve grid units.
const (
	nodeSepMult  = 12
	layerSepMult = 12
	// labelEndMult is the room an edge label keeps from each end of its edge:
	// graphs keeps a label 14 px from the ends, where an arrowhead draws, and
	// four grid units is the next whole step above that.
	labelEndMult = 4
	// labelClearMult is the clearance around a label's text.
	labelClearMult = 1
)

// arrangeSpacing is the layered tuning for a diagram that leaves room for its
// edge labels.
//
// Why spacing and not label avoidance: an edge's label sits on the stretch of
// edge between its two nodes. When that stretch is shorter than the label plus
// the margin each end needs for its arrowhead, there is nowhere to put the
// label that clears the arrowhead, and no placement rule can invent room. So
// the view widens the gap between layers (the stretch an edge crosses) until
// the tallest label (the widest, when layers run left to right) fits with its
// margins, and widens the gap within a layer so labels on side-by-side edges
// do not meet. Edges that join the same two nodes run side by side with the
// labels of the two outer ones on the outer sides, so the gap within a layer is
// the widest label; each line between them needs a stretch of the flow of its own.
//
// **Ensures:** LayerSep is never below the default, and at least the longest
// label's extent along the flow plus the margins and clearance of both ends;
// NodeSep is never below the default, and at least half the widest label (all
// of it when two labelled edges join one pair of nodes).
// A diagram without edge labels gets the defaults.
func arrangeSpacing(d *diagram.Doc, dir graphs.ArrangeDirection) layered.Options {
	tk := theme.Active().Tokens
	o := layered.Options{NodeSep: tk.Space(nodeSepMult), LayerSep: tk.Space(layerSepMult)}
	if d == nil || d.Graph == nil {
		return o
	}
	w, h := widestEdgeLabel(d)
	if w == 0 {
		return o
	}
	along := h
	if dir == graphs.ArrangeLR || dir == graphs.ArrangeRL {
		along = w
	}
	if k := parallelLabelled(d); k > 2 {
		// The two outer lines of a bundle take their labels beside them; each
		// line between them needs a stretch of its own.
		along = (k-1)*along + (k-2)*2*tk.Space(labelClearMult)
	}
	margins := 2*tk.Space(labelEndMult) + 2*tk.Space(labelClearMult)
	o.LayerSep = max(o.LayerSep, along+margins)
	o.NodeSep = max(o.NodeSep, w/2)
	if parallelLabelled(d) > 1 {
		// Edges that join the same two nodes run side by side, and each label
		// goes on the outer side of its own line, so the pair is as wide as its
		// two labels.
		o.NodeSep = max(o.NodeSep, w)
	}
	return o
}

// widestEdgeLabel is the largest width and the largest height of any edge's
// label, in pixels, measured the way graphs measures a mid label.
func widestEdgeLabel(d *diagram.Doc) (w, h int) {
	lineH, _ := theme.UITextMetrics(theme.UITextStyleBody)
	for _, e := range d.Graph.Edges {
		plain := e.Label.Plain()
		if plain == "" {
			continue
		}
		lines := strings.Split(plain, "\n")
		h = max(h, lineH*len(lines))
		for _, ln := range lines {
			w = max(w, render.MeasureUITextWidth(ln))
		}
	}
	return w, h
}

// parallelLabelled is the most labelled edges that join one pair of nodes, in
// either direction: 2 for a state that goes back and forth, 1 for a diagram
// that has no such pair. A self-loop is not parallel to anything.
func parallelLabelled(d *diagram.Doc) int {
	most := 1
	n := map[[2]string]int{}
	for _, e := range d.Graph.Edges {
		if e.Label.Plain() == "" || e.From == e.To {
			continue
		}
		k := [2]string{e.From, e.To}
		if k[0] > k[1] {
			k[0], k[1] = k[1], k[0]
		}
		n[k]++
		most = max(most, n[k])
	}
	return most
}
