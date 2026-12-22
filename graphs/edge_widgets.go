package graphs

import (
	"math"
	"sort"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// EdgeWidget anchors a live widget — typically a ButtonGroup of outcome
// and gate affordances — to a parametric point of an edge route. The
// widget tracks re-routes for free: its rect recomputes from the live
// cached route every frame.
//
// Edge frames live in world space, exactly like node frames: the hosted
// widget lays out at its native size (world px, measured once and cached)
// and the frame composites it scaled by the graph's Zoom, so the adornment
// holds a fixed size relative to the nodes it sits beside — bigger when
// zoomed in, smaller when zoomed out, like the cards. Hit-testing bridges
// through dispatch.CursorTransformer (and ScreenSpaceTransformer for
// popups), so clicks, hovers, drags and drops reach the hosted controls at
// any zoom. A hosted widget's CacheImage() keeps working: the frame still
// draws the subtree through its own surface, which populates the widget's
// own cache (the host uses it for the drag ghost).
//
// **invariant:** T is clamped to [0,1] on layout; the frame lays the
// widget out at native size and composites it at Zoom.
type EdgeWidget struct {
	// ID stably identifies this adornment for removal. Unique per graph.
	ID string
	// EdgeID names the edge whose route carries the widget.
	EdgeID string
	// T is the route parameter in [0,1] (0 = source end). Clamped.
	T float64
	// Widget is the hosted control. The graph measures it once at attach,
	// caches the native size, and lays it out centered on the route point
	// (world px), compositing the result at Zoom.
	Widget core.Widget
	// Clearance is the world-px gap the frame keeps from both endpoint
	// nodes and from earlier-placed widgets on the same (from, to) edge
	// pair. With Clearance > 0 the graph seats the frame deterministically
	// from the live route: walking from T toward the target to the first
	// point clearing the inflated source rect, then back toward the source
	// if the target rect is overlapped — the route midpoint when a short
	// edge cannot satisfy both ends. Zero keeps the legacy placement
	// centred on the route point at T.
	Clearance int
}

// graphEdgeFrame hosts one EdgeWidget: positioned from the live route in
// world space, composited at Zoom on top of nodes and edges.
//
// **invariant:** scaled.nativeW/H is the hosted widget's layout size at
// zoom=1, measured at attach and re-measured only after invalidation;
// scaled.cache holds its raster, composited at Zoom; the frame's Bounds
// is the screen-space rect of the native rect centred on the resolved
// route point.
type graphEdgeFrame struct {
	*core.BaseWidget
	scaled scaledFrame
	edgeID string
	// fromID/toID pin the edge's endpoints at attach (edges never rewire,
	// so the resolver can read node rects without an edge lookup per draw).
	fromID, toID string
	t            float64
	// clearance mirrors EdgeWidget.Clearance: the world-px gap the frame
	// keeps from both endpoint rects and earlier same-pair frames.
	clearance int
}

// pointAtT returns the world-space point at route parameter t (0..1,
// clamped) by arc length, or false when the polyline is degenerate.
func pointAtT(pts []pointF, t float64) (float64, float64, bool) {
	if len(pts) == 0 {
		return 0, 0, false
	}
	if t <= 0 {
		return pts[0].X, pts[0].Y, true
	}
	if t >= 1 || len(pts) == 1 {
		last := pts[len(pts)-1]
		return last.X, last.Y, true
	}
	total := 0.0
	segLen := make([]float64, len(pts)-1)
	for i := 0; i+1 < len(pts); i++ {
		dx, dy := pts[i+1].X-pts[i].X, pts[i+1].Y-pts[i].Y
		segLen[i] = math.Sqrt(dx*dx + dy*dy)
		total += segLen[i]
	}
	if total <= 0 {
		return pts[0].X, pts[0].Y, true
	}
	target := t * total
	for i := 0; i+1 < len(pts); i++ {
		if target <= segLen[i] || i == len(pts)-2 {
			f := 0.0
			if segLen[i] > 0 {
				f = target / segLen[i]
			}
			return pts[i].X + f*(pts[i+1].X-pts[i].X), pts[i].Y + f*(pts[i+1].Y-pts[i].Y), true
		}
		target -= segLen[i]
	}
	last := pts[len(pts)-1]
	return last.X, last.Y, true
}

// InvalidateEdgeWidgetSize clears the cached native size on the named edge
// widget's frame so the next layout pass re-measures the hosted widget (and
// re-runs its native layout and route seating). Call this when a hosted
// widget's natural size has changed — for example, a ButtonGroup whose
// orientation flipped from horizontal to vertical. A no-op for unknown IDs.
//
// The steady-state draw path never re-measures on its own: without this
// call a grown widget keeps its stale native size (and stale seating)
// indefinitely. This is the edge-widget sibling of InvalidateNodeSize.
func (g *Graph) InvalidateEdgeWidgetSize(id string) {
	f := g.edgeFrames[id]
	if f == nil {
		return
	}
	f.scaled.invalidateNativeSize()
	g.Repaint()
}

// layoutEdgeWidgets repositions every edge frame from the live cached
// routes (building them if dirty — the same call drawEdges makes, so no
// extra routing work). Frames resolve in sorted ID order so same-pair
// separation is deterministic: every frame sees the world rects of the
// frames before it. Unroutable edges hide their frames (zero bounds drop
// out of hit-testing). Called at the top of Draw, before edges paint.
//
// While nodes are being dragged the router is skipped outright (a full
// re-route per mousemove froze dense diagrams — see drawEdges), and so
// is this: frames hold their last positions until the drop, when the
// pending dirty set routes for real.
func (g *Graph) layoutEdgeWidgets() {
	if g.interaction == isDraggingNodes {
		return
	}
	if len(g.edgeFrames) == 0 {
		return
	}
	routes := g.avoidEdgeRoutes()
	// World-space node rects for the clearance resolver (X/Y plus the
	// effective node size, matching the router's obstacle geometry).
	nodeRect := make(map[string]render.Rect, len(g.nodes))
	for _, n := range g.nodes {
		w, h := nodeSize(n)
		nodeRect[n.NodeID] = render.Rect{X: n.X, Y: n.Y, W: w, H: h}
	}
	// placed accumulates each frame's resolved world rect keyed by directed
	// (from, to) pair, so later frames on the same pair clear earlier ones.
	placed := make(map[string][]render.Rect)
	for _, id := range g.edgeWidgetOrder() {
		if f := g.edgeFrames[id]; f != nil {
			f.layoutFrom(routes, nodeRect, placed)
		}
	}
}

// layoutFrom resolves one frame against the route set. With Clearance == 0
// the frame centres on the route point at T; otherwise the deterministic
// clearance resolver seats it from the live route, the endpoint rects and
// the earlier same-pair frames (see resolveEdgeCentre). Either way the
// frame's screen bounds are the native-size rect centred on the resolved
// world point, scaled by Zoom.
func (f *graphEdgeFrame) layoutFrom(routes map[string][]pointF, nodeRect map[string]render.Rect, placed map[string][]render.Rect) {
	pts, ok := routes[f.edgeID]
	if !ok || len(pts) == 0 {
		f.SetBounds(render.Rect{})
		return
	}
	nw, nh, ok := f.ensureNative()
	if !ok {
		f.SetBounds(render.Rect{})
		return
	}
	if f.clearance <= 0 {
		t := f.t
		if t < 0 {
			t = 0
		}
		if t > 1 {
			t = 1
		}
		wx, wy, ok := pointAtT(pts, t)
		if !ok {
			f.SetBounds(render.Rect{})
			return
		}
		f.seatNative(wx, wy, nw, nh)
		return
	}
	src, srcOK := nodeRect[f.fromID]
	dst, dstOK := nodeRect[f.toID]
	key := f.fromID + "\x00" + f.toID
	cx, cy := resolveEdgeCentre(pts, f.t, nw, nh, f.clearance, src, dst, srcOK, dstOK, placed[key])
	placed[key] = append(placed[key], worldCentred(cx, cy, nw, nh))
	f.seatNative(cx, cy, nw, nh)
}

// resolveEdgeCentre is the deterministic clearance resolver: a pure
// function of the live route, the endpoint rects and the frame's native
// size, so the same inputs seat the frame identically every frame —
// nothing is nudged, nothing is remembered between frames.
//
// Starting at the requested T and walking toward the target, it takes the
// first route point whose native-size world rect clears the source node's
// rect inflated by clearance; if that rect overlaps the target node's
// rect inflated the same way, it walks back toward the source for a point
// clearing both. When no point clears both (a short edge), it returns the
// route midpoint. Finally it steps forward past every earlier frame on the
// same (from, to) pair, clearing each by clearance, so parallel moves never
// stack their badges.
func resolveEdgeCentre(pts []pointF, t float64, nw, nh, clearance int, src, dst render.Rect, srcOK, dstOK bool, earlier []render.Rect) (float64, float64) {
	if t < 0 {
		t = 0
	}
	if t > 1 {
		t = 1
	}
	samples := sampleRoute(pts)
	if len(samples) == 0 {
		return routeMidpoint(pts)
	}
	start := int(math.Round(t * float64(len(samples)-1)))
	if start < 0 {
		start = 0
	}
	if start >= len(samples) {
		start = len(samples) - 1
	}
	srcInfl := inflateRect(src, clearance)
	dstInfl := inflateRect(dst, clearance)
	at := func(i int) render.Rect { return worldCentred(samples[i].X, samples[i].Y, nw, nh) }
	clears := func(r render.Rect, upto []render.Rect) bool {
		if srcOK && r.Overlaps(srcInfl) {
			return false
		}
		if dstOK && r.Overlaps(dstInfl) {
			return false
		}
		for _, e := range upto {
			if r.Overlaps(inflateRect(e, clearance)) {
				return false
			}
		}
		return true
	}
	// First point from T toward the target clearing the source.
	cand := -1
	for i := start; i < len(samples); i++ {
		r := at(i)
		if !srcOK || !r.Overlaps(srcInfl) {
			cand = i
			break
		}
	}
	if cand < 0 {
		return routeMidpoint(pts)
	}
	base := cand
	if dstOK && at(cand).Overlaps(dstInfl) {
		// Overlaps the target: walk back toward the source for a point
		// clearing both ends.
		base = -1
		for i := cand; i >= 0; i-- {
			if clears(at(i), nil) {
				base = i
				break
			}
		}
		if base < 0 {
			return routeMidpoint(pts)
		}
	}
	// Step forward past earlier same-pair frames so parallel badges queue
	// toward the target instead of stacking.
	for i := base; i < len(samples); i++ {
		if clears(at(i), earlier) {
			return samples[i].X, samples[i].Y
		}
	}
	return routeMidpoint(pts)
}

// sampleRoute returns world-space points along pts from the source end to
// the target end in ~1px arc-length steps (at least 16 samples, at most
// 1025), so the resolver walks the route at badge-relevant resolution.
func sampleRoute(pts []pointF) []pointF {
	total := 0.0
	for i := 0; i+1 < len(pts); i++ {
		dx, dy := pts[i+1].X-pts[i].X, pts[i+1].Y-pts[i].Y
		total += math.Sqrt(dx*dx + dy*dy)
	}
	if total <= 0 {
		return append([]pointF(nil), pts...)
	}
	n := int(math.Ceil(total))
	if n < 16 {
		n = 16
	}
	if n > 1024 {
		n = 1024
	}
	out := make([]pointF, 0, n+1)
	for i := 0; i <= n; i++ {
		x, y, ok := pointAtT(pts, float64(i)/float64(n))
		if !ok {
			break
		}
		out = append(out, pointF{X: x, Y: y})
	}
	return out
}

// routeMidpoint returns the route point at T=0.5, degrading to the first
// point for a degenerate route.
func routeMidpoint(pts []pointF) (float64, float64) {
	if x, y, ok := pointAtT(pts, 0.5); ok {
		return x, y
	}
	if len(pts) > 0 {
		return pts[0].X, pts[0].Y
	}
	return 0, 0
}

// worldCentred returns the native-size world rect centred on (wx, wy).
func worldCentred(wx, wy float64, nw, nh int) render.Rect {
	cx := int(math.Round(wx))
	cy := int(math.Round(wy))
	return render.Rect{X: cx - nw/2, Y: cy - nh/2, W: nw, H: nh}
}

// inflateRect grows r by d world px on every side. A non-positive d (or an
// empty r) returns r unchanged.
func inflateRect(r render.Rect, d int) render.Rect {
	if d <= 0 || r.IsEmpty() {
		return r
	}
	return render.Rect{X: r.X - d, Y: r.Y - d, W: r.W + 2*d, H: r.H + 2*d}
}

// ensureNative returns the cached native size, measuring the hosted widget
// when no size is cached yet. The steady-state draw path never re-measures;
// see InvalidateEdgeWidgetSize. Reports false when there is no hosted widget
// or it measures zero in either dimension.
func (f *graphEdgeFrame) ensureNative() (int, int, bool) {
	if f.scaled.inner == nil {
		return 0, 0, false
	}
	nw, nh := f.scaled.nativeW, f.scaled.nativeH
	if nw <= 0 || nh <= 0 {
		sz := f.scaled.inner.Measure(render.Constraints{})
		nw, nh = sz.W, sz.H
	}
	if nw <= 0 || nh <= 0 {
		return 0, 0, false
	}
	return nw, nh, true
}

// seatNative seats the frame with its native-size rect centred on the world
// point (wx, wy), compositing at Zoom. The hosted widget is laid out at
// native size only when that size is new — re-running Layout every draw
// would thrash a deep subtree for no behavioural change (pan and zoom never
// alter the native rect).
func (f *graphEdgeFrame) seatNative(wx, wy float64, nw, nh int) {
	if f.scaled.noteSize(nw, nh, 1) {
		f.scaled.layoutInner()
	}
	zoom := f.scaled.parent.Zoom
	sp := f.scaled.parent.WorldToScreen(render.Point{X: int(math.Round(wx)), Y: int(math.Round(wy))})
	w := int(math.Round(float64(nw) * zoom))
	h := int(math.Round(float64(nh) * zoom))
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	f.SetBounds(render.Rect{X: sp.X - w/2, Y: sp.Y - h/2, W: w, H: h})
}

// TransformCursor maps a screen-space cursor point into the frame-local
// space the hosted widget was laid out in, so clicks on a scaled badge
// land on the matching inner bounds at any zoom.
func (f *graphEdgeFrame) TransformCursor(p render.ScreenPoint) render.Point {
	return f.scaled.transformCursor(f.Bounds(), p)
}

// LocalToScreen is the inverse of TransformCursor — it maps a point in
// the hosted subtree's frame-local space back to screen coordinates, so
// overlay widgets nested in the badge (a Tooltip, a dropdown) paint at
// the on-screen position.
func (f *graphEdgeFrame) LocalToScreen(p render.Point) render.ScreenPoint {
	return f.scaled.localToScreen(f.Bounds(), p)
}

// newGraphEdgeFrame wraps the widget for dispatcher hit-testing: the
// frame parents it with no mouse handling of its own, so events reach
// the hosted controls. The frame IS a CursorTransformer (see the
// EdgeWidget doc): the subtree is laid out in frame-local native space,
// so the dispatcher must descend with transformed coordinates. The native
// size is measured here at attach; layoutFrom reuses it until invalidated.
func newGraphEdgeFrame(g *Graph, ew *EdgeWidget) *graphEdgeFrame {
	f := &graphEdgeFrame{
		BaseWidget: core.NewBaseWidget("__graph_edge_" + ew.ID),
		edgeID:     ew.EdgeID,
		t:          ew.T,
		clearance:  ew.Clearance,
	}
	f.SetSelf(f)
	f.scaled.parent = g
	f.scaled.inner = ew.Widget
	for _, e := range g.edges {
		if e.EdgeID == ew.EdgeID {
			f.fromID, f.toID = e.FromID, e.ToID
			break
		}
	}
	if ew.Widget != nil {
		f.AddChild(ew.Widget)
		sz := ew.Widget.Measure(render.Constraints{})
		// Measure AND lay out at attach, establishing the frame's native
		// invariant up front: seatNative then only re-runs Layout when
		// the cached size actually changes (see InvalidateEdgeWidgetSize).
		f.scaled.noteSize(sz.W, sz.H, 1)
		f.scaled.layoutInner()
	}
	return f
}

// drawEdgeWidgets paints every edge-anchored widget whose frame overlaps
// the viewport, in insertion order.
func (g *Graph) drawEdgeWidgets(s canvas.Surface) {
	vp := g.Bounds()
	for _, id := range g.edgeWidgetOrder() {
		f := g.edgeFrames[id]
		if f == nil {
			continue
		}
		if (render.Rect{} == f.Bounds()) || !f.Bounds().Overlaps(vp) {
			continue
		}
		f.Draw(s)
	}
}

// edgeWidgetOrder returns edge-widget IDs in sorted order. Map iteration
// would reshuffle paint (and hit-test) order every frame; sorted IDs keep
// both deterministic.
func (g *Graph) edgeWidgetOrder() []string {
	ids := make([]string, 0, len(g.edgeFrames))
	for id := range g.edgeFrames {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

// Draw paints the hosted widget through the zoom transform: the subtree
// is laid out at native size and composited scaled by Zoom, exactly like
// a node frame (see scaledFrame.composite). A hosted widget's CacheImage()
// keeps working — drawing through the frame's surface populates it.
func (f *graphEdgeFrame) Draw(s canvas.Surface) {
	f.scaled.composite(s, f.Bounds())
}
