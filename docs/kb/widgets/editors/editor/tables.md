# Editor — Tables

A markdown table is one embed: an `inputs.Tree` in its Embedded variant with a
cell cursor, one per table. What a cell holds and what is written back is in
[glfm.md](../../../glfm.md#table-cells); how paper draws a table is in
[printing.md](../../../printing.md).

## Values

A cell shows what is written. A date or a time stays as the author wrote it:
the forms a data table gives them ([times.md](../../inputs/tree/times.md)) are
not used, because a document has no column types.

## Widths

The table is as wide as the text and its columns share that width by what they
hold, by the same rule as on paper: a column whose cells and title are short
gets what they need, the others share the rest, and no word is broken.

- A title wraps at its spaces and is never cut off.
- A word longer than sixteen ems, such as an address, is broken when it would
  take more than its share.
- When the longest words do not fit side by side the table scrolls sideways,
  by the wheel, by its scrollbar and with the cell cursor. A wheel turned up or
  down over it turns the page.
- A column drawn to a width by its divider keeps it until the table is read
  again from its source.
