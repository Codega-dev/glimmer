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
`NewList` are the flat/single-column presets; `TableFromSlice` / `ListFromSlice`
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

## Levels

`ChainedSource` serves a tree whose depths are different tables (users, then
memberships, then a role): each `ChainLevel` fetches its own table, scoped to
the parent row, and owns its columns, its row kind and its optional `Insert` /
`Update` / `Delete` mutators. A level without a mutator is read-only, and the
tree hides the affordance that could not commit. Specified in
[levels.md](levels.md).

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

A cell built from `Designer.CellDropdownFor` sorts by the text it shows, not by
`Texts` or `Record`: the option label matching the value, else `Display`, else
the raw value. A committed pick in the sort column re-places the row at once,
with no reload. When the sort is pushed to a `SortingSource`, the source owns
the order and the host's reload re-places the row. The host's `CellDropdownFor`
must reflect the committed value by the time `UpdateCell` returns, and is called
once per row per in-memory sort pass, so it must be cheap. A dropdown that is
`Disabled` or carries no `Options` renders a read-only `Label` showing its
current text rather than an inert dropdown, rebuilt by the host's rerun of
`CellDropdownFor` once options land.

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
[GanttBar](../../display/gantt-bar/index.md)). The variants are
[Gantt](gantt.md), [GanttCompact](gantt-compact.md),
[GanttPortfolio](gantt-portfolio.md) and, for a chart shown in a page rather
than worked in, [GanttFigure](gantt-figure.md). The timeline column is the whole
column: a bar sits at its date's offset from the column's left edge, wherever
the column has scrolled to.

**The scale.** `GanttTimescale` maps times to x and draws the header. Position
follows the wall clock of the times the caller gives, never elapsed time, so a
zone that changes its clock inside the range moves no bar and a calendar day is
always one day wide. Every option below is off by default; a chart that uses
none draws as it always did.

- `SubDay` lets the header use minute and hour cells, the finest whose labels
  fit. Tasks position by fractional days regardless. `GanttFitTimescale(start,
  end, width)` builds a sub-day scale for a range of 30 minutes to many years,
  and `scale.Fit(start, end, width)` refits any scale, keeping its options.
- `Tick` fixes the lower header cells (`GanttInterval{Count: 2, Unit:
  GanttUnitDay}`); cells restart at the next larger unit, and weeks start on
  Monday. `TickFormat` is a Go time layout for their labels. A label that does
  not fit its cell is not drawn, so two never overlap. `TickLabel` writes the
  labels itself (for a format a Go layout cannot spell) and wins over
  `TickFormat`; `WeekStartsOn` sets the day week cells begin on (Monday by
  default); `NoHeader` leaves the date header blank for a chart with no date.
- `Exclude` (`GanttExclusion`) shades days: `Weekends` (with `WeekendDays` to
  say which), `Weekdays`, `Dates` and a `Rule func(day time.Time) bool`. Shading
  runs the full height of the timeline, behind the bars.

**The overlay.** `GanttOverlayConfig` draws what crosses rows. A dependency arrow
whose plain elbow would run through a label beside a bar leaves from the bottom of
its bar instead. Beside the
dependency `Edges`, `ShowToday` and `ShowBoundary` it has `Today` (the date of
the today line and the "now" lateness is judged against; zero reads the clock),
`Markers` (a vertical line with an optional label, `GanttMarker`, on a chip in the
first row where it covers nothing),
`CriticalTasks` (rows critical whatever their dependencies, beside the computed
`Critical` path; a Record with `GanttRecordCritical` is one too), `HideLate`,
`Labels` (`GanttLabelName`, `GanttLabelTimes`, `GanttLabelNone`) and `Tips`
(a tooltip with the task's name and dates). `TodayColor`, `TodayWidth` and
`TodaySolid` dress the today line (the warning tone, one pixel, dashed, by
default), and `BottomAxis` repeats the date header as a band under the rows of
a read-only figure. Times of day appear in labels,
tooltips and the grid only for a task that has one (`GanttTaskHasTime`).

A bar or milestone narrower than a pixel is drawn as a short mark at its time,
and `GanttBar.HitRect` is never narrower than `Space(3)`; `SubscribeClicked`
fires on a press and release on it.

**A figure.** `BuildGanttFigure(id, tasks, options)` returns the Tree for a chart
shown as a document figure:

```go
tasks := []*inputs.GanttTask{
	{ID: "dev", Title: "Development", Start: &from, End: &to, Children: []*inputs.GanttTask{
		{ID: "api", Title: "Service API", Start: &from, End: &mid, Critical: true},
	}},
}
fig := inputs.BuildGanttFigure("fig", tasks, inputs.GanttFigureOptions{
	Exclude: &inputs.GanttExclusion{Weekends: true},
	Markers: []inputs.GanttMarker{{At: demo, Label: "Demo"}},
})
fig.SubscribeRowClicked(func(ev inputs.RowActivated) { open(string(ev.Key)) })
```

A task's `Look` dresses its bar (`GanttLookActive` outlines it, `GanttLookDone`
fills it in a quiet grey with a check mark; a milestone is hollow or grey), and
`Unplaced`, the reason a task has no dates, keeps its row with a "not placed"
mark and the reason as its tooltip. `Cover` lists dates the timeline must reach
beyond the tasks' own, and `TickLabel`, `WeekStartsOn`, `TodayColor`,
`TodayWidth`, `TodaySolid` and `BottomAxis` pass through to the scale and the
overlay. `Tree.RowPointer(key)` shows the pointer cursor over a row it accepts,
for rows that follow a link when clicked. A parent row is a bracket even when
its children all fall on one day. The [diagram view](../../../diagrams/gantt-view.md)
builds on all of it.

It is `ReadOnly` (set with `SetReadOnly`; nothing edits, sorts, filters,
selects, drags or answers the keyboard, and a press on a row still reports
through `SubscribeRowClicked`), every section is expanded, and `TimelineFit`
spans the tasks' own date range across whatever width the Tree is offered, so
it never scrolls sideways or inside. It measures to the width on offer and to
its rows' height. At a narrow width the task names wrap onto more lines and
the timeline shortens, each held to a floor wide enough to read.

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
