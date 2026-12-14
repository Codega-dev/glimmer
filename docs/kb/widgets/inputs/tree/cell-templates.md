# Tree — Cell templates

How a column declares the catalog widget its cells render.

Widget overview: [index.md](index.md).

## Cell templates

`TreeColumn.CellTemplate{Widget, Props}` declares the widget a column renders
in every cell, by catalog name, so a designed file can say "this column is a
ProgressBar bound to row.pct" without Go in its sibling file. `Widget` is a
catalog widget name (`ProgressBar`, `Chip`, `Badge`, `Avatar`, `Button`, …);
`Props` maps one of that widget's registered fields to a row field:
`{"Value": "pct"}` sets the ProgressBar's `Value` from `node.Record["pct"]`
for each row (dotted paths like `group.name` resolve through nested records).

The Tree builds the cell through the catalog (the entry's constructor, then
each mapped prop through its `FieldSpec.Set` after decoding the row value to
the field's type) and caches it per (row, column) like any other cell. Props
apply in name order so a build is deterministic; a prop the widget does not
register, or a row value that will not decode to the prop's type, is skipped
(and logged once) and leaves the widget's default — one bad mapping never
blanks the column.

The template is the column's default cell: an authored `Tree.CellFor` still
wins, and a `Widget` the catalog does not know renders the plain text cell
(and logs once per Tree), so a stale template never blanks a column. A widget
that publishes a signal the Tree knows how to surface — a Button's `Clicked`,
a ButtonGroup Switch's `Changed`, a Checkbox's `Changed` — publishes
`RowAction` with the column's index, so the existing wire grammar covers it.
A templated widget's action carries the widget as `RowActionEvent.Cell`, so a
host anchors a popover to the clicked cell.

## A fixed look and fixed values

A column can pin a look through `Variant` and fixed data through `Set`, leaving
row data through `Props`. Application order is: variant (looks), then fixed
values (`Set`), then row values (`Props`); a name present in both `Set` and
`Props` takes the row's value.

```go
&CellTemplate{Widget: "Button", Variant: "Icon", Set: map[string]string{"IconName": "close", "Tooltip": "Remove"}}
```
