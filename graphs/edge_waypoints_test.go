package graphs

import (
	"testing"

	"github.com/ricochet2200/ariadne/layered"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// waypointGraph builds A(0,0)→B(300,0) plus a far obstacle node, routes,
// and returns the graph with the A→B edge ID.
func waypointGraph(t *testing.T) (*Graph, string) {
	t.Helper()
	g := NewGraph("g")
	g.WaypointsEditable = true
	for _, n := range []GraphNode{
		{NodeID: "A", X: 0, Y: 0, W: 100, H: 60},
		{NodeID: "B", X: 300, Y: 0, W: 100, H: 60},
		{NodeID: "wall", X: 150, Y: 200, W: 100, H: 60},
	} {
		if err := g.AddNode(&GraphNode{
			NodeID: n.NodeID, X: n.X, Y: n.Y, W: n.W, H: n.H,
		}); err != nil {
			t.Fatalf("AddNode %s: %v", n.NodeID, err)
		}
	}
	if err := g.AddEdge(&GraphEdge{FromID: "A", ToID: "B", Style: EdgeManhattan}); err != nil {
		t.Fatalf("AddEdge: %v", err)
	}
	routes := g.avoidEdgeRoutes()
	if len(routes) != 1 {
		t.Fatalf("setup: routed %d edges, want 1", len(routes))
	}
	var id string
	for _, e := range g.Edges() {
		id = e.EdgeID
	}
	return g, id
}

func routeHasPoint(t *testing.T, route []pointF, pt render.Point, tol float64) {
	t.Helper()
	d := distanceToPolyline(pointF{X: float64(pt.X), Y: float64(pt.Y)}, route)
	if d > tol {
		t.Errorf("route misses waypoint %v by %v:\n%v", pt, d, route)
	}
}

// TestWaypoint_ChainedRoutePassesThrough pins the core contract: a
// waypoint diverts the solved route through itself instead of the
// automatic corridor.
func TestWaypoint_ChainedRoutePassesThrough(t *testing.T) {
	g, id := waypointGraph(t)
	plain := append([]pointF(nil), g.cachedRoutes[id]...)

	wp := render.Point{X: 200, Y: 150}
	g.SetEdgeWaypoints(id, []render.Point{wp})
	routes := g.avoidEdgeRoutes()
	routed, ok := routes[id]
	if !ok || len(routed) < 2 {
		t.Fatalf("waypoint edge has no route: %v", routes)
	}
	routeHasPoint(t, routed, wp, 1.0)
	if samePolyline(plain, routed) {
		t.Errorf("waypoint route identical to plain route — the point had no effect")
	}
}

// TestWaypoint_BlockedLegFallsBackKeepsData: a waypoint inside an
// obstacle (the wall node) cannot chain, so the edge renders its plain
// route — but the points survive for when the obstruction moves away.
func TestWaypoint_BlockedLegFallsBackKeepsData(t *testing.T) {
	g, id := waypointGraph(t)
	wp := render.Point{X: 200, Y: 230} // inside wall (150,200,100x60)
	g.SetEdgeWaypoints(id, []render.Point{wp})
	routes := g.avoidEdgeRoutes()
	routed, ok := routes[id]
	if !ok || len(routed) < 2 {
		t.Fatalf("blocked waypoint edge lost its route entirely: %v", routes)
	}
	if e := g.edgeByID(id); len(e.Waypoints) != 1 {
		t.Fatalf("fallback dropped the waypoint data: %v", e.Waypoints)
	}
}

// TestWaypoint_CRUDPublishes: adds/removes/clears publish with copies,
// silent paths (set, drag-move) publish nothing.
func TestWaypoint_CRUDPublishes(t *testing.T) {
	g, id := waypointGraph(t)
	var events []EdgeWaypointsEvent
	g.SubscribeEdgeWaypointsChanged(func(ev EdgeWaypointsEvent) {
		events = append(events, ev)
	})

	g.SetEdgeWaypoints(id, []render.Point{{X: 1, Y: 2}})
	if len(events) != 0 {
		t.Fatalf("Set published %d events; restore must be silent", len(events))
	}
	at := render.Point{X: 200, Y: 100}
	if idx := g.AddEdgeWaypoint(id, at); idx != 1 {
		t.Fatalf("Add index = %d, want 1 (after the restored point near the start)", idx)
	}
	if len(events) != 1 || len(events[0].Points) != 2 {
		t.Fatalf("Add published %v, want one event with 2 points", events)
	}
	events[0].Points[0] = render.Point{X: 999, Y: 999}
	if got := g.edgeByID(id).Waypoints[0]; got.X == 999 {
		t.Fatalf("published points alias the live list")
	}
	g.MoveEdgeWaypoint(id, 0, render.Point{X: 5, Y: 6})
	if len(events) != 1 {
		t.Fatalf("Move published; drags publish once at release, got %v", events)
	}
	g.RemoveEdgeWaypoint(id, 0)
	if len(events) != 2 || len(events[1].Points) != 1 {
		t.Fatalf("Remove published %v, want one event with 1 point", events)
	}
	g.ClearEdgeWaypoints()
	if len(events) != 3 || len(events[2].Points) != 0 {
		t.Fatalf("Clear published %v, want one event with empty points", events)
	}
	if e := g.edgeByID(id); len(e.Waypoints) != 0 {
		t.Fatalf("Clear left %v", e.Waypoints)
	}
	nEvents := len(events)
	g.ClearEdgeWaypoints()
	if len(events) != nEvents {
		t.Fatalf("Clear on empty graph published; must be a no-op")
	}
}

// TestWaypoint_InsertOrderKeepsPathOrder: two adds land in src→dst
// route order however they are clicked, so legs never zigzag.
func TestWaypoint_InsertOrderKeepsPathOrder(t *testing.T) {
	g, id := waypointGraph(t)
	g.avoidEdgeRoutes()
	route := g.cachedRoutes[id]
	if len(route) < 2 {
		t.Fatal("setup: no route")
	}
	// Click near the END of the route first, then near the START.
	end := route[len(route)-1]
	start := route[0]
	g.AddEdgeWaypoint(id, render.Point{X: int(end.X), Y: int(end.Y)})
	g.AddEdgeWaypoint(id, render.Point{X: int(start.X), Y: int(start.Y)})
	wps := g.edgeByID(id).Waypoints
	if len(wps) != 2 {
		t.Fatalf("waypoints = %v, want 2", wps)
	}
	t0 := projectArcLength(pointF{X: float64(wps[0].X), Y: float64(wps[0].Y)}, route)
	t1 := projectArcLength(pointF{X: float64(wps[1].X), Y: float64(wps[1].Y)}, route)
	if t0 > t1 {
		t.Errorf("waypoints out of path order: arcs %v then %v", t0, t1)
	}
}

// TestAutoArrange_ClearsWaypoints: a fresh layout owns its routes —
// arrange drops the points and tells subscribers.
func TestAutoArrange_ClearsWaypoints(t *testing.T) {
	g, id := waypointGraph(t)
	g.SetEdgeWaypoints(id, []render.Point{{X: 200, Y: 150}})
	var cleared []string
	g.SubscribeEdgeWaypointsChanged(func(ev EdgeWaypointsEvent) {
		if len(ev.Points) == 0 {
			cleared = append(cleared, ev.EdgeID)
		}
	})
	g.AutoArrange(layered.Options{})
	if e := g.edgeByID(id); len(e.Waypoints) != 0 {
		t.Fatalf("arrange kept %v", e.Waypoints)
	}
	if len(cleared) != 1 || cleared[0] != id {
		t.Fatalf("arrange published clears for %v, want [%s]", cleared, id)
	}
}

// TestWaypoint_AltClickAddsDragMovesDblClickDeletes drives the full
// gesture chain with fabricated mouse events: Alt+click on the route
// adds, a handle press-drag-release moves (publishing once), and a
// double-click on the handle deletes.
func TestWaypoint_AltClickAddsDragMovesDblClickDeletes(t *testing.T) {
	g, id := waypointGraph(t)
	var events []EdgeWaypointsEvent
	g.SubscribeEdgeWaypointsChanged(func(ev EdgeWaypointsEvent) {
		events = append(events, ev)
	})
	route := g.cachedRoutes[id]
	mid := route[len(route)/2]
	sp := g.WorldToScreen(render.Point{X: int(mid.X), Y: int(mid.Y)})

	down := &core.MouseEvent{Button: core.MouseButtonLeft, Modifiers: core.ModAlt, Pos: sp}
	g.handleGraphMouseDown(down)
	if !down.Handled {
		t.Fatal("Alt+click on route was not handled")
	}
	e := g.edgeByID(id)
	if len(e.Waypoints) != 1 {
		t.Fatalf("Alt+click added %v, want 1 point", e.Waypoints)
	}
	if len(events) != 1 {
		t.Fatalf("add published %d events, want 1", len(events))
	}

	// Drag the handle well past the click threshold, then release.
	hsp := g.WorldToScreen(e.Waypoints[0])
	press := &core.MouseEvent{Button: core.MouseButtonLeft, Pos: hsp}
	g.handleGraphMouseDown(press)
	if g.interaction != isDraggingWaypoint {
		t.Fatalf("handle press started %v, want isDraggingWaypoint", g.interaction)
	}
	dragTo := render.Point{X: hsp.X + 60, Y: hsp.Y + 40}
	g.handleMouseMove(&core.MouseMoveEvent{Pos: dragTo})
	g.handleMouseUp(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: dragTo})
	if g.interaction != isIdle {
		t.Fatalf("interaction = %v after release, want idle", g.interaction)
	}
	if len(events) != 2 {
		t.Fatalf("drag published %d events total, want 2 (add + release)", len(events))
	}
	moved := g.edgeByID(id).Waypoints[0]
	want := g.ScreenToWorld(dragTo)
	if moved != want {
		t.Errorf("handle landed at %v, want %v", moved, want)
	}

	// Double-click the handle deletes it.
	hsp2 := g.WorldToScreen(moved)
	g.handleGraphDoubleClick(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: hsp2})
	if len(g.edgeByID(id).Waypoints) != 0 {
		t.Fatalf("double-click left %v", g.edgeByID(id).Waypoints)
	}
	if len(events) != 3 || len(events[2].Points) != 0 {
		t.Fatalf("delete published %v, want an empty-points event", events)
	}
}

