package graphs

import (
	"image"
	"math"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// Edge waypoints: hand-placed routing points that chain the avoid router
// leg-by-leg through each point (see routeAvoidEdges). This file holds the
// data-plane API (Set/Add/Move/Remove/Clear + the change publisher), the
// gesture handling (Alt+click to add, drag a handle to move, double-click
// a handle to delete), and the handle rendering + hit-testing. Waypoints
// live in world coordinates so pan and zoom never disturb them; the route
// cache stores the solved legs, rebuilt on every waypoint edit.
//
// Lifetime contract, shared with subscribers:
//   - SetEdgeWaypoints is the silent restore path (seeding, bulk loads):
//     no publish, so restoring a saved diagram never trips a persistence
//     subscriber into a load→save loop (mirrors SetNodePositions).
//   - Add/Move/Remove publish EdgeWaypointsEvent; drags publish once at
//     release, never per mousemove.
//   - Waypoints are sticky: node drags keep them (incident legs re-route
//     through the fixed points via the incremental path). Full AutoArrange
//     clears them (a fresh layout owns its routes); the visible-only
//     reflow keeps them. Edge removal drops them with the edge; a leg the
//     router cannot solve falls back to the plain route transiently while
//     the points are retained.

// waypointHandlePx is the screen-space side of a waypoint handle square —
// fixed in screen px (not world) so handles stay grabbable at any zoom.
const waypointHandlePx = 10

// waypointGrabPx is the screen-space hit radius around a handle centre.
// Slightly generous over the drawn box: dense routes need forgiveness.
const waypointGrabPx = 9

// waypointGrab is waypointGrabPx at the current UI scale.
func waypointGrab() int { return uiInt(waypointGrabPx) }

// copyWaypoints snapshots pts so publishers and subscribers never share
// backing arrays with the live edge.
func copyWaypoints(pts []render.Point) []render.Point {
	if len(pts) == 0 {
		return nil
	}
	out := make([]render.Point, len(pts))
	copy(out, pts)
	return out
}

func (g *Graph) edgeByID(edgeID string) *GraphEdge {
	for _, e := range g.edges {
		if e.EdgeID == edgeID {
			return e
		}
	}
	return nil
}

func (g *Graph) publishWaypoints(e *GraphEdge) {
	g.edgeWaypoints.Publish(EdgeWaypointsEvent{EdgeID: e.EdgeID, Points: copyWaypoints(e.Waypoints)})
}

// SetEdgeWaypoints replaces an edge's waypoint list silently (no publish,
// no selection change) and re-routes. The restore path — the binder
// re-applies persisted points after seeding without tripping its own
// persistence subscriber. Unknown IDs are ignored. Invalidates the full
// route cache: restores run in bulk at load, where incremental merging
// would just repeat the same rebuild per edge.
func (g *Graph) SetEdgeWaypoints(edgeID string, pts []render.Point) {
	e := g.edgeByID(edgeID)
	if e == nil {
		return
	}
	e.Waypoints = copyWaypoints(pts)
	g.invalidateRoutes()
	g.Repaint()
}

// AddEdgeWaypoint inserts pt (world) into the edge's waypoint list at the
// position along the current route nearest to pt, so the src→dst order
// follows the drawn path. Publishes the change. Returns the insertion
// index, or -1 when the edge is unknown. Against an unsolved edge (no
// cached route) it falls back to the straight endpoint line so points
// can still be added to exactly the edges that need them most.
func (g *Graph) AddEdgeWaypoint(edgeID string, pt render.Point) int {
	e := g.edgeByID(edgeID)
	if e == nil {
		return -1
	}
	route := g.cachedRoutes[edgeID]
	if len(route) < 2 {
		route = worldStraightRoute(g, e)
	}
	idx := waypointInsertIndex(route, e.Waypoints, pt)
	e.Waypoints = append(e.Waypoints, render.Point{})
	copy(e.Waypoints[idx+1:], e.Waypoints[idx:])
	e.Waypoints[idx] = pt
	g.invalidateRoutes()
	g.publishWaypoints(e)
	g.Repaint()
	return idx
}

// MoveEdgeWaypoint drags one waypoint to pt (world) without publishing —
// the gesture publishes once at release. Re-routes just this edge and
// merges it into the cache so each mousemove pays for one edge, mirroring
// the node-drag incremental path. Out-of-range indexes are ignored.
func (g *Graph) MoveEdgeWaypoint(edgeID string, idx int, pt render.Point) {
	e := g.edgeByID(edgeID)
	if e == nil || idx < 0 || idx >= len(e.Waypoints) {
		return
	}
	e.Waypoints[idx] = pt
	out, bounds := g.routeAvoidEdges([]*GraphEdge{e})
	g.mergeRoutedEdges(out, bounds, []*GraphEdge{e})
	g.Repaint()
}

// RemoveEdgeWaypoint deletes one waypoint and publishes the change (empty
// points means back to automatic routing). Out-of-range indexes are
// ignored.
func (g *Graph) RemoveEdgeWaypoint(edgeID string, idx int) {
	e := g.edgeByID(edgeID)
	if e == nil || idx < 0 || idx >= len(e.Waypoints) {
		return
	}
	e.Waypoints = append(e.Waypoints[:idx], e.Waypoints[idx+1:]...)
	g.invalidateRoutes()
	g.publishWaypoints(e)
	g.Repaint()
}

// ClearEdgeWaypoints drops every edge's waypoints, publishing one event
// per cleared edge so subscribers (e.g. the UMLBinder) drop the persisted
// entries too. A no-op when nothing is pinned to clear — AutoArrange calls
// this unconditionally and must not spam subscribers on waypoint-less
// diagrams.
func (g *Graph) ClearEdgeWaypoints() {
	var cleared []*GraphEdge
	for _, e := range g.edges {
		if len(e.Waypoints) == 0 {
			continue
		}
		e.Waypoints = nil
		cleared = append(cleared, e)
	}
	if len(cleared) == 0 {
		return
	}
	for _, e := range cleared {
		g.publishWaypoints(e)
	}
	g.invalidateRoutes()
	g.Repaint()
}

// worldStraightRoute is the hit-test/insertion fallback for an edge with
// no cached route: the straight world-space line between the endpoint
// node rects. Space-agnostic straightPath over world rects keeps the
// polyline in the same coordinates as the waypoints.
func worldStraightRoute(g *Graph, e *GraphEdge) []pointF {
	a, b := g.nodeIdx[e.FromID], g.nodeIdx[e.ToID]
	if a == nil || b == nil {
		return nil
	}
	return straightPath(g.endpointRect(a), g.endpointRect(b))
}

// waypointInsertIndex returns the waypoint-list position for a click at pt
// (world): the arc-length slot along route where pt projects, keeping the
// list in src→dst path order. Existing waypoints project onto the same
// route (they sit exactly on it when the chained legs solved); against a
// fallback route they project nearest, which is still the right slot.
func waypointInsertIndex(route []pointF, existing []render.Point, pt render.Point) int {
	if len(route) < 2 {
		return len(existing)
	}
	click := pointF{X: float64(pt.X), Y: float64(pt.Y)}
	tClick := projectArcLength(click, route)
	for i, w := range existing {
		if projectArcLength(pointF{X: float64(w.X), Y: float64(w.Y)}, route) > tClick {
			return i
		}
	}
	return len(existing)
}

// projectArcLength returns the arc length along route of the point on
// route nearest to p. Route must have at least 2 points.
func projectArcLength(p pointF, route []pointF) float64 {
	best, bestT, walked := math.MaxFloat64, 0.0, 0.0
	for i := 1; i < len(route); i++ {
		a, b := route[i-1], route[i]
		dx, dy := b.X-a.X, b.Y-a.Y
		segLen := math.Sqrt(dx*dx + dy*dy)
		t := 0.0
		if segLen > 0 {
			t = ((p.X-a.X)*dx + (p.Y-a.Y)*dy) / (segLen * segLen)
			if t < 0 {
				t = 0
			} else if t > 1 {
				t = 1
			}
		}
		cx, cy := a.X+t*dx, a.Y+t*dy
		ddx, ddy := p.X-cx, p.Y-cy
		if d := ddx*ddx + ddy*ddy; d < best {
			best = d
			bestT = walked + t*segLen
		}
		walked += segLen
	}
	return bestT
}

// waypointHandleAt hit-tests the waypoint handles in ev.Pos space (the
// same space updateEdgeHover uses): nearest handle within grab range
// (waypointGrab, as a strict upper bound) wins. Returns the edge,
// waypoint index, and true on a hit.
func (g *Graph) waypointHandleAt(screenPos render.Point) (string, int, bool) {
	bestEdge, bestIdx, bestD := "", -1, float64(waypointGrab()+1)
	for _, e := range g.edges {
		if len(e.Waypoints) == 0 {
			continue
		}
		if n := g.nodeIdx[e.FromID]; n != nil && n.Hidden {
			continue
		}
		if n := g.nodeIdx[e.ToID]; n != nil && n.Hidden {
			continue
		}
		for i, w := range e.Waypoints {
			sp := g.WorldToScreen(w)
			dx, dy := float64(sp.X-screenPos.X), float64(sp.Y-screenPos.Y)
			if d := math.Sqrt(dx*dx + dy*dy); d < bestD {
				bestD, bestEdge, bestIdx = d, e.EdgeID, i
			}
		}
	}
	return bestEdge, bestIdx, bestIdx >= 0
}

// addWaypointAt inserts a waypoint where the user Alt+clicked: nearest
// cached route within the hover tolerance (8/zoom world, same grab feel
// as hovering). Stubs for hidden endpoints are not targets. Returns true
// when a point was added.
func (g *Graph) addWaypointAt(screenPos render.Point) bool {
	if len(g.cachedRoutes) == 0 {
		return false
	}
	zoom := g.Zoom
	if zoom == 0 {
		zoom = 1
	}
	tol := uiPx(8) / zoom
	wp := g.ScreenToWorld(screenPos)
	cur := pointF{X: float64(wp.X), Y: float64(wp.Y)}
	bestEdge, bestDist := "", tol
	for _, e := range g.edges {
		if n := g.nodeIdx[e.FromID]; n != nil && n.Hidden {
			continue
		}
		if n := g.nodeIdx[e.ToID]; n != nil && n.Hidden {
			continue
		}
		route, ok := g.cachedRoutes[e.EdgeID]
		if !ok || len(route) < 2 {
			continue
		}
		if d := distanceToPolyline(cur, route); d < bestDist {
			bestDist, bestEdge = d, e.EdgeID
		}
	}
	if bestEdge == "" {
		return false
	}
	return g.AddEdgeWaypoint(bestEdge, wp) >= 0
}

// startWaypointDrag begins a handle drag: the move threshold mirrors the
// node drag (a press that never travels publishes nothing), and the mouse
// is captured so the drag survives leaving the handle.
func (g *Graph) startWaypointDrag(edgeID string, idx int, ev *core.MouseEvent) {
	g.interaction = isDraggingWaypoint
	g.waypointEdgeID = edgeID
	g.waypointIndex = idx
	g.waypointMoved = false
	g.dragStartScreen = ev.Pos
	dispatch.CaptureMouse(g)
	ev.Handled = true
}

// handleGraphDoubleClick deletes the waypoint handle under a double-click.
// Node double-clicks never reach here — the frame marks them handled when
// publishing nodeActivated — so no hit-test scoping beyond the handles is
// needed.
func (g *Graph) handleGraphDoubleClick(ev *core.MouseEvent) {
	g.syncAccess()
	if ev.Handled || ev.Button != core.MouseButtonLeft || !g.WaypointsEditable || g.readOnlyNow() {
		return
	}
	if edgeID, idx, ok := g.waypointHandleAt(ev.Pos); ok {
		g.RemoveEdgeWaypoint(edgeID, idx)
		ev.Handled = true
	}
}

// drawWaypointHandles paints one square per waypoint, in screen space so
// the grab target stays constant under zoom. Drawn after the hover pass
// so handles sit above every edge halo. Handles are user artifacts (few
// by construction); the per-point WorldToScreen walk is negligible.
func (g *Graph) drawWaypointHandles(s canvas.Surface) {
	if g.readOnlyNow() {
		return
	}
	any := false
	for _, e := range g.edges {
		if len(e.Waypoints) > 0 {
			any = true
			break
		}
	}
	if !any {
		return
	}
	col := theme.Active().Tokens.Primary
	if col.A == 0 {
		col = theme.Active().Tokens.OnSurface
	}
	side := uiInt(waypointHandlePx)
	half := side / 2
	for _, e := range g.edges {
		for _, w := range e.Waypoints {
			sp := g.WorldToScreen(w)
			s.FillRect(image.Rect(sp.X-half, sp.Y-half, sp.X-half+side, sp.Y-half+side), col)
		}
	}
}
