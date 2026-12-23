package graphs

import (
	"github.com/ricochet2200/glimmer/theme"
	"math"
	"sort"

	"github.com/ricochet2200/ariadne/avoid"
	"github.com/ricochet2200/glimmer/render"
)

// avoidEdgeRoutes returns the avoid-orthogonal route for every
// edge, keyed by EdgeID, in WORLD coordinates. Results are cached
// on the Graph — only the first call (or one after a mutation
// that flipped routesDirty) actually runs the router.
//
// The cache hangs off Graph.cachedRoutes / Graph.routesDirty, set
// by every mutator that changes the world-space layout (AddNode,
// MoveShape, AddEdge, …) and cleared here once the routes are
// recomputed. Pan and zoom do not touch the dirty flag because
// they only change the viewport transform, not the underlying
// world geometry — so panning and zooming around the graph are
// O(1) per frame instead of triggering a fresh O(n²) avoid Run.
//
// A node move (drag, SetNodePosition) marks only Graph.dirtyNodes
// instead of the whole cache: the next call re-routes just the
// edges the move can have disturbed (incident edges plus any whose
// cached polyline crosses a moved node) and merges them into the
// cache. Every other obstacle and endpoint is untouched by a move,
// so untouched routes stay valid and a drag mousemove pays for a
// handful of edges rather than the whole diagram.
//
// Coordinates are world-space so the cached routes survive the
// viewport-only pan/zoom case. drawEdges applies WorldToScreen
// to each polyline vertex before drawing.
//
// ZBack nodes (containment-chrome frames like tenant boundaries)
// are excluded from the obstacle set so an edge between two
// contained nodes isn't blocked by the surrounding chrome.
func (g *Graph) avoidEdgeRoutes() map[string][]pointF {
	if !g.routesDirty && len(g.dirtyNodes) == 0 && g.cachedRoutes != nil {
		return g.cachedRoutes
	}
	if len(g.edges) == 0 {
		g.cachedRoutes = nil
		g.cachedRouteBounds = nil
		g.routesDirty = false
		clear(g.dirtyNodes)
		return nil
	}
	if g.routesDirty || g.cachedRoutes == nil {
		out, bounds := g.routeAvoidEdges(g.edges)
		g.cachedRoutes = out
		g.cachedRouteBounds = bounds
		g.routesDirty = false
		clear(g.dirtyNodes)
		g.separateSharedRoutes()
		g.uncrossPartners()
		g.spreadWideMarkerPorts()
		g.spreadLabelledBundles()
		return g.cachedRoutes
	}
	g.routeAvoidEdgesIncremental()
	clear(g.dirtyNodes)
	g.separateSharedRoutes()
	g.uncrossPartners()
	g.spreadWideMarkerPorts()
	g.spreadLabelledBundles()
	return g.cachedRoutes
}

