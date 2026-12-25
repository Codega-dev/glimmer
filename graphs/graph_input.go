package graphs

import (
	"math"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/render"
)

func (g *Graph) handleGraphMouseDown(ev *core.MouseEvent) {
	g.syncAccess()
	if ev.Handled {
		return
	}
	// Ghost pills first: a click on a hidden boundary node's pill reveals it
	// (the host toggles the node's group). Visible cards overlapping a pill
	// never reach here — the dispatcher routes those hits to the frame.
	// ScreenPos (not Pos) is compared because pill rects are composited in
	// screen space: Pos is pre-transformed for the handler's own widget,
	// which would misalign the hit whenever an ancestor remaps coordinates.
	if ev.Button == core.MouseButtonLeft && g.nodeActivated.HasSubscribers() {
		for id, r := range g.ghostRects {
			if r.ContainsPoint(ev.ScreenPos) {
				g.nodeActivated.Publish(id)
				ev.Handled = true
				return
			}
		}
	}
	switch ev.Button {
	case core.MouseButtonMiddle:
		g.startPan(ev)
		ev.Handled = true
	case core.MouseButtonLeft:
		if g.readOnlyNow() {
			// Edge-widget badges still own their press.
			if g.pressOnEdgeWidget(ev) {
				ev.Handled = true
				return
			}
			g.startReadOnlyPan(ev)
			return
		}
		// Edge-widget badges own their gesture first: a press landing
		// inside one is a badge click or a dnd tear-off (the dnd
		// DragLayer sees the press independently of Handled). Starting a
		// rubber band here too paints a selection rect under every badge
		// drag, so bow out before touching the selection. Frames live in
		// screen space, so compare against ScreenPos like the ghost pills
		// above; check topmost-first (reverse paint order).
		if g.pressOnEdgeWidget(ev) {
			ev.Handled = true
			return
		}
		// Waypoint gestures run before selection/rubber-band: a press on
		// a handle starts a waypoint drag (Alt+click on one deletes
		// it), and Alt+click on a route adds a point there. A miss
		// falls through to the normal click path. Badge presses
		// already returned above, so workflow tear-offs are unaffected.
		if g.WaypointsEditable {
			if edgeID, idx, ok := g.waypointHandleAt(ev.Pos); ok {
				if ev.Modifiers.Has(core.ModAlt) {
					g.RemoveEdgeWaypoint(edgeID, idx)
					ev.Handled = true
					return
				}
				g.startWaypointDrag(edgeID, idx, ev)
				return
			}
			if ev.Modifiers.Has(core.ModAlt) {
				if g.addWaypointAt(ev.Pos) {
					ev.Handled = true
					return
				}
			}
		}
		if !ev.Modifiers.Has(core.ModShift) {
			g.clearSelectionInternal()
		}
		g.startRubberBand(ev)
		ev.Handled = true
	}
}

// pressOnEdgeWidget reports whether the press landed inside an edge-widget
// badge, topmost first (reverse paint order). Frames live in screen space,
// so the comparison uses ScreenPos.
func (g *Graph) pressOnEdgeWidget(ev *core.MouseEvent) bool {
	ids := g.edgeWidgetOrder()
	for i := len(ids) - 1; i >= 0; i-- {
		f := g.edgeFrames[ids[i]]
		if f == nil {
			continue
		}
		if b := f.Bounds(); !(render.Rect{} == b) && b.ContainsPoint(ev.ScreenPos) {
			return true
		}
	}
	return false
}

// startReadOnlyPan starts a left-drag pan on a ReadOnly graph, but only
// when there is something to pan to: a figure that fits its embed leaves
// the press unhandled so it never swallows a page gesture.
func (g *Graph) startReadOnlyPan(ev *core.MouseEvent) {
	if !g.canPanHorizontally() {
		return
	}
	g.startPan(ev)
	ev.Handled = true
}

