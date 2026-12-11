# Tree — Text parts

How a Tree column shows several row fields on one line, each in its own text
role: a bold subject followed by a muted snippet.

Widget overview: [index.md](index.md).

## Text parts

`TreeColumn.TextParts` is an ordered list of runs (`TextPart{Field, Style,
Separator}`) that a column draws on one line in place of its single value.
Each run reads one row field and paints in one text role. Use it when the
fields belong under one header and share one width, as in an inbox row
("**Quarterly report** Hi team, attached is…"), where Subject | Preview
columns would split them. Like `ValueIcons` and `CellTemplate`, the list is
compile-time data in the column literal of a page's glimmer file, so a
designed table declares it without Go in its sibling file:

```go
tt.SetColumns([]inputs.TreeColumn{
	{Title: "From", Field: "from", Sizing: inputs.ColumnFixed, Width: 150},
	{Title: "Message", Field: "subject", TextParts: []inputs.TextPart{
		{Field: "subject", Style: inputs.TextPartStrong},
		{Field: "snippet", Style: inputs.TextPartMuted},
	}},
})
```

`Field` is a row record key. Dotted paths (`owner.name`) resolve through
nested records, the same way `CellTemplate` props do. A run's value
stringifies like any field-keyed cell. A positional row (one with no
`Record`) has only the column's own text, so the first part shows that text
and the other parts show nothing.

## Styles

`TextPart.Style` (`TextPartStyle`) picks the run's text role. Every role is
a theme token, so a light/dark switch recolours the runs.

| Style | Paints |
|---|---|
| `TextPartBody` (zero) | the column's normal cell text: body size, regular, in the Tree's text tone |
| `TextPartStrong` | the Strong role (`theme.UITextStyleStrong`), in the Tree's text tone |
| `TextPartMuted` | body size, regular, in `OnSurfaceVariant` |
| `TextPartCaption` | the Caption role (`theme.UITextStyleCaption`), in `OnSurfaceVariant` |

All runs sit on one baseline, the first run's, so a Caption run sits on the
Body baseline and does not float at the centre of the line. Per-part
colours, icons inside a part and links inside a part are out of scope.
Per-value paint belongs to conditional formatting.

## Gaps and separators

Two runs with no separator between them sit `Space(2)` apart (8dp at the
default grid). A run whose `Separator` is non-empty (`" · "`, `" — "`) draws
that text before itself, in the Muted look, with `Space(1)` on either side,
but only when an earlier run showed. A part whose value is empty (missing,
`nil` or `""`) is skipped together with its separator, so a row with no
email reads `Grace Hopper` with no stray dot after it.

```go
{Title: "Person", Field: "name", TextParts: []inputs.TextPart{
	{Field: "name", Style: inputs.TextPartBody},
	{Field: "email", Style: inputs.TextPartCaption, Separator: " · "},
}}
```

## Truncation

The cell is one line by definition and never wraps, whatever `CellTruncate`
says. Every run before the last keeps its natural width. The last run takes
the remaining width and ellipsizes when it is too long, and hovering an
ellipsized run shows the whole run. When the leading runs alone are wider
than the cell, the run that crosses the edge ellipsizes into the width left,
and every later run and separator gets no width and is not drawn. The cell's
minimum width is the first run's ellipsis, so a squeezed column keeps a
legible start. For row height the cell reads as text: rows pad around its
line as they do around a plain text cell.

## What the column's value is

Parts are display only. Sorting, filtering (the column filter and an "is"
match included), copying and the column-value queries all read the column's
`Field` (`CellRawValue`), never the joined text. Set `Field` to the first
part's field, as garnish does, so the column sorts and filters by what reads
first.

## Precedence

A column's cell comes from the first of these that applies:

1. an authored `Tree.CellFor`;
2. the column's `CellTemplate`;
3. the column's `TextParts`;
4. the column's `ValueIcons`. A column with parts never consults its
   `ValueIcons`, even when an entry matches;
5. the rest: a cell the source handed over in `node.Cells`, the
   `CellFromType` hook, the dropdown hook, the bool Checkbox, and plain text.

Like a template, parts outrank a source's own cell in `node.Cells`. Cell
building, `usesNodeCell` and the row-height probe all apply the same order,
so what is measured is what is drawn. The insert row's draft keeps its
editor cells.

## Row state

A Disabled row dims every run and every separator through the
disabled-content emphasis, and enabling the row again puts each one back on
the tone it was built with. The row text tint (`RowTextColor` and its
per-row conditions) recolours the Body and Strong runs only. Muted runs,
Caption runs and separators keep `OnSurfaceVariant`, so a tinted row still
reads as subject over snippet.

## Shots

`tree-textparts-inbox` shows the inbox table above: three rows, with the
second snippet ellipsized at the column's edge. `tree-textparts-separator`
shows the Person column: a Body name, then a Caption email after `" · "`,
and a row with no email.