// routeAvoidEdges runs the avoid router over every current node shape but
// only the given edges, returning world-space polylines and their bounding
// boxes keyed by EdgeID. Edges the router cannot solve are simply absent —
// callers fall back to edgePath() on a miss, same as the full rebuild.
func (g *Graph) routeAvoidEdges(edges []*GraphEdge) (map[string][]pointF, map[string]render.Rect) {
	// Direct edges (EdgeStraight, and self-loops of any style) are never
	// drawn from a router polyline, so they skip AddConnector. They still get
	// their world line in the result, so hover, culling and edge widgets see
	// a route. Hidden edges are neither routed nor given a route: they must not
	// push the visible edges' endpoints around.
	var straight, routed []*GraphEdge
	for _, e := range edges {
		if e.Hidden {
			continue
		}
		if isDirectEdge(e) {
			straight = append(straight, e)
		} else {
			routed = append(routed, e)
		}
	}
	if len(routed) == 0 {
		// Nothing needs the router: building it would cost a shape per node
		// for no route anyone draws.
		out := make(map[string][]pointF, len(straight))
		bounds := make(map[string]render.Rect, len(straight))
		g.addStraightRoutes(straight, out, bounds)
		return out, bounds
	}
	edges = routed
	router := avoid.NewRouter(avoid.OrthogonalRouting)
	if u := render.UIScale(); u != 1 {
		router.SetPenalties(scaledPenalties(router.Penalties(), u))
	}
	if d := cardinalityNudging(edges); d > 0 {
		pen := router.Penalties()
		pen.IdealNudgingDistance = math.Max(pen.IdealNudgingDistance, d)
		router.SetPenalties(pen)
	}
	shapeBy := map[string]*avoid.Shape{}
	anyOutline := false

	for _, n := range g.nodes {
		if hasOutliner(n) {
			anyOutline = true
		}
		if n.ZBack || n.Phantom {
			continue
		}
		// Skip nodes that haven't been laid out yet (no frame).
		if g.frames[n.NodeID] == nil {
			continue
		}
		nw, nh := nodeSize(n)
		if nw <= 0 || nh <= 0 {
			continue
		}
		rect := avoid.NewRect(
			avoid.Point{X: float64(n.X), Y: float64(n.Y)},
			avoid.Point{X: float64(n.X + nw), Y: float64(n.Y + nh)},
		)
		shapeBy[n.NodeID] = router.AddShape(rect)
	}

	// A group's title is text an edge must not run through, though the chrome
	// around it is open canvas. It is a shape with no id of its own: no edge
	// ends on it, so it only steers routes round it.
	for _, n := range g.nodes {
		if r, ok := g.groupTitleRect(n); ok {
			router.AddShape(avoid.NewRect(
				avoid.Point{X: float64(r.X), Y: float64(r.Y)},
				avoid.Point{X: float64(r.Right()), Y: float64(r.Bottom())},
			))
		}
	}

	conns := make([]edgeRef, 0, len(edges))
	if len(g.spineOrder) > 0 {
		for _, p := range g.spineEndpoints(shapeBy, edges) {
			var wp []render.Point
			src, dst := p.src, p.dst
			if e := g.edgeByID(p.edgeID); e != nil {
				wp = e.Waypoints
				src, dst = g.applyEdgeSides(e, src, dst)
			}
			conns = append(conns, makeEdgeRef(router, p.edgeID, src, dst, wp))
		}
	} else {
		for _, e := range edges {
			a, b := g.nodeIdx[e.FromID], g.nodeIdx[e.ToID]
			if a == nil || b == nil {
				continue
			}
			if (shapeBy[e.FromID] == nil && !g.isGroup(a)) || (shapeBy[e.ToID] == nil && !g.isGroup(b)) {
				continue
			}
			srcRect := g.endpointRect(a)
			dstRect := g.endpointRect(b)
			srcAnchorY := g.resolveAnchorWorldY(a, e.FromAnchor, srcRect)
			dstAnchorY := g.resolveAnchorWorldY(b, e.ToAnchor, dstRect)
			var srcEnd, dstEnd avoid.ConnEnd
			if srcAnchorY != nil || dstAnchorY != nil {
				srcEnd, dstEnd = chooseAnchoredEndpoints(srcRect, srcAnchorY, dstRect, dstAnchorY)
			} else {
				srcEnd, dstEnd = chooseEdgeEndpoints(srcRect, dstRect)
			}
			srcEnd, dstEnd = g.applyEdgeSides(e, srcEnd, dstEnd)
			if e.ExactDst {
				dstEnd.NoNudge = true
			}
			conns = append(conns, makeEdgeRef(router, e.EdgeID, srcEnd, dstEnd, e.Waypoints))
		}
	}

	if _, err := router.Run(); err != nil {
		// Partial success is fine — Run still populates routes for
		// the connectors it could solve. Callers that need a route
		// always fall back to edgePath() on a miss.
		_ = err
	}

	// Waypoint edges with a failed leg fall back to their plain route:
	// a point dragged inside a node (or a node moved onto a point)
	// must not dash the whole edge while the obstruction is
	// transient. The second Run only routes the fresh fallback
	// connectors — everything solved stays untouched.
	var fellBack []edgeRef
	for _, c := range conns {
		if !c.chained || chainedSolved(c.conns) {
			continue
		}
		fellBack = append(fellBack, c)
	}
	if len(fellBack) > 0 {
		for i := range fellBack {
			fellBack[i].conns = []*avoid.Connector{router.AddConnector(fellBack[i].srcEnd, fellBack[i].dstEnd)}
			fellBack[i].chained = false
		}
		if _, err := router.Run(); err != nil {
			_ = err
		}
		byID := make(map[string]int, len(conns))
		for i, c := range conns {
			byID[c.edgeID] = i
		}
		for _, fb := range fellBack {
			conns[byID[fb.edgeID]] = fb
		}
	}

	out := make(map[string][]pointF, len(conns)+len(straight))
	bounds := make(map[string]render.Rect, len(conns)+len(straight))
	g.addStraightRoutes(straight, out, bounds)
	// Only a graph with a shaped node pays for the edge lookup that lets a
	// route end on the shape's outline.
	var edgeBy map[string]*GraphEdge
	if anyOutline {
		edgeBy = make(map[string]*GraphEdge, len(edges))
		for _, e := range edges {
			edgeBy[e.EdgeID] = e
		}
	}
	for _, c := range conns {
		var ps []avoid.Point
		if c.chained {
			ps = stitchLegRoutes(c.conns)
			if len(ps) == 0 {
				continue
			}
		} else {
			route := c.conns[0].Route()
			if route.Empty() {
				continue
			}
			ps = route.Ps
		}
		pts := make([]pointF, len(ps))
		for i, p := range ps {
			pts[i] = pointF{X: p.X, Y: p.Y}
		}
		if edgeBy != nil {
			g.snapRouteToNodeOutlines(edgeBy[c.edgeID], pts)
		}
		out[c.edgeID] = pts
		bounds[c.edgeID] = pointsBounds(pts)
	}
	return out, bounds
}

// addStraightRoutes records each direct edge's world line (appendDirectRoute:
// for a plain straight edge what worldStraightRoute returns) in out and bounds. The lines share one backing
// array, so the cost does not grow with the edge count; each is capped at its
// own two points so no caller can append into its neighbour.
func (g *Graph) addStraightRoutes(straight []*GraphEdge, out map[string][]pointF, bounds map[string]render.Rect) {
	buf := make([]pointF, 0, 2*len(straight))
	for _, e := range straight {
		a, b := g.nodeIdx[e.FromID], g.nodeIdx[e.ToID]
		if a == nil || b == nil {
			continue
		}
		start := len(buf)
		buf = g.appendDirectRoute(buf, e, a, b)
		pts := buf[start:len(buf):len(buf)]
		out[e.EdgeID] = pts
		bounds[e.EdgeID] = pointsBounds(pts)
	}
}

// pointsBounds is the integer world box enclosing pts (non-empty).
func pointsBounds(pts []pointF) render.Rect {
	minX, minY := pts[0].X, pts[0].Y
	maxX, maxY := minX, minY
	for _, p := range pts {
		minX, minY = math.Min(minX, p.X), math.Min(minY, p.Y)
		maxX, maxY = math.Max(maxX, p.X), math.Max(maxY, p.Y)
	}
	return render.Rect{
		X: int(math.Floor(minX)), Y: int(math.Floor(minY)),
		W: int(math.Ceil(maxX-minX)) + 1, H: int(math.Ceil(maxY-minY)) + 1,
	}
}

// edgeRef is one edge's router registration: one connector per leg —
// a single entry for plain edges, src→w1→…→wn→dst legs for waypoint
// edges. srcEnd/dstEnd are the node-side endpoints, retained so a
// waypoint edge whose legs fail can fall back to its plain route with
// a second Run.
type edgeRef struct {
	edgeID         string
	conns          []*avoid.Connector
	srcEnd, dstEnd avoid.ConnEnd
	chained        bool
}

