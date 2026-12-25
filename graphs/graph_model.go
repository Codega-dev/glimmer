package graphs

import (
	"errors"
	"strconv"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// NodeContextMenuEvent carries the node right-clicked and the raw mouse event
// (for its screen position).
type NodeContextMenuEvent struct {
	NodeID string
	Event  *core.MouseEvent
}

// SubscribeNodeContextMenu registers fn to be called on right-click of a node.
func (g *Graph) SubscribeNodeContextMenu(fn func(NodeContextMenuEvent)) func() {
	return g.nodeContextMenu.Subscribe(fn)
}

// SubscribeNodeActivated registers fn to be called on double-click of a node,
// and on a click of the ghost pill of a hidden node (an edge stub's visible
// endpoint for a filtered-out table) with the hidden node's ID. Hosts wiring a
// group filter reveal the node's group here. Ghost pills are purely
// informational until something subscribes.
func (g *Graph) SubscribeNodeActivated(fn func(nodeID string)) func() {
	return g.nodeActivated.Subscribe(fn)
}

// NewGraph constructs an empty graph widget. Defaults: zoom=1, GridSpacing=50,
// MinZoom=0.2, MaxZoom=4. Focusable so Delete/Escape key handlers work after
// a click. A graph under an ancestor at core.AccessRead behaves as read-only
// (no editing, handles, context menus or selection), without changing its
// ReadOnly field; returning to write restores editing.
func NewGraph(id string) *Graph {
	g := &Graph{
		BaseWidget:           core.NewBaseWidget(id),
		nodeIdx:              map[string]*GraphNode{},
		frames:               map[string]*graphNodeFrame{},
		edgeFrames:           map[string]*graphEdgeFrame{},
		childrenOf:           map[string][]string{},
		Zoom:                 1.0,
		containerPaddingMult: defaultContainerPaddingMult,
		MinZoom:              0.2,
		MaxZoom:              4.0,
		GridSpacing:          50,
		EdgesVisible:         true,
		dragSnapshot:         map[string]render.Point{},
		dragPrimary:          map[string]bool{},
		ghostRects:           map[string]render.Rect{},
		routesDirty:          true,
	}
	g.Focusable = true
	g.SetStretch(1, 1)
	g.OnMouseDown = g.handleGraphMouseDown
	g.OnMouseMove = g.handleMouseMove
	g.OnMouseUp = g.handleMouseUp
	g.OnDoubleClick = g.handleGraphDoubleClick
	g.OnWheel = g.handleWheel
	g.OnPinch = g.handlePinch
	g.OnKeyDown = g.handleKeyDown
	g.AddUnmountCancel(theme.SubscribeThemeChange(g.Repaint))
	g.AddUnmountCancel(func() { g.drawCache.Release() })
	return g
}

// AddNode registers a node. NodeID must be unique; Widget may be nil (the
// node renders only as a placeholder rect at its declared W/H). If
// n.ParentID is non-empty, the parent must already be registered.
func (g *Graph) AddNode(n *GraphNode) error {
	if n == nil {
		return errors.New("graph: nil node")
	}
	if n.NodeID == "" {
		return errors.New("graph: empty node id")
	}
	if _, exists := g.nodeIdx[n.NodeID]; exists {
		return errors.New("graph: duplicate node id: " + n.NodeID)
	}
	if n.ParentID != "" {
		if _, ok := g.nodeIdx[n.ParentID]; !ok {
			return errors.New("graph: unknown parent node: " + n.ParentID)
		}
		if n.ParentID == n.NodeID {
			return errors.New("graph: node cannot parent itself")
		}
	}
	g.nodes = append(g.nodes, n)
	g.nodeIdx[n.NodeID] = n
	if n.ParentID != "" {
		g.childrenOf[n.ParentID] = append(g.childrenOf[n.ParentID], n.NodeID)
	}
	f := newGraphNodeFrame(g, n)
	g.frames[n.NodeID] = f
	g.AddChild(f)
	g.invalidateRoutes()
	g.Repaint()
	return nil
}

// RemoveNode drops the node and any edges referencing it. Descendants are
// cascade-removed; OnNodeRemoved fires for every removed node, OnEdgeRemoved
// fires for each cascade-deleted edge.
func (g *Graph) RemoveNode(id string) {
	if _, ok := g.nodeIdx[id]; !ok {
		return
	}
	// Descend depth-first, removing descendants before this node so callbacks
	// fire in leaf-first order — useful for application code that needs to
	// undo nested state.
	for _, cid := range append([]string(nil), g.childrenOf[id]...) {
		g.RemoveNode(cid)
	}
	kept := g.edges[:0]
	for _, e := range g.edges {
		if e.FromID == id || e.ToID == id {
			g.edgeRemoved.Publish(e.EdgeID)
			continue
		}
		kept = append(kept, e)
	}
	g.edges = kept
	n := g.nodeIdx[id]
	for i, m := range g.nodes {
		if m.NodeID == id {
			g.nodes = append(g.nodes[:i], g.nodes[i+1:]...)
			break
		}
	}
	delete(g.nodeIdx, id)
	if f := g.frames[id]; f != nil {
		g.RemoveChild(f)
	}
	delete(g.frames, id)
	delete(g.dragSnapshot, id)
	delete(g.dragPrimary, id)
	if n != nil && n.ParentID != "" {
		g.detachFromParent(id, n.ParentID)
	}
	delete(g.childrenOf, id)
	if g.hoverNodeID == id {
		g.hoverNodeID = ""
	}
	g.invalidateRoutes()
	g.nodeRemoved.Publish(id)
	g.Repaint()
}

// SetNodeParent re-parents a node. The new parent must exist and must not be
// the node itself or one of its descendants (that would cycle). The node's
// frame is moved to the end of g.Children() so reverse-order hit-testing still
// prefers it over the new parent's chrome.
func (g *Graph) SetNodeParent(childID, parentID string) error {
	n := g.nodeIdx[childID]
	if n == nil {
		return errors.New("graph: unknown child node: " + childID)
	}
	if n.ParentID == parentID {
		return nil
	}
	if parentID != "" {
		if _, ok := g.nodeIdx[parentID]; !ok {
			return errors.New("graph: unknown parent node: " + parentID)
		}
		if parentID == childID {
			return errors.New("graph: node cannot parent itself")
		}
		// Cycle check.
		for _, did := range g.allDescendants(childID) {
			if did == parentID {
				return errors.New("graph: cannot reparent under own descendant")
			}
		}
	}
	old := n.ParentID
	if old != "" {
		g.detachFromParent(childID, old)
	}
	n.ParentID = parentID
	if parentID != "" {
		g.childrenOf[parentID] = append(g.childrenOf[parentID], childID)
	}
	// Move the child's frame to the end of g.Children() so it is hit-tested
	// before its new parent. DetachChild + AddChild re-parents in glimmer's
	// child list without unmounting the frame.
	if f := g.frames[childID]; f != nil {
		g.DetachChild(f)
		g.AddChild(f)
	}
	g.relayout()
	g.nodeReparented.Publish(NodeReparentEvent{NodeID: childID, OldParentID: old, NewParentID: parentID})
	return nil
}

// detachFromParent removes childID from parentID's child list. Caller is
// responsible for clearing the child's ParentID afterwards.
func (g *Graph) detachFromParent(childID, parentID string) {
	siblings := g.childrenOf[parentID]
	for i, cid := range siblings {
		if cid == childID {
			g.childrenOf[parentID] = append(siblings[:i], siblings[i+1:]...)
			break
		}
	}
	if len(g.childrenOf[parentID]) == 0 {
		delete(g.childrenOf, parentID)
	}
}

// allDescendants returns every transitive descendant of id (excluding id
// itself), in DFS pre-order. Used by drag-subtree, cycle checks, and
// auto-reparent's "don't fall into yourself" exclusion.
func (g *Graph) allDescendants(id string) []string {
	var out []string
	var walk func(p string)
	walk = func(p string) {
		for _, c := range g.childrenOf[p] {
			out = append(out, c)
			walk(c)
		}
	}
	walk(id)
	return out
}

// depthOf returns the nesting depth of a node — top-level nodes are depth 0,
// their direct children depth 1, etc. Used by auto-reparent to pick the
// deepest enclosing tenant.
func (g *Graph) depthOf(id string) int {
	d := 0
	for cur := g.nodeIdx[id]; cur != nil && cur.ParentID != ""; cur = g.nodeIdx[cur.ParentID] {
		d++
		if d > 1000 {
			break // defensive; prevents infinite loop on accidental cycles
		}
	}
	return d
}

// findEnclosingParent returns the NodeID of the deepest tenant whose
// *virtual* chrome (computed as if the dragged node and its descendants
// didn't exist) contains the centre of node id. The exclusion is what makes
// drag-out work: without it, a tenant's auto-expanded chrome trivially
// follows the dragged node and never "lets go". Returns "" when nothing
// encloses the node — promote to top-level.
func (g *Graph) findEnclosingParent(id string) string {
	n := g.nodeIdx[id]
	if n == nil {
		return ""
	}
	nw, nh := nodeSize(n)
	centre := render.Point{X: n.X + nw/2, Y: n.Y + nh/2}

	forbidden := map[string]bool{id: true}
	for _, did := range g.allDescendants(id) {
		forbidden[did] = true
	}

	bestID := ""
	bestDepth := -1
	for _, cand := range g.nodes {
		if forbidden[cand.NodeID] {
			continue
		}
		if cand.Hidden {
			continue
		}
		// Only candidates that still have at least one non-excluded
		// descendant are actual tenants. A leaf node has no chrome to
		// enclose anything but itself, and a tenant whose only descendant is
		// the dragged-out node should release the node, not re-enclose it.
		chrome, hasKids := g.virtualChromeBounds(cand.NodeID, forbidden)
		if !hasKids {
			continue
		}
		if !chrome.ContainsPoint(centre) {
			continue
		}
		if d := g.depthOf(cand.NodeID); d > bestDepth {
			bestID, bestDepth = cand.NodeID, d
		}
	}
	return bestID
}

// EnclosingParentAt returns the deepest tenant whose virtual chrome contains
// world-point p, or "" if none. Use this when adding a fresh node so it
// inherits the drop location's tenant scope — the existing reparent path
// only fires for *moves*, not for new nodes.
func (g *Graph) EnclosingParentAt(p render.Point) string {
	bestID := ""
	bestDepth := -1
	for _, cand := range g.nodes {
		if cand.Hidden {
			continue
		}
		chrome, hasKids := g.virtualChromeBounds(cand.NodeID, nil)
		if !hasKids {
			continue
		}
		if !chrome.ContainsPoint(p) {
			continue
		}
		if d := g.depthOf(cand.NodeID); d > bestDepth {
			bestID, bestDepth = cand.NodeID, d
		}
	}
	return bestID
}

// virtualChromeBounds returns the world-space chrome of parentID computed
// as if every NodeID in the exclude set didn't exist. hasKids reports
// whether any non-excluded descendant remained — callers use this to skip
// "tenants" that no longer hold anyone.
//
// FixedChrome nodes always return hasKids=true with their declared W×H as
// the chrome, regardless of whether they currently have children.
func (g *Graph) virtualChromeBounds(parentID string, exclude map[string]bool) (render.Rect, bool) {
	n := g.nodeIdx[parentID]
	if n == nil {
		return render.Rect{}, false
	}
	nw, nh := nodeSize(n)
	chrome := render.Rect{X: n.X, Y: n.Y, W: nw, H: nh}
	if n.FixedChrome {
		return chrome, true
	}
	chrome.X, chrome.W = chrome.X-n.HeaderX, chrome.W+n.HeaderX
	hasKids := false
	for _, did := range g.allDescendants(parentID) {
		if exclude[did] {
			continue
		}
		desc := g.nodeIdx[did]
		if desc == nil {
			continue
		}
		hasKids = true
		dw, dh := nodeSize(desc)
		chrome = chrome.Union(render.Rect{X: desc.X, Y: desc.Y, W: dw, H: dh})
	}
	if hasKids {
		pad := theme.Active().Tokens.Space(g.containerPaddingMult)
		chrome.X -= pad
		chrome.Y -= pad
		chrome.W += 2 * pad
		chrome.H += 2 * pad
	}
	return chrome, hasKids
}

// Node returns the node with the given ID, or nil.
func (g *Graph) Node(id string) *GraphNode { return g.nodeIdx[id] }

// SetNodeWidget swaps the widget rendered inside the node's frame. Both the
// GraphNode.Widget pointer and the frame's cached inner reference are
// updated, and the frame's child set is rebuilt so hit-testing routes
// clicks to the new subtree. Triggers a relayout because the new widget's
// natural size may differ. No-op if id is unknown.
func (g *Graph) SetNodeWidget(id string, w core.Widget) {
	n := g.nodeIdx[id]
	f := g.frames[id]
	if n == nil || f == nil {
		return
	}
	n.Widget = w
	f.scaled.inner = w
	// SetChildren unmounts a replaced widget and leaves the same widget
	// untouched if it is set again.
	if w != nil {
		f.SetChildren([]core.Widget{w})
	} else {
		f.SetChildren(nil)
	}
	f.scaled.resetCache()
	g.invalidateRoutes()
	g.relayout()
}

// Nodes returns a defensive copy of the node slice in insertion order.
func (g *Graph) Nodes() []*GraphNode {
	out := make([]*GraphNode, len(g.nodes))
	copy(out, g.nodes)
	return out
}

// AddEdge appends an edge. Both endpoints must be registered. If EdgeID is
// empty it gets auto-assigned ("e<N>"); duplicate explicit IDs are rejected.
func (g *Graph) AddEdge(e *GraphEdge) error {
	if e == nil {
		return errors.New("graph: nil edge")
	}
	if _, ok := g.nodeIdx[e.FromID]; !ok {
		return errors.New("graph: edge from unknown node: " + e.FromID)
	}
	if _, ok := g.nodeIdx[e.ToID]; !ok {
		return errors.New("graph: edge to unknown node: " + e.ToID)
	}
	if e.EdgeID == "" {
		g.edgeSeq++
		e.EdgeID = "e" + strconv.Itoa(g.edgeSeq)
	} else {
		for _, ex := range g.edges {
			if ex.EdgeID == e.EdgeID {
				return errors.New("graph: duplicate edge id: " + e.EdgeID)
			}
		}
	}
	g.edges = append(g.edges, e)
	g.invalidateRoutes()
	g.Repaint()
	return nil
}

// RemoveEdge removes an edge by ID. Fires OnEdgeRemoved if a callback is set.
func (g *Graph) RemoveEdge(id string) {
	for i, e := range g.edges {
		if e.EdgeID == id {
			g.edges = append(g.edges[:i], g.edges[i+1:]...)
			g.removeEdgeWidgets(id)
			g.invalidateRoutes()
			g.edgeRemoved.Publish(id)
			g.Repaint()
			return
		}
	}
}

// AddEdgeWidget anchors a live widget to an edge route. The edge must
// exist; IDs must be unique. The widget tracks re-routes and draws above
// nodes and edges; removing the edge cascades to its widgets.
func (g *Graph) AddEdgeWidget(ew *EdgeWidget) error {
	if ew == nil {
		return errors.New("graph: nil edge widget")
	}
	if ew.ID == "" {
		return errors.New("graph: empty edge widget id")
	}
	if _, exists := g.edgeFrames[ew.ID]; exists {
		return errors.New("graph: duplicate edge widget id: " + ew.ID)
	}
	known := false
	for _, e := range g.edges {
		if e.EdgeID == ew.EdgeID {
			known = true
			break
		}
	}
	if !known {
		return errors.New("graph: unknown edge id: " + ew.EdgeID)
	}
	f := newGraphEdgeFrame(g, ew)
	g.edgeFrames[ew.ID] = f
	g.AddChild(f)
	g.Repaint()
	return nil
}

// RemoveEdgeWidget detaches an edge widget by ID. No-op for unknown IDs.
func (g *Graph) RemoveEdgeWidget(id string) {
	f, ok := g.edgeFrames[id]
	if !ok {
		return
	}
	delete(g.edgeFrames, id)
	g.RemoveChild(f)
	g.Repaint()
}

// removeEdgeWidgets drops every widget anchored to the named edge.
func (g *Graph) removeEdgeWidgets(edgeID string) {
	for id, f := range g.edgeFrames {
		if f.edgeID == edgeID {
			delete(g.edgeFrames, id)
			g.RemoveChild(f)
		}
	}
}

// Edges returns a defensive copy of the edge slice.
func (g *Graph) Edges() []*GraphEdge {
	out := make([]*GraphEdge, len(g.edges))
	copy(out, g.edges)
	return out
}

// SetNodePosition updates a node's world coordinates and triggers relayout.
func (g *Graph) SetNodePosition(id string, x, y int) {
	n := g.nodeIdx[id]
	if n == nil {
		return
	}
	n.X, n.Y = x, y
	g.invalidateRoutesFor([]string{id})
	g.relayout()
}

// SetNodeHidden hides or reveals a node's card without touching the model:
// positions, widget state, and edge routes are preserved, so revealing is
// O(1) plus a repaint. Hiding also deselects the node (a hidden selection
// would drag invisibly) and drops it from tenant-drop candidacy. No-op for
// unknown IDs or the current state.
func (g *Graph) SetNodeHidden(id string, hidden bool) {
	n := g.nodeIdx[id]
	if n == nil || n.Hidden == hidden {
		return
	}
	n.Hidden = hidden
	if f := g.frames[id]; f != nil {
		// HitTest skips invisible widgets, so the card stops intercepting
		// clicks the moment it disappears; Draw consults n.Hidden directly.
		f.SetVisible(!hidden)
	}
	if hidden && n.Selected {
		n.Selected = false
		g.fireSelectionChanged()
	}
	g.Repaint()
}

// GhostRect returns the screen-space pill rect drawn for a hidden boundary
// node this frame, or false when the node drew no pill (visible, edgeless,
// culled, or edges hidden). Hosts use it for testing and for custom
// hit-handling outside the built-in click-to-reveal.
func (g *Graph) GhostRect(id string) (render.Rect, bool) {
	r, ok := g.ghostRects[id]
	return r, ok
}
