# Tree — Events

What a Tree's events carry and which publisher reports what.

Widget overview: [index.md](index.md).

## Row identity on the wire

Single-row events carry `RowActivated{Key, Label, Texts, Node}` — one
constructor (`rowSnapshot`), shared by `Activated`, `RowClicked`, and the
`Row` half of `RowActionEvent`. `Key` is the `DataSource` key (`""` in
static mode); `Node.Record` is the field-keyed payload wires project
from. Multiplexed signals split via `Case` (`RowAction` guards on `Col`,
hands the handler `Row`), so per-source wires share the `RowActivated`
signature. `DeleteRow(RowActivated)` takes the same snapshot.

`SelectionChanged` is the deliberate exception: it delivers the primary
`*TreeNode` and the full set is read via `SelectedNodes()` at execution
time. Bulk seams stay payload-free for the same reason — `DeleteSelected()`
is nullary and reads the live selection, `SubscribeSelectionCountChanged`
carries only the size. Never persist visible-row indices (rebuilt every
refresh) or `*TreeNode` pointers (cleared by `SetRoot`/reload) across
frames; source keys are the stable identity, and static trees have none
(`Key == ""`), which is why bulk reads live state instead of key lists.

## Change signals

`SubscribeRowsChanged(fn func(RowsChanged))` is the one change publisher.
`RowsChanged{Kind, Key, Level, Node}` has `Kind` of `RowsInserted`,
`RowsUpdated`, `RowsDeleted` or `RowsReloaded`; `Level` is the zero-based
nesting depth. A static tree publishes it after each mutation it performs
(draft commit, grid edit commit, delete). A source-backed tree publishes it
after each source `Change` it applies, so a mutation made through the tree
surfaces when the source reports it and a failed write publishes nothing; a
whole-tree reload carries `Key ""` and no `Node`.

The row-lifecycle hooks are publishers, never callback fields:
`SubscribeExpand` / `SubscribeCollapse` / `SubscribeNodeToggle` for
expand/collapse, `SubscribeSortChanged` for header sorts,
`SubscribeGridExit` for cursor moves off the grid, `SubscribeRowDrop`
(set `ev.Accepted`) for foreign drops, `SubscribeReload` /
`SubscribeUpdate` / `SubscribeCreate` for the data-binding seams, and
the `SubscribeDesigner*` family for authoring affordances. Selection and
activation publish through `SubscribeSelectionChanged` and
`SubscribeActivated` (read `ev.Node`); removals and grid mutations
publish through `SubscribeRowsChanged` (`RowsDeleted`, `RowsUpdated`,
`RowsInserted`); filter changes publish through
`SubscribeFilterChanged`. Row reorder and drop publish
`SubscribeDesignerRowMoved` and `SubscribeRowDrop` (`tree_dnd.go`).

Drop feedback paints one signal per rect: a reparent drop washes the target row
and outlines it, except on a selected row, where the wash alone shows over the
selection fill; the dragged-row slot and the column-reorder wash are fill-only.

`SubscribeQueryChanged(fn func(TreeQuery))` fires once after a person or the
host changes the filter, the sort or the filter logic. It is a catalog signal
(`QueryChanged`), so a page can wire it in its designed file. So are the events
of a Tree whose rows a person arranges: `NodeToggle`, `RowMoved`, `CellEdited`,
`RowDrop` and `RowMenu`. The methods and events named `Designer…` are the same ones
under their first names.
