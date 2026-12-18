# The mindmap view

A `diagram.Doc` of kind mindmap is drawn by `view.Build` as a figure that paints its own geometry: a two-sided
tree from the root, a curved branch to each child, a box at the end of each. The model it reads is on
[mindmaps in the Mermaid codec](mindmap.md). The figure takes the width it is given, shrinks to fit it (never
above 1, never below a half) and pans sideways for the rest, draws on a CPU surface, and repaints when the theme
changes, so a Word export snapshots it unchanged. It takes no click, hover or key; a drag pans it, and only
when it is wider than the room.

![A root and three branches, each in its own colour](../../shots/mindmap-basic.png)

## The layout

`layoutMindmap` (`mindmap_layout.go`) is a pure function of the nodes' sizes and the tree: no widget, no theme,
the same answer every time, time and space linear in the number of nodes, and no recursion, so a chain of any
depth is as safe as a fan.

- **Reading order.** The root's children are split into a right group and a left group at the cut that makes
  the two stacks of subtrees closest in height, keeping the text order. The first children are the right group,
  from the top down; the rest are the left group, which reads from the bottom up. The text therefore goes
  **clockwise from the top right**, round the root. A root with one child puts it on the right. Below the first level, a
  node's children stand in a column beside it, on its own side, in text order from the top down.
- **Rooms.** A subtree takes the height of its tallest part: its children stacked with a gap, or its own box when
  that is taller. A node stands at the middle of its room. So subtrees never share a row, and a branch, which
  runs from a parent to a child inside the parent's room, never meets another subtree.
- **Branches.** A cubic curve with a horizontal tangent at each end, from the middle of the parent's side that
  faces the child to the middle of the child's side that faces the parent.
- **Size.** The whole, with a margin; every rectangle and every branch lies inside it.

`mindmap_layout_test.go` proves it on random trees, the shapes that break layouts (one node, a chain of a
thousand, a fan of a thousand, a binary tree, a broom, a caterpillar) and every mindmap of both corpora: no two
nodes meet, no branch passes through a node or crosses another (sampled as a polyline of 32 segments), a child
stands exactly the level gap beyond its parent, children are in order, the split is the most even of all the cuts,
everything is inside the size and finite, two runs agree, and the time grows as the number of nodes. A
thousand nodes lay out in about 25 microseconds.

### Where Mermaid differs

Mermaid's own layout is force-directed (`cose-bilkent`): it has no order to keep, spreads the first-level branches
round the root at angles it finds, and can put a branch at any side. Its optional tidy-tree layout (a separate
package) deals the root's children to the two sides alternately, so the text order is lost. This layout keeps the text
as an outline would. The colours, shapes and the thickness of the branches follow Mermaid; the placement is glimmer's.

## Elements

| Model | Drawn |
| --- | --- |
| root | a box in the theme's primary colour, the ink for it on top; a circle when written as one |
| a first-level node | the strong tone of its branch's colour |
| deeper nodes | the soft tone of the branch's colour, fainter with each level (to half of it); the outline thins from 1.5 px to a hairline at depth 3 |
| a branch | the branch's strong tone, 5, 3.5, 2.5 and then 2 px wide by the depth of the node it leads to |
| a node with no shape | a rounded rectangle with no outline |
| `[x]`, `(x)`, `((x))`, `{{x}}` | a rectangle, a rounded rectangle, a circle and a hexagon, as the flowchart draws them |
| `))x((` and `)x(` | a starburst (bang) and a scalloped ellipse (cloud) |
| long labels | wrapped at `maxNodeWidth` (200 by default, in Mermaid's pixels: `Space(50)`); a line break stays |
| markdown labels | `**bold**` and `*italic*`, and the text's own line breaks |
| `::icon(name)` | **kept in the model and not drawn**: the name refers to a font the page loads, which a document does not have |
| `:::name` | kept; Mermaid leaves a class name to the page's style sheet, so it draws nothing unless the document defines the class |
| the document's own classes and `style` | drawn as the other kinds draw them: `fill`, `stroke`, `stroke-width`, `stroke-dasharray`, `color`, `font-weight`, `font-style` replace the part they name, and a fill with no `color` takes the ink that reads on it |
| title | the diagram's title above, in the Title role |
| accessible text | `view.Summary`: the title, the accessible title and description, then `Mind map, 12 nodes, 11 edges` |

![Every shape, each with a child](../../shots/mindmap-shapes.png)

## Colour

Colours come from the theme's categorical palette (ten slots, read at paint time, so a theme change repaints with
no rebuild). By default each first-level branch has a slot, in text order, and everything below it shares it
(`mindmap.colorBy: branch`). With `colorBy: depth` every depth has a slot, across the branches. Mermaid has 11 sections;
the palette has 10, so the eleventh branch takes the first colour again.

Text is always in an ink that reads on its box, in either theme: on the strong tone, whichever of the theme's two
inks contrasts more (taken toward black or white only as far as it must reach 4.5:1); on the soft tones, the palette's
own ink for them, which the theme guarantees at 5:1. A test holds every node of both corpora to 4.5:1 in both themes.

![Seven levels down one branch: the colours fade and the branches thin](../../shots/mindmap-deep.png)

![Colour by depth, a narrower wrap, more padding, icons kept, two classes with colours](../../shots/mindmap-styled.png)

## Text at any zoom

The boxes and branches are painted at the diagram's own size into a layer and the layer is scaled; the text is not. Below a
zoom of 1 each line is drawn as one run of one style (a run a word long if the style changes), at the zoom's size and
centred where the layout centred it, so a letter is rasterised at the size it shows and words never run into each other.

![The basic mindmap in less than half the width it needs](../../shots/mindmap-narrow.png)

## Options

| Option | Effect |
| --- | --- |
| `mindmap.colorBy` | `branch` (default) or `depth` |
| `mindmap.maxNodeWidth` | the width a label wraps at, 200 by default |
| `mindmap.padding` | the room inside a node, 10 by default, as a multiple of the usual padding |
| `layout`, `mindmap.layoutAlgorithm` | not read: the layout above is the only one |

## What is not drawn

A statement the reader could not take is kept raw and not drawn. When there are some, a muted line under the diagram
counts them, as for the other kinds, and the rest draws as if they were not there. Icons are kept and not drawn, as above.

## Testing

`diagram/view/mindmap_test.go` builds every mindmap of both corpora in both themes, wide and narrow, checks the contrast of
every node, and has a test per element above: colour by branch and by depth, fading and thinning, shapes, wrapping, markdown,
styles, icons (the picture is the same with and without them), determinism and a theme change, fit and pan, and a thousand
nodes. The scenes are `mindmap-*` in `cmd/widget-shots/diagramshots`, in both themes, and the editor's `mermaid` fence draws a
mindmap (`TestDiagramEmbed_MindmapDrawn`).