// HandleNodeMouseDown is called by graphNodeFrame when the frame's
// OnMouseDown fires. Exported only on the package level (lowercase 'h' kept
// for internal use); the frame is package-private.
func (g *Graph) handleNodeMouseDown(nodeID string, ev *core.MouseEvent) {
	g.syncAccess()
	switch ev.Button {
	case core.MouseButtonMiddle:
		g.startPan(ev)
		ev.Handled = true
		return
	case core.MouseButtonRight:
		// Bubble normally so OnContextMenu fires on mouseup.
		return
	case core.MouseButtonLeft:
		// fall through
	default:
		return
	}
	if g.readOnlyNow() {
		// A figure's nodes are not selectable, draggable or connectable;
		// a left press on one pans an overflowing figure like the canvas.
		g.startReadOnlyPan(ev)
		return
	}
	f := g.frames[nodeID]
	if f == nil {
		return
	}
	n := g.nodeIdx[nodeID]
	if n == nil {
		return
	}
	// Resize corner takes priority over port handles for FixedChrome nodes.
	if n.FixedChrome {
		b := f.Bounds()
		corner := render.Rect{X: b.Right() - resizeCorner(), Y: b.Bottom() - resizeCorner(), W: resizeCorner(), H: resizeCorner()}
		if corner.ContainsPoint(ev.Pos) {
			g.startNodeResize(nodeID, ev)
			ev.Handled = true
			return
		}
	}
	for _, h := range g.handleRectsFor(f.Bounds()) {
		if h.ContainsPoint(ev.Pos) {
			g.startEdgeDrag(nodeID, ev)
			ev.Handled = true
			return
		}
	}
	if ev.Modifiers.Has(core.ModShift) {
		n.Selected = !n.Selected
		g.fireSelectionChanged()
	} else if !n.Selected {
		g.clearSelectionInternal()
		n.Selected = true
		g.fireSelectionChanged()
	}
	g.startNodeDrag(ev)
	ev.Handled = true
}

func (g *Graph) startPan(ev *core.MouseEvent) {
	g.interaction = isPanning
	g.panButton = ev.Button
	g.panStartScreen = ev.Pos
	g.panOriginX, g.panOriginY = g.PanX, g.PanY
	dispatch.CaptureMouse(g)
}

func (g *Graph) startRubberBand(ev *core.MouseEvent) {
	g.interaction = isRubberBand
	wp := g.ScreenToWorld(ev.Pos)
	g.rubberStartWorld = pointF{X: float64(wp.X), Y: float64(wp.Y)}
	g.rubberCurWorld = g.rubberStartWorld
	dispatch.CaptureMouse(g)
}

// nodeDragThresholdPx is how far the cursor must travel after press
// before a node drag engages (screen px, so zoom-independent). Below it
// the gesture is a click: nodes stay put, routes stay cached, and
// mouse-up publishes no moves — without this, trackpad jitter between
// down and up nudges the node a pixel and re-routes its edges under it.
// Written for UI scale 1; nodeDragThreshold is it at the current scale, as
// dispatch scales its click radii.
const nodeDragThresholdPx = 8

// nodeDragThreshold is nodeDragThresholdPx at the current UI scale.
func nodeDragThreshold() int { return uiInt(nodeDragThresholdPx) }

func (g *Graph) startNodeDrag(ev *core.MouseEvent) {
	g.interaction = isDraggingNodes
	wp := g.ScreenToWorld(ev.Pos)
	g.dragStartWorld = pointF{X: float64(wp.X), Y: float64(wp.Y)}
	g.dragStartScreen = ev.Pos
	g.dragMoved = false
	g.dragSnapshot = make(map[string]render.Point, len(g.nodes))
	g.dragPrimary = make(map[string]bool, len(g.nodes))
	// Snapshot every selected node *and* its descendants. dragPrimary keeps
	// track of which IDs the user actually selected (vs. those swept in by
	// being descendants), so auto-reparent on drag end fires only for the
	// user's intended targets.
	for _, n := range g.nodes {
		if n.Selected {
			g.dragPrimary[n.NodeID] = true
			g.snapshotSubtree(n.NodeID)
		}
	}
	dispatch.CaptureMouse(g)
}

// snapshotSubtree adds id and every transitive descendant to dragSnapshot.
// Idempotent — re-adding an id is a harmless map write.
func (g *Graph) snapshotSubtree(id string) {
	if n := g.nodeIdx[id]; n != nil {
		g.dragSnapshot[id] = render.Point{X: n.X, Y: n.Y}
	}
	for _, cid := range g.childrenOf[id] {
		g.snapshotSubtree(cid)
	}
}

func (g *Graph) startEdgeDrag(nodeID string, ev *core.MouseEvent) {
	g.interaction = isDraggingEdge
	g.edgeFromID = nodeID
	wp := g.ScreenToWorld(ev.Pos)
	g.edgePreviewWorld = pointF{X: float64(wp.X), Y: float64(wp.Y)}
	dispatch.CaptureMouse(g)
}