// TestWaypoint_SpineChainedRoute: waypoint chaining applies under the
// workflow spine rule too — the chained legs solve through the point
// while the spine endpoints keep their port pinning.
func TestWaypoint_SpineChainedRoute(t *testing.T) {
	g := NewGraph("g")
	for _, n := range []GraphNode{
		{NodeID: "A", X: 0, Y: 0, W: 100, H: 60},
		{NodeID: "B", X: 0, Y: 300, W: 100, H: 60},
		{NodeID: "C", X: 0, Y: 600, W: 100, H: 60},
	} {
		if err := g.AddNode(&GraphNode{
			NodeID: n.NodeID, X: n.X, Y: n.Y, W: n.W, H: n.H,
		}); err != nil {
			t.Fatalf("AddNode %s: %v", n.NodeID, err)
		}
	}
	if err := g.AddEdge(&GraphEdge{FromID: "A", ToID: "B", Style: EdgeOrthogonal}); err != nil {
		t.Fatalf("AddEdge: %v", err)
	}
	g.AutoArrange(layered.Options{Spine: []string{"A", "B", "C"}})
	var id string
	for _, e := range g.Edges() {
		id = e.EdgeID
	}
	wp := render.Point{X: 250, Y: 150}
	g.SetEdgeWaypoints(id, []render.Point{wp})
	routes := g.avoidEdgeRoutes()
	routed, ok := routes[id]
	if !ok || len(routed) < 2 {
		t.Fatalf("spine waypoint edge has no route: %v", routes)
	}
	routeHasPoint(t, routed, wp, 1.0)
}

// TestWaypoint_PlainClickStillRubberBands: without Alt and off every
// handle, the gesture falls through to selection — waypoints never
// swallow ordinary clicks.
func TestWaypoint_PlainClickStillRubberBands(t *testing.T) {
	g, _ := waypointGraph(t)
	far := render.Point{X: 4000, Y: 4000} // empty canvas, no route near
	down := &core.MouseEvent{Button: core.MouseButtonLeft, Pos: far}
	g.handleGraphMouseDown(down)
	if g.interaction != isRubberBand {
		t.Fatalf("plain click started %v, want rubber band", g.interaction)
	}
	g.handleMouseUp(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: far})
}
