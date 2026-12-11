package graphs

import (
	"github.com/ricochet2200/ariadne/layered"
)

// runLayeredArrange reassigns the given nodes' (X, Y) with the layered
// Sugiyama layout. It honours the same contract as runHolaArrange — writes
// positions back by NodeID, publishes nodeMoved per arranged node so
// subscribers persist them, then invalidates routes and relayouts — so
// callers can switch strategies without changing anything else.
func (g *Graph) runLayeredArrange(nodes []*GraphNode, edges []*GraphEdge, opts layered.Options) {
	dn := make([]layered.Node, len(nodes))
	for i, n := range nodes {
		w, h := nodeSize(n)
		dn[i] = layered.Node{ID: n.NodeID, W: w, H: h}
	}
	de := make([]layered.Edge, len(edges))
	for i, e := range edges {
		de[i] = layered.Edge{From: e.FromID, To: e.ToID}
	}
	layout := layered.Arrange(dn, de, opts)
	for _, np := range layout.Nodes {
		if n, ok := g.nodeIdx[np.ID]; ok {
			n.X, n.Y = np.X, np.Y
		}
	}
	for _, n := range nodes {
		// Pinned nodes keep their positions: no write-back touched them,
		// so publishing a move would be a phantom dirtying subscribers.
		if opts.Pinned[n.NodeID] {
			continue
		}
		g.nodeMoved.Publish(NodeMoveEvent{NodeID: n.NodeID, X: n.X, Y: n.Y})
	}
	g.invalidateRoutes()
	g.relayout()
}
