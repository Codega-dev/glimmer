# The architecture view

A `diagram.Doc` of kind architecture is drawn by `view.Build` as a read-only `graphs.Graph` (the `Figure` variant that the flowchart uses): every service a tile with its
title under it, every junction a dot, every group a dashed frame round what is in it, every edge a line from [the line router](routing.md) that leaves and arrives on the sides
it names. The model it reads, and everything Mermaid does with it, is on [architecture diagrams in the Mermaid codec](architecture.md). The figure takes the width it is
given, shrinks to fit it (never above 1, never below a half) and pans sideways for the rest, draws on a CPU surface, and passes a wheel turn to the page.

![A shop in a group and a visitor outside it](../../shots/architecture-basic.png)

## Where everything stands

Mermaid hands the cells of `diagram.ArchSpatial` to a force layout as hints, and the springs decide. Here they are columns and rows, the same picture every time. `archPlace`
(`arch_place.go`) is a pure function of the model: it gives every service and junction a column and a row of the whole page, so services in two groups line up too. Nothing is measured in
it. The distances between the columns and rows come later, from the sizes, the lines and their labels.

It takes what the text says as facts about two nodes at a time, in this order, and within a kind in the order of the text. A fact that contradicts those already taken is left out.

1. **`align row` and `align column`.** The members share a row, in their order from left to right, or a column, from top to bottom. So an alignment wins from an edge that says
   otherwise, and the first of two alignments from the second. (Mermaid fails on either.)
2. **Sides.** The other end of an edge stands on the side the edge names: to the right for `R`, below for `B`. An end written `{group}` is a side of the whole group.
3. **Straight lines.** The ends of an edge between opposite sides share the row or the column. Of several lines on one side of a service the middle one is straight.
4. **Fans.** The services at the far ends of those lines stand in one column (or row), in the order of the text.

An edge between two equal sides (`a:R -- R:b`) puts its ends level, one beside the other, with the line round that side.

**Two siblings never overlap**, a sibling being a service, a junction, or a group with all that is in it. This rule stands above every fact. So no cell holds two nodes, no service of
another group or of none stands inside a group, and no two groups cross, whatever the edges ask. Where the facts let two siblings overlap, one goes to the right of the other, below,
to the left or above, whichever costs least: the facts that have to go for it first, those worth least before the others, then the length and the bends of all the edges. Columns and
rows come in between as they are needed. This settles what the cells of `ArchSpatial` leave open:

| Left open | Settled |
| --- | --- |
| two nodes in one cell (two services at the `L` side of a third) | one above the other, in the order of the text |
| a ring of sides that cannot close (`a:R -- L:b`, `b:R -- L:c`, `c:R -- L:a`) | the edge that comes last in the text gives way, and its line goes round |
| a group whose cells another node stands between | the node, or a part of the group, gets a row or column of its own |
| two groups whose cells interleave | the same, for the one that costs least |
| sets of services that nothing joins | side by side in the order of the text, at most six columns to a row (more only when one set is wider), the rows as even as they can be; inside a group one below the other when that leaves the edges a better way |
| a group with nothing in it | a cell of its own, as a service has |

Last, the ends of every edge are drawn as near each other as the rules allow.

Every edge of the corpora but three has both ends on the sides it names (381 edges in 316 diagrams). The three are asked for what cannot be: `architecture-odd/139`
is the ring above, and in `171` and `225` an alignment says otherwise. On 1500 random diagrams, whose edges join any two nodes on any sides, groups and alignments across them, one edge
in ten misses a side.

![Groups in groups, edges across their borders and from border to border](../../shots/architecture-groups.png)

![Alignments](../../shots/architecture-align.png)

![Sets that nothing joins](../../shots/architecture-unconnected.png)

## Edges

