# Node graph

The `graphs` package provides `Graph`, a 2D canvas that hosts arbitrary glimmer
widgets as **nodes** connected by directed **edges**, with pan, zoom, selection,
drag-to-reorder, and hierarchical containment. It is the foundation for the UML
diagram widget and for app-specific views like flow graphs.

This is a **node/relationship graph**, not a chart. If you want a data
visualization, see [Charts](../charts/index.md).

[Widget reference](index.md) · [../index.md](../index.md)

## Graph

Construct with `NewGraph(id)` (defaults: zoom 1, grid spacing 50, zoom range
0.2–4). The canvas is focusable so Delete/Escape work after a click, and it
stretches to fill its parent.

### Nodes

A `GraphNode` wraps any `core.Widget` into a positioned, selectable element at
world coordinates `(X, Y)` with size `(W, H)` (0 falls back to the widget's
measured size). Add and manage nodes with `AddNode`, `RemoveNode` (cascade-removes
descendants and incident edges), `SetNodeWidget`, `SetNodePosition` /
`SetNodePositions`, and `Node(id)`.

Notable node fields:

- `ParentID` — hierarchical containment. A node with a parent renders inside the
  parent's auto-expanded chrome and moves with it; this is what UML "Package"
  notation and figma-style groups are built on. Auto-reparent on drag keeps it in
  sync.
- `FixedChrome` — pins a container's boundary to its declared size (a
  user-resizable tenant) rather than auto-expanding to enclose children.
- `Container` — a group with or without members: an empty one draws its chrome
  around its header, where a node with no members is its widget alone.
- `ChromeFill` / `ChromeStroke` (`theme.ColorValue`) and `ChromeDash` — override
  the colours of a group's chrome, and draw its outline dashed (a subgraph's
  `style`). Unset keeps the theme's translucent surface and hairline.
- `Frameless` — a group that only keeps its members together: no chrome, its
  header is a single point, and `AutoArrangeNested` reserves no header row for
  it (it still pads its members). `Divided` draws a dashed divider between a node
  and the previous `Divided` sibling, across the gap between them (a diagram's
  concurrency regions); it runs on to the parent's frame when the host made that larger with `ChromeW`. `Phantom` reserves room in the layout and is nothing else:
  it draws nothing and is no obstacle to an edge or a label, and it is left out of
  its group's chrome and of the diagram's bounds.
- **A group's title** is an obstacle: routes go round the header text at the top
  left of a group's chrome, and so do labels, where a route round it exists. The
  chrome around the members stays open canvas an edge may cross.
  `AuditRoutes` counts a line through a title (`RoutesOnGroupTitles`), and two edge
  ends whose markers draw over each other (`MarkersOnMarkers`).
- `Selected` / `Active` — selection chrome vs. a distinct edit-focus accent
  border.
- `ZBack` — paints the node behind its siblings (used for containment
  backgrounds).
- `RenderScale` — supersamples the node's offscreen buffer so rich nodes stay
  sharp when zoomed in.

### Edges

A `GraphEdge` connects two nodes by ID (`FromID` → `ToID`). Add with `AddEdge`
(auto-assigns an ID if blank), remove with `RemoveEdge`. Edges carry rich
styling, motivated by diagramming:

- **`Style`** — `EdgeStraight`, `EdgeOrthogonal` (single right-angle bend),
  `EdgeManhattan` (two bends routed through the midline gap — best for trees and
  sitemaps), or `EdgeBezier`.
- **`SourceMarker` / `TargetMarker`** — `MarkerArrow`, `MarkerOpenTriangle`,
  `MarkerFilledTriangle`, `MarkerOpenDiamond`, `MarkerFilledDiamond` (the UML
  relationship vocabulary), plus the diagram markers `MarkerOpenArrow` (async
  head), `MarkerCross`, `MarkerCircle`, `MarkerLollipop` and the ER
  cardinalities `MarkerOne`, `MarkerZeroOrOne`, `MarkerOneOrMore`,
  `MarkerZeroOrMore`. Each marker asks the router for `markerInset` of
  headroom and draws the stretch of line it cuts away, so a hollow ring never
  leaves a gap.
  The triangles, diamonds, lollipop and cardinalities are wide, so two edges
  that end on one side of a node have their ports spread until the markers
  clear one another (`spreadWideMarkerPorts`). Edges that run straight and side
  by side have no lane to slide, so a graph with a cardinality marker asks the
  router to fan such lines out by a marker's width; a graph with none routes as
  it always did. A mid label also keeps off the boxes the cardinality markers
  draw in. Edges paint in passes (every line, then every label, then every marker),
  so a later edge's line never paints over an earlier label and the backing of a
  label on a short last stretch never hides a head. Labels keep a small gap from
  one another (`AuditRoutes` counts two closer than it in `LabelsOnLabels`), prefer
  a spot that does not cover a bend of their own route, and, among spots equally
  clear of other labels, lines and nodes, one clear of their own arrowheads; a
  clear arrowhead never outweighs clearing another label or line.
  Every pixel length of an edge (the head's size, the stroke, a dash, a label's
  margin, a self-loop's reach, the distance routes keep from one another) is
  written for UI scale 1 and drawn at `render.UIScale()` times that, with the
  zoom on top as before, so a graph on paper (scale 3) or on a dense screen is
  the graph at scale 1 enlarged. `MarkerExtent` and `SelfLoopExtent` give the
  room a layout leaves for a head and a loop at the scale it is built at. The
  pointer's reach (hover over an edge, a waypoint's handle, how far a press
  travels before it is a drag) scales too.
- **`Line`** — `LineSolid`, `LineDashed`, `LineDotted`.
- **`Label` / `SourceLabel` / `TargetLabel`** — text at the midpoint and near
  each endpoint (typical home for multiplicity strings like `0..*`). `Label`
  may span several lines separated by `\n`.
