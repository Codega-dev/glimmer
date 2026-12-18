# Graph

Part of `graphs` — package overview: [../index.md](../index.md).

DAG node/edge editor canvas.

**Variants:**

- [`Standard`](standard.md) — 50-unit grid, edge labels always shown (the resting
  look). Shows every field in the inspector.
- [`Dense`](dense.md) — a finer 25-unit grid and edge labels only on hover, for a
  canvas with many nodes and edges. The inspector narrows to `Fill`, `ShowGrid`
  and `EdgesVisible`.

Each variant pins `GridSpacing` and `EdgeLabelsOnHover`; `EdgesVisible` is a
per-instance view toggle.

With `EdgeLabelsOnHover` on, an edge shows its labels only while it is hovered.
On a device where hover is unavailable (touch), the labels of every edge
touching a selected node show instead, so selecting a node reveals its edges'
labels.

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