The router takes the columns and rows as a [lattice](routing.md#a-lattice), with the sides each edge names, and sets the distances between them. It keeps the rules it keeps for the other
kinds, and here a needless bend is judged among the sides named: an edge is bent when its sides do not face each other, and counts as bent too often when another way **between the
same two sides** has fewer bends. So `a:R -- T:b` has one bend and `a:R -- R:b` two.

- A straight line runs through the middle of a tile where there is room. Two lines on one side stand 16 px apart; a tile grows when a side has more lines than its 64 px hold.
- A line meets a service on its tile, on the lower side under its title.
- An end written `{group}` is on the border of the group, beside the service it names.
- Lines that meet at a junction end on its dot, so a line through it reads as one. A side of a junction that several lines use is a bar, with room for each.
- A title stands on the middle of a leg of its line, level, whichever way the line runs, with arrowheads at the ends that have them.
- The heading of a group is at its top left. When a line from above comes down to a service under it, the heading stands to the right of the line, if that makes the better picture.

![Every pair of sides, with heads and titles](../../shots/architecture-edges.png)

![Junctions](../../shots/architecture-junctions.png)

## Elements

| Model | Drawn |
| --- | --- |
| a service with a built-in icon | a rounded tile in the theme's informational tone with the bundled icon of the same thing: `cloud`, `database`, `disk` (`storage`), `internet` (`public`), `server` (`dns`), `unknown` (`help`); `blank` is an empty tile |
| an icon of a pack (`logos:aws-s3`) | the pack is not here: a quiet tile with the name after the colon |
| an icon text | the text in a tile of the informational tone, wrapped, with an ellipsis when it does not fit |
| neither | a dashed tile with nothing in it, as Mermaid draws it |
| a title | under the tile, centred, wrapped at one and a half tiles; a longer word is cut |
| a junction | a dot in the colour of an arrowhead |
| a group | a dashed frame in the theme's group chrome, its icon and its title in bold at the top; an icon of a pack is the missing-icon mark; a group with neither has no heading |
| a group with nothing in it | the frame round its heading |
| an edge | a line with a filled arrowhead at each end that has one, and its title |
| title | the diagram's title above it in the Title role (Mermaid draws none) |
| accessible text | `view.Summary`: the title, `accTitle`, `accDescr`, then `Architecture diagram, 5 nodes, 4 edges` |

![The five icons, a pack's icon, a text and neither](../../shots/architecture-icons.png)

## Options

| Option | Effect |
| --- | --- |
| `architecture.iconSize` | scales the tile, 64 px at Mermaid's 80, between 24 and 320 px |
| `architecture.padding` | scales the padding of a group, 16 px at Mermaid's 40 |
| `architecture.idealEdgeLengthMultiplier` | scales the least gap between two services, 40 px at Mermaid's 1.5 |
| `architecture.fontSize` | nothing: text reads a role of the theme |
| `randomize`, `seed`, `nodeSeparation`, `edgeElasticity`, `numIter` | nothing: they steer the force layout, and there is none |
| `look`, `theme`, `themeVariables` | not read: the theme decides |

## Fit

The figure measures to the content at the zoom that fits the width it is offered, never above 1 and never below 0.5. Below that it keeps 0.5 and pans sideways by drag, and a wheel turn
goes to the page, as for a flowchart.

![A chain given less width than it needs](../../shots/architecture-narrow.png)

## Where Mermaid differs

| Case | Mermaid | Here |
| --- | --- | --- |
| the layout | springs between hints, with a seed | columns and rows |
| the neighbour on two axes of an end that names `L` or `R` first (`a:R -- T:b`) | its table puts `b` above, though the line enters it from above | below, so the line has one bend |
| two services on one side of a third | on top of each other, unless an alignment parts them | beside each other |
| services and groups that interleave | a service can stand on the border of a group or in one that is not its own | each in its own place |
| a line between services that do not share a row or a column | slanted | level and plumb |
| a line on the lower side of a service, or into the heading of a group | through the title | clear of it |
| several lines on one side | end on one point | end beside each other |
| the title of a plumb or bent edge | turned on its side or slanted, beside or over the line | level, on the line |
| icons | white on blue squares | the theme's icons and colours |
| an unknown icon | a question mark | its name |
| a junction | nothing | a dot |

## What is not drawn

A statement the reader could not take is kept raw and not drawn. When there are some, a muted line under the diagram counts them, as for the other kinds, and the rest
draws as if they were not there. `Pos` is not used: the placement stands for every service.

## Testing

`arch_place_test.go` tests the rules of the placement one at a time and, on both corpora and 1500 random diagrams with groups in groups, edges on any sides and alignments, that every
node has a cell of its own, no group holds a stranger or crosses another, no column or row is empty, and the same diagram gives the same cells. `archUntrueWhy` lists the diagrams with an edge that
misses a side, with the reason.

`arch_rules_test.go` holds the edges to [the router's rules](routing.md#how-it-is-tested), the named sides among them: the 316 diagrams of the corpora break none, nor do 1595 edges of 200
random diagrams. Over 1500 random diagrams, 4 of 11,789 edges are not straight though their tiles face each other, and no other rule is broken. `architecture_test.go` builds every corpus diagram
in both themes, wide and narrow, holds the label audit (32 labels, none on a line, a service or a border) and the frames to their members in the finished figure, and has a test per
element and option above. `BenchmarkArchitectureView_Place` takes 3 ms for 10 edges, 20 ms for 30 (half of it to try a heading in both its places), 0.13 s for 200 between mostly neighbouring services and 0.7 s for 200 between any two of 80;
the placement alone is 10 ms of the last. The scenes are `architecture-*` in `cmd/widget-shots/diagramshots`, in both themes, and the editor's `mermaid` fence draws an architecture
diagram (`TestDiagramEmbed_DrawsArchitecture`).
