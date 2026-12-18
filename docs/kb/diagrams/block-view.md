# The block view

A `diagram.Doc` of kind block is drawn by `view.Build` as a read-only `graphs.Graph` (the `Figure` variant that the flowchart uses): every block a node standing
where a column grid puts it, every nested block a group frame round the blocks it holds, every edge routed by the graph's own router. The model it reads is on
[block diagrams in the Mermaid codec](block.md). The figure takes the width it is given, shrinks to fit it (never above 1, never below a half) and pans sideways
for the rest, draws on a CPU surface, and passes a wheel turn to the page, so a Word export snapshots it unchanged.

![A grid of blocks in the order of the text](../../shots/block-basic.png)

## The layout

`layoutBlocks` (`block_layout.go`) is a pure function of the tree of blocks and the natural size of each box: nothing is measured or drawn in it, it is the same
every time, and `block_layout_test.go` proves it on random nested trees. The rules, for the top level and for every nested block:

- **Columns.** A block has the columns its `columns` statement gives, or, with none or `auto`, as many as its blocks take, which puts them in one row. A setting
  wider than the blocks need counts only the columns they fill.
- **Order.** The blocks go in the order of the text, left to right, a row at a time. A block takes as many columns as its span says. **A block that does not fit
  in what is left of its row starts the next row**, and the cells it leaves behind stay empty: an unfinished row is not stretched, and the last row is
  the same as any other.
- **A span wider than the columns** is as wide as the columns: the block takes a row of its own.
- **A `space`** takes the columns of its span and draws nothing. A row of nothing but spaces is as tall as the tallest row of its block.
- **Uneven widths.** The columns of a block are all one width, wide enough for the widest block in them: a block that spans n columns needs a width of n columns
  and the gaps between them. So the blocks of a block are equal however their labels differ.
- **Uneven heights.** A row is as tall as its tallest block, and the blocks of the row stretch to it; the rows may differ.
- **Room to spare.** A nested block that is given more room than it needs (it stands in a wide column, a wide neighbour made it so) shares the extra among its
  columns and rows, a pixel at a time to the first ones, so what it holds fills it.
- **A nested block** has the gap of the diagram as padding on every side, a title row above its blocks when it has a title, and its blocks inside it. One with nothing
  in it that draws (no blocks, or only spaces) is a box with its title.