- **`Color`** — the line and the markers at its ends; unset keeps the theme's
  edge and arrowhead tones.
- **`LabelPlacement`** — `LabelAbove` (the default) sits the label above the
  midpoint; `LabelOnLine` centres it on the route over a rectangle in the
  canvas colour, as Mermaid draws flowchart labels. A self-loop leaves the right
  side of its node `SelfLoopReach` out, and its label goes beside the outer leg.
- **Edges that join the same two nodes** run side by side. Two that cross on the
  way have their ports swapped (`uncrossPartners`), and three or more straight
  ones with on-line labels move apart until a label between two lines fits
  (`spreadLabelledBundles`), where the nodes are wide enough.
- **`LabelColor`** — a `theme.ColorValue` for all three labels; unset keeps the
  theme's edge-label colour. Bind a token, or author a literal.

- **`EdgeStraight`** skips the router and draws solid, as authored. With
  `FromAnchor` / `ToAnchor` it runs from the anchor row on the side facing the
  other node (a sequence diagram's level messages); one anchored end makes the
  other face it at its midpoint.
- **Self-loops** (`FromID == ToID`, any style) are a rectangular loop out of the
  right side and back, 30 units out, spanning the two anchor rows when anchors
  resolve (otherwise a quarter of the height above and below the centre, never
  less than 14 units). `FromSide` moves the loop to another side.
- **`Hidden`** keeps an edge in the model and in `AutoArrange` but never draws,
  routes or hover-tests it (Mermaid's `~~~`). Set it before `AddEdge`.
- **`FromSide` / `ToSide`** (`EdgeSideTop`, `Right`, `Bottom`, `Left`) pin an
  end to a named side: the side's midpoint, or the anchor's row on left and
  right. Routed edges leave and enter outward; the unnamed end is chosen as
  usual.
- **`Outliner`** is an optional interface on a node's widget
  (`Outline(b render.Rect) [][2]float64`, a closed polygon beside
  `RowAnchorer`). Each routed or straight end moves along its last segment onto
  the outline, so an arrow touches a diamond or a circle, not its box.

![Edge markers](../../../shots/graph-edge-markers.png)
![Edge labels](../../../shots/graph-edge-labels.png)
![Direct edges](../../../shots/graph-direct-edges.png)
![Nested groups](../../../shots/graph-nested-groups.png)

`EdgesVisible` toggles whether committed edges draw at all. (In v1, edges are not
individually hit-testable — remove by ID; markers and labels are decoration.)

### Viewport, layout, and events

- **Viewport:** `SetPan`, `SetZoom`, `ZoomToFit(padding)`, and the
  `WorldToScreen` / `ScreenToWorld` transforms for overlays. `ShowGrid` /
  `GridSpacing` control the background grid.
- **Auto-layout:** `AutoArrange(layered.Options)` / `AutoLayout()` assign positions
  via a layered Sugiyama algorithm (`github.com/ricochet2200/ariadne/layered`) — good for the dozens-of-nodes UML and
  flow workloads it targets — and publish each move so a persistence layer can
  save the result.
- **Nested auto-layout:** `AutoArrangeNested(NestedArrange)` arranges a graph
  with groups. Each group's members (member groups stand in as single boxes the
  size of their own arranged chrome) are one layered problem in that group's
  direction, solved bottom-up and then placed top-down, so a group's chrome
  encloses its members and sits clear of every unrelated node. An edge across a
  group boundary is lifted to the sibling ancestors at each level, and an edge
  that ends on a group takes part where that group is a member.
  `Direction` is the top level's (`ArrangeTB`, `ArrangeBT`, `ArrangeLR`,
  `ArrangeRL`; BT and RL are the top-down and left-to-right results mirrored),
  and `GroupDirection` overrides it for one group and the groups inside it that
  name none. `Base` carries the layered tuning, and `Base.Pinned` keeps nodes
  put (a pinned group keeps its subtree; free nodes are not moved clear of
  it). `FixedChrome` nodes are not groups here. A graph with no groups arranges
  top-down exactly as `AutoArrange` does; left-to-right measures boxes the right
  way round, which `AutoArrange`'s does not.
- **Edges and groups:** an edge into or out of a group meets the group's chrome,
  not its header box, and follows the chrome as members move.
- **Signals:** subscribe to `SubscribeNodeMoved`, `SubscribeNodeResized`,
  `SubscribeNodeRemoved`, `SubscribeEdgeRemoved`, `SubscribeNodeReparented`,
  `SubscribeSelectionChanged`, `SubscribeNodeContextMenu` (right-click), and
  `SubscribeNodeActivated` (double-click, or a click on a hidden node's ghost
  pill). The one decision hook stays a function field:
  `OnEdgeCreated(from, to) bool`, which can veto a new edge.

Interaction is built in: left-drag rubber-bands a selection, dragging a node (or
a selected subtree) moves it, dragging from a port handle creates an edge,
middle-drag pans, and the wheel zooms.

For display rather than editing, use the **Figure** variant (`ReadOnly` +
`FitWidth`): no editing gestures, the wheel scrolls the page, and the diagram
fits the available width without scaling up (floor 0.5, then horizontal pan).
See [Graph](graph/index.md#figure-read-only-display).

**Use when:** you're showing entities and the relationships between them — UML,
flowcharts, dependency graphs, sitemaps, node editors. Subclass or compose it
when you need a domain-specific graph; the UML package is the worked example.

## Not yet written up

These widgets have a page seeded from the catalog summary; the prose
is still to be written.

- **[Graph](graph/index.md)** — DAG node/edge editor canvas.