func (g *Graph) startNodeResize(nodeID string, ev *core.MouseEvent) {
	n := g.nodeIdx[nodeID]
	if n == nil {
		return
	}
	g.interaction = isResizingNode
	g.resizeNodeID = nodeID
	g.resizeStartScreen = ev.Pos
	g.resizeNodeOrigW = n.W
	g.resizeNodeOrigH = n.H
	dispatch.CaptureMouse(g)
}

func (g *Graph) handleMouseMove(ev *core.MouseMoveEvent) {
	g.syncAccess()
	switch g.interaction {
	case isPanning:
		dx := float64(ev.Pos.X - g.panStartScreen.X)
		dy := float64(ev.Pos.Y - g.panStartScreen.Y)
		zoom := g.Zoom
		if zoom == 0 {
			zoom = 1
		}
		g.PanX = g.panOriginX - dx/zoom
		g.PanY = g.panOriginY - dy/zoom
		g.relayout()
	case isDraggingNodes:
		// Click-vs-drag: sub-threshold jitter (a press that never
		// really moves) must not touch positions or routes.
		if render.AbsInt(ev.Pos.X-g.dragStartScreen.X) <= nodeDragThreshold() &&
			render.AbsInt(ev.Pos.Y-g.dragStartScreen.Y) <= nodeDragThreshold() {
			break
		}
		g.dragMoved = true
		wp := g.ScreenToWorld(ev.Pos)
		dx := wp.X - int(g.dragStartWorld.X)
		dy := wp.Y - int(g.dragStartWorld.Y)
		moved := make([]string, 0, len(g.dragSnapshot))
		for id, start := range g.dragSnapshot {
			n := g.nodeIdx[id]
			if n == nil {
				continue
			}
			n.X = start.X + dx
			n.Y = start.Y + dy
			moved = append(moved, id)
		}
		g.invalidateRoutesFor(moved)
		g.relayout()
	case isRubberBand:
		wp := g.ScreenToWorld(ev.Pos)
		g.rubberCurWorld = pointF{X: float64(wp.X), Y: float64(wp.Y)}
		g.repaintTransient()
	case isDraggingWaypoint:
		// Click-vs-drag, same threshold as nodes: a press that never
		// travels must not publish (subscribers persist these).
		if render.AbsInt(ev.Pos.X-g.dragStartScreen.X) <= nodeDragThreshold() &&
			render.AbsInt(ev.Pos.Y-g.dragStartScreen.Y) <= nodeDragThreshold() {
			break
		}
		g.waypointMoved = true
		e := g.edgeByID(g.waypointEdgeID)
		if e == nil || g.waypointIndex < 0 || g.waypointIndex >= len(e.Waypoints) {
			break
		}
		wp := g.ScreenToWorld(ev.Pos)
		g.MoveEdgeWaypoint(g.waypointEdgeID, g.waypointIndex, wp)
	case isDraggingEdge:
		wp := g.ScreenToWorld(ev.Pos)
		g.edgePreviewWorld = pointF{X: float64(wp.X), Y: float64(wp.Y)}
		g.repaintTransient()
	case isResizingNode:
		n := g.nodeIdx[g.resizeNodeID]
		if n == nil {
			break
		}
		zoom := g.Zoom
		if zoom == 0 {
			zoom = 1
		}
		dx := int(math.Round(float64(ev.Pos.X-g.resizeStartScreen.X) / zoom))
		dy := int(math.Round(float64(ev.Pos.Y-g.resizeStartScreen.Y) / zoom))
		n.W = max(uiInt(60), g.resizeNodeOrigW+dx)
		n.H = max(uiInt(40), g.resizeNodeOrigH+dy)
		g.invalidateRoutesFor([]string{g.resizeNodeID})
		g.relayout()
	}
	// Idle hover tracking: when no other interaction is active,
	// figure out which edge (if any) is under the cursor so
	// drawEdges can highlight it. Skipped during drags/pans so
	// we don't waste cycles or flicker the highlight while the
	// user is focused on something else.
	if g.interaction == isIdle && !g.readOnlyNow() {
		g.updateEdgeHover(ev.Pos)
	}
}

