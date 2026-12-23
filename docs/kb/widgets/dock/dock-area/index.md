# DockArea

Part of `dock` — package overview: [../index.md](../index.md).

The top-level dock container — the workspace root. `NewDockArea(id)`.

It owns a tree whose internal nodes are `Splitter`s and whose leaves are
`DockGroup`s, plus a list of `FloatingFrame`s that overlay the main tree. The
root is either a single group or a splitter whose children are themselves groups
or splitters, recursively.

**Variants:** [`Standard`](../../containers/dock-area/standard.md) — tabbed groups split by draggable sashes,
with panels that tear off into floating frames (the resting look). It is the only
variant: the area paints nothing itself, and a `Dense` look would need the tab
strip's fixed height (inside `DockGroup`) to become a field first.

**Use when:** building a multi-panel workspace. `AddPanel` attaches a panel
(creating a default group on the first add); `Move` shuffles a panel between
groups and is what keeps the two structural invariants — **every panel has exactly
one host group**, and an emptied group collapses so its parent splitter is replaced
by its surviving sibling (the tree never carries a placeholder). `panels` indexes
every panel by ID for O(1) lookup during a drop.

**Drag and drop:** each `DockGroup` is both a `dnd.DropTarget` and a
`dnd.DragSource` for the `application/x-glimmer-dock-panel` MIME. Pressing on
a tab arms a drag carrying that tab's panel ID with the tab itself as the
cursor ghost; pressing anywhere else (the content area, an empty strip)
cancels, so clicks and content drags are unaffected. Dropping onto another
group's centre merges the panel into its tabs; dropping on an edge splits the
target into a `Splitter` — both paths go through `DockArea.Move`, which is
also what collapses the drained source group. Covered by
`dock/dock_dnd_test.go`, which drives a real tab → other-group gesture
through `testutil.RunGesture` and asserts the panel moved and the cue stayed
visible on every active frame.
