# Tree — Value icons

How a Tree column shows a value as an icon.

Widget overview: [index.md](index.md).

## Value icons

`TreeColumn.ValueIcons` is a short ordered list of value → icon pairs
(`ValueIcon{Value, Icon}`) for columns whose value is one of a few words
better shown as an icon: a design's kind (`page`, `widget`, `card`), whether
a plugin is connected (`true`, `false`). A cell whose display text equals an
entry's `Value` draws that entry's `Icon` alone, with the value as its hover
text — or the entry's `Label` when set. Set `Label` when the stored value is
not a word a person should read: a ticket kind stored as `requirements`
reads `Requirement`.

Matching compares the cell's display text (not the raw value, so a bool
column matches `true` / `false` and an upper-case enum value matches a
lower-case entry), ignoring case, with the first match winning. Three cases
fall back to text: a value with no entry, an entry with no `Icon`, and an
icon name the active theme does not know. Sorting, filtering and copying keep
reading the value — only the drawn cell changes.

The icon cell is display only: an icon-only `Label` at the small icon size,
not selectable, not focusable and not editable, with the value (or the
entry's `Label`) as its tooltip. Its minimum width is the icon: an icon
cannot ellipsize the way text does, so a table squeezed narrow shrinks its
text columns and keeps every icon whole. It wins over a cell the source handed over in `node.Cells` and over
the bool Checkbox derivation; an authored `CellFor` and a column
`CellTemplate` still win over it, and a column with `TextParts` never
consults its `ValueIcons`. The list is compile-time data written in
the column literal of a page's glimmer file, while the icon itself resolves
at draw time through the active theme's icon provider.

## Several fields in one cell

A value icon replaces one value. To show several row fields on one line in
one column, each in its own text role (a bold subject, then a muted
snippet), declare `TreeColumn.TextParts` on the column instead. It follows
the same contract: it is declared in the column literal, it is display only,
and sorting, filtering and copying read `Field`. See
[text-parts.md](text-parts.md).

## Status dots

For an on/off column that should read as a status light, the bundled icon
set carries a matched pair: `fiber_manual_record_fill` is a solid dot and
`fiber_manual_record` an empty ring of the same diameter. Give the solid one
the "on" value and a status colour, the ring the "off" value and a neutral
one (`Outline`), and the column reads at a glance without a tick or a cross
implying success or failure.

## Colour

`ValueIcon.Color` (`theme.ColorValue`) tints the icon. Zero draws it in the
column's text tone — today's behaviour, the tone the Tree hands its own
default cells. A theme token (`theme.TokenColor(theme.ColorPrimary)`)
follows theme changes: the entry carries the token, the cell resolves it at
draw time through `Label.TextColor`, so switching light ↔ dark recolours the
icon without a rebuild; a literal (`theme.LiteralColor(...)`) does not
follow. Colour is how a column of kinds reads in the theme's primary, or a
Connected column reads true/false in success/error. The colour survives
selection and hover: those paint translucent washes under the cells, and the
row-text tint never touches an icon cell. No new painting, no raw colour in
widget code — the colour comes only from the entry.

## An icon column without a header

A column of icons usually wants no header word. Set `TreeColumn.HideTitle`:
the header cell for the column paints blank (the funnel and "⋮" affordances
still behave as any other column's), while `Title` keeps naming the column
everywhere else — the filter bar and its Add filter picker, bulk edit, the
insert row's placeholder, the actions overflow, column-value queries — so the
column stays filterable. An empty `Title` is not the same: a column with no
title is left out of the filter bar, losing its filter.

What a hidden title loses: the header paints no sort caret for the column
(even when the Tree is sorted by it from code), a click there has no sort
target, and a header double-click does not rename it (`BeginColumnRename`
on it does nothing). The width floor counts no title text and no caret slot
(padding and the affordance reserve stay), so an icon column can shrink to
its icons.

## Status chips

Set `TreeColumn.ValueStyle` to `ValueStyleChip` and every non-empty value of
the column draws as a status chip (`NewStatusChip`): a small Soft chip in the
entry's `Tone`, with its `Icon` as the leading glyph and its `Label` as the
text (the raw value when `Label` is empty). The icon is optional: an entry
with no `Icon` draws a chip without one, unlike icon style, which falls back
to text. `ValueIcon.Color` is ignored in chip style — the tone is the colour.
The chip is display only (not focusable, not clickable) and hugs its text,
placed by the column's `Align`; a narrow column ellipsizes the label inside
the chip. When the chip text differs from the value, the raw value is its
tooltip. A selected row keeps the chip's tone. The zero value,
`ValueStyleIcon`, is the icon style described above. A chip column with an
`Editor` keeps the editor's own cell; how an EditChoice cell looks as chips
is the chip-options work.

## Unmapped values

A value with no entry is never dropped and never an error: in a chip column
it is a neutral chip showing the raw text. Sort, filter, distinct values and
copy still read the raw value, never the chip's `Label`. An empty value draws
the ordinary empty cell — no chip of nothing. The designer preview shows one
extra "other" value when the column has fewer than three entries, so the
neutral chip is visible.

## Later stage (not built)

- A reference column's values styled from its related table (tone and icon
  columns on the related rows).
- A `ToneField` / `IconField` on the relation.
- A run-time `ValueStyleFor` host hook.
- Labels in omni's enum syntax.
- "Allow other values" free text in the Choice editor.
- Live drift notices.

## One chip in the cell, the editor and the filter

In a chip column the display cell, the Choice editor's trigger and dropdown, and
the filter's value lists all draw the same status chip for a value, from the same
entry. An unmapped value is a neutral chip of its raw text in all three.

## Row icon

`TreeColumn.RowIcon` (`bool`) — when true, this column's ValueIcons mark the
row: the column's own cells draw as plain text (their `ValueStyle` is not
consulted), and the first matching ValueIcons entry supplies the row's
column-0 leading icon inked by the entry's Tone (tones only; `Color` is
ignored). `ToneNeutral` keeps today's text-colour tint. A row whose value
matches no entry, or an entry with an empty `Icon`, keeps `node.Icon`
exactly as today. Only the first column with `RowIcon` counts; `RowIcon` on
column 0 itself puts the icon before its own text.

| Column property | Effect |
|---|---|
| `RowIcon: true` | Cells read as plain text; first matching ValueIcons entry gives row's leading icon inked by entry's Tone |
| `RowIcon: true` on column 0 | Column-0 cell gets its own text plus the leading icon |
| `ValueIcons` with empty `Icon` | Keeps `node.Icon` as today's tint |