// updateEdgeHover finds the closest cached edge route to the
// cursor (in world coordinates) and updates g.hoverEdgeID if it
// changed. The hit-test tolerance is sized to the zoom level so
// hovering feels equally easy at any magnification. Triggers a
// repaint only on transition — moving along an already-hovered
// edge is a no-op.
func (g *Graph) updateEdgeHover(screenPos render.Point) {
	prev := g.hoverEdgeID
	next := ""
	if len(g.cachedRoutes) > 0 {
		zoom := g.Zoom
		if zoom == 0 {
			zoom = 1
		}
		// 8px-worth of slack in screen space, expressed in world
		// units. Wide enough to grab the line easily, tight enough
		// that nearby edges don't fight for the hover.
		tol := uiPx(8) / zoom
		wp := g.ScreenToWorld(screenPos)
		cur := pointF{X: float64(wp.X), Y: float64(wp.Y)}
		bestDist := tol
		itol := int(tol) + 1
		for _, e := range g.edges {
			// Stubs for hidden endpoints are not hover targets.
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
			// Skip the per-segment distance walk for edges whose world-space
			// bounding box (grown by the hover tolerance) doesn't contain the
			// cursor — on a large diagram that's nearly every edge.
			if b, ok := g.cachedRouteBounds[e.EdgeID]; ok {
				if wp.X < b.X-itol || wp.X > b.Right()+itol ||
					wp.Y < b.Y-itol || wp.Y > b.Bottom()+itol {
					continue
				}
			}
			d := distanceToPolyline(cur, route)
			if d < bestDist {
				bestDist = d
				next = e.EdgeID
			}
		}
	}
	if next != prev {
		g.hoverEdgeID = next
		g.repaintTransient()
	}
}

// polylineScreenBounds returns the integer bounding rect of pts grown by
// margin on every side. Used to viewport-cull an edge before the expensive
// polyline/marker/label draw. pts must be non-empty.
func polylineScreenBounds(pts []pointF, margin int) render.Rect {
	minX, minY := pts[0].X, pts[0].Y
	maxX, maxY := minX, minY
	for _, p := range pts {
		minX, minY = math.Min(minX, p.X), math.Min(minY, p.Y)
		maxX, maxY = math.Max(maxX, p.X), math.Max(maxY, p.Y)
	}
	x := int(math.Floor(minX)) - margin
	y := int(math.Floor(minY)) - margin
	return render.Rect{
		X: x, Y: y,
		W: int(math.Ceil(maxX)) + margin - x,
		H: int(math.Ceil(maxY)) + margin - y,
	}
}

// distanceToPolyline returns the minimum distance from p to any
// segment of route. route must have at least 2 points; callers
// guard against shorter inputs.
func distanceToPolyline(p pointF, route []pointF) float64 {
	min := math.MaxFloat64
	for i := 1; i < len(route); i++ {
		d := render.DistanceToSegment(p.X, p.Y, route[i-1].X, route[i-1].Y, route[i].X, route[i].Y)
		if d < min {
			min = d
		}
	}
	return min
}

// resetInteraction drops whatever gesture is in progress back to idle and
// releases the pointer capture the press took. It commits nothing and changes
// no selection; callers that need the gesture's work done do it before
// calling this.
func (g *Graph) resetInteraction() {
	g.interaction = isIdle
	g.dragSnapshot = map[string]render.Point{}
	g.dragPrimary = map[string]bool{}
	g.dragMoved = false
	g.edgeFromID = ""
	g.waypointEdgeID = ""
	g.waypointIndex = -1
	g.waypointMoved = false
	g.resizeNodeID = ""
	dispatch.ReleaseMouse()
}

