# Graph

Part of `graphs` — package overview: [../index.md](../index.md).

DAG node/edge editor canvas.

**Variants:**

- [`Standard`](../../display/graph/standard.md) — 50-unit grid, edge labels always shown (the resting
  look). Shows every field in the inspector.
- [`Dense`](../../display/graph/dense.md) — a finer 25-unit grid and edge labels only on hover, for a
  canvas with many nodes and edges. The inspector narrows to `Fill`, `ShowGrid`
  and `EdgesVisible`.

- [`Figure`](../../display/graph/figure.md) — a read-only diagram for display (see
  [Figure](#figure-read-only-display) below). Pins `ReadOnly`, `FitWidth`,
  `ShowGrid=false` and `EdgeLabelsOnHover=false`.

Standard and Dense pin `GridSpacing` and `EdgeLabelsOnHover`; `EdgesVisible` is a
per-instance view toggle.

With `EdgeLabelsOnHover` on, an edge shows its labels only while it is hovered.
On a device where hover is unavailable (touch), the labels of every edge
touching a selected node show instead, so selecting a node reveals its edges'
labels.

## Figure (read-only display)

`ReadOnly` turns a graph into a figure. A reader cannot select, drag, resize or
delete a node, draw an edge, or grab a waypoint, and the canvas is not
focusable. The wheel is not taken, so the page scrolls over the figure. A
figure wider than its embed pans by left- or middle-drag (and by touch), and
only horizontally. Programmatic edits (`AddNode`, `SetNodePosition`, ...) still
work: the host builds the figure that way. Use `SetReadOnly(bool)` rather than
writing the field, so focus and any in-flight gesture follow.

`FitWidth` sizes the graph to its content instead of the fixed 400x300:

- `Measure` returns the content bounds (nodes, container chrome, routed edges,
  edge labels, plus a margin) at `zoom = min(1, MaxW / contentW)`. The figure
  is never scaled up.
- The zoom never drops below **0.5**. A figure wider than that keeps 0.5, is
  as wide as its container, and pans horizontally inside it.
- There is no height cap: the whole diagram shows at full height. (The
  200-480 px clamp belongs to the editable embed, not to figures.)
- `Layout` applies the zoom and the pan: content that fits is centred, and
  content that overflows starts at its left edge.

The two flags are independent catalog fields; the editable Graph leaves both
off and behaves as before.

## Routes from the host

A host that lays out its own diagram can route it too. `GraphEdge.Route` is the line an edge draws, in world units from
box to box, and `GraphEdge.LabelAt` the point its label is centred on. The router leaves such an edge alone and does not
steer the others round it, so a host that sets them does so for every edge, and again when a node moves. Each end still
slides onto its node's outline. `GraphNode.ChromeW` and `ChromeH` are the least size of a group's chrome, for a group that
edges run through beside its members. `GraphNode.HeaderX` moves a group's header to the right of its left padding, for an edge that
comes down there. Without them everything is as it was: the [C4 view](../../../diagrams/c4-view.md) uses
the first three and the [architecture view](../../../diagrams/architecture-view.md) all of them.

`Graph.AuditRoutes` counts what a picture shows, whoever routed it: labels on lines, boxes, group borders, other labels and
their own arrowheads, and lines on titles or alongside each other, up to a node they share.

## Edge widgets

`AddEdgeWidget` anchors a live widget (typically a `ButtonGroup` of outcome
and gate affordances) to a parametric point of an edge route. The widget
tracks re-routes for free: its rect recomputes from the live cached route
every frame, and removing the edge cascades to its widgets.

Edge frames live in **world space**, exactly like node frames: the hosted
widget lays out at its native size (world px, measured once at attach and
cached) and the frame composites it scaled by the graph's `Zoom`, so the
adornment holds a fixed size relative to the nodes it sits beside — bigger
when zoomed in, smaller when zoomed out, like the cards. Hit-testing bridges
through the frame's cursor transform, so clicks, hovers, drags and drops
reach the hosted controls at any zoom. No host has to write `IconSize`,
`Gap`, or zoom arithmetic to keep badges in proportion.

- **`Clearance`** (world px) seats the frame clear of its endpoints. With
  `Clearance > 0` the graph resolves the frame's centre deterministically
  from the live route: walking from `T` toward the target to the first
  point clearing the inflated source rect, then back toward the source if
  the target rect is overlapped — the route midpoint when a short edge
  cannot satisfy both ends. Frames resolve in sorted ID order and each
  later frame also clears every earlier frame on the same (from, to) pair,
  so parallel moves never stack their badges. `Clearance == 0` keeps the
  legacy placement centred on the route point at `T`.
- **Invalidation:** the native size is cached — the steady-state draw path
  never re-measures. A host that changes a hosted widget's natural size
  (e.g. flipping a `ButtonGroup` from horizontal to vertical) calls
  `InvalidateEdgeWidgetSize(id)` so the next pass re-measures, re-lays
  out, and re-seats the frame. This is the edge-widget sibling of
  `InvalidateNodeSize`.

<!-- seeded from the catalog summary; not yet written up -->
