# Tree — Levels

How a ChainedSource serves a tree whose depths are different tables.

Widget overview: [index.md](index.md).

## Levels

`ChainedSource` serves a tree whose depths are different tables (users, then
memberships, then a role): each `ChainLevel` fetches its own table, scoped to
the parent row through `parent.Record` link fields. Each level also owns:

- **Columns.** `ChainLevel.Columns` lists the level's fields in column order;
  position `i` feeds shared column slot `i` (dotted paths like `group.name`
  resolve through nested records). A level with fewer fields leaves trailing
  cells blank, and a field the row lacks is blank, never an error. The source
  projects the row (`Texts`, the shared columns' `Field` keys, `Label`) and
  drops any `Cells` the level built for its own projection, so the tree reads
  each depth through its own mapping.
- **Kinds.** With `Tree.RowKinds` unset, the depth chip and the "Add {kind}…"
  draft take the level `Name`s (a source opts in by implementing
  `LevelNames() []string`); an explicit `RowKinds` wins.
- **Mutators.** `Insert`, `Update` and `Delete` are optional per level.
  `ChainedSource` implements `RowMutator` and `HierarchicalInserter` by
  dispatching on the level of the target row (an insert goes to the level below
  its parent; a root insert to level 0). `Insert` receives the parent `Row` so
  the foreign key can be filled; `Update`/`Delete` receive the raw (unprefixed)
  key. A success publishes `ChangeInsert` (the new row), `ChangeUpdate`, or, for
  a delete, `ChangeReload` of the parent.
- **Delivery.** `Fetch` runs on a worker goroutine, and a mutator may finish on
  one. Both wait for `Poll`, which `Tree.Update` calls each frame, so nothing
  touches the tree off the UI goroutine. Code that pages a `ChainedSource`
  without a widget must call `Poll` itself.
- **The read-only rule.** A level without the function refuses with
  `ErrLevelReadOnly`, and the source answers `CanInsertChild(parent)` false so
  the tree hides its Add affordance while the draft would land under that
  depth. No dead controls: nothing is drawn that cannot commit.
