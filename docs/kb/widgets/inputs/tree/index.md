# Tree

Part of `inputs` — package overview: [../index.md](../index.md).

A multi-column hierarchical data grid. `NewTree(id)`.

**Variants (`TreeVariant`):**
- `TreeGrid` (default) — hierarchical: rows nest with expand/collapse carets (MUI DataGrid).
- `TreeTable` — flat multi-column grid, no carets, root hidden (MUI Table); build via `NewTable(id)`.
- `TreeList` — flat single-column list, one stretch column, no header (MUI List); build via `NewList(id)`.

**Use when:** displaying tabular or nested data. Tree is rich — key capabilities:
per-column layout via `TreeColumn` (`Sizing` — Auto / Content / Fixed / Stretch
— plus `Flex`, `MinWidth`, `MaxWidth`, `Sortable`, `Resizable`, `Align`,
`FilterKind`, `ValueIcons`, `TextParts`); a `CellFor` builder for arbitrary cell widgets
(or `SetCellFor` for the single-column List); row selection; inline cell editing;
column header menus; and a pluggable `DataSource` for windowed, async,
change-notifying data (vs. the eager `Root`/`Children` mode). `NewTable` and
`NewList` are the constructors for the flat/single-column shapes; `TableFromSlice` / `ListFromSlice`
build one over a typed `SliceSource[T]`.

## Data sources

A tree with no source renders its eager `Root`/`Children` node graph.
`SetSource` switches it to a `DataSource` (`data.PagedSource[Row]` plus
`Columns()`): windowed async pages, change broadcasts, and selection
preserved by stable row keys across reloads. Three kinds exist:

- **`SliceSource[T]`** — in-memory items with `Key`/`Row` shapers (and an
  optional `Kids` hierarchy walker). Mutators publish deltas; bulk edits go
  through `Reload()`.
- **`FuncSource[T]`** — rows computed on demand by a `Fetch` function.
  `Reload()` re-invokes it, so polling or invalidation-driven data needs no
  manual rebinding.
