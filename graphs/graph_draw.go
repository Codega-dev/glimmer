package graphs

import (
	"image"
	"image/color"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// graphDrawKey captures every input of the cached static scene besides the
// per-widget repaint state observed separately (embeddedWidgetsDirty).
type graphDrawKey struct {
	gen               uint64
	w, h              int
	panX, panY, zoom  float64
	theme             *theme.Theme
	style, derived    *render.Style
	fill              theme.ColorValue
	showGrid          bool
	gridSpacing       int
	edgesVisible      bool
	edgeLabelsOnHover bool
	readOnly          bool
	draggingNodes     bool
	hoverAvailable    bool
}

// Repaint marks the graph for redraw and invalidates its cached static scene.
// Overlay-only changes (hover, drag ghost, rubber band) call
// repaintTransient instead so the cached diagram is reused.
func (g *Graph) Repaint() {
	g.drawGen++
	g.BaseWidget.Repaint()
}

func (g *Graph) repaintTransient() { g.BaseWidget.Repaint() }

func (g *Graph) drawKey(b render.Rect) graphDrawKey {
	return graphDrawKey{
		gen:               g.drawGen,
		w:                 b.W,
		h:                 b.H,
		panX:              g.PanX,
		panY:              g.PanY,
		zoom:              g.Zoom,
		theme:             theme.Active(),
		style:             g.Style(),
		derived:           g.DerivedStyle(),
		fill:              g.Fill,
		showGrid:          g.ShowGrid,
		gridSpacing:       g.GridSpacing,
		edgesVisible:      g.EdgesVisible,
		edgeLabelsOnHover: g.EdgeLabelsOnHover,
		readOnly:          g.readOnlyNow(),
		draggingNodes:     g.interaction == isDraggingNodes,
		hoverAvailable:    core.HoverAvailable(),
	}
}

// embeddedWidgetsDirty reports whether any hosted node or edge widget's
// subtree has been flagged for repaint. A RepaintSelf inside a cached node
// does not bubble, so the graph's static layer must notice it before reusing.
func (g *Graph) embeddedWidgetsDirty() bool {
	for _, f := range g.frames {
		if f != nil && frameSubtreeNeedsRepaint(f.scaled.inner) {
			return true
		}
	}
	for _, f := range g.edgeFrames {
		if f != nil && frameSubtreeNeedsRepaint(f.scaled.inner) {
			return true
		}
	}
	return false
}

func (g *Graph) Draw(s canvas.Surface) {
	g.syncAccess()
	b := g.Bounds()
	if b.W <= 0 || b.H <= 0 {
		return
	}
	g.drawStaticLayer(s, b)
	out := s
	if g.readOnlyNow() {
		// A figure that overflows its embed (the 0.5 floor) must not bleed
		// onto the page around it; the editable canvas is left as it was.
		out = s.SubSurface(image.Rect(b.X, b.Y, b.X+b.W, b.Y+b.H))
	}
	g.drawTransientOverlays(out)
}

// drawStaticLayer paints the cached diagram (background, grid, nodes, edges,
// labels and edge widgets) into a widget-sized layer owned by the backend,
// reusing it until the key, repaint generation or a hosted subtree changes.
// A layer cannot be cached when the graph is outside dst's bounds or too
// large, in which case the scene paints directly.
func (g *Graph) drawStaticLayer(dst canvas.Surface, b render.Rect) {
	if g.embeddedWidgetsDirty() {
		g.drawCache.Invalidate()
	}
	rect := image.Rect(b.X, b.Y, b.Right(), b.Bottom())
	if b.W > render.MaxSurfaceDim || b.H > render.MaxSurfaceDim || !rect.In(dst.Bounds()) {
		g.drawStaticContent(dst)
		return
	}
	g.drawCache.Draw(dst, "graph-static", b, g.drawKey(b), func(layer canvas.Surface, _ render.Rect) {
		g.drawStaticContent(&translatedSurface{Surface: layer, off: image.Pt(b.X, b.Y)})
	})
}

// drawStaticContent paints every persistent part of the diagram. Hover chrome
// is suppressed here and painted by drawTransientOverlays over the cached
// layer, so a hover change never invalidates this raster.
func (g *Graph) drawStaticContent(s canvas.Surface) {
	surface := g.ResolveStyle(g.surfaceChrome())
	render.DrawBackgroundBorder(s, surface, g.Bounds())
	if g.readOnlyNow() {
		b := g.Bounds()
		s = s.SubSurface(image.Rect(b.X, b.Y, b.X+b.W, b.Y+b.H))
	}

	if g.ShowGrid {
		g.drawGrid(s)
	}

	// Three-pass node+edge draw: ZBack frames (containment chrome — tenant
	// boundaries, packages) paint first so they sit behind everything. Edges
	// paint NEXT, between the chrome and the content nodes — this guarantees
	// the arrowhead lives in the gap between two cards rather than getting
	// painted under a tenant's translucent chrome fill. Content nodes paint
	// last, on top of the edge, so the edge tip can still die under the card
	// border but the head body stays clearly visible in the gap.
	savedHoverNode, savedHoverEdge := g.hoverNodeID, g.hoverEdgeID
	g.hoverNodeID, g.hoverEdgeID = "", ""
	defer func() { g.hoverNodeID, g.hoverEdgeID = savedHoverNode, savedHoverEdge }()

	vp := g.Bounds()
	for _, n := range g.nodes {
		if !n.ZBack || n.Hidden {
			continue
		}
		if f := g.frames[n.NodeID]; f != nil && f.Bounds().Overlaps(vp) {
			f.Draw(s)
		}
	}

	g.drawEdges(s)

	for _, n := range g.nodes {
		if n.ZBack || n.Hidden {
			continue
		}
		if f := g.frames[n.NodeID]; f != nil && f.Bounds().Overlaps(vp) {
			f.Draw(s)
		}
	}

	// Edge-adornment widgets paint last (over nodes and edges): controls
	// must stay clickable where routes and cards overlap. layoutEdgeWidgets
	// resolves positions from the live cached routes first.
	g.layoutEdgeWidgets()
	g.drawEdgeWidgets(s)
}

// drawTransientOverlays paints hover chrome, the drag preview, ghost pills and
// the rubber-band selection rectangle over the cached static layer.
func (g *Graph) drawTransientOverlays(s canvas.Surface) {
	if !g.readOnlyNow() && g.hoverNodeID != "" {
		if f := g.frames[g.hoverNodeID]; f != nil {
			if n := g.nodeIdx[g.hoverNodeID]; n != nil && !n.Hidden && f.Bounds().Overlaps(g.Bounds()) {
				g.drawPortHandles(s, f.Bounds())
			}
		}
	}
	g.drawHoveredEdge(s)
	if g.interaction == isDraggingEdge {
		g.drawEdgePreview(s)
	}
	clear(g.ghostRects)
	g.drawGhosts(s)
	if g.interaction == isRubberBand {
		g.drawRubberBand(s)
	}
}

// drawHoveredEdge paints the highlighted version of the edge under the cursor
// over the static pass's ordinary rendering of it.
func (g *Graph) drawHoveredEdge(s canvas.Surface) {
	if g.hoverEdgeID == "" || !g.EdgesVisible {
		return
	}
	e := g.edgeByID(g.hoverEdgeID)
	if e == nil || e.Hidden {
		return
	}
	if fromH, toH := g.hiddenEndpoints(e); fromH || toH {
		// The static pass already drew its ghost stub (or nothing when both
		// ends are hidden); a highlight has no visible line to promote.
		return
	}
	style := graphPaletteFor(theme.Active().Tokens)
	defaultCol := style.Edge
	if defaultCol.A == 0 {
		defaultCol = theme.Active().Tokens.OnSurface
	}
	defaultWidth := style.EdgeWidth
	if defaultWidth <= 0 {
		defaultWidth = 2
	}
	arrowCol := style.Arrowhead
	if arrowCol.A == 0 {
		arrowCol = defaultCol
	}
	labelCol := style.EdgeLabel
	if labelCol.A == 0 {
		labelCol = defaultCol
	}
	dragging := g.interaction == isDraggingNodes
	var avoidRoutes map[string][]pointF
	if !dragging {
		avoidRoutes = g.avoidEdgeRoutes()
	}
	g.drawOneEdge(s, e, avoidRoutes, defaultCol, defaultWidth, arrowCol, labelCol, true, dragging, phaseAll)
}

func (g *Graph) drawGrid(s canvas.Surface) {
	gridCol := graphPaletteFor(theme.Active().Tokens).Grid
	if gridCol.A == 0 || g.GridSpacing <= 0 {
		return
	}
	tl := g.ScreenToWorld(render.Point{X: g.Bounds().X, Y: g.Bounds().Y})
	br := g.ScreenToWorld(render.Point{X: g.Bounds().X + g.Bounds().W, Y: g.Bounds().Y + g.Bounds().H})
	spacing := g.GridSpacing
	startX := render.FloorDiv(int64(tl.X), int64(spacing)) * spacing
	startY := render.FloorDiv(int64(tl.Y), int64(spacing)) * spacing
	dots := g.gridDots[:0]
	dot := uiInt(2)
	for wy := startY; wy <= br.Y; wy += spacing {
		for wx := startX; wx <= br.X; wx += spacing {
			sp := g.WorldToScreen(render.Point{X: wx, Y: wy})
			dots = append(dots, render.Rect{X: sp.X, Y: sp.Y, W: dot, H: dot})
		}
	}
	g.gridDots = dots // retain capacity
	// One batched DrawTriangles instead of a DrawRect per dot — the visible
	// grid can be hundreds of dots and it redraws on every pan frame.
	render.DrawFilledRects(s, dots, gridCol)
}

// routeScreenPts transforms a cached avoid route to screen space for
// drawing, or nil when the edge has no usable route (straight style,
// unroutable, or the router was skipped for the frame). Callers fall back
// to the legacy endpoint path on nil. Points reuse the edgePts scratch:
// edges draw sequentially and each consumes its points before the next
// overwrites them.
func (g *Graph) routeScreenPts(e *GraphEdge, avoidRoutes map[string][]pointF) []pointF {
	if g.usesLegacyLine(e) {
		return nil
	}
	route, ok := avoidRoutes[e.EdgeID]
	if (!ok || len(route) < 2) && isDirectEdge(e) {
		// The router is paused for a node drag, but a direct edge costs one
		// line: compute it live so a self-loop or an anchored message follows
		// the node instead of collapsing to a centre line.
		a, b := g.nodeIdx[e.FromID], g.nodeIdx[e.ToID]
		if a == nil || b == nil {
			return nil
		}
		g.directScratch = g.appendDirectRoute(g.directScratch[:0], e, a, b)
		route, ok = g.directScratch, true
	}
	if !ok || len(route) < 2 {
		return nil
	}
	pts := g.edgePts[:0]
	for _, wp := range route {
		sp := g.WorldToScreen(render.Point{X: int(wp.X), Y: int(wp.Y)})
		pts = append(pts, pointF{X: float64(sp.X), Y: float64(sp.Y)})
	}
	g.edgePts = pts // retain grown capacity across edges/frames
	return pts
}

func (g *Graph) drawEdges(s canvas.Surface) {
	if !g.EdgesVisible {
		return
	}
	style := graphPaletteFor(theme.Active().Tokens)
	defaultCol := style.Edge
	if defaultCol.A == 0 {
		defaultCol = theme.Active().Tokens.OnSurface
	}
	defaultWidth := style.EdgeWidth
	if defaultWidth <= 0 {
		defaultWidth = 2
	}
	arrowCol := style.Arrowhead
	if arrowCol.A == 0 {
		arrowCol = defaultCol
	}
	labelCol := style.EdgeLabel
	if labelCol.A == 0 {
		labelCol = defaultCol
	}

	// Route every EdgeOrthogonal edge through avoid in one batch so
	// the router sees all edges together and can fan out shared
	// endpoints + nudge overlapping interior segments. Other styles
	// (straight, bezier, manhattan) keep the legacy per-edge routing
	// because they exist precisely for the cases avoid would
	// rasterise the same way.
	//
	// While nodes are being dragged the router is skipped outright:
	// a full re-route per mousemove is what froze dense diagrams, and
	// the incremental path still costs a visibility-graph rebuild per
	// frame. Edges render as straight legacy lines until the drop,
	// when the pending dirty set routes for real. The dirty flags are
	// left untouched so nothing is lost by the skipped call.
	var avoidRoutes map[string][]pointF
	dragging := g.interaction == isDraggingNodes
	if !dragging {
		avoidRoutes = g.avoidEdgeRoutes()
	}
	// Mid labels are placed together, clear of every other edge and label.
	// While nodes drag the routes are paused, so each label keeps to the
	// nodes alone and the placement waits for the drop.
	g.labelSpots = nil
	if !dragging && g.anyMidLabel() {
		g.labelSpots = g.edgeLabelSpots(avoidRoutes)
	}
	g.endSpots = nil
	if !dragging && g.anyClearEndLabel() {
		g.endSpots = g.endLabelSpots(avoidRoutes)
	}

	// Passes: every non-hovered edge's line, then every label, then every
	// marker, then the hovered edge on top. Were it not last, its halo
	// would be painted under any sibling edge drawn later: in dense
	// routing zones the halo only shows in the narrow gaps
	// BETWEEN the lines that overpaint it — visually that reads
	// as "several adjacent edges are lit up" rather than one
	// thick halo. Drawing the hovered edge last keeps the halo
	// uninterrupted over every neighbour in the same lane.
	var hoveredEdge *GraphEdge
	for _, phase := range [3]edgePhase{phaseLines, phaseLabels, phaseMarkers} {
		for _, e := range g.edges {
			if e.Hidden {
				continue
			}
			if g.hoverEdgeID != "" && e.EdgeID == g.hoverEdgeID {
				hoveredEdge = e
				continue
			}
			if fromH, toH := g.hiddenEndpoints(e); fromH || toH {
				// A stub for a half-hidden edge, or nothing when both ends
				// are hidden — there is no visible endpoint to attach to.
				if phase == phaseLines && (!fromH || !toH) {
					g.drawGhostStub(s, e, avoidRoutes, defaultCol, defaultWidth, arrowCol)
				}
				continue
			}
			g.drawOneEdge(s, e, avoidRoutes, defaultCol, defaultWidth, arrowCol, labelCol, false, dragging, phase)
		}
	}
	if hoveredEdge != nil {
		// A hover that survived its edge's hiding (same-frame hide between
		// hover and draw) renders as a stub, never highlighted.
		if fromH, toH := g.hiddenEndpoints(hoveredEdge); fromH || toH {
			if !fromH || !toH {
				g.drawGhostStub(s, hoveredEdge, avoidRoutes, defaultCol, defaultWidth, arrowCol)
			}
		} else {
			g.drawOneEdge(s, hoveredEdge, avoidRoutes, defaultCol, defaultWidth, arrowCol, labelCol, true, dragging, phaseAll)
		}
	}
	g.drawWaypointHandles(s)
}

// edgePhase says which parts of an edge drawOneEdge paints. The graph paints
// every edge's lines, then every edge's labels, then every edge's markers, so a
// later edge's line or label backing never paints over an earlier label's text
// or an earlier head.
type edgePhase int

const (
	phaseLines edgePhase = 1 << iota
	phaseLabels
	phaseMarkers
	phaseAll = phaseLines | phaseLabels | phaseMarkers
)

// drawOneEdge paints a single edge — polyline, optional hover
// halo, markers, and any labels. Extracted from drawEdges so the
// two-pass hover ordering doesn't need to duplicate the polyline
// resolution + fallback logic. When highlight is true, a wider
// translucent halo is laid down first and the line + arrow
// colours promote to theme Primary so the edge reads as the
// active hover target. When dragPreview is true the router was
// deliberately skipped for the frame (node drag in progress), so a
// legacy polyline keeps its authored line style instead of reading
// as an unsolved-route dashed fallback.
func (g *Graph) drawOneEdge(s canvas.Surface, e *GraphEdge, avoidRoutes map[string][]pointF, defaultCol color.RGBA, defaultWidth int, arrowCol, labelCol color.RGBA, highlight, dragPreview bool, phase edgePhase) {
	if e.Hidden {
		return
	}
	fa := g.frames[e.FromID]
	fb := g.frames[e.ToID]
	if fa == nil || fb == nil {
		return
	}
	col, arrowCol := edgeInks(e, defaultCol, arrowCol)
	w := defaultWidth
	if e.Width > 0 {
		w = e.Width
	}
	// Line width, arrowheads and labels follow the zoom (down to a floor), so
	// zoomed out they stay in proportion to the nodes instead of crowding them.
	k := g.edgeScale()
	drawW := scaledEdgeWidth(w, k)
	// Early O(1) cull for avoid-routed edges: their world bounding box is
	// cached, so we can reject an off-viewport edge before transforming any of
	// its points. Edges without a cached box (straight/fallback) fall through
	// to the point-based cull below. This is what keeps a large diagram's
	// off-screen edges cheap.
	if wb, ok := g.cachedRouteBounds[e.EdgeID]; ok {
		tl := g.WorldToScreen(render.Point{X: wb.X, Y: wb.Y})
		br := g.WorldToScreen(render.Point{X: wb.Right(), Y: wb.Bottom()})
		m := uiInt(w + 8)
		sb := render.Rect{X: tl.X - m, Y: tl.Y - m, W: br.X - tl.X + 2*m, H: br.Y - tl.Y + 2*m}
		if !sb.Overlaps(g.Bounds()) {
			return
		}
	}
	var pts []pointF
	// fellBackToLegacy flags an edge that avoid couldn't route —
	// e.g., because A* exhausted the visibility graph without
	// reaching the destination under the ConnDir constraints, or
	// because endpoint snapping failed. The legacy edgePath
	// router (orthogonal/straight/bezier from screen bounds) is
	// NOT obstacle-aware, so a fallback edge will pass through
	// any obstacle in its way. We render fallbacks dashed so the
	// user can immediately spot which edges have this problem
	// rather than mistaking a dumb legacy route for a proper
	// avoid one.
	fellBackToLegacy := false
	// All orthogonal-shaped styles (Orthogonal, Manhattan) get
	// avoid routing. Straight stays straight (no obstacle
	// avoidance — that's the user's explicit choice when they
	// pick EdgeStraight). Bezier is orthogonal under the hood per
	// avoid's only-mode-is-orthogonal limitation, so it gets the
	// same treatment as the other orthogonals.
	pts = g.routeScreenPts(e, avoidRoutes)
	if pts == nil {
		pts = edgePath(e.Style, fa.Bounds(), fb.Bounds())
		// A straight edge is the author's explicit choice of no routing, so
		// its line is the intended one, not a failed route to flag.
		fellBackToLegacy = e.Style != EdgeStraight
	}
	if len(pts) < 2 {
		return
	}
	// Cull edges whose screen-space extent doesn't meet the viewport. A long
	// edge can cross the viewport with both endpoints off-screen, so this
	// tests the polyline's own bounding box (not the endpoint nodes). The
	// margin covers the hover halo (w+6) and arrow markers that paint slightly
	// outside the line. Nodes are culled separately in Graph.Draw.
	if !polylineScreenBounds(pts, uiInt(w+8)).Overlaps(g.Bounds()) {
		return
	}
	if !highlight {
		col, arrowCol, labelCol = g.inkInGroup(e, pts, col, arrowCol, labelCol)
	}
	line := e.Line
	if fellBackToLegacy && line == LineSolid && !dragPreview {
		line = LineDashed
	}
	pts = append([]pointF(nil), pts...) // shortened below: never the cached route
	startTip, startDir := shortenEndpoint(pts, 0, markerInset(e.SourceMarker, w)*k)
	endTip, endDir := shortenEndpoint(pts, len(pts)-1, markerInset(e.TargetMarker, w)*k)
	if highlight {
		tokens := theme.Active().Tokens
		if phase&phaseLines != 0 {
			haloCol := render.WithOpacity(tokens.Primary, render.HaloOpacity)
			drawPolylineStyled(s, pts, drawW+scaledEdgeWidth(6, k), LineSolid, haloCol)
		}
		col = tokens.Primary
		arrowCol = tokens.Primary
	}
	if phase&phaseLines != 0 {
		drawPolylineStyled(s, pts, drawW, line, col)
	}
	if phase&phaseLabels != 0 {
		edgeLabelCol := e.LabelColor.Or(labelCol)
		if e.Label != "" && g.edgeLabelsShown(e, highlight) {
			if sp, ok := g.labelSpots[e.EdgeID]; ok {
				backing := g.backdropAt(render.Point{X: int(sp.At.X), Y: int(sp.At.Y)})
				drawEdgeLabelScaled(s, sp.At, e.Label, e.LabelPlacement, edgeLabelCol, backing, k, sp.Hits > 0)
			} else {
				at := edgeLabelAnchorK(pts, e.Label, e.LabelPlacement, g.labelObstacles(), k)
				backing := g.backdropAt(render.Point{X: int(at.X), Y: int(at.Y)})
				drawEdgeLabelScaled(s, at, e.Label, e.LabelPlacement, edgeLabelCol, backing, k, false)
			}
		}
		if e.SourceLabel != "" && g.edgeLabelsShown(e, highlight) {
			g.drawEndLabel(s, e, pts, e.SourceLabel, true, edgeLabelCol, k)
		}
		if e.TargetLabel != "" && g.edgeLabelsShown(e, highlight) {
			g.drawEndLabel(s, e, pts, e.TargetLabel, false, edgeLabelCol, k)
		}
	}
	// The markers are painted last, over the labels: a label's backing hides
	// the line it sits on, and on a short last stretch it would hide the head
	// that shows which way the edge points.
	if phase&phaseMarkers != 0 {
		if e.SourceMarker != MarkerNone {
			drawEdgeMarkerScaled(s, startTip, startDir, e.SourceMarker, w, drawW, k, arrowCol)
		}
		if e.TargetMarker != MarkerNone {
			drawEdgeMarkerScaled(s, endTip, endDir, e.TargetMarker, w, drawW, k, arrowCol)
		}
	}
}

// edgeInks is the colour of e's line and of its markers: the palette's, or the
// edge's own for both, since a head in another colour than its line reads as
// belonging to another edge.
func edgeInks(e *GraphEdge, line, arrow color.RGBA) (color.RGBA, color.RGBA) {
	if e.Color != nil {
		return *e.Color, *e.Color
	}
	return line, arrow
}

// edgeLabelsVisible reports whether an edge's text labels draw: always,
// unless EdgeLabelsOnHover restricts them to the hovered edge (highlight
// is drawOneEdge's hover flag for this edge).
func (g *Graph) edgeLabelsVisible(highlight bool) bool {
	return !g.EdgeLabelsOnHover || highlight
}

// edgeLabelsShown reports whether edge e's text labels draw. When
// EdgeLabelsOnHover hides them and hover is unavailable (touch), the labels
// of every edge touching a selected node draw in place of the hover test.
func (g *Graph) edgeLabelsShown(e *GraphEdge, highlight bool) bool {
	if g.edgeLabelsVisible(highlight) {
		return true
	}
	if core.HoverAvailable() {
		return false
	}
	for _, id := range g.SelectedIDs() {
		if id == e.FromID || id == e.ToID {
			return true
		}
	}
	return false
}

func (g *Graph) drawEdgePreview(s canvas.Surface) {
	f := g.frames[g.edgeFromID]
	if f == nil {
		return
	}
	from := pointF{
		X: float64(f.Bounds().X + f.Bounds().W/2),
		Y: float64(f.Bounds().Y + f.Bounds().H/2),
	}
	cursorScreen := g.WorldToScreen(g.edgePreviewWorld.toPoint())
	to := pointF{X: float64(cursorScreen.X), Y: float64(cursorScreen.Y)}
	col := graphPaletteFor(theme.Active().Tokens).EdgePreview
	if col.A == 0 {
		col = render.WithOpacity(theme.Active().Tokens.Primary, render.EdgePreviewOpacity)
	}
	drawThickLine(s, from, to, uiInt(2), col)
}

func (g *Graph) drawRubberBand(s canvas.Surface) {
	rs := g.WorldToScreen(g.rubberStartWorld.toPoint())
	rc := g.WorldToScreen(g.rubberCurWorld.toPoint())
	x0, y0 := rs.X, rs.Y
	x1, y1 := rc.X, rc.Y
	if x1 < x0 {
		x0, x1 = x1, x0
	}
	if y1 < y0 {
		y0, y1 = y1, y0
	}
	w, h := x1-x0, y1-y0
	if w <= 0 || h <= 0 {
		return
	}
	style := graphPaletteFor(theme.Active().Tokens)
	if style.RubberBand.A != 0 {
		s.FillRect(image.Rect(x0, y0, x0+w, y0+h), style.RubberBand)
	}
	border := style.RubberBorder
	if border.A == 0 {
		border = theme.Active().Tokens.Primary
	}
	t := uiInt(1)
	s.FillRect(image.Rect(x0, y0, x0+w, y0+t), border)
	s.FillRect(image.Rect(x0, y1-t, x0+w, y1), border)
	s.FillRect(image.Rect(x0, y0, x0+t, y0+h), border)
	s.FillRect(image.Rect(x1-t, y0, x1, y0+h), border)
}

// handleRectsFor returns the four port-handle rects (top, right, bottom, left)
// for a frame's screen bounds. Used both for drawing and hit-testing.
func (g *Graph) handleRectsFor(b render.Rect) [4]render.Rect {
	hs := uiInt(handleSize)
	in := handleInset()
	return [4]render.Rect{
		{X: b.X + b.W/2 - hs/2, Y: b.Y + in - hs/2, W: hs, H: hs},        // top
		{X: b.Right() - in - hs/2, Y: b.Y + b.H/2 - hs/2, W: hs, H: hs},  // right
		{X: b.X + b.W/2 - hs/2, Y: b.Bottom() - in - hs/2, W: hs, H: hs}, // bottom
		{X: b.X + in - hs/2, Y: b.Y + b.H/2 - hs/2, W: hs, H: hs},        // left
	}
}

func (g *Graph) drawPortHandles(s canvas.Surface, b render.Rect) {
	style := graphPaletteFor(theme.Active().Tokens)
	tk := theme.Active().Tokens
	col := style.PortHandle
	hot := style.PortHandleHot
	if col.A == 0 {
		col = tk.OutlineVariant
	}
	if hot.A == 0 {
		hot = tk.Primary
	}
	cx, cy := core.CursorPosition()
	for _, h := range g.handleRectsFor(b) {
		c := col
		if h.Contains(cx, cy) {
			c = hot
		}
		s.FillRect(image.Rect(h.X, h.Y, h.X+h.W, h.Y+h.H), c)
	}
}

func (g *Graph) drawSelectionChrome(s canvas.Surface, b render.Rect, w core.Widget) {
	col := graphPaletteFor(theme.Active().Tokens).Selection
	if col.A == 0 {
		col = theme.Active().Tokens.Primary
	}
	thick := uiInt(2)
	ring := render.Rect{X: b.X - thick, Y: b.Y - thick, W: b.W + 2*thick, H: b.H + 2*thick}
	render.DrawRoundedOutline(s, ring, ringRadius(w, b, thick), thick, col)
}

// ringShaper is the shape-reporting subset a node widget may implement
// (BaseWidget always does). The selection and active rings follow the
// node's own corner radius so a square ring never frames a rounded
// widget.
type ringShaper interface{ Shape() render.ShapeRole }

// ringRadius resolves the chrome radius for bounds b around w: the
// widget's own radius plus the ring offset, so the ring runs concentric
// with the widget chrome. Square when w reports no shape.
func ringRadius(w core.Widget, b render.Rect, offset int) int {
	if s, ok := w.(ringShaper); ok {
		return theme.ShapeRadius(s.Shape(), b.W, b.H) + offset
	}
	return 0
}

// drawActiveChrome paints the edit/focus accent border around an Active node —
// raw Primary at 3px, deliberately stronger than the derived selection ring
// so the two read distinctly when a node is both active and selected.
func (g *Graph) drawActiveChrome(s canvas.Surface, b render.Rect, w core.Widget) {
	col := theme.Active().Tokens.Primary
	thick := uiInt(3)
	off := thick + uiInt(2)
	ring := render.Rect{X: b.X - off, Y: b.Y - off, W: b.W + 2*off, H: b.H + 2*off}
	render.DrawRoundedOutline(s, ring, ringRadius(w, b, off), thick, col)
}

// drawEndLabel draws one end label: where endLabelSpots put it for an edge that
// asks for a clear one, else at the original fixed step from the end.
func (g *Graph) drawEndLabel(s canvas.Surface, e *GraphEdge, pts []pointF, text string, atStart bool, c color.RGBA, k float64) {
	if e.EndLabelsClear {
		if sp, ok := g.endSpots[endKey(e.EdgeID, atStart)]; ok {
			render.DrawUITextZoomed(s, text, sp.X, sp.Y, c, textZoom(k))
			return
		}
	}
	drawEdgeEndLabelScaled(s, pts, text, atStart, c, k)
}