func (g *Graph) handleMouseUp(ev *core.MouseEvent) {
	g.syncAccess()
	// A cancelled release ends the gesture without completing it: a touch the
	// browser took over, or a press a pinch claimed. Any interaction state the
	// press started is dropped so the canvas is idle again, but nothing the
	// gesture would have committed happens — no selection change, no click, no
	// rubber-band commit, no edge, no published move. A node already moved or
	// resized by the gesture keeps the position/size it reached, so a pinch
	// that interrupts a drag leaves the node where the finger left it.
	if ev.Canceled {
		g.resetInteraction()
		return
	}
	switch g.interaction {
	case isPanning:
		if ev.Button != g.panButton {
			return
		}
		g.interaction = isIdle
		dispatch.ReleaseMouse()
	case isDraggingNodes:
		if ev.Button != core.MouseButtonLeft {
			return
		}
		// Below-threshold gestures are clicks, not drags: positions are
		// untouched, so there is nothing to reparent and no moves to
		// publish (subscribers persist these — a click must not write).
		if g.dragMoved {
			// Auto-reparent: only nodes the user directly selected are eligible.
			// Descendants pulled in by their ancestor's drag stay attached to
			// the ancestor — we don't want a child to "fall out" of its tenant just
			// because the tenant moved.
			for id := range g.dragPrimary {
				n := g.nodeIdx[id]
				if n == nil {
					continue
				}
				newParent := g.findEnclosingParent(id)
				if newParent != n.ParentID {
					_ = g.SetNodeParent(id, newParent)
				}
			}
			for id := range g.dragSnapshot {
				n := g.nodeIdx[id]
				if n == nil {
					continue
				}
				g.nodeMoved.Publish(NodeMoveEvent{NodeID: id, X: n.X, Y: n.Y})
			}
		}
		g.dragSnapshot = map[string]render.Point{}
		g.dragPrimary = map[string]bool{}
		g.dragMoved = false
		g.interaction = isIdle
		dispatch.ReleaseMouse()
	case isRubberBand:
		if ev.Button != core.MouseButtonLeft {
			return
		}
		x0 := math.Min(g.rubberStartWorld.X, g.rubberCurWorld.X)
		y0 := math.Min(g.rubberStartWorld.Y, g.rubberCurWorld.Y)
		x1 := math.Max(g.rubberStartWorld.X, g.rubberCurWorld.X)
		y1 := math.Max(g.rubberStartWorld.Y, g.rubberCurWorld.Y)
		rect := render.Rect{X: int(x0), Y: int(y0), W: int(x1 - x0), H: int(y1 - y0)}
		changed := false
		for _, n := range g.nodes {
			if n.Hidden {
				continue
			}
			nw, nh := nodeSize(n)
			nr := render.Rect{X: n.X, Y: n.Y, W: nw, H: nh}
			if !nr.Intersect(rect).IsEmpty() {
				if !n.Selected {
					n.Selected = true
					changed = true
				}
			}
		}
		g.interaction = isIdle
		dispatch.ReleaseMouse()
		if changed {
			g.fireSelectionChanged()
			g.Repaint()
		} else {
			g.repaintTransient()
		}
	case isDraggingEdge:
		if ev.Button != core.MouseButtonLeft {
			return
		}
		wp := g.ScreenToWorld(ev.Pos)
		targetID := ""
		for _, n := range g.nodes {
			if n.Hidden {
				continue
			}
			nw, nh := nodeSize(n)
			nr := render.Rect{X: n.X, Y: n.Y, W: nw, H: nh}
			if nr.Contains(wp.X, wp.Y) {
				targetID = n.NodeID
				break
			}
		}
		if targetID != "" && targetID != g.edgeFromID {
			accept := true
			if g.OnEdgeCreated != nil {
				accept = g.OnEdgeCreated(g.edgeFromID, targetID)
			}
			if accept {
				// Interactively-created edges default to a directed arrow at
				// the target — the most common case for "I'm pointing this
				// over there." Callers can mutate the returned edge or use
				// AddEdge directly for other shapes.
				_ = g.AddEdge(&GraphEdge{
					FromID:       g.edgeFromID,
					ToID:         targetID,
					Style:        EdgeStraight,
					TargetMarker: MarkerArrow,
				})
			}
		}
		g.edgeFromID = ""
		g.interaction = isIdle
		dispatch.ReleaseMouse()
		g.repaintTransient()
	case isDraggingWaypoint:
		if ev.Button != core.MouseButtonLeft {
			return
		}
		// Below-threshold presses are clicks, not drags: the point
		// never moved, so there is nothing to publish (subscribers
		// persist these — a click must not write).
		if g.waypointMoved {
			if e := g.edgeByID(g.waypointEdgeID); e != nil {
				g.publishWaypoints(e)
			}
		}
		g.waypointEdgeID = ""
		g.waypointIndex = -1
		g.waypointMoved = false
		g.interaction = isIdle
		dispatch.ReleaseMouse()
		g.Repaint()
	case isResizingNode:
		if ev.Button != core.MouseButtonLeft {
			return
		}
		n := g.nodeIdx[g.resizeNodeID]
		if n != nil {
			g.nodeResized.Publish(NodeResizeEvent{NodeID: g.resizeNodeID, W: n.W, H: n.H})
		}
		g.resizeNodeID = ""
		g.interaction = isIdle
		dispatch.ReleaseMouse()
	}
}

