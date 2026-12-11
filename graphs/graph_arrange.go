package graphs

import (
	"github.com/ricochet2200/ariadne/hola"
	"github.com/ricochet2200/ariadne/layered"
	"github.com/ricochet2200/glimmer/render"
)

// AutoArrange reassigns every node's (X, Y) with the placement algorithm
// named by Strategy (ArrangeDagre by default; ArrangeHola for undirected
// content — avoid handles edge routing at draw time either way) and fires
// SubscribeNodeMoved for each repositioned node so callers (e.g. the
// UMLBinder) can persist the new positions without polling. Idempotent:
// running twice on the same graph produces the same result.
//
// The layered.Options input tunes the arrange: NodeSep and LayerSep set the
// gaps (per-strategy defaults when zero), ReverseEdges surfaces referenced
// tables at the top for ER diagrams, Direction is honoured by the layered
// path (hola is top-down only), and Pinned keeps named nodes where they
// are on the layered path (no write-back, no move event; hola ignores it).
//
// A full arrange also clears every edge's waypoints (publishing one
// EdgeWaypointsEvent per cleared edge so subscribers drop them too):
// world-space points from the old layout are meaningless once every
// node moves, and a fresh layout owns its routes. The visible-only
// reflow deliberately keeps them — tidying a filter must not nuke
// hand-tuned edges, and the legs simply re-route around the moved
// cards.
func (g *Graph) AutoArrange(opts layered.Options) {
	g.ClearEdgeWaypoints()
	g.arrange(g.nodes, g.edges, opts)
}

// AutoArrangeVisible reassigns the (X, Y) of visible nodes only, with the
// placement algorithm named by Strategy over the visible subgraph: hidden
// nodes keep their positions and edges touching a hidden endpoint are left
// out of the layout input. Filter views call this after toggling so the
// remaining cards reflow into a readable diagram instead of holding the
// unfiltered layout. Like AutoArrange it fires SubscribeNodeMoved per
// repositioned (visible) node and invalidates routes once at the end.
func (g *Graph) AutoArrangeVisible(opts layered.Options) {
	var nodes []*GraphNode
	for _, n := range g.nodes {
		if !n.Hidden {
			nodes = append(nodes, n)
		}
	}
	var edges []*GraphEdge
	for _, e := range g.edges {
		a, b := g.nodeIdx[e.FromID], g.nodeIdx[e.ToID]
		if a == nil || b == nil || a.Hidden || b.Hidden {
			continue
		}
		edges = append(edges, e)
	}
	g.arrange(nodes, edges, opts)
}

// arrange runs the Strategy-selected placer over nodes/edges. AutoArrange
// and AutoArrangeVisible build their (possibly filtered) inputs and funnel
// here so the strategy dispatch lives in one place.
func (g *Graph) arrange(nodes []*GraphNode, edges []*GraphEdge, opts layered.Options) {
	// Remember the Spine designation for the edge router: a non-empty
	// spine switches routing to the workflow port rule (forward via
	// bottom/top, backlinks via sides). Cleared when the caller passes
	// no spine so non-flow diagrams keep the generic facing-pair rule.
	if len(opts.Spine) > 0 {
		g.spineOrder = make(map[string]int, len(opts.Spine))
		for i, id := range opts.Spine {
			if _, ok := g.nodeIdx[id]; ok {
				g.spineOrder[id] = i
			}
		}
		if len(g.spineOrder) == 0 {
			g.spineOrder = nil
		}
	} else {
		g.spineOrder = nil
	}
	if g.Strategy == ArrangeDagre {
		g.runLayeredArrange(nodes, edges, opts)
		return
	}
	g.runHolaArrange(nodes, edges, opts)
}