- **The gap** is 12 px (three grid units; Mermaid's padding is 8), 32 px in a diagram that has edges, so a line has room to run and bend between two blocks, and
  `block.padding` scales either (16 doubles it). Between two blocks that are neighbours in the grid and are joined by a labelled edge, the gap is the label's width
  (or height, when they are stacked) with the margin an arrowhead needs at each end, so the label sits on the stretch of line between them. Blocks with something
  between them need no more: their line runs a long way, and the label finds a clear stretch of it. In a diagram with labelled edges, every column gap is at least
  half the widest label and every row gap at least its height with the same margins, so the corridors a long line runs in have room for a label too.
- **A circle** stays round, in the middle of its cell.
- **Labels** wrap at 200 px (`Space(50)`), as Mermaid's do.

![A block spanning columns, a space of two, and columns that stay the same width](../../shots/block-spans.png)

### Where Mermaid's layout (`layout.ts`) differs

| Case | Mermaid | Here |
| --- | --- | --- |
| a block that does not fit what is left of its row | it takes the last column and hangs out of the row to the right; the next block starts the next row | it starts the next row, the cells it leaves are empty |
| a span wider than the columns | as wide as it says, hanging out of its block | as wide as the columns, a row of its own |
| no `columns`, or `auto` | the blocks go in one row, but the box is sized as if the spans made more rows (`A:2 B` is sized for two) | one row, as tall as it is |
| row height | every block as tall as the tallest block of the block it is in | a row as tall as its own tallest block |
| a row of spaces | the tallest height | the tallest row of its block |
| a nested block's title | drawn over its blocks | a row of its own above them |
| a nested block's blocks when it is wider than they need | shared out equally | shared out equally (the same) |
| an edge | a straight line between the middles of its blocks, through any block in the way, and its label on the line | routed round the blocks, with its label on a stretch of line that is clear of blocks and other lines |
| a block arrow of two axes (`x, down`) | a trapezoid | a box with a head on each side it points to |
| a circle | stretched to its cell | round, in the middle of its cell |
| a nested block's colour | a slot of the theme's palette for each | the group frame of the theme, or the block's own style |

## Elements

| Model | Drawn |
| --- | --- |
| a block | the shape named by `Shape`, as the flowchart draws it, in the theme's fill, stroke and text |
| `Shape` `""` | a rectangle |
| `ShapeBlockArrow` and `Block.Dirs` | a box with a triangular head on each side it points to (`right`, `left`, `up`, `down`; `x` is left and right, `y` up and down; none is right), the label in the box; the heads stand a little beyond the box on the other axis, so they read as heads |
| a `space` | nothing |
| a nested block | a frame (the flowchart's group frame, in the theme's translucent surface with a hairline outline and rounded corners) holding the blocks, its title at the top left |
| an edge | an orthogonal line from the outline of one block to the outline of the other, with its markers (`>` arrow, `x` cross, `o` circle, `<` arrow at the start), solid, dotted (dashed) or thick, and its label on the line; to or from a nested block it meets the frame |
| `classDef`, `class`, `style` | drawn as the other kinds draw them: `fill`, `stroke`, `stroke-width`, `stroke-dasharray`, `color`, `font-weight`, `font-style` replace the part they name; a fill with no `color` takes the ink that reads on it; the class `default` is the style of a block that has no class (and only of those, as Mermaid has it) |
| a nested block's `style` and classes | the frame's fill, outline and dash |
| title | the diagram's title above it in the Title role |
| accessible text | `view.Summary`: the title, the accessible title and description when a document built in code has them (Mermaid's block grammar has no statement for them), then `Block diagram, 7 blocks, 3 edges` |

![Every block shape](../../shots/block-shapes.png)

![Block arrows pointing every way](../../shots/block-arrows.png)

![Nested blocks with their own columns and a title](../../shots/block-nested.png)

![Edges routed round the blocks between them, with a label, and one to a nested block](../../shots/block-edges.png)

![Classes and styles drawn as written, in the theme's ink where they say none](../../shots/block-styled.png)

## Fit

The figure measures to the content (every block, frame, label and line) at the zoom that fits the width it is offered, never above 1 and never below 0.5. Below that it
keeps 0.5 and pans sideways by drag, and a wheel turn goes to the page, as for a flowchart.

![A wide row given less width than it needs](../../shots/block-narrow.png)

## Options

| Option | Effect |
| --- | --- |
| `block.padding` | scales the gap and the padding of nested blocks, 8 by default |
| `look`, `theme`, `themeVariables` | not read: the theme decides |

## What is not drawn

A statement the reader could not take is kept raw and not drawn. When there are some, a muted line under the diagram counts them, as for the other kinds, and the rest
draws as if they were not there. A `space` draws nothing. `Pos` is not used: the grid places every block.

## Testing

`diagram/view/block_layout_test.go` tests the rules above one at a time and, on 400 random nested trees with random spans, spaces, column settings, sizes and
gap constraints, that the layout is deterministic and finite, every block lies inside its parent and in the columns it was given, siblings do not meet, and
every block is as large as it needs. `diagram/view/block_test.go` builds every block diagram of both corpora in both themes, wide and narrow, holds the label
audit (no label on a block, a line or another label, no line through a nested block's title: 13 labels in the corpora, none on a block or a line) and
has a test per element above, and a random test of 150 diagrams with spans, spaces, nested blocks and labelled edges (no panic in either theme at two widths; no label on another label or a nested block's title, and a tenth at most on a foreign line). The scenes are `block-*` in `cmd/widget-shots/diagramshots`, in both themes, and the editor's `mermaid` fence draws a block
diagram (`TestDiagramEmbed_BlockDrawn`).