// makeEdgeRef registers one edge's connector(s): chained legs when the
// edge carries waypoints, a single connector otherwise. Shared by the
// spine and generic endpoint rules so waypoint chaining applies under
// both.
func makeEdgeRef(router *avoid.Router, edgeID string, srcEnd, dstEnd avoid.ConnEnd, waypoints []render.Point) edgeRef {
	ref := edgeRef{edgeID: edgeID, srcEnd: srcEnd, dstEnd: dstEnd}
	if legs := waypointLegs(waypoints, srcEnd, dstEnd); legs != nil {
		for _, leg := range legs {
			ref.conns = append(ref.conns, router.AddConnector(leg[0], leg[1]))
		}
		ref.chained = true
	} else {
		ref.conns = append(ref.conns, router.AddConnector(srcEnd, dstEnd))
	}
	return ref
}

// waypointLegs splits a waypoint list into avoid leg endpoint pairs:
// src→w1, w1→w2, …, wn→dst. Joint ends are free-floating exact points
// (NoNudge) so consecutive legs meet precisely at the waypoint; the
// node-side ends keep their picked directions and nudge behaviour.
// Returns nil for an empty list (plain edge) or when every point
// coincides with its neighbours (nothing to chain through).
func waypointLegs(waypoints []render.Point, srcEnd, dstEnd avoid.ConnEnd) [][2]avoid.ConnEnd {
	if len(waypoints) == 0 {
		return nil
	}
	stops := make([]avoid.ConnEnd, 0, len(waypoints)+2)
	stops = append(stops, srcEnd)
	for _, w := range waypoints {
		pt := avoid.Point{X: float64(w.X), Y: float64(w.Y)}
		if pt == stops[len(stops)-1].Pt {
			continue
		}
		end := avoid.NewConnEnd(pt)
		end.NoNudge = true
		stops = append(stops, end)
	}
	stops = append(stops, dstEnd)
	legs := make([][2]avoid.ConnEnd, 0, len(stops)-1)
	for i := 1; i < len(stops); i++ {
		if stops[i].Pt == stops[i-1].Pt {
			continue
		}
		legs = append(legs, [2]avoid.ConnEnd{stops[i-1], stops[i]})
	}
	if len(legs) == 0 {
		return nil
	}
	return legs
}

// chainedSolved reports whether every leg connector produced a route.
func chainedSolved(conns []*avoid.Connector) bool {
	for _, c := range conns {
		if c.Route().Empty() {
			return false
		}
	}
	return true
}

// stitchLegRoutes concatenates solved leg polylines into one route,
// dropping the duplicated joint points where consecutive legs meet.
// Joints are exact (NoNudge both sides) so equality is precise, with a
// defensive sweep for any other consecutive duplicates.
func stitchLegRoutes(conns []*avoid.Connector) []avoid.Point {
	var out []avoid.Point
	for _, c := range conns {
		for _, p := range c.Route().Ps {
			if n := len(out); n > 0 && out[n-1] == p {
				continue
			}
			out = append(out, p)
		}
	}
	return out
}

// mergeRoutedEdges folds freshly routed edges into the cache: solved
// routes (and their bounds) overwrite, while an affected edge the router
// could not solve must not keep its stale polyline — dropping the entry
// sends it down the legacy fallback path, the same treatment a full
// rebuild gives an unsolved edge.
func (g *Graph) mergeRoutedEdges(out map[string][]pointF, bounds map[string]render.Rect, affected []*GraphEdge) {
	if g.cachedRoutes == nil {
		g.cachedRoutes = map[string][]pointF{}
	}
	if g.cachedRouteBounds == nil {
		g.cachedRouteBounds = map[string]render.Rect{}
	}
	routed := make(map[string]bool, len(out))
	for id, pts := range out {
		g.cachedRoutes[id] = pts
		routed[id] = true
	}
	for id, b := range bounds {
		g.cachedRouteBounds[id] = b
	}
	for _, e := range affected {
		if !routed[e.EdgeID] {
			delete(g.cachedRoutes, e.EdgeID)
			delete(g.cachedRouteBounds, e.EdgeID)
		}
	}
}

// routeAvoidEdgesIncremental re-routes only the edges the dirtyNodes set can
// have disturbed and merges the fresh routes into the cache. A node move
// leaves every other obstacle and endpoint untouched, so untouched routes
// stay valid — the drag path uses this instead of a full rebuild so each
// mousemove pays for a handful of edges rather than the whole diagram.
func (g *Graph) routeAvoidEdgesIncremental() {
	affected := g.affectedEdges()
	if len(affected) == 0 {
		return
	}
	out, bounds := g.routeAvoidEdges(affected)
	g.mergeRoutedEdges(out, bounds, affected)
}

// affectedEdges returns the edges a move of the dirtyNodes set can have
// disturbed: edges incident to a moved node, edges whose cached polyline
// crosses a moved node's new rect (a corridor the move may have blocked),
// and edges missing from the cache. Everything else keeps its route.
func (g *Graph) affectedEdges() []*GraphEdge {
	var moved []render.Rect
	for id := range g.dirtyNodes {
		n := g.nodeIdx[id]
		if n == nil {
			continue
		}
		r := g.endpointRect(n)
		// Grown by one world unit so a route merely grazing the moved
		// rect still counts as disturbed.
		moved = append(moved, render.Rect{X: r.X - 1, Y: r.Y - 1, W: r.W + 2, H: r.H + 2})
	}
	var out []*GraphEdge
	for _, e := range g.edges {
		if e.Hidden {
			continue
		}
		if g.dirtyNodes[e.FromID] || g.dirtyNodes[e.ToID] {
			out = append(out, e)
			continue
		}
		b, ok := g.cachedRouteBounds[e.EdgeID]
		if !ok {
			out = append(out, e)
			continue
		}
		for _, r := range moved {
			if !b.Intersect(r).IsEmpty() {
				out = append(out, e)
				break
			}
		}
	}
	return out
}