func (g *Graph) runHolaArrange(nodes []*GraphNode, edges []*GraphEdge, opts layered.Options) {
	holaNodes := make([]hola.Node, len(nodes))
	for i, n := range nodes {
		w, h := nodeSize(n)
		holaNodes[i] = hola.Node{ID: n.NodeID, W: w, H: h}
	}
	holaEdges := make([]hola.Edge, len(edges))
	for i, e := range edges {
		from, to := e.FromID, e.ToID
		if opts.ReverseEdges {
			from, to = to, from
		}
		holaEdges[i] = hola.Edge{From: from, To: to}
	}
	// Generous defaults for visual breathing room when the caller
	// doesn't specify spacing — hola's library defaults (40/60)
	// produce cramped layouts at typical UML card sizes. The
	// numbers here are tuned for ER cards: measured on an 8-table
	// schema-like graph, 96/120 cuts the bounding-box area ~36%
	// and total edge length ~23% versus the previous 160/200
	// while keeping every card gap wide enough for the router's
	// nudged parallel lanes. Callers that pass non-zero
	// NodeSep/LayerSep are respected verbatim.
	nodeSep := opts.NodeSep
	if nodeSep <= 0 {
		nodeSep = 96
	}
	rankSep := opts.LayerSep
	if rankSep <= 0 {
		rankSep = 120
	}
	holaOpts := hola.Options{
		NodeSep: nodeSep,
		RankSep: rankSep,
	}
	layout := hola.Layout(holaNodes, holaEdges, holaOpts)
	for _, np := range layout.Nodes {
		if n, ok := g.nodeIdx[np.ID]; ok {
			n.X, n.Y = np.X, np.Y
		}
	}
	// Fire nodeMoved so subscribers (e.g. a host UMLBinder) persist the
	// new positions without requiring a full SetDocument reseed. Only the
	// arranged nodes report — hidden nodes keep whatever they had.
	for _, n := range nodes {
		g.nodeMoved.Publish(NodeMoveEvent{NodeID: n.NodeID, X: n.X, Y: n.Y})
	}
	g.invalidateRoutes()
	g.relayout()
}

// AutoLayout reassigns every node's (X, Y) using the layered Sugiyama layout
// with default options. Equivalent to AutoArrange(layered.Options{}).
func (g *Graph) AutoLayout() {
	g.AutoArrange(layered.Options{})
}

// CenterVisibleOn translates every visible node so the bounding box of the
// visible set centres on world-space point p. Filter reflows call this with
// the viewport centre so the arranged diagram lands where the user is
// looking instead of at the layout's arbitrary origin — and, crucially,
// without touching zoom, which a ZoomToFit would crush for wide cards.
// Hidden nodes stay pinned. Like the arrange paths it publishes
// SubscribeNodeMoved per shifted node (so positions persist) and refreshes
// routes once on the next draw. No-op when nothing is visible or the set is
// already centred.
func (g *Graph) CenterVisibleOn(p render.Point) {
	minX, minY := 0, 0
	maxX, maxY := 0, 0
	first := true
	for _, n := range g.nodes {
		if n.Hidden {
			continue
		}
		nw, nh := nodeSize(n)
		if first {
			minX, minY, maxX, maxY = n.X, n.Y, n.X+nw, n.Y+nh
			first = false
			continue
		}
		if n.X < minX {
			minX = n.X
		}
		if n.Y < minY {
			minY = n.Y
		}
		if n.X+nw > maxX {
			maxX = n.X + nw
		}
		if n.Y+nh > maxY {
			maxY = n.Y + nh
		}
	}
	if first {
		return
	}
	dx := p.X - (minX+maxX)/2
	dy := p.Y - (minY+maxY)/2
	if dx == 0 && dy == 0 {
		return
	}
	for _, n := range g.nodes {
		if n.Hidden {
			continue
		}
		n.X += dx
		n.Y += dy
		g.nodeMoved.Publish(NodeMoveEvent{NodeID: n.NodeID, X: n.X, Y: n.Y})
	}
	g.invalidateRoutesFor(g.visibleIDs())
	g.relayout()
}

// visibleIDs returns the IDs of non-hidden nodes for route invalidation
// after a visible-only move.
func (g *Graph) visibleIDs() []string {
	var out []string
	for _, n := range g.nodes {
		if !n.Hidden {
			out = append(out, n.NodeID)
		}
	}
	return out
}