func (g *Graph) handleWheel(ev *core.WheelEvent) {
	g.syncAccess()
	// Kept on raw ReadOnly on purpose: a figure set through SetReadOnly
	// leaves the wheel to the page, but an ancestor's AccessRead still
	// allows pinch/wheel/pan zoom (see the plan: those stay available
	// at read); the effective check belongs in syncAccess, not here.
	if g.ReadOnly || ev.DY == 0 {
		return
	}
	cursor := pointF{X: float64(ev.Pos.X), Y: float64(ev.Pos.Y)}
	worldBefore := g.screenToWorldF(cursor)
	newZoom := g.Zoom * (1 + 0.1*ev.DY)
	if newZoom < g.MinZoom {
		newZoom = g.MinZoom
	}
	if newZoom > g.MaxZoom {
		newZoom = g.MaxZoom
	}
	g.Zoom = newZoom
	worldAfter := g.screenToWorldF(cursor)
	g.PanX += worldBefore.X - worldAfter.X
	g.PanY += worldBefore.Y - worldAfter.Y
	g.relayout()
	ev.Handled = true
}

// handlePinch applies one frame of a two-finger pinch: scale the viewport about
// the fingers' midpoint, then follow the midpoint's movement. It mirrors
// handleWheel's anchor zoom (the world point under ev.Center stays fixed) and
// ScrollBy's finger pan (the content tracks the fingers), so a pinch over the
// canvas feels like the same gesture as a wheel zoom plus a drag.
func (g *Graph) handlePinch(ev *core.PinchEvent) {
	g.syncAccess()
	// A zero scale (the source lost the previous finger distance) means "no
	// scaling this frame", not "zoom to nothing"; a zero zoom is likewise read
	// as 1, so the world conversion below never divides by zero.
	scale := ev.Scale
	if scale == 0 {
		scale = 1
	}
	zoom := g.Zoom
	if zoom == 0 {
		zoom = 1
	}
	if scale != 1 {
		center := pointF{X: float64(ev.Center.X), Y: float64(ev.Center.Y)}
		worldBefore := g.screenToWorldF(center)
		newZoom := zoom * scale
		if newZoom < g.MinZoom {
			newZoom = g.MinZoom
		}
		if newZoom > g.MaxZoom {
			newZoom = g.MaxZoom
		}
		g.Zoom = newZoom
		worldAfter := g.screenToWorldF(center)
		g.PanX += worldBefore.X - worldAfter.X
		g.PanY += worldBefore.Y - worldAfter.Y
	}
	// Pan follows the fingers, so the content moves with them: screen x is
	// (world x − PanX) × Zoom, so a rightward midpoint move subtracts from
	// PanX. Pan is in whole screen pixels; the zoom converts them to the world
	// units PanX is stored in.
	g.PanX -= float64(ev.Pan.X) / zoom
	g.PanY -= float64(ev.Pan.Y) / zoom
	g.relayout()
	ev.Handled = true
}

func (g *Graph) handleKeyDown(ev *core.KeyEvent) {
	g.syncAccess()
	// Delete/Backspace are intentionally NOT bound to node deletion: nodes
	// often host text-editing widgets (editable card titles, field rows),
	// where those keys must reach the focused editor. Node removal goes
	// through an explicit affordance on the node's chrome instead.
	switch ev.Key {
	case core.KeyEscape:
		if g.interaction == isResizingNode {
			// Restore original dimensions and cancel.
			if n := g.nodeIdx[g.resizeNodeID]; n != nil {
				n.W = g.resizeNodeOrigW
				n.H = g.resizeNodeOrigH
			}
			g.resizeNodeID = ""
			g.interaction = isIdle
			dispatch.ReleaseMouse()
			g.relayout()
		}
		if g.interaction == isDraggingEdge || g.interaction == isRubberBand {
			g.interaction = isIdle
			g.edgeFromID = ""
			dispatch.ReleaseMouse()
			g.repaintTransient()
			ev.Handled = true
		}
	}
}