// spineEndpoints builds the workflow port rule endpoints, active only when
// the graph carries a Spine designation (see Graph.spineOrder, set by arrange
// from layered.Options.Spine — the workflow page names its main path there).
// The rule is the one workflow diagrams read best as:
//
//   - forward edges (destination below the source) leave the source's bottom
//     edge and enter the destination's top edge, so the spine draws as one
//     straight vertical line;
//   - backlinks (anything else: above or level) leave and enter the sides,
//     so return arcs run in the east/west channels instead of crossing the
//     spine corridor;
//   - fan-outs spread equally and centrally along their edge — except the
//     backbone link, which reserves the exact center slot on both ends so
//     the column draws dead straight with no S-jog; branches spread around
//     it (see branchSlot), leaning toward their counterpart's side.
//
// Ports are pinned (NoNudge) so the router keeps the equal spacing instead of
// re-fanning. Anchored edges (ER row pins) bypass the rule and keep the legacy
// anchored path. Single forward edges on the spine track land on both centres,
// which is the straight-line case with no bend beyond the router's channel.
// spineEndpoint is one workflow-ruled edge's pinned endpoints.
type spineEndpoint struct {
	edgeID string
	src    avoid.ConnEnd
	dst    avoid.ConnEnd
}

// spineGeom carries one edge's rects plus its forward/backlink verdict.
type spineGeom struct {
	idx      int
	e        *GraphEdge
	srcRect  render.Rect
	dstRect  render.Rect
	forward  bool
	anchored bool
}

