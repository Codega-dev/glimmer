# Editor — Tables

A markdown table is one embed: an `inputs.Tree` in its Embedded variant with a
cell cursor, one per table. What a cell holds and what is written back is in
[glfm.md](../../../glfm.md#table-cells); how paper draws a table is in
[printing.md](../../../printing.md).

## Values

A cell shows what is written. A date or a time stays as the author wrote it:
the forms a data table gives them ([times.md](../../inputs/tree/times.md)) are
not used, because a document has no column types.

## Content

A cell draws its inline content as the document's text does: bold, italic,
struck text, code, links, icons at the size of the cell's text, and pictures
no wider than their column (a column makes room for eight ems of a picture
before it scales it down). A picture that cannot be shown is a
[card](images.md) one line high. Titles are plain text. A cell with nothing to
see in it (`<br>`, `&nbsp;`) is one line high and is edited as any other.

- A link opens as one in the text does: a reader clicks it, a writer
  Ctrl/Cmd+clicks it. By keyboard, Enter opens the link of the cell under the
  cursor for a reader and Ctrl/Cmd+Enter for a writer; a cell with several
  links shows a menu of them.
- An edit is on the cell's source, marks and all, and the row grows with it.
  What was typed is drawn when the edit ends.
- A drag selects a part of a cell and Ctrl/Cmd+C copies it as it is shown.
  With nothing selected Ctrl/Cmd+C copies the source of the cell.
- A reader's Tab goes on to what follows the table. A writer's Tab moves
  through the cells.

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
