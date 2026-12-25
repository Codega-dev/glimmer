package graphs

import (
	"image/color"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// EdgeStyle selects the polyline shape used to render an edge.
type EdgeStyle int

const (
	EdgeStraight EdgeStyle = iota
	// EdgeOrthogonal routes via a single right-angle bend on the dominant
	// axis (|dx|≥|dy| → horizontal-first). The bend lands on the target's
	// centerline, so the polyline can pass through other nodes when one
	// sits between the endpoints. Prefer EdgeManhattan when the layout has
	// well-defined channels between source and target columns/rows.
	EdgeOrthogonal
	EdgeBezier
	// EdgeManhattan routes via two right-angle bends so the perpendicular
	// segment sits in the midline between the two rects rather than on a
	// node's centerline. This keeps the polyline in the gap between
	// source and target rather than passing through intervening nodes —
	// the right shape for tree- and sitemap-style diagrams where every
	// arrow exits the parent's side and enters the child's opposite side.
	// Always horizontal-first: source's right (or left if target is to
	// the left) → midX → midX → target's opposite side. Use a different
	// style when sources and targets share the same column.
	EdgeManhattan
)

// EdgeMarker selects the decoration drawn at an edge endpoint. UML and
// diagramming use cases motivate the variety: arrows for directed
// associations, triangles for inheritance/realization, diamonds for
// aggregation/composition.
type EdgeMarker int

const (
	MarkerNone           EdgeMarker = iota
	MarkerArrow                     // → directed association
	MarkerOpenTriangle              // ▷ inheritance / generalization
	MarkerFilledTriangle            // ▶ alt for emphasis
	MarkerOpenDiamond               // ◇ aggregation
	MarkerFilledDiamond             // ◆ composition
	// The markers below were added for diagram rendering. They append to the
	// enum so every existing value keeps its number.
	MarkerOpenArrow  // async / open head: two strokes, no fill
	MarkerCross      // lost message / cross end
	MarkerCircle     // filled circle end
	MarkerLollipop   // hollow ball on a stem (provided interface)
	MarkerOne        // exactly one (ER)
	MarkerZeroOrOne  // zero or one (ER)
	MarkerOneOrMore  // one or more, crow's foot (ER)
	MarkerZeroOrMore // zero or more, crow's foot (ER)
)

// EdgeLabelPlacement selects where an edge's Label sits relative to its route.
type EdgeLabelPlacement int

const (
	// LabelAbove draws the label just above the midpoint, the original look.
	// It is the zero value, so edges that never set a placement are unchanged.
	LabelAbove EdgeLabelPlacement = iota
	// LabelOnLine centres the label on the route over a backing rectangle in
	// the canvas colour, the way Mermaid draws flowchart edge labels.
	LabelOnLine
)

// LineStyle selects how the polyline is rasterised. Dashed and dotted are
// used for UML's realization (dashed + open triangle) and dependency
// (dashed + arrow) relationships.
type LineStyle int

const (
	LineSolid LineStyle = iota
	LineDashed
	LineDotted
)

// GraphNode wraps any glimmer widget into a positioned, selectable element.
// World coordinates are stored as ints to match Rect; the renderer applies
// the Graph's pan/zoom transform when laying the wrapped widget into screen
// space. UserData is an open hook for subclasses to attach metadata
// (e.g. the host FlowNode info) without forcing API growth.
//
// ParentID enables hierarchical containment: when set to another node's
// NodeID, this node renders inside the parent's auto-expanded chrome and
// moves with the parent on drag. Empty = top-level. Used by UML "Package"
// notation (the tenant model) and figma-style groups.
type GraphNode struct {
	NodeID   string
	Widget   core.Widget
	X, Y     int
	W, H     int // 0 falls back to Widget.Measure
	Selected bool
	// Active marks the node as the current edit/focus target. The frame draws an
	// accent border (distinct from selection chrome, and independent of Selected)
	// so a host — e.g. its in-place page editor — can show which frame is
	// being edited.
	Active   bool
	ParentID string
	// FixedChrome pins the containment boundary to the declared W×H rather
	// than auto-expanding to enclose children. Use for manually-resizable
	// tenant containers where the user drags the corner to set the boundary.
	// The node is always treated as a tenant (even when empty) so fresh drops
	// inside the rect acquire it as a parent.
	FixedChrome bool
	// Container makes the node a group with or without members: an empty one
	// draws its chrome around its header, where a node with no members is
	// otherwise its widget alone. A diagram sets it on a scope the text may
	// leave empty.
	Container bool
	// ZBack flags this node as a "background-class" frame (a containment
	// scope, e.g. a tenant boundary). ZBack nodes paint in a separate
	// pass before everything else, so they always sit visually behind
	// non-ZBack siblings regardless of insertion order. Hit-testing is
	// unchanged — clicks still resolve to whichever node is topmost in
	// reverse-insertion order.
	ZBack bool
	// ChromeFill and ChromeStroke override the colours of this node's
	// container chrome (a subgraph's `style` in a diagram). Zero keeps the
	// theme's translucent surface and hairline outline. They apply when the
	// node draws as a group, that is, when it has members, is a Container or is
	// FixedChrome.
	ChromeFill   theme.ColorValue
	ChromeStroke theme.ColorValue
	// ChromeDash draws the container outline dashed.
	ChromeDash bool
	// Frameless makes a group that only keeps its members together in the
	// layout: it draws no chrome, its header is a single point at the top-left
	// of its members, and AutoArrangeNested reserves no header row or gap for
	// it (it still pads its members, so neighbours keep apart). A frameless
	// node with no members is a point. A diagram uses it to pair a state with
	// its note, and for a concurrency region.
	Frameless bool
	// Phantom reserves room in the layout and is nothing else: it draws
	// nothing, is no obstacle to an edge or a label, and does not count toward
	// its group's chrome or the diagram's bounds. A diagram uses it to hold
	// the free side of a state that has a note on the other, so the state
	// stays centred on its edges.
	Phantom bool
	// Divided draws a dashed divider between this node and the previous
	// Divided sibling that shares its parent, across the gap that separates
	// them, spanning the siblings. It is the line between concurrency regions.
	Divided bool
	// ChromeW and ChromeH are the least size of the chrome a group expands to,
	// in world units; the chrome still grows to hold its members. A host that
	// runs edges through a group beside its members makes room with them. Zero
	// (the default) is the members' extent alone.
	ChromeW, ChromeH int
	// HeaderX is how far a group's header stands to the right of the group's left
	// padding, in world units: a host whose edge comes down beside the left border
	// leaves it room. The node's X is the header's. Zero (the default) is a header
	// at the padding.
	HeaderX int
	// RenderScale enlarges the offscreen buffer the frame composites from.
	// Default 0/1 = no supersampling (innerCache sized to node W×H). Values
	// > 1 lay out the inner widget at (W*RenderScale, H*RenderScale) and
	// composite to screen scaled by Zoom/RenderScale, so zoom-in preserves
	// detail (fewer screen pixels need to be magnified from cache pixels).
	// Memory cost scales as RenderScale². Use for rich nodes (page
	// thumbnails, miniaturized canvases) that need to look sharp at MaxZoom.
	RenderScale int
	// Hidden removes the node's card from what is drawn and hit-tested
	// without removing it from the model: positions, widget state, and
	// edge routes are untouched, so revealing it later is O(1) plus a
	// repaint. The host reads this as a group filter — see SetNodeHidden.
	// Hidden nodes stay in the edge router's obstacle set (their corridors
	// remain valid) and edges incident to exactly one hidden endpoint
	// render as dimmed stubs ending in a ghost pill. Use Label for the
	// pill text; empty falls back to NodeID.
	Hidden bool
	// Label is the display name used for the ghost pill when Hidden is
	// true. Hosts showing renamed content (e.g. a table card whose header
	// no longer matches its stable NodeID) keep this current; empty
	// falls back to NodeID.
	Label    string
	UserData any
}

// GraphEdge connects two nodes by ID. Color and Width override the theme
// defaults when non-zero; Color is the line's and its markers'. UserData mirrors GraphNode.UserData.
//
// SourceMarker / TargetMarker decorate the endpoints (default MarkerNone).
// Line picks solid / dashed / dotted. Label renders near the polyline
// midpoint; SourceLabel / TargetLabel render near each endpoint and are
// typical homes for multiplicity strings ("1", "0..*").
type GraphEdge struct {
	EdgeID       string
	FromID       string
	ToID         string
	Style        EdgeStyle
	Color        *color.RGBA
	Width        int
	SourceMarker EdgeMarker
	TargetMarker EdgeMarker
	Line         LineStyle
	Label        string
	SourceLabel  string
	TargetLabel  string
	// LabelPlacement positions Label (LabelAbove by default). Label may hold
	// several lines separated by "\n"; they stack, each centred.
	LabelPlacement EdgeLabelPlacement
	// LabelColor overrides the label text colour; the zero value keeps the
	// theme's edge-label colour. It colours Label, SourceLabel and TargetLabel.
	LabelColor theme.ColorValue
	// EndLabelsClear draws SourceLabel and TargetLabel beside their own end of
	// the line, clear of it, of the marker, of every node, of other edges and
	// of other labels, on whichever side has room. The zero value keeps the
	// original placement, a fixed step in from the end.
	EndLabelsClear bool
	UserData       any
	// Route, when it has two points or more, is the line the edge draws, in
	// world units from the source's box to the target's: the host's own route.
	// The router leaves such an edge alone and does not steer the others round
	// it, so a host that sets it routes every edge of the diagram, and sets it
	// again when a node moves. Each end still slides onto its node's outline.
	Route []render.Point
	// LabelAt, when set, is the world point Label is centred on; nil lets the
	// graph find a clear place on the line. It goes with Route.
	LabelAt *render.Point
	// FromAnchor / ToAnchor name an interior attachment point on
	// the corresponding node's widget. When set, the router asks
	// the widget (via RowAnchorer) for the screen Y of that
	// anchor and forces the endpoint to that Y on the node's
	// left/right side, instead of using the bounding-box
	// midpoint. Empty strings preserve the legacy midpoint
	// behaviour. The intended consumer is ER-style cards where
	// each FK column should originate the edge from its own row,
	// so two FKs to the same parent are visually distinct.
	FromAnchor string
	ToAnchor   string
	// ExactDst pins the route's tip exactly at the destination
	// endpoint: the router skips its endpoint fan-out for this
	// edge, so several ExactDst edges into one anchor stack
	// their arrowheads instead of spreading into adjacent ports.
	// The ER consumer sets this on FK edges sharing a target
	// anchor ("id") — one stacked arrow reads better than a fan
	// — while arrivals from opposite sides stay distinct arrows
	// that merely share a tip. Edges without it keep the legacy
	// fan-out, which labelled workflow transitions rely on.
	ExactDst bool
	// Hidden keeps the edge in the model, and in everything that reads the
	// model (AutoArrange still separates its endpoints), but never draws,
	// routes or hover-tests it. Mermaid's invisible link (~~~) is this. Set it
	// before AddEdge; the router does not revisit an edge after the fact.
	Hidden bool
	// FromSide / ToSide pin the edge's end to a named side of the node
	// (EdgeSideAuto, the zero value, lets the router choose). The routed
	// styles leave or enter through that side's midpoint, or the anchor's Y on
	// the left and right sides when FromAnchor / ToAnchor resolves; a straight
	// edge ends there. On a self-loop FromSide picks the side the loop leaves
	// from (right by default).
	FromSide EdgeSide
	ToSide   EdgeSide
	// Waypoints are hand-placed routing points in world coordinates,
	// in source-to-destination order. A non-empty list chains the
	// avoid router leg-by-leg through each point (see routeAvoidEdges);
	// when a leg is unsolvable the edge falls back to its plain route
	// and the points are kept for when the obstruction moves away.
	// Empty means fully automatic routing. Managed via Set/Add/Move/
	// RemoveEdgeWaypoint (and cleared by AutoArrange); mutate only
	// through those so the route cache and subscribers stay coherent.
	Waypoints []render.Point
}

// EdgeSide names one side of a node for GraphEdge.FromSide and ToSide.
type EdgeSide int

// EdgeSide values. The zero value leaves the choice to the router.
const (
	EdgeSideAuto EdgeSide = iota
	EdgeSideTop
	EdgeSideRight
	EdgeSideBottom
	EdgeSideLeft
)

// rectSide maps s to the internal side; ok is false for EdgeSideAuto and
// out-of-range values.
func (s EdgeSide) rectSide() (rectSide, bool) {
	switch s {
	case EdgeSideTop:
		return sideTop, true
	case EdgeSideRight:
		return sideRight, true
	case EdgeSideBottom:
		return sideBottom, true
	case EdgeSideLeft:
		return sideLeft, true
	}
	return 0, false
}

// RowAnchorer is an optional interface a GraphNode's widget can
// implement to expose interior attachment points by name. When a
// GraphEdge sets FromAnchor or ToAnchor, the router calls
// AnchorY to resolve the anchor's vertical offset before picking
// endpoint coordinates.
//
// Returned Y is in the widget's OWN coordinate space — i.e.,
// relative to the widget's top-left, in NATIVE pixels (the
// dimensions the widget reports from Measure, which match the
// GraphNode's world W/H). The graph layer adds the node's world
// Y to land in the world coordinate space the router uses; no
// screen-space conversion is involved.
//
// Returning ok=false (anchor unknown, or layout not yet run)
// makes the router fall back to the node's bounding-box midpoint
// for that endpoint — there is no error path, an unresolved
// anchor degrades gracefully to the legacy behaviour.
//
// **invariant:** AnchorY's yLocal is in the implementer's own widget-local
// coordinate space (top-left origin, native pixels), never screen space;
// ok=false means the anchor is unresolved and the caller must fall back.
type RowAnchorer interface {
	AnchorY(anchorID string) (yLocal int, ok bool)
}

type interactionState int

const (
	isIdle interactionState = iota
	isPanning
	isRubberBand
	isDraggingNodes
	isDraggingEdge
	isResizingNode
	isDraggingWaypoint
)

// Visual constants for port-handle rendering. Handles sit fully inside the
// frame so they're hit-tested as part of the frame's bounds — drawing them
// outside would put their hit zone in dispatcher dead space (the frame would
// no longer be the hover target).
const (
	handleSize       = 10
	handleInsetMult  = 2   // distance from frame border to handle centre, in Space multiples
	resizeCornerMult = 3.5 // SE corner hit-target size for FixedChrome resize, in Space multiples

	// defaultContainerPaddingMult is the default GraphContainerPadding: the
	// world-space padding around descendants, in Space multiples.
	defaultContainerPaddingMult = 3
)

// handleInset is the distance from a frame border to its port-handle centre.
func handleInset() int { return theme.Active().Tokens.Space(handleInsetMult) }

// resizeCorner is the SE-corner hit-target size for FixedChrome resize.
func resizeCorner() int { return theme.Active().Tokens.Space(resizeCornerMult) }

// Graph is the canvas widget. Nodes and edges are managed via the
// Add/Remove APIs; positions are world-space (independent of pan/zoom).
//
// **invariant:** nodeIdx mirrors the nodes slice (every node in nodes has
// an entry in nodeIdx, and vice versa); frames holds one graphNodeFrame
// per node for rendering; Zoom is in [MinZoom, MaxZoom] at all times.
type Graph struct {
	*core.BaseWidget

	// containerPaddingMult is the GraphContainerPadding: world-space padding
	// around descendants when auto-sizing a parent node's chrome, in Space
	// multiples. Set with SetGraphContainerPadding.
	containerPaddingMult float64

	// Fill overlays the derived canvas colour; zero follows the theme.
	Fill            theme.ColorValue
	surfaceStyle    *render.Style
	surfaceStyleKey color.RGBA

	nodes   []*GraphNode
	nodeIdx map[string]*GraphNode
	frames  map[string]*graphNodeFrame
	// edgeFrames hosts live widgets anchored to edge routes, keyed by
	// EdgeWidget ID. Repositioned from live routes every draw; an edge's
	// removal cascades to its widgets.
	edgeFrames map[string]*graphEdgeFrame
	edges      []*GraphEdge
	edgeSeq    int
	childrenOf map[string][]string // parent NodeID → ordered child NodeIDs

	// layoutVisited is a reusable scratch set for Layout's node walk. Layout
	// runs on every pan mouse-move (positions shift with the viewport), so a
	// freshly-allocated map each call is per-frame garbage — cheap on desktop,
	// a GC-stutter source under TinyGo/wasm. Reused + cleared instead. Layout
	// is never re-entrant (single-threaded Update/Draw), so one scratch is safe.
	layoutVisited map[string]bool

	// edgePts is a reusable scratch for building an edge's screen-space
	// polyline in drawOneEdge. Edges draw sequentially and each consumes its
	// points before the next overwrites them, so one buffer (grown to the
	// widest route) replaces a per-edge, per-frame allocation.
	edgePts []pointF
	// directScratch holds a direct edge's world line while the router is
	// paused for a drag (see routeScreenPts).
	directScratch []pointF

	// gridDots is a reusable scratch for the visible grid-dot rects, handed to
	// render.DrawFilledRects as a single batched draw. Rebuilt each frame the
	// grid shows (its dots shift with pan/zoom) but never reallocated.
	gridDots []render.Rect

	// Viewport.
	PanX, PanY       float64
	Zoom             float64
	MinZoom, MaxZoom float64

	// Visual.
	ShowGrid    bool
	GridSpacing int
	// EdgeLabelsOnHover hides the mid/end edge labels until their edge is
	// hovered. Default false (labels always draw). Dense diagrams read as
	// pure topology with it on; the hovered edge still paints its halo and
	// its full label, so no information is lost, only deferred. Where hover
	// is unavailable (touch), the labels of every edge touching a selected
	// node draw instead.
	EdgeLabelsOnHover bool
	// EdgesVisible gates whether committed edges are drawn. Default true (set
	// in NewGraph). A display toggle in the spirit of ShowGrid — lets a view
	// hide connectors without removing them from the model. The in-progress
	// edge-drag preview is unaffected.
	EdgesVisible bool

	// Strategy selects the node-placement algorithm AutoArrange and
	// AutoArrangeVisible run: ArrangeDagre (layered, direction-aware — the
	// default) or ArrangeHola (stress, direction-blind — opt in for
	// undirected content). Zero value is ArrangeDagre. Routing and labels
	// are shared by both.
	Strategy ArrangeStrategy

	// OnEdgeCreated is a veto hook — it returns a decision — so it stays a
	// callback field; every other event is a Subscribe* publisher.
	OnEdgeCreated func(fromID, toID string) (accept bool)

	// Publishers — multi-subscriber broadcast signals.
	nodeMoved        core.Publisher[NodeMoveEvent]
	nodeResized      core.Publisher[NodeResizeEvent]
	edgeRemoved      core.Publisher[string]
	edgeWaypoints    core.Publisher[EdgeWaypointsEvent]
	nodeRemoved      core.Publisher[string]
	nodeReparented   core.Publisher[NodeReparentEvent]
	selectionChanged core.Publisher[[]string]
	nodeActivated    core.Publisher[string]
	nodeContextMenu  core.Publisher[NodeContextMenuEvent]

	// Interaction state.
	interaction interactionState
	hoverNodeID string
	// hoverEdgeID is the edge currently under the cursor in the
	// idle interaction state, or "" if none. drawEdges paints
	// hovered edges with a primary-coloured halo on either side
	// of the polyline to indicate it as the interactive target.
	// Updated by handleMouseMove via updateEdgeHover.
	hoverEdgeID     string
	dragSnapshot    map[string]render.Point // node id → world pos at drag start (incl. descendants)
	dragPrimary     map[string]bool         // nodes the user actually selected (eligible for auto-reparent)
	dragStartWorld  pointF
	dragStartScreen render.Point // cursor at drag press, screen px (threshold is zoom-independent)
	dragMoved       bool         // cursor passed the drag threshold this gesture

	panStartScreen         render.Point
	panOriginX, panOriginY float64

	rubberStartWorld pointF
	rubberCurWorld   pointF

	edgeFromID       string
	edgePreviewWorld pointF

	resizeNodeID      string
	resizeStartScreen render.Point
	resizeNodeOrigW   int
	resizeNodeOrigH   int

	// WaypointsEditable gates the waypoint gestures (Alt+click an edge
	// to add a point, drag a handle to move it, double-click a handle
	// to delete it). Off by default so hosts without waypoint
	// persistence (e.g. the workflow page) never grow session-only
	// points a reload would silently drop; the UML page opts in.
	WaypointsEditable bool

	// ReadOnly makes the graph a figure: readers can pan a figure that is
	// wider than its embed, but cannot select, drag, resize, draw edges,
	// grab waypoints or zoom with the wheel (the page scrolls instead).
	// Set it through SetReadOnly so focusability follows; the Figure
	// variant pins it. Programmatic edits (AddNode, SetNodePosition...)
	// still work, because a host builds the figure that way.
	ReadOnly bool
	// FitWidth sizes the graph to its content instead of the fixed 400x300:
	// Measure returns the content bounds scaled by min(1, MaxW/contentW),
	// never below fitMinZoom, and Layout applies that zoom. A figure that
	// is narrower than its container is never scaled up. Below the floor
	// the figure keeps fitMinZoom and pans horizontally.
	FitWidth bool
	// fitAppliedZoom is the zoom applyFit last set (0 before the first fit),
	// so a change of fit zoom resets the horizontal pan to the left edge.
	fitAppliedZoom float64
	// lastReadOnly is the effective read state (ReadOnly or ancestor
	// AccessRead) the graph last acted on; syncAccess compares against it.
	lastReadOnly bool
	// panButton is the mouse button that started the current pan, so mouse
	// up releases on the same button (middle always pans; a ReadOnly graph
	// also pans on left-drag).
	panButton core.MouseButton
	// waypointEdgeID / waypointIndex name the handle under drag while
	// interaction is isDraggingWaypoint; waypointMoved mirrors
	// dragMoved (a press that never travels publishes nothing).
	waypointEdgeID string
	waypointIndex  int
	waypointMoved  bool

	// cachedRoutes holds the most recently computed avoid polylines
	// for every edge, keyed by EdgeID, in WORLD coordinates.
	// drawEdges transforms each point to screen space at render
	// time so pan and zoom are O(1) per frame — they only change
	// the viewport transform, not the routes themselves.
	cachedRoutes map[string][]pointF
	// labelSpotCache is where every mid label drew last, valid while
	// labelSpotKey matches (see edgeLabelSpots). labelSpots is the set the
	// frame in progress draws from, nil while a node drag pauses the router.
	labelSpotCache map[string]labelSpot
	labelSpotKey   uint64
	labelSpots     map[string]labelSpot
	// endSpotCache is where every clear end label drew last, valid while
	// endSpotKey matches (see endLabelSpots); endSpots is the set the frame in
	// progress draws from.
	endSpotCache map[string]endSpot
	endSpotKey   uint64
	endSpots     map[string]endSpot
	// cachedRouteBounds is the world-space bounding box of each cached route,
	// keyed by EdgeID and rebuilt with cachedRoutes. updateEdgeHover uses it to
	// skip the per-segment distance test for edges nowhere near the cursor —
	// on a large diagram most edges are far from any given mouse position.
	cachedRouteBounds map[string]render.Rect
	// ghostRects holds the screen-space pill rect of every hidden boundary
	// node drawn this frame (hidden nodes incident to a visible edge),
	// keyed by NodeID. Rebuilt by the ghost pass of every Draw and read by
	// handleGraphMouseDown for click-to-reveal; cleared at the top of Draw
	// so a filter change never leaves stale hit targets.
	ghostRects map[string]render.Rect
	// routesDirty flags cachedRoutes as stale. Set true by any
	// world-state mutator (AddNode, RemoveNode, edges, position
	// changes, drag, resize); cleared by avoidEdgeRoutes once it
	// rebuilds the cache. NewGraph initialises this to true so the
	// first Draw computes routes from scratch.
	routesDirty bool
	// dirtyNodes names the nodes a position-only change moved since
	// the last route build. avoidEdgeRoutes re-routes just the edges
	// those nodes can have disturbed and merges them into the cache
	// — the drag path marks here instead of flipping routesDirty so
	// each mousemove pays for a handful of edges. Structural changes
	// still flip routesDirty, which subsumes this set (cleared with
	// it after a full rebuild).
	dirtyNodes map[string]bool
	// spineOrder records the layered Spine designation from the last
	// AutoArrange, as a nodeID → position index. Non-empty only for
	// flow diagrams (notably the workflow page) that name their main
	// path. The edge router consults it to enforce the workflow port
	// rule: forward edges leave the bottom and enter the top, backlinks
	// leave and enter the sides, and fan-outs spread along the edge.
	spineOrder map[string]int

	// drawCache holds the rasterised static scene (background, grid, nodes,
	// edges, labels and edge widgets). A repaint that changes only transient
	// overlays — hover highlight, drag ghost, rubber-band selection rectangle
	// — blits this layer instead of re-rendering the diagram.
	drawCache core.SurfaceCache[graphDrawKey]
	// drawGen increments whenever static content may have changed (model
	// mutation through Repaint, or a Layout that moved/resized anything), so
	// the cache key changes while overlay-only repaints leave it alone.
	drawGen uint64
}

// NodeMoveEvent carries the final position of a node after a drag.
type NodeMoveEvent struct {
	NodeID string
	X, Y   int
}

// NodeReparentEvent carries the node and both parent IDs after an auto-reparent.
type NodeReparentEvent struct {
	NodeID, OldParentID, NewParentID string
}

// NodeResizeEvent carries the new dimensions of a FixedChrome node after the
// user finishes dragging its resize corner.
type NodeResizeEvent struct {
	NodeID string
	W, H   int
}

// SubscribeNodeMoved registers fn to be called after a node drag completes.
func (g *Graph) SubscribeNodeMoved(fn func(NodeMoveEvent)) func() {
	return g.nodeMoved.Subscribe(fn)
}

// SubscribeNodeResized registers fn to be called when the user finishes
// resizing a FixedChrome node by dragging its corner handle.
func (g *Graph) SubscribeNodeResized(fn func(NodeResizeEvent)) func() {
	return g.nodeResized.Subscribe(fn)
}

// SubscribeEdgeRemoved registers fn to be called when an edge is removed.
func (g *Graph) SubscribeEdgeRemoved(fn func(edgeID string)) func() {
	return g.edgeRemoved.Subscribe(fn)
}

// EdgeWaypointsEvent carries an edge's full waypoint list after a
// waypoint add, move, delete, or clear. Points is a copy in
// source-to-destination world order; empty means the edge is back to
// fully automatic routing. Subscribers (e.g. a host UMLBinder)
// persist these; silent restores via SetEdgeWaypoints publish nothing.
type EdgeWaypointsEvent struct {
	EdgeID string
	Points []render.Point
}

// SubscribeEdgeWaypointsChanged registers fn to be called after a
// waypoint edit completes (add on click, move on drag release, delete,
// or clear). Drags publish once at release, never per mousemove.
func (g *Graph) SubscribeEdgeWaypointsChanged(fn func(EdgeWaypointsEvent)) func() {
	return g.edgeWaypoints.Subscribe(fn)
}

// SubscribeNodeRemoved registers fn to be called when a node is removed.
func (g *Graph) SubscribeNodeRemoved(fn func(nodeID string)) func() {
	return g.nodeRemoved.Subscribe(fn)
}

// SubscribeNodeReparented registers fn to be called when a node is moved to a new parent.
func (g *Graph) SubscribeNodeReparented(fn func(NodeReparentEvent)) func() {
	return g.nodeReparented.Subscribe(fn)
}

// SubscribeSelectionChanged registers fn to be called when the selection changes.
func (g *Graph) SubscribeSelectionChanged(fn func(nodeIDs []string)) func() {
	return g.selectionChanged.Subscribe(fn)
}