func (g *Graph) spineEndpoints(shapeBy map[string]*avoid.Shape, edges []*GraphEdge) []spineEndpoint {
	type geom = spineGeom
	geoms := make([]geom, 0, len(edges))
	for i, e := range edges {
		a, b := g.nodeIdx[e.FromID], g.nodeIdx[e.ToID]
		if a == nil || b == nil {
			continue
		}
		if shapeBy[e.FromID] == nil || shapeBy[e.ToID] == nil {
			continue
		}
		if e.FromID == e.ToID {
			continue
		}
		aw, ah := nodeSize(a)
		bw, bh := nodeSize(b)
		srcRect := render.Rect{X: a.X, Y: a.Y, W: aw, H: ah}
		dstRect := render.Rect{X: b.X, Y: b.Y, W: bw, H: bh}
		if g.resolveAnchorWorldY(a, e.FromAnchor, srcRect) != nil ||
			g.resolveAnchorWorldY(b, e.ToAnchor, dstRect) != nil {
			geoms = append(geoms, geom{idx: i, e: e, srcRect: srcRect, dstRect: dstRect, anchored: true})
			continue
		}
		forward := dstRect.Y >= srcRect.Bottom()
		geoms = append(geoms, geom{idx: i, e: e, srcRect: srcRect, dstRect: dstRect, forward: forward})
	}

	// Group forward fan-outs per node; backlink side ports per node+side.
	outFwd := map[string][]int{}
	inFwd := map[string][]int{}
	for gi, gm := range geoms {
		if gm.anchored || !gm.forward {
			continue
		}
		outFwd[gm.e.FromID] = append(outFwd[gm.e.FromID], gi)
		inFwd[gm.e.ToID] = append(inFwd[gm.e.ToID], gi)
	}
	for _, list := range outFwd {
		sort.Slice(list, func(a, b int) bool {
			ca := geoms[list[a]].dstRect.X + geoms[list[a]].dstRect.W/2
			cb := geoms[list[b]].dstRect.X + geoms[list[b]].dstRect.W/2
			if ca != cb {
				return ca < cb
			}
			return geoms[list[a]].e.EdgeID < geoms[list[b]].e.EdgeID
		})
	}
	for _, list := range inFwd {
		sort.Slice(list, func(a, b int) bool {
			ca := geoms[list[a]].srcRect.X + geoms[list[a]].srcRect.W/2
			cb := geoms[list[b]].srcRect.X + geoms[list[b]].srcRect.W/2
			if ca != cb {
				return ca < cb
			}
			return geoms[list[a]].e.EdgeID < geoms[list[b]].e.EdgeID
		})
	}
	srcX := map[int]int{}
	dstX := map[int]int{}
	for _, list := range outFwd {
		rect := geoms[list[0]].srcRect
		center := rect.X + rect.W/2
		var spineGI = -1
		var branches []int
		for _, gi := range list {
			if spineGI < 0 && g.isSpineLink(geoms[gi].e.FromID, geoms[gi].e.ToID) {
				spineGI = gi
			} else {
				branches = append(branches, gi)
			}
		}
		if spineGI >= 0 {
			srcX[spineGI] = center
		}
		for k, gi := range branches {
			gm := geoms[gi]
			dcx := gm.dstRect.X + gm.dstRect.W/2
			srcX[gi] = branchSlot(center, rect.W, len(branches), k, dcx >= center)
		}
	}
	for _, list := range inFwd {
		rect := geoms[list[0]].dstRect
		center := rect.X + rect.W/2
		var spineGI = -1
		var branches []int
		for _, gi := range list {
			if spineGI < 0 && g.isSpineLink(geoms[gi].e.FromID, geoms[gi].e.ToID) {
				spineGI = gi
			} else {
				branches = append(branches, gi)
			}
		}
		if spineGI >= 0 {
			dstX[spineGI] = center
		}
		for k, gi := range branches {
			gm := geoms[gi]
			scx := gm.srcRect.X + gm.srcRect.W/2
			dstX[gi] = branchSlot(center, rect.W, len(branches), k, scx >= center)
		}
	}

	// Backlink sides: aligned nodes share the east channel; lateral nodes
	// use the facing side pair. Side-port Y spreads per node+side below.
	type sidePort struct {
		gi    int
		isSrc bool
	}
	sideGroups := map[string][]sidePort{}
	backSide := map[int][2]bool{}
	for gi, gm := range geoms {
		if gm.anchored || gm.forward {
			continue
		}
		scx := gm.srcRect.X + gm.srcRect.W/2
		dcx := gm.dstRect.X + gm.dstRect.W/2
		aligned := render.AbsInt(dcx-scx) < theme.Active().Tokens.Space(alignedSpanMult)
		var srcEast, dstEast bool
		if aligned {
			srcEast, dstEast = true, true
		} else if dcx >= scx {
			srcEast, dstEast = true, false
		} else {
			srcEast, dstEast = false, true
		}
		backSide[gi] = [2]bool{srcEast, dstEast}
		var sKey, dKey string
		if srcEast {
			sKey = gm.e.FromID + ":E"
		} else {
			sKey = gm.e.FromID + ":W"
		}
		if dstEast {
			dKey = gm.e.ToID + ":E"
		} else {
			dKey = gm.e.ToID + ":W"
		}
		sideGroups[sKey] = append(sideGroups[sKey], sidePort{gi: gi, isSrc: true})
		sideGroups[dKey] = append(sideGroups[dKey], sidePort{gi: gi, isSrc: false})
	}
	for key, list := range sideGroups {
		var nodeID string
		if len(key) > 2 {
			nodeID = key[:len(key)-2]
		}
		n := g.nodeIdx[nodeID]
		if n == nil {
			continue
		}
		nw, nh := nodeSize(n)
		rect := render.Rect{X: n.X, Y: n.Y, W: nw, H: nh}
		sort.Slice(list, func(a, b int) bool {
			ya := sideOtherY(geoms[list[a].gi], list[a].isSrc)
			yb := sideOtherY(geoms[list[b].gi], list[b].isSrc)
			if ya != yb {
				return ya < yb
			}
			return geoms[list[a].gi].e.EdgeID < geoms[list[b].gi].e.EdgeID
		})
		for k, sp := range list {
			y := spreadAlong(rect.Y+rect.H/2, rect.H, len(list), k)
			if sp.isSrc {
				geoms[sp.gi].srcRect.Y = y - geoms[sp.gi].srcRect.H/2
			} else {
				geoms[sp.gi].dstRect.Y = y - geoms[sp.gi].dstRect.H/2
			}
		}
		sideGroups[key] = list
	}
	// Re-resolve the spread Y back into per-edge values keyed by gi.
	srcSideY := map[int]int{}
	dstSideY := map[int]int{}
	for _, list := range sideGroups {
		for k := range list {
			sp := list[k]
			gm := geoms[sp.gi]
			if sp.isSrc {
				srcSideY[sp.gi] = gm.srcRect.Y + gm.srcRect.H/2
			} else {
				dstSideY[sp.gi] = gm.dstRect.Y + gm.dstRect.H/2
			}
		}
	}

	out := make([]spineEndpoint, 0, len(geoms))
	for gi, gm := range geoms {
		if gm.anchored {
			srcAnchorY := g.resolveAnchorWorldY(g.nodeIdx[gm.e.FromID], gm.e.FromAnchor, gm.srcRect)
			dstAnchorY := g.resolveAnchorWorldY(g.nodeIdx[gm.e.ToID], gm.e.ToAnchor, gm.dstRect)
			srcEnd, dstEnd := chooseAnchoredEndpoints(gm.srcRect, srcAnchorY, gm.dstRect, dstAnchorY)
			out = append(out, spineEndpoint{edgeID: gm.e.EdgeID, src: srcEnd, dst: dstEnd})
			continue
		}
		if gm.forward {
			sx, ok := srcX[gi]
			if !ok {
				sx = gm.srcRect.X + gm.srcRect.W/2
			}
			dx, ok := dstX[gi]
			if !ok {
				dx = gm.dstRect.X + gm.dstRect.W/2
			}
			srcEnd := avoid.NewConnEndDir(avoid.Point{X: float64(sx), Y: float64(gm.srcRect.Bottom())}, avoid.ConnDirDown)
			dstEnd := avoid.NewConnEndDir(avoid.Point{X: float64(dx), Y: float64(gm.dstRect.Y)}, avoid.ConnDirUp)
			srcEnd.NoNudge = true
			dstEnd.NoNudge = true
			out = append(out, spineEndpoint{edgeID: gm.e.EdgeID, src: srcEnd, dst: dstEnd})
			continue
		}
		sides := backSide[gi]
		sy, ok := srcSideY[gi]
		if !ok {
			sy = gm.srcRect.Y + gm.srcRect.H/2
		}
		dy, ok := dstSideY[gi]
		if !ok {
			dy = gm.dstRect.Y + gm.dstRect.H/2
		}
		var srcEnd, dstEnd avoid.ConnEnd
		if sides[0] {
			srcEnd = avoid.NewConnEndDir(avoid.Point{X: float64(gm.srcRect.Right()), Y: float64(sy)}, avoid.ConnDirRight)
		} else {
			srcEnd = avoid.NewConnEndDir(avoid.Point{X: float64(gm.srcRect.X), Y: float64(sy)}, avoid.ConnDirLeft)
		}
		if sides[1] {
			dstEnd = avoid.NewConnEndDir(avoid.Point{X: float64(gm.dstRect.Right()), Y: float64(dy)}, avoid.ConnDirRight)
		} else {
			dstEnd = avoid.NewConnEndDir(avoid.Point{X: float64(gm.dstRect.X), Y: float64(dy)}, avoid.ConnDirLeft)
		}
		srcEnd.NoNudge = true
		dstEnd.NoNudge = true
		out = append(out, spineEndpoint{edgeID: gm.e.EdgeID, src: srcEnd, dst: dstEnd})
	}
	return out
}

