# The flowchart view

A `diagram.Doc` of kind flowchart is drawn by `view.Build` as a read-only
`graphs.Graph` in the Figure variant: it fits the width it is given, is never
scaled up, and shows at its full height. This page covers how the model becomes
a graph and what a reader sees. The shapes, labels, colours and links of a node
are on [the diagram view](view.md).

![A decision flowchart with labelled edges](../../shots/flowchart-pipeline.png)

## From the model to a graph

| Model | Graph |
|---|---|
| node | a node whose widget is a shape node, sized to its label |
| group (subgraph) | a node with members, drawn as chrome around them; its title is the node's widget |
| edge | an orthogonal edge with the route [the line router](routing.md) gave it, ending on the outline of its shapes |
| `Pos` of a node | the node's position, pinned |

A group is a graph node, so an edge may end on one, and a group in a group nests.
`Build` returns a figure that holds the graph, lays it out in the rectangle it is
given, and carries the document's `TextSummary()`: title, accessible title and
description, then "Flowchart, 16 nodes, 21 edges". glimmer has no accessibility
API yet; a host reads the text and gives it to assistive output.

## Layout

`AutoArrangeNested` finds the layers. Each subgraph's members are one layered
problem in that subgraph's own `direction`, and a subgraph with none takes the
direction around it; the top level takes the diagram's header direction, top to
bottom when it names none. [The line router](routing.md) then keeps the layers and the
order in them and sets the rest ("In an order" there): each box stands over those it is joined
to as far as its neighbours let it, a chain is straight, and the gaps hold the lines and
labels that run through them. `arrangeLayered` (`diagram/view/layered.go`) does both, for a
state, a class and an entity relationship diagram too.

A plain box with more lines than its sides have places for is drawn wider (taller when the
flow runs sideways), and a diamond or another shape larger as a whole, so every line
ends on its box, apart from the next. Lines that leave a box for five others or more are drawn
as a fan: in the order of the boxes they go to, none across another.

A node with a saved position, from the `%% glimmer: pos` block, is pinned where it says, and the
rest arrange around it. Then no box moves for a line, and the lines make do with the room there is.
The same document always arranges the same way.

Two things Mermaid does that the figure does not: it reads a link's length
(`--->`) as extra distance between ranks, and it draws curved edges. The length
is kept in the model for writing back; the edges run level and plumb, as in
every other kind of diagram.

## Edges

| Model | Drawn |
|---|---|
| plain link | solid, 1 px |
| dotted link (`-.->`) | dashed |
| thick link (`==>`) | solid, 3 px |
| invisible link (`~~~`) | laid out, never drawn |
| arrow, open arrow, cross, circle at either end | the graph's marker of that name |
| label | on the line, over a backing rectangle in the page colour; lines stay lines |

## Colours

The diagram's own styles draw as written (decision 2); everything else follows
the theme (decision 2b).

- A node's style is the `default` class, its classes, the `clickable` class if
  it has a link (Mermaid adds it for a `click`), then its own `style`.
- A subgraph's `fill`, `stroke` and `stroke-dasharray` colour its chrome; `color`
  its title, and a fill with no `color` draws the title in the more readable of
  the theme's two inks.
- An edge's stroke is the default `linkStyle`, the classes of the edge, then its
  own `linkStyle`: `stroke` colours the line and its heads, `stroke-width` sets its width,
  `stroke-dasharray` dashes it and `color` colours its label.

![Subgraphs, click links and the classDef that colours linked nodes](../../shots/flowchart-links.png)

## Links

A click on a node with an href calls `Host.FollowLink`. In the editor that is the
link path of a clicked text link, so a same-page `.#frag` scrolls to its
heading. The pointer cursor and the tooltip are on the node.

## What is not drawn

A statement the reader could not take is kept raw and not drawn. When there are
any, a muted line under the diagram counts the lines ("2 lines of this diagram
aren't drawn; they're kept as written."). The lines are never dropped from the
text.

## Size

The figure measures to its content at the width offered: the zoom is
`min(1, width / content)`, never below 0.5. A diagram that needs a smaller zoom
keeps 0.5 and pans sideways by drag inside its box; the page scrolls with the
wheel. There is no height cap. Below a zoom of about 0.7 an edge's label and
arrowhead are larger than the node text beside them, because the graph draws
edge decoration at screen size. Raise the width, not the zoom floor, for a wide
diagram.

## Shots

`go run ./cmd/widget-shots -filter flowchart-` (and `-dark`) renders
`flowchart-pipeline`, `flowchart-groups`, `flowchart-nested`, `flowchart-links`,
`flowchart-edges`, `flowchart-unread` and `flowchart-embed`, from diagrams of the
anonymised wiki corpus and one invented edge-kinds sheet.
