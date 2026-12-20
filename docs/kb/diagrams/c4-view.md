# The C4 view

`diagram/view/c4.go` and the `c4_*.go` files beside it draw a C4 diagram on a read-only `Figure` graph.
The reader is [C4 diagrams in the Mermaid codec](c4.md).

## What is drawn

- **Elements** are cards, all as wide as the widest, so rows and columns line up: the name in bold, the type and technology
  in brackets (`[Person]`, `[Software System]`, `[Container: Go]`), the description wrapped at 200 px. The outline is the
  type's: a person (a round head, a third of a typical card, over rounded shoulders), a cylinder for a database, a pipe for a queue, a rounded box for the rest. As in
  Mermaid 12.4.1 a `$shape`, `$sprite` or tag that is one of `person`, `box`, `rounded`, `cylinder`,
  `database`, `db`, `queue`, `pipe` or `component` chooses the outline; the sprite itself is kept and not drawn.
- **Tones** come from the theme: an element of the system in the informational tone, one outside it (`_Ext`)
  in the quiet surface tone. A colour from `UpdateElementStyle` is drawn as written; a fill with no font colour
  gets the ink that reads on it, in both themes.
- **Boundaries and deployment nodes** are dashed groups, nested as written, titled with the name in bold, the
  type (a deployment node's technology) in brackets and the description.
- **Relations** are routed lines with the label, the technology in brackets and the description, an arrow at
  the end the kind names (`BiRel` both, `Rel_Back` the source), numbered in a dynamic diagram by their place, as Mermaid does.
  `UpdateRelStyle` colours the line, its head and the text.
- A click on an element with `$link` calls `Host.FollowLink`. A boundary's `$link` and a relation's are kept and do nothing:
  Mermaid 12.4.1 follows none of the three (its own tests say the `link` attribute is not rendered), and a click on a boundary
  or a line would also fight the figure's pan. The title, accessibility text and `Summary` are as for the other kinds.
  Raw statements are not drawn.

## Placement

The order of everything is Mermaid's row wrap: the shapes of a boundary in rows of four, then its boundaries in rows
of two below them, as `UpdateLayoutConfig` says, each boundary sized by what it holds. Only the gaps are glimmer's. They are
64 px between cards and 96 px between rows, and wider where the relations that pass through them need it.

The nested layered layout the other graph kinds use was compared on the corpus. It puts elements that no relation joins in
a single column or row (the docs' context diagram came out 2800 px tall, scaled to half), and orders the rest by flow, which
C4 diagrams do not have; the row wrap keeps the author's order, the boundaries as boxes, and a diagram of any size within one
page width. An element with a `%% glimmer: pos` keeps its position; then no gap is fitted, and the lines make do with the room
there is.

The direction in `Rel_U`, `Rel_D`, `Rel_L` and `Rel_R` places nothing, as in Mermaid, which draws only the
arrows. Version 12.4.1 has no `Lay_*` macros. The offsets of `UpdateRelStyle` are kept and not drawn: the label's
place is decided by the router so that no label sits on a line, a box or another label where there is room, and an
offset would undo that.

## Routes

Relations are drawn by [the line router](routing.md), which places the cards in their rows, joins the ones that face each other by straight lines, finds ways round
those for the rest, and then sizes the gaps from what passes through them. C4 gives it Mermaid's rows (`c4_rows.go`), and with them the freedom to make any gap as
wide as it needs: a gap between two boundaries belongs to their row alone, and a boundary can have room between its members and its border.

A person is met at the head or the shoulders from above, and below the shoulders from the side. `GraphNode.ChromeW` and `ChromeH` hold the least size of a
boundary, for lines that run inside it beside its members.

## Differences from Mermaid

- Lines are level and plumb and go round the boxes, not straight across them; labels are on their lines with a backing, not beside a straight line.
- Colours that are not set in the text come from the theme; Mermaid's blues and greys are not used. `%%{init}%%` and front matter `config` change nothing.
- The legend, shadowing, sprites and the offsets above are not drawn.

Scenes: `c4-context`, `c4-container`, `c4-component`, `c4-dynamic`, `c4-deployment`, `c4-styled` and `c4-narrow`, light and dark, in `docs/shots`,
each canvas the size of its figure plus 16 px; all but the narrow one are drawn at zoom 1.

## How clean it is

`TestC4View_Corpus` reads `graphs.RouteAudit` at widths 900 and 360 in both themes: labels on lines, boxes and borders, labels on
their own ends (`LabelsOnOwnEnds`) and pairs of relations alongside each other within 3 px (`RoutesOverlapping`, which counts
them up to a box they share). All three are 0 over the 274 diagrams of both corpora, and `c4Fallbacks`, the list of exceptions, is empty.

`TestC4View_RulesOnTheCorpus` and `TestC4View_RulesOnRandomRows` check the finished boxes, routes and label places against the rules
themselves (see [the line router](routing.md)): facing boxes are joined straight, no two legs run nearer than an
arrowhead's width, every label is clear on its own line, no line runs through a card, a heading or along a border, and no other route
would have fewer bends. The corpus breaks none. On 200 random placements with 1564 relations only the last is broken, by 2: a
route can keep a bend that a better order of routing would have saved.

`BenchmarkC4View_Place` times it: about 5 ms for 10 relations, 20 ms for 30 and 0.13 s for 200 between mostly neighbouring cards. 200
relations between any two of 80 cards take about 0.45 s.