// scaledPenalties is p, which the router tunes for UI scale 1, at scale u: the
// distances grow with u and so do the costs of a bend and a crossing, which are
// priced in lengths. The price of running near a shape is per length and per
// distance short, so it falls by u to keep the routes the same shape.
func scaledPenalties(p avoid.Penalties, u float64) avoid.Penalties {
	p.Bend *= u
	p.CrossingPenalty *= u
	p.ShapeBufferDistance *= u
	p.SegmentProximityPenalty /= u
	p.IdealChannelHalfWidth *= u
	p.IdealNudgingDistance *= u
	return p
}

// spreadAlong returns the k-th of n ports centered on center over an edge of
// length span: single ports sit on the centre, splits spread equally around it
// with a 28px pitch clamped to an 8px inset so ports never touch a corner, both
// at UI scale 1.
func spreadAlong(center, span, n, k int) int {
	if n <= 1 {
		return center
	}
	pitch := uiInt(28)
	inset := uiInt(8) // conformance:ignore custom-spacing -- world-unit port-routing inset, not theme spacing
	want := pitch * (n - 1)
	maxSpread := span - 2*inset
	if maxSpread < 0 {
		maxSpread = 0
	}
	step := pitch
	if want > maxSpread {
		if n-1 > 0 {
			step = maxSpread / (n - 1)
		} else {
			step = 0
		}
		want = step * (n - 1)
	}
	x := center - want/2 + k*step
	lo := center - span/2 + inset
	hi := center + span/2 - inset
	if x < lo {
		x = lo
	}
	if x > hi {
		x = hi
	}
	return x
}

// isSpineLink reports whether from→to is one consecutive backbone step
// (spineOrder[to] exactly one past spineOrder[from]). Backbone links earn
// the exact center port on both ends so the column draws dead straight;
// branches spread around them (see branchSlot).
func (g *Graph) isSpineLink(fromID, toID string) bool {
	if len(g.spineOrder) == 0 {
		return false
	}
	of, ok1 := g.spineOrder[fromID]
	ot, ok2 := g.spineOrder[toID]
	return ok1 && ok2 && ot == of+1
}

// branchSlot returns the k-th of M counterpart-sorted branch ports along
// an edge centered at center with total length span. The exact center is
// reserved for the backbone link: base slots come from spreadAlong, and
// any slot hugging the center closer than centerSep is pushed out to
// ±centerSep — outward when already off-center (preserving order), toward
// the counterpart's side on an exact-center collision (the short-jog
// side). centerSep clears arrowhead width with margin (see the clearance
// test), and the result stays inside the edge insets.
func branchSlot(center, span, m, k int, sideRight bool) int {
	inset := uiInt(8) // conformance:ignore custom-spacing -- world-unit port-routing inset, not theme spacing
	centerSep := uiInt(14)
	x := spreadAlong(center, span, m, k)
	switch d := x - center; {
	case d >= 0 && d < centerSep:
		if d == 0 && !sideRight {
			x = center - centerSep
		} else {
			x = center + centerSep
		}
	case d < 0 && d > -centerSep:
		x = center - centerSep
	}
	lo := center - span/2 + inset
	hi := center + span/2 - inset
	if x < lo {
		x = lo
	}
	if x > hi {
		x = hi
	}
	return x
}

// sideOtherY orders side ports by the far endpoint's centre so stacked
// backlinks keep their vertical order instead of crossing.
func sideOtherY(gm spineGeom, isSrc bool) int {
	if isSrc {
		return gm.dstRect.Y + gm.dstRect.H/2
	}
	return gm.srcRect.Y + gm.srcRect.H/2
}

// chooseEdgeEndpoints returns a pair of ConnEnds (src and dst)
// using a "best of four facing pairs" heuristic. For each of the
// four cardinal directions that has the destination on the
// matching side of the source (right, left, below, above), we
// compute the Manhattan distance between the candidate side
// midpoints and pick the smallest. Falls back to dominant-axis
// for cards that overlap in both axes (where no facing pair is
// strictly valid).
//
// Why this is better than the previous "dominant axis per
// endpoint" rule: when the source and destination have a clear
// separation in one axis but overlap in the other, the dominant-
// axis rule from each end could disagree (e.g., picking sideRight
// from src but sideTop from dst). The facing-pair approach
// always picks a matched pair, so the resulting endpoints sit on
// SIDES THAT FACE EACH OTHER. That removes the "right-handed src
// + top-handed dst" surprise that produced wrapping routes.
//
// Inputs are in WORLD coordinates — the caller pre-converts from
// frame.Bounds() (screen-space) before invoking this routine, so
// the resulting routes stay viewport-independent and cacheable.
func chooseEdgeEndpoints(srcRect, dstRect render.Rect) (avoid.ConnEnd, avoid.ConnEnd) {
	scx := srcRect.X + srcRect.W/2
	scy := srcRect.Y + srcRect.H/2
	dcx := dstRect.X + dstRect.W/2
	dcy := dstRect.Y + dstRect.H/2

	type option struct {
		valid bool
		cost  int
		srcEd avoid.ConnEnd
		dstEd avoid.ConnEnd
	}
	opts := [4]option{
		// dst is to the right of src
		{
			valid: dstRect.X >= srcRect.Right(),
			cost:  (dstRect.X - srcRect.Right()) + render.AbsInt(scy-dcy),
			srcEd: avoid.NewConnEndDir(avoid.Point{X: float64(srcRect.Right()), Y: float64(scy)}, avoid.ConnDirRight),
			dstEd: avoid.NewConnEndDir(avoid.Point{X: float64(dstRect.X), Y: float64(dcy)}, avoid.ConnDirLeft),
		},
		// dst is to the left of src
		{
			valid: dstRect.Right() <= srcRect.X,
			cost:  (srcRect.X - dstRect.Right()) + render.AbsInt(scy-dcy),
			srcEd: avoid.NewConnEndDir(avoid.Point{X: float64(srcRect.X), Y: float64(scy)}, avoid.ConnDirLeft),
			dstEd: avoid.NewConnEndDir(avoid.Point{X: float64(dstRect.Right()), Y: float64(dcy)}, avoid.ConnDirRight),
		},
		// dst is below src
		{
			valid: dstRect.Y >= srcRect.Bottom(),
			cost:  (dstRect.Y - srcRect.Bottom()) + render.AbsInt(scx-dcx),
			srcEd: avoid.NewConnEndDir(avoid.Point{X: float64(scx), Y: float64(srcRect.Bottom())}, avoid.ConnDirDown),
			dstEd: avoid.NewConnEndDir(avoid.Point{X: float64(dcx), Y: float64(dstRect.Y)}, avoid.ConnDirUp),
		},
		// dst is above src
		{
			valid: dstRect.Bottom() <= srcRect.Y,
			cost:  (srcRect.Y - dstRect.Bottom()) + render.AbsInt(scx-dcx),
			srcEd: avoid.NewConnEndDir(avoid.Point{X: float64(scx), Y: float64(srcRect.Y)}, avoid.ConnDirUp),
			dstEd: avoid.NewConnEndDir(avoid.Point{X: float64(dcx), Y: float64(dstRect.Bottom())}, avoid.ConnDirDown),
		},
	}

	best := -1
	bestCost := 1<<31 - 1
	for i := range opts {
		if !opts[i].valid {
			continue
		}
		if opts[i].cost < bestCost {
			best = i
			bestCost = opts[i].cost
		}
	}
	if best != -1 {
		return opts[best].srcEd, opts[best].dstEd
	}
	// Overlap fallback: dominant axis from each end. Same behavior
	// as the previous endpoint picker; matches what the caller did
	// when no facing pair was clearly applicable.
	return chooseEdgeEndpointDominant(srcRect, dstRect),
		chooseEdgeEndpointDominant(dstRect, srcRect)
}

