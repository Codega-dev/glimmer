# Tree — Totals row

A table can show a totals row under its body: each column declares an
aggregate, the row aligns to the columns, and the values come from the
complete data set, never a loaded page.

Widget overview: [index.md](index.md).

## Declaring it

A column declares its reduction with `TreeColumn.Aggregate`
(`ColumnAggregate`); the Tree turns the row on with `ShowTotals` (a
Feature, "Totals row"):

| Aggregate | Shows |
|---|---|
| `AggregateNone` | nothing (the zero value) |
| `AggregateSum` | the sum of the numeric values |
| `AggregateCount` | the number of non-empty values |
| `AggregateAverage` | the mean of the numeric values |
| `AggregateMin` | the smallest numeric value |
| `AggregateMax` | the largest numeric value |

Like `ValueIcons` and `TextParts`, the declaration is compile-time data in the
column literal, so a designed table states it without Go in its sibling:

```go
tt.SetColumns([]inputs.TreeColumn{
	{Title: "Item", Field: "item"},
	{Title: "Qty", Field: "qty", Align: inputs.ColumnAlignRight, Aggregate: inputs.AggregateSum},
	{Title: "Amount", Field: "amount", Align: inputs.ColumnAlignRight, Aggregate: inputs.AggregateSum},
})
tt.ShowTotals = true
```

`TotalsLabel` (a Field, "Totals label", default `"Total"`) is the caption the
row shows in its **first column without an aggregate**; an empty label, or a
table whose every column aggregates, shows none. The row is reserved only
while `ShowTotals` is on and some column aggregates.

## Which rows count

The totals reduce the **top-level rows** the table lists under its current
rules — the root's children, so a parent's children are never counted twice.
Left out:

- rows a filter drops, whichever front-end set it (funnel, chip bar,
  `SetQuery`, a saved filter — see [query.md](query.md));
- context rows that ancestor-keeping lists only because a descendant matches
  ([filtering.md](filtering.md));
- rows `RowVisible` hides;
- subheaders, separators, loading skeletons and the insert draft.

Footer pagination does not narrow the set: the totals cover every page, not
the page on screen.

## Never a partial set

A source-backed Tree holds pages, not the data (see the bound-filter
contract in `inputs/tree_query.go`), and the rule that forbids filtering,
searching or sorting a partial set forbids reducing one too. The values come
from exactly one of three places:

1. **A static Tree** reduces the rows it lists.
2. **An `AggregatingSource`** reduces them itself when it accepts every
   aggregated column (`SupportsAggregate(col, agg)`) and the rows it serves
   are exactly the rows the table lists: no data rule filters in memory, no
   `state.*` rule narrows the list and `RowVisible` hides nothing. The Tree
   calls `Aggregate(col, agg, done)` once per aggregated column and caches the
   answers per request; it asks again when the rules it delegated change or
   the source publishes a change (insert, update, remove or reload). A
   refresh by itself never re-asks. The Tree requests no extra pages for the
   totals in this mode.
3. **Otherwise** the Tree loads the complete root level (the same
   `requestRemaining` walk an in-memory filter uses) and reduces once it
   holds every row.

```go
// AggregatingSource is a DataSource that reduces a column over every row it
// serves under the rules it accepted through SetRules.
type AggregatingSource interface {
	DataSource
	SupportsAggregate(col int, agg ColumnAggregate) bool
	Aggregate(col int, agg ColumnAggregate, done func(value any, err error))
}
```

`done` is called exactly once, on the UI goroutine like a `Page` callback,
and the value covers every row the source serves under the rules it
accepted. It is a number, a string the source formatted itself, or `nil`
when there is nothing to reduce; an error shows the cell empty.

## Placeholder while loading

Until a value is known — the root level still loading, or a delegated answer
still in flight — its cell shows a placeholder bar instead of a number: one
text line tall, `Space(12)` wide (clamped to the cell), placed by the
column's `Align`, in the tone of a loading row (`SurfaceHigh` at
`render.PendingFillOpacity`). At no frame does the row show a number computed
from fewer rows than the table lists.

## The band

The row is a band one single-line row tall, pinned at the bottom of the body
like the other sticky bands. Bottom to top: the insert-draft band (while a
draft is open), the pagination band (`PaginationFooter` on a source), then
the totals band directly under the body. The scrolling body stops above all
of them, so `bodyViewport` is one row shorter while the totals show.

It wears the insert-draft band's treatment: a `SurfaceLow` fill and a 1px
`OutlineVariant` rule along its top, plus the column dividers when
`ColumnDividers` is on. Its cells use the body's column geometry — frozen
columns and the horizontal scroll offset included — and the body's cell
padding, so a value sits exactly where a top-level row's text in that column
sits: `ColumnAlignRight` puts a total flush with the right-aligned numbers
above it.

The cells are composed `Label`s (ids `<tree>-total-<col>` and
`<tree>-total-label`), in the Strong role (`theme.UITextStyleStrong`) in the Tree's text tone,
ellipsizing when the column is too narrow. They are display-only: the
dispatcher never routes to them, and a press on the band selects nothing.

## Formatting

A value is formatted through the column's own formatter — the one its body
cells use (`CellType` `"number"`, `"date"` and so on) — so a total reads like
the column:

- Sum, Average, Min and Max coerce each value the way sorting does (Go
  numbers and numeric strings) and skip values that are not numeric. The
  result keeps the most decimal places any counted value shows, so a column
  of `"480.00"`-style amounts totals `"1240.00"` and a sum of integers stays
  an integer.
- An Average that does not come out exact at that precision shows at least
  two decimal places.
- Average, Min and Max of no numeric values show empty; a Sum of none is
  `0`.
- Count counts non-empty values and is always a plain integer.

Group subtotals, per-page totals and editable totals are not provided.
