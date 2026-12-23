# Tree — Row actions

Where a row's actions show, and when they fold into one menu.

Widget overview: [index.md](index.md).

## Row actions overflow

`Tree.ActionsOverflow` (`ActionsOverflowNever` / `ActionsOverflowNarrow` / `ActionsOverflowAlways`)
decides whether a Tree's action columns stay as one button per action or fold
into a single trailing `⋮` column. An action column is one whose `CellType`
is `"action"`, or whose `CellTemplate` is a Button: it carries no row value,
only a control that fires `RowAction{Col}`.

- `ActionsOverflowNever` (default) keeps every action column as authored.
- `ActionsOverflowNarrow` folds when the granted width is smaller than the data
  columns' minimum widths plus the action columns' natural widths, and
  re-decides on every `Layout`, so widening the Tree unfolds them.
- `ActionsOverflowAlways` always folds: the dense setting.

The fit rule is content-driven, not tier-driven (see
[Breakpoints](../../../breakpoints.md)): folding shrinks the grid, but
never the number the decision compares the grant against — the decision reads
each data column at its minimum plus each action column at its natural width
(header or widest cell, whichever is larger), unfolded. When folded, the last
action column hosts the kebab and every other folded action column collapses
to zero width; the kebab is the Icon variant of Button (the same composition
ButtonGroup's `CollapseToMenu` uses for its overflow) and its menu lists the
row's actions by label — the button's own text, else the column title, else
`"Action"`. Picking one publishes the `RowAction{Col}` the unfolded button
would have, through `FireRowAction`, so every wire that listens to the button
listens to the menu. An action whose button is hidden or disabled is left out
of the menu, and a row with no action to offer draws no kebab: no dead
controls. On a `Deletable` Tree the menu ends with `Delete`, which does what
the row's trash does.

## Revealing row actions

`Tree.ActionsReveal` (`ActionsRevealAlways` / `ActionsRevealOnHover`, a
Feature) decides where a row's actions show. A row's actions are one group, in
column order: each action column's cell (or the folded `⋮` when
`ActionsOverflow` folds them), then the `Deletable` trash.

- `ActionsRevealAlways` (default) gives every action column its width and
  draws its buttons on every row. The `Deletable` trash keeps a reserved
  trailing slot (`Space(7)`, 28px at the default unit) and shows on the
  hovered row. The slot comes out of the width the columns share, for the
  header and the body alike, so every column — an action column last
  included — has the same edges in both and nothing in it is cropped. Under
  Always an action column's title reads as clutter beside its icons: set
  `HideTitle` on it.
- `ActionsRevealOnHover` gives action columns **zero width**: they leave
  `Measure`, paint no header title, and the data columns take the width back.
  The trash reserves nothing either (the designer's header "+ Add column"
  still keeps its slot; the rows' fill runs under it). The group shows only on
  the row under the pointer, the row holding the visible keyboard cursor, a
  row one of whose actions holds focus, and the row whose actions menu is
  open; every other row draws no action and offers none to the dispatcher.

**Placement.** By default the group floats at the row's trailing edge: each
widget at its natural size, vertically centred, `Space(1)` apart, its right
edge at the row's right edge less the scrollbar gutter and `Space(2)`. A
column with `TreeColumn.ActionsAnchor` places it instead: on the shown row the
actions replace that column's cell (the date swapped for the actions),
right-aligned in the column. The first anchored column wins and an action
column cannot anchor. An anchor column narrower than the group keeps the
group's right edge and lets it run left over the neighbouring cells. Under
Always the anchor is ignored. On the last data column the anchor's right edge
is the row's trailing edge, so the placement matches the unanchored one and
only the replaced cell differs, which shows only when the group is narrower
than the column.

**Scrim.** Covered cells are drawn and only covered: the group sits on an
opaque scrim (its rect plus `Space(2)` either side) with a `Space(8)` fade to
its left, from the scrim colour at alpha 0 to the scrim colour. The scrim is
the row's own wash — its base fill (Surface, SurfaceLow on a zebra row, its
`RowFill` over that) with the row's state layer applied, selected over hover —
and under On hover the row paints its wash as that same resolved colour, so
the overlay shows no seam.

The row draw and `Children` read one predicate, so an action is drawn exactly
when it can be hovered, clicked or focused, and the shown row's group is a
child after every cell, so a press over it reaches the action and not the cell
underneath. Hidden-by-reveal is not hidden-by-host: the actions menu still
lists a hidden row's actions.

**Keyboard.** `Shift+F10` opens the keyboard-cursor row's actions menu in
either mode — anchored at the row's `⋮` when folded, else at its last action
(the trash counts) — listing the row's actions by label and `Delete` on a
`Deletable` Tree; picking one fires `RowAction{Col}` for that row. The row
stays shown while its menu is open. A row with no actions opens nothing.

glimmer has no pointer-kind signal, so **choose Always where there is no
hover** (touch): On hover's actions would otherwise be reachable only by
keyboard.