// chooseEdgeEndpointDominant is the legacy dominant-axis picker
// preserved for the overlap fallback. Picks the side facing the
// other shape's centre by the larger absolute axis component;
// when both axes are tied, sides default to right/bottom.
func chooseEdgeEndpointDominant(srcRect, dstRect render.Rect) avoid.ConnEnd {
	scx := srcRect.X + srcRect.W/2
	scy := srcRect.Y + srcRect.H/2
	dcx := dstRect.X + dstRect.W/2
	dcy := dstRect.Y + dstRect.H/2
	dx := dcx - scx
	dy := dcy - scy

	if render.AbsInt(dx) >= render.AbsInt(dy) {
		if dx >= 0 {
			return avoid.NewConnEndDir(
				avoid.Point{X: float64(srcRect.Right()), Y: float64(scy)},
				avoid.ConnDirRight,
			)
		}
		return avoid.NewConnEndDir(
			avoid.Point{X: float64(srcRect.X), Y: float64(scy)},
			avoid.ConnDirLeft,
		)
	}
	if dy >= 0 {
		return avoid.NewConnEndDir(
			avoid.Point{X: float64(scx), Y: float64(srcRect.Bottom())},
			avoid.ConnDirDown,
		)
	}
	return avoid.NewConnEndDir(
		avoid.Point{X: float64(scx), Y: float64(srcRect.Y)},
		avoid.ConnDirUp,
	)
}

// invalidateRoutes flags the cached avoid routes as stale so the
// next avoidEdgeRoutes call rebuilds them. Called by every mutator
// that changes the world-space layout (node positions, sizes, the
// edge set, the ZBack flag, etc.). Pan and zoom do NOT call this —
// they change only the viewport transform, not the world.
func (g *Graph) invalidateRoutes() {
	g.routesDirty = true
}

// invalidateRoutesFor marks the routes touching the given nodes for
// recompute without invalidating the whole cache. A position-only move
// leaves every other obstacle and endpoint untouched, so the next
// avoidEdgeRoutes call re-routes just the disturbed edges (see
// affectedEdges). Unknown IDs are ignored. A no-op while a full rebuild
// is already pending.
func (g *Graph) invalidateRoutesFor(nodeIDs []string) {
	if g.routesDirty {
		return
	}
	for _, id := range nodeIDs {
		if _, ok := g.nodeIdx[id]; !ok {
			continue
		}
		if g.dirtyNodes == nil {
			g.dirtyNodes = map[string]bool{}
		}
		g.dirtyNodes[id] = true
		// A moved member reshapes every enclosing group's chrome, and an
		// edge may end on that chrome.
		for p := g.nodeIdx[id].ParentID; p != ""; p = g.nodeIdx[p].ParentID {
			g.dirtyNodes[p] = true
		}
	}
}

// InvalidateNodeSize clears the cached native size on nodeID's
// frame so the next Layout pass re-runs nodeSize (and the
// expensive Widget.Measure descent it performs for nodes without
// an explicit W/H). Call this when a node's widget's natural
// size has changed — for example, a Card whose field list
// grew or shrank. A no-op for unknown IDs. Also marks routes
// dirty so endpoint geometry tracks the new bounds.
func (g *Graph) InvalidateNodeSize(nodeID string) {
	f := g.frames[nodeID]
	if f == nil {
		return
	}
	f.scaled.invalidateNativeSize()
	g.routesDirty = true
	g.Repaint()
}