- **Query sources** — server-backed lists (e.g. a host's GraphQL source);
  the framework defines only the interface, backends live with consumers.
  `FilterSource` wraps any source with row clauses.

Prefer a source over hand-built nodes for anything that reloads, pages, or
shares row identity across frames; keep the static graph for fixed chrome.

## Scrolling

`OverflowY` defaults to `OverflowDefault` (NewTree) and resolves at call time
through `EffectiveOverflowY()`: `OverflowAuto` when the author bounded the
Tree's height — a vertical stretch weight above zero, or a max height hint
above zero (a fixed height, where min = max, counts) — and `OverflowVisible`
otherwise. A height-bounded Tree keeps its granted height, scrolls its rows
internally under a pinned header, and reserves the scrollbar gutter while
Auto. A content-sized Tree (no bound) does not scroll: it measures to its full
content and its container must scroll or grow. Set `OverflowY` explicitly to
override the default — an owner that drives `ScrollY` itself (a dropdown list,
a print half) sets `OverflowVisible`. This differs from Container's rule,
which resolves Default only for a fixed size.

`OverflowX` also defaults to `OverflowDefault` (NewTree) and resolves at
call time through `EffectiveOverflowX()`: `OverflowAuto` for a derived
axis. Columns shrink to their minimums first, and the Tree scrolls
sideways only when they still do not fit — `FrozenCols` pins the leading
columns to the left edge while the rest scroll. Unlike an explicit
`OverflowAuto` or `OverflowScroll`, the default reserves no room for the
horizontal bar until it shows, while an explicit Auto or Scroll always
reserves it; `Measure` adds the gutter exactly when `Layout` at the same
width shows the bar. An owner that drives `ScrollX` itself (a dropdown
list, a print half) sets `OverflowX` to `OverflowVisible`. The two axes
are independent: each scrolls, is driven by hand, or is Visible on its
own, so a caller may drive `ScrollY` under a Visible Y axis while X
scrolls by default.

A derived X axis absorbs sideways overflow only down to an intrinsic
floor: the floor of its first or frozen column, plus its lead (caret,
indent, selection slot) and any vertical gutter, bounded by the
natural width and at least 8px. The floor is published as `Hints.Min.W`
by `Measure` (the way `Container` does), so `ClampSize` re-applies it
and a parent layout clamps a stretch child at it instead of collapsing
the Tree under a tight constraint. A Tree whose column floors really do
not fit the width it is given still measures at that width, shows the
horizontal bar, and scrolls its last column into view.

## Dimmed rows

`Row.Dimmed` (`TreeNode.Dimmed`) draws the Tree's own label and text-parts
cells in `OnSurfaceVariant`. Unlike `Disabled` the row stays selectable.
`Disabled` and a non-zero `RowTextColor` outrank it; host-supplied cells keep
their own styling.

## Column-0 lead

Column 0 reserves, per row, the handle gutter, the selection checkbox slot
(`SelectionCheckbox` and `SelectionCheckboxOnHover` reserve it identically;
the on-hover style only hides boxes until they are useful, see
[selection.md](selection.md#selection-styles)), one
indent step per level and the caret slot, in that order and separated by
`cellPad`, so leaf and caret rows share one content X. The drag grip paints
flush with its gutter's trailing edge, so the grip→content gap is the cell
inset too. `SuppressHierarchy` hides caret and indent (flat tables);
`SuppressCaret` keeps the indent but drops the caret slot together with the
pad that separated it, its paint and its hit-testing (groups that never
collapse). `Col0LeadPx(depth)` is a row's full content offset including the
cell inset, beside `IndentStepPx` / `RowHeightPx`, for embedders seating
chrome under a column-0 row.

## Row heights

A row hugs its content: text cells (`*Label`) get the row padding on both
sides; control cells (any other widget, per row or from `CellFor`) add
exactly their own height, since a control carries its own padding. A
composed cell counts as a control, so it pads itself. A cell with
horizontal stretch fills its column rather than hugging its natural width.

Measure reports the height at the constraint width (the natural width when
unbounded), before or after any Layout.

## Dates and times

A read-only default cell whose value detects as a time (`timefmt.Detect`)
shows the adaptive local form (`timefmt.Auto`: `3:04 PM` today,
`Nov 12, 3:04 PM` this year, `Nov 12, 2025` otherwise) instead of raw ISO;
editable and grid-edit cells show the same form but edit and commit the raw
value, while filtering and sorting keep the raw value. Specified in
[times.md](times.md).

## Row identity on the wire

Single-row events carry `RowActivated{Key, Label, Texts, Node}`; `Key` is the
`DataSource` key and the stable identity (`""` in a static tree). Never keep a
visible-row index or a `*TreeNode` across frames. Specified in
[events.md](events.md#row-identity-on-the-wire).

## Levels

`ChainedSource` serves a tree whose depths are different tables (users, then
memberships, then a role): each `ChainLevel` fetches its own table, scoped to
the parent row, and owns its columns, its row kind and its optional `Insert` /
`Update` / `Delete` mutators. A level without a mutator is read-only, and the
tree hides the affordance that could not commit. Specified in
[levels.md](levels.md).

## Change signals

`SubscribeRowsChanged` is the one change publisher, and every row-lifecycle
hook is a `Subscribe*` publisher, never a callback field. The full list, and
what a drop paints, is in [events.md](events.md#change-signals).

## Cell templates

`TreeColumn.CellTemplate{Widget, Props}` declares the catalog widget a column
renders in every cell and maps that widget's registered fields to row fields,
so a designed file needs no Go for the cell. An authored `Tree.CellFor` still
wins, an unknown `Widget` renders the plain text cell, and a widget signal the
Tree can surface publishes `RowAction` with the column's index. Specified in
[cell-templates.md](cell-templates.md).

## Value icons

`TreeColumn.ValueIcons` (`ValueIcon{Value, Icon}` pairs) draws a cell whose
display text matches an entry, ignoring case, as that icon alone, with the
value as its hover text; anything unmatched stays text, and sorting,
filtering and copying keep reading the value. With
`ValueStyle: ValueStyleChip` every non-empty value is a toned status chip
instead (an unmapped value a neutral chip of the raw text). Specified in
[value-icons.md](value-icons.md).

## Row icon

`TreeColumn.RowIcon` (`bool`) — when true, this column's ValueIcons mark the
row: the column's own cells draw as plain text (their `ValueStyle` is not
consulted), and the first matching ValueIcons entry supplies the row's
column-0 leading icon inked by the entry's Tone (tones only; `Color` is
ignored). `ToneNeutral` keeps today's text-colour tint. A row whose value
matches no entry, or an entry with an empty `Icon`, keeps `node.Icon`
exactly as today. Only the first column with `RowIcon` counts; `RowIcon` on
column 0 itself puts the icon before its own text.

Documented beside the ValueIcons text on the tree kb page.

| Column property | Effect |
|---|---|
| `RowIcon: true` | Cells read as plain text; first matching ValueIcons entry gives row's leading icon inked by entry's Tone |
| `RowIcon: true` on column 0 | Column-0 cell gets its own text plus the leading icon |
| `ValueIcons` with empty `Icon` | Keeps `node.Icon` as today's tint |

## Text parts

`TreeColumn.TextParts` (`TextPart{Field, Style, Separator}` runs) shows
several row fields on one line in one column, each in its own text role
(Body, Strong, Muted, Caption): a bold subject then a muted snippet. Runs
sit `Space(2)` apart, or `Space(1)` either side of a separator. The leading
runs keep their natural width and the last run ellipsizes. Sorting,
filtering and copying keep reading the column's `Field`. Parts rank under
`CellFor` and `CellTemplate` and over `ValueIcons`. Specified in
[text-parts.md](text-parts.md).

## Column alignment

`TreeColumn.Align` defaults to `ColumnAlignAuto`, which right-aligns number
columns (`CellType` "number" / "NumberInput", or a plain cell whose
`ValueKind` is "number" / "currency" or whose `Editor` is `EditNumber`) and
left-aligns the rest; an explicit `ColumnAlignLeft`, `Center` or `Right`
always wins. `TreeColumn.EffectiveAlign` is the resolved value the body,
header title, totals and column menu all read, and a right-aligned header
draws its sort caret on the title's leading side.

## Column titles and widths

A column is never narrower than its title on one line in the body's face. The
title is drawn in a larger one, so a long title can end in "…". With
`WrapHeader` (set by the Embedded variant) a title wraps at its spaces and the
header grows, and the column is wide enough for the title's longest word as it
is drawn. `FitColumns` hands the widths to the host: it gets the shared width,
the least width of each column and the width that shows its title on one line.

## Totals row

`ShowTotals` (a Feature) adds a one-row band directly under the body, above
the pagination and insert-draft bands, whose cells show each column's
`TreeColumn.Aggregate` (`AggregateSum` / `Count` / `Average` / `Min` /
`Max`) aligned to the column and formatted through its formatter, with
`TotalsLabel` ("Total") in the first column without an aggregate. The values
reduce every top-level row the table lists under its current rules — through
an `AggregatingSource` when the source can, otherwise only once the complete
root level is loaded, with a placeholder until then — never a loaded page.
Specified in [totals.md](totals.md).

## Empty state

An empty Tree can fill its body with an
[EmptyState](../../display/empty-state/index.md) (icon, title, hint and one
action) instead of a blank body. `EmptyIcon`, `EmptyTitle`, `EmptyHint` and
`EmptyAction` configure it, and clicking the button publishes the
`EmptyAction` signal. It shows only when `EmptyTitle` is set and the data,
fully loaded and unfiltered, has no rows. Specified in
[empty-state.md](empty-state.md).

## Row actions overflow

`Tree.ActionsOverflow` (`ActionsOverflowNever` / `ActionsOverflowNarrow` /
`ActionsOverflowAlways`) decides whether a Tree's action columns stay as one
button per action or fold into a single trailing `⋮` column whose menu lists
the row's actions. Picking a menu item publishes the same `RowAction{Col}` the
button would. Specified in
[row-actions.md](row-actions.md#row-actions-overflow).

## Revealing row actions

`Tree.ActionsReveal` (`ActionsRevealAlways` / `ActionsRevealOnHover`, a
Feature) decides where a row's actions show: on every row, or only on the row
under the pointer, the keyboard-cursor row, a row with a focused action and
the row whose actions menu is open. `Shift+F10` opens the cursor row's actions
menu in either mode. Choose Always where there is no hover (touch).

Touch rule: a finger cannot hover, so when `core.HoverAvailable()` reports no
hover the `OnHover` mode reveals the selected rows' floating action groups on
those rows too, and the `Deletable` trash of a selected row shows in its own
reserved slot (`ActionsRevealAlways`) instead of only the hovered row's.
Showing every row's actions on touch is deliberately not the answer: it costs
table width. The tap that selects the row lays its trash out and hit-tests it,
so the control is never dead; a tap on the trailing slot of an unselected row
only selects that row. Specified
in [row-actions.md](row-actions.md#revealing-row-actions).

## Selection

A multi-select Tree (`Selection = SelectionMulti`) carries its own bulk
actions in the top band (an "N selected" count, clear, `Delete (N)`, and an
`Edit (N)` panel over the columns' dropdowns — a declared Choice `Editor`
joins with no host hook) and follows the
 standard list interactions (click, Primary+click, Shift ranges, checkbox
 ranges, keyboard cursor, select-all). Both are specified in
 [selection.md](selection.md).

## Editing

A column is editable if and only if its `Editor.Kind` is not `EditNone`;
`Tree.Editable` only edits the row label of a tree with no declared columns.
Specified in [editing.md](editing.md).

## Dropdown cells and sorting

A dropdown cell sorts by the text it shows, not by `Texts` or `Record`.
Specified in [editing.md](editing.md#dropdown-cells-and-sorting).

## Top band

The controls band and the rule under it: [top-band.md](top-band.md).

## Query value

`TreeQuery` holds a Tree's filter and sort as one value keyed by column
field; `Query()`/`SetQuery` read and apply it atomically, and
`EncodeTreeQuery`/`DecodeTreeQuery` persist it as canonical JSON. Named
views over it — saved filters with a host-owned store, private or shared
with a host-named audience, read-only where the host says so, a per-viewer
default and a picker in the filter bar — are specified in
[query.md](query.md#saved-filters). A Kanban hosts them too.
A background store's answers are
applied on the next frame through `Tree.Update`; while a write is in
flight the snapshot reads `Busy`, and the save and delete popovers wait for
the store and show its error in place.

## Filtering a hierarchy

A filter on a hierarchy keeps every match plus its ancestors (context rows,
not counted by `FilteredCount`); a collapsed row hiding matches draws
expanded while a rule is active without writing `Expanded`. Specified in
[filtering.md](filtering.md).

## Gantt

A Tree is a Gantt chart when one column is the timeline: `SetupGantt(scale,
rows, padDays, width)` appends that column, freezes the grid columns beside it
and builds a `GanttBar` per row from the row's `Record` (see
[GanttBar](../../display/gantt-bar/index.md)). `GanttTimescale` maps times to x
and draws the date header, `GanttOverlayConfig` draws what crosses rows
(dependency arrows, the today line, markers), and `BuildGanttFigure` returns a
read-only chart for a document. The variants are [Gantt](gantt.md),
[GanttCompact](gantt-compact.md), [GanttPortfolio](gantt-portfolio.md) and
[GanttFigure](gantt-figure.md). Specified in [timeline.md](timeline.md).

## Frameless

`Frameless` skips the Tree's own outer background fill and border. A Tree
inside a paper that already draws a frame (a Card, an Outlined or a visibly
Filled Container) drops its own frame automatically; `Frameless = true`
forces the frame off, and `Frameless = false` means automatic. Frameless
changes paint only, not measure or layout.

## Saved properties in the catalog

Every property a page saves is a catalog field under its Go name (see
[How a catalog field is saved](../../../glimmer-files-and-catalog.md#how-a-catalog-field-is-saved)).
Besides the fields above, the Tree's catalog lists `RowKinds`,
`AcceptedRowTypes`, `GridEdit`, `ReorderableColumns`, `RowDragAlways`,
`ShowColumnAlign`, `ShowColumnType`, `SortColumn`, `SortDir`,
`SuppressCaret`, `TimelineCol`, `TimelineScale`, `GanttOverlay`,
`TimelineFit` and `ReadOnly` (Features); and `CellPad`, `CellTruncate`, `IndentGuides` and
`MinimalChrome` (Style). `CellBorder`, `CellBorderColor` and `CellGap` live
on the `TreeCell` child kind.

`inputs.TreeCatalogFields(tree)` and `inputs.TreeCellSpecs(tree)` return
these lists with every closure reading the `*Tree` through `tree`, so a
widget that embeds a Tree (`files.FileExplorer`) lists the same declarations
rather than a copy.