// resolveAnchorWorldY returns the world Y for an anchor on n's
// widget, or nil when no resolution is possible (anchor empty,
// widget doesn't implement RowAnchorer, anchor unknown, or layout
// not yet run). nodeRect bounds the result to the node's vertical
// span so a stale or out-of-band anchor can't push the endpoint
// outside the node.
//
// The widget's AnchorY returns Y in WIDGET-LOCAL coordinates
// (relative to the widget's top-left, in native pixels). The
// graph layer lays node widgets out at private node-local (0,0,
// nw*rs, nh*rs) — see Graph.layoutFrame — so the local Y is in
// "scaled" units when RenderScale > 1. Divide by RenderScale to
// undo that and land back in world units, then offset by n.Y.
func (g *Graph) resolveAnchorWorldY(n *GraphNode, anchorID string, nodeRect render.Rect) *int {
	if anchorID == "" || n == nil || n.Widget == nil {
		return nil
	}
	a, ok := n.Widget.(RowAnchorer)
	if !ok {
		return nil
	}
	localY, ok := a.AnchorY(anchorID)
	if !ok {
		return nil
	}
	rs := n.RenderScale
	if rs < 1 {
		rs = 1
	}
	worldY := n.Y + localY/rs
	if worldY < nodeRect.Y {
		worldY = nodeRect.Y
	} else if worldY > nodeRect.Y+nodeRect.H {
		worldY = nodeRect.Y + nodeRect.H
	}
	return &worldY
}

// chooseAnchoredEndpoints picks endpoint ConnEnds when at least
// one side has a row-anchored Y. Both endpoints leave/enter via
// the LEFT or RIGHT side (top/bottom would not make sense for a
// row anchor — the anchor sits on the horizontal axis of the
// row). The side is chosen by relative X position of the rect
// centres so the edge naturally faces the other node.
//
// Either srcAnchorY or dstAnchorY may be nil. A nil side falls
// back to the midpoint Y of its rect — useful for the
// asymmetric case where only the FK column on one side is
// known.
func chooseAnchoredEndpoints(srcRect render.Rect, srcAnchorY *int, dstRect render.Rect, dstAnchorY *int) (avoid.ConnEnd, avoid.ConnEnd) {
	sy := srcRect.Y + srcRect.H/2
	if srcAnchorY != nil {
		sy = *srcAnchorY
	}
	dy := dstRect.Y + dstRect.H/2
	if dstAnchorY != nil {
		dy = *dstAnchorY
	}
	srcExitsRight := (dstRect.X + dstRect.W/2) >= (srcRect.X + srcRect.W/2)
	if srcExitsRight {
		return avoid.NewConnEndDir(
				avoid.Point{X: float64(srcRect.Right()), Y: float64(sy)},
				avoid.ConnDirRight),
			avoid.NewConnEndDir(
				avoid.Point{X: float64(dstRect.X), Y: float64(dy)},
				avoid.ConnDirLeft)
	}
	return avoid.NewConnEndDir(
			avoid.Point{X: float64(srcRect.X), Y: float64(sy)},
			avoid.ConnDirLeft),
		avoid.NewConnEndDir(
			avoid.Point{X: float64(dstRect.Right()), Y: float64(dy)},
			avoid.ConnDirRight)
}

// alignedSpanMult is the centre-to-centre distance, in Space multiples,
// under which a backward link's endpoints count as vertically aligned.
const alignedSpanMult = 10

// applyEdgeSides overrides the endpoints of e that name a side (FromSide,
// ToSide) with that side's midpoint, or the anchor's row on the left and
// right sides, facing outward; ends with no named side keep the ones the
// caller chose. A no-op for the common edge with neither set.
func (g *Graph) applyEdgeSides(e *GraphEdge, srcEnd, dstEnd avoid.ConnEnd) (avoid.ConnEnd, avoid.ConnEnd) {
	if e.FromSide == EdgeSideAuto && e.ToSide == EdgeSideAuto {
		return srcEnd, dstEnd
	}
	a, b := g.nodeIdx[e.FromID], g.nodeIdx[e.ToID]
	if a == nil || b == nil {
		return srcEnd, dstEnd
	}
	srcRect := g.endpointRect(a)
	dstRect := g.endpointRect(b)
	if s, ok := e.FromSide.rectSide(); ok {
		srcEnd = sideConnEnd(srcRect, s, g.resolveAnchorWorldY(a, e.FromAnchor, srcRect))
	}
	if s, ok := e.ToSide.rectSide(); ok {
		dstEnd = sideConnEnd(dstRect, s, g.resolveAnchorWorldY(b, e.ToAnchor, dstRect))
	}
	return srcEnd, dstEnd
}

// sideConnEnd is the router endpoint on side s of rect, leaving or entering
// outward. On the left and right sides a resolved anchorY replaces the
// midpoint's Y.
func sideConnEnd(rect render.Rect, s rectSide, anchorY *int) avoid.ConnEnd {
	p := sideMidpoint(rect, s)
	if anchorY != nil && (s == sideLeft || s == sideRight) {
		p.Y = float64(*anchorY)
	}
	dir := avoid.ConnDirRight
	switch s {
	case sideLeft:
		dir = avoid.ConnDirLeft
	case sideTop:
		dir = avoid.ConnDirUp
	case sideBottom:
		dir = avoid.ConnDirDown
	}
	return avoid.NewConnEndDir(avoid.Point{X: p.X, Y: p.Y}, dir)
}

// snapRouteToNodeOutlines moves a routed edge's two ends onto the outlines of
// shaped end nodes (see Outliner). A no-op when e is nil or neither end is
// shaped.
func (g *Graph) snapRouteToNodeOutlines(e *GraphEdge, pts []pointF) {
	if e == nil {
		return
	}
	a, b := g.nodeIdx[e.FromID], g.nodeIdx[e.ToID]
	if !hasOutliner(a) && !hasOutliner(b) {
		return
	}
	var from, to [][2]float64
	if a != nil {
		aw, ah := nodeSize(a)
		from = nodeOutline(a, render.Rect{X: a.X, Y: a.Y, W: aw, H: ah})
	}
	if b != nil {
		bw, bh := nodeSize(b)
		to = nodeOutline(b, render.Rect{X: b.X, Y: b.Y, W: bw, H: bh})
	}
	snapRouteToOutlines(pts, from, to)
}
