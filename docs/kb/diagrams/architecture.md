# Architecture diagrams in the Mermaid codec

`diagram/mermaid/architecture_*.go` reads and writes `architecture-beta`. The reader follows `architecture.langium` (with the `common` and `arch`
grammars it imports), its value converters and `architectureDb.ts` at Mermaid 12.4.1: `architecture_lex.go` is the token set in the order Langium
gives it to Chevrotain, `architecture_parse.go` the grammar, `architecture_read.go` the database walk that builds the model, `architecture_write.go`
the writer. `diagram.ArchSpatial` (in `diagram/architecture.go`) is the placement the database derives from the edges. How the kind is drawn is on
[the architecture view](architecture-view.md).

## The model

A service and a junction are `Node`s, a group is a `Group` of role `GroupArchGroup`, and an edge joins two nodes by the side each end leaves from.

| Mermaid | Model |
| --- | --- |
| `service db(database)[Database] in api` | a `Node`, id `db`, `Label` `Database`, `Arch.Icon` `database`, `Group` `api` |
| `service s "RAM" [Cache]` | `Arch.IconText` `RAM` instead of an icon (a service has one or the other) |
| `junction j in api` | a `Node` with `Arch.Junction`, no label or icon |
| `group api(cloud)[API] in outer` | a `Group`, `Label` `API`, `Arch.Icon` `cloud`, `Parent` `outer` |
| `a:R --> L:b` | an `Edge`, key `e0`, `e1`, ... in text order; `FromSide` right, `ToSide` left, `ToMarker` `MarkerArrow` |
| `<` at the start, `>` at the end | `FromMarker`, `ToMarker` `MarkerArrow`; no head is `MarkerNone`; the line is `LineSolid` |
| `a:R -[title]- L:b` | `Edge.Label` `title` (quotes round it, and `\"` and `\'` inside, are resolved) |
| `a{group}:R -- L:b{group}` | `Edge.FromGroup`, `Edge.ToGroup`: the end attaches to the edge of its node's group |
| `align row a b c` | `GraphData.Aligns`, key `a0`, `a1`, ...: `Dir` `row` or `column`, `Members` in order |
| `title`, `accTitle`, `accDescr` (a line, or a braced block) | `Doc.Title`, `AccTitle`, `AccDescr`; the last of each counts |
| the `architecture` options of front matter or `%%{init}%%` | `GraphData.Arch` (`ArchSettings`: `IconSize`, `Padding`, `FontSize`, `Randomize`, `NodeSeparation`, `IdealEdgeLengthMultiplier`, `EdgeElasticity`, `NumIter`, `Seed`); the directive wins; `useMaxWidth` is not read |

Nodes are listed in the order of the text, services and junctions together, and groups in the order of the text. `Doc.Validate` holds an architecture
diagram to the model: every node has an `Arch`, a junction no title or icon, a service an icon or an icon text and not both, no node a shape, every
group an architecture group, every edge two nodes (not a group: the database fails on one) and a side at each end, and an alignment two or more distinct
services or junctions. `ArchSettings.EffIconSize` and `EffPadding` give the sizes with the renderer's defaults (80, 40); `FontSize` is kept as data (Mermaid's 16), since a drawing reads its text size from a role.

### The database applies the statements in its own order

`architectureParser.ts` adds every group, then every service, then every junction, then every edge, then every alignment, each in the order of the text.
The reader does the same, to decide which statement is raw. So a service may be `in` a group declared after it, and an edge may join nodes declared
after it, but a group's parent must come first, and an id used twice is rejected at the later of the two kinds in that order (a service named
like a group fails, whichever stands first in the text). A statement the database rejects registers nothing: the statements that name it
(an edge to it, an alignment of it) are rejected too.

### What is raw

The reader keeps the line, and reads the rest, where Mermaid rejects the whole text.

- What the grammar does not accept, a statement running to the end of its line: a statement not ended by a line break (two on one line, `;` at the end;
  only the header's line may hold one), a keyword as an id (`in`, `row`, `column`, `align`, `group`, `service`, `junction`), a title or an icon of the wrong
  shape (`[]`, `()`, `(two words)`, an icon after the title, two icons, an icon on a junction, an icon text on a group), an edge with one dash and no title,
  with three dashes, a side that is not one capital letter of `LRTB`, or no colon, `align` with one member or a word other than `row` or `column`, an unterminated
  string or title (the line is read as far as the token goes: a quote left open runs to the next line that closes one, as in Mermaid).
- What Chevrotain's token order does to an id: it takes the first token that matches, not the longest, and the side letters come before the id. An id that
  starts with `L`, `R`, `T` or `B` is that letter and a stray rest (`Lambda`, `Router`, `B`), one that starts with `title` is `title` and a stray rest
  (`titlex`), and an id with a dash at its end is the id and a dash. A keyword followed by more id characters is an id (`inner`, `row2`, `group-1`), and `---`
  followed by a line is a block the grammar hides (the source map keeps it as a comment).
- What the database rejects: an id used twice (a service, a junction and a group share one namespace), a parent that is not a group declared earlier or is the
  node itself, an edge to an id that is not a service or junction (a group is no better than an unknown id: the database dereferences it and fails), a `{group}` end
  on a node whose group is the other end's group, an alignment that names a group or an id that is not there or one twice.
- A header that is not `architecture-beta` (`architecture` is detected and then rejected): the whole body is one raw statement.

What Mermaid accepts and makes nothing of stays in the model as written: an edge whose two sides are the same (`a:R -- R:b`) is an edge, and adds no link to the
placement; an edge to the node itself; the same edge twice; a title given twice (the last is the document's; the others are statements with no facet).

## Statements

Kinds of the source map: `header`, `title`, `accTitle`, `accDescr`, `group`, `service`, `junction`, `edge` and `align`, with `comment`, `blank`, `glimmer` and `raw`
between them. A statement is a line; a quoted title or icon text, and a braced `accDescr`, may run over several. The header's own line may hold a title or one
statement (`architecture-beta service a`): the header's span stops at its keyword. A `%%` comment after a statement belongs to it.

The refs are `group:ID` with `decl`, `label`, `icon` and `parent`; `node:ID` with `decl`, `label`, `icon`, `icontext` and `group` (and `pos`, from a
`%% glimmer:` line); `edge:KEY` with `decl` (the two ends), `from-side`, `to-side`, `from-head`, `to-head`, `label`, `from-group` and `to-group`; `align:KEY/decl`;
and `doc/title`, `accTitle`, `accDescr` on the last statement of each.

## Canonical forms

| Element | Form |
| --- | --- |
| header | `architecture-beta` |
| group | `group id(icon)[title] in parent` |
| service | `service id(icon)[title] in parent`, or `service id "text" [title] in parent` |
| junction | `junction id in parent` |
| edge | `a{group}:R <-[title]-> L:b{group}`; with no title `--` for `-[title]-` |
| alignment | `align row a b c` |
| title statements | `title X`, `accTitle: X`, `accDescr: X`, or `accDescr {` and indented lines `}` for several lines |
| a title in brackets | bare when it reads back as it is; else double quotes with `\"`; else single quotes with `\'` |
| an icon text | double quotes with the escapes the grammar reads (`\"`, `\\`, `\n`) |
| indentation | that of the statements already there, else four spaces |

## What an edit does

An edit changes only the lines it names, and only the token on the line that holds the fact: spacing, a comment after the statement, its indentation and
its line break stay.

- A title, an icon, an icon text, a parent, a side, an arrowhead, an edge's title or a `{group}` is patched where it stands, or added or removed
  (`[title]`, `(icon)`, `"text"`, `in group`, `<`, `>`, `{group}`, `-[title]-` for `--`). A service changes between an icon and an icon text in place.
- A service moved to another group changes its `in`; one moved out loses it; one moved in gets it.
- A statement added goes at the end of the diagram, before a trailing `%% glimmer:` block: groups first, parents before their groups, then services and
  junctions, edges and alignments, each in the order of the model. A title, an accTitle and an accDescr that have no statement go after the header.
- An element removed drops its statement; an edge that joins a removed node goes with it, and a removed member goes out of an alignment, which goes when fewer
  than two members are left. A statement that shared the header's line leaves the header on its own.
- An alignment's members are rewritten in one run (`align row a b c`), its direction in place.

The spliced text is read back and compared with the model; if they differ the document is written canonically. In the mutation test that happens in
1 of 12,480 writes (60 seeds over every architecture diagram of both corpora; none in the 1,664 of the default run), the one a title that opens a quote the
next statement closes.

### What the writer cannot say

These edits change the model, and the text can only say the nearest thing, so the document is written whole (from the model, with the raw statements
and the front matter kept):

- a title (a service's, a group's, an edge's) with a space or a tab at either end (the grammar trims it), or one no quoting round trips (a value that starts
  and ends with a quote and holds a backslash before one);
- a document title or accTitle with two spaces in a row, or a space at either end (read with the spaces made one), a `%%` in a title, accTitle or accDescr
  (it starts a comment), or a line break in the title or accTitle; an accDescr's lines are trimmed and its blank lines gone;
- clearing a title that is in the front matter (the front matter is kept as written);
- an id that is not an id (a space, a non-ASCII letter, a dash at its end, a first letter `L`, `R`, `T` or `B`, a word of the grammar, a start of `title`) and an icon
  name outside letters, digits, underscores, dashes and colons;
- an edge end with no side, or one that is neither plain nor an arrow;
- a group moved under one that stands later in the text (the database reads parents first: the whole text is written with the groups in order, which moves lines);
- the order of nodes or edges changed (no statement owns the order).

### What it does not write

- Front matter, directives and the options they set: they stay as written. `GraphData.Arch` is read-only.
- A node's `Link`, `Style`, `Classes`, an edge's `ID`, `Style`, `Line`, `Classes` and `MinLen`, `Doc.Direction` and `Doc.Classes`: the grammar has no statement for them.
- `Pos`, as for the other kinds, goes in the `%% glimmer:` block. Mermaid ignores positions: the layout is the spatial map's.

## Differences from Mermaid

- Mermaid rejects the whole text at the first error; the reader keeps the statement raw and reads the rest.
- A front matter `title:` is the document's title here; Mermaid's database for this kind leaves it out (its title is only that of a `title` statement).
- Titles and icon texts are kept as written (`<b>`, `&amp;`, `#35;`); Mermaid sanitises them when it draws.
- The models of Mermaid's database list services before junctions; `GraphData.Nodes` keeps the text's order, and `diagram.ArchSpatial` restores Mermaid's.

## The placement the database derives

`diagram.ArchSpatial(g)` is `getDataStructures` of `architectureDb.ts` as a pure function of the model (no layout, no clock):

1. Take the nodes services first, then junctions, each in the order of the text.
2. For each node, in the order its edges were written (an edge counts for both of its ends, twice for an edge to itself), add a link `pair -> other`:
   `pair` is the node's own side and then the other end's (`a:R -- L:b` gives `a` the link `RL -> b` and `b` the link `LR -> a`). The same pair twice
   keeps the later node, in the place of the first. Two equal sides give no link. When the two ends are in different groups and the sides are on one axis
   (`L`/`R`, or `T`/`B`) the groups are recorded as aligned on that axis (`horizontal`, `vertical`), the later edge replacing an earlier one for the same two groups;
   sides on different axes (a bend) record nothing.
3. Take the first node not yet placed, put it at cell (0, 0), and walk breadth-first: for each link not yet visited, the neighbour goes one cell away, by the
   first side of the pair: `L` -1 in x, `R` +1 in x, `T` +1 in y, `B` -1 in y, and, when the second side is on the other axis, one more cell along that
   one (`RT` is (+1, +1), `LB` is (-1, -1), `TL` is (+1, +1), `BR` is (-1, -1)). When the first side is `L` or `R` the step along y goes the way the second side
   looks, not the way the line has to come from: `RT` puts the neighbour above, where its top side looks away from the node. A node can be queued twice and takes the cell of the last route to it; two nodes can
   share a cell. Each walk is one map, and the next unplaced node starts another.

`ArchPlacement` holds the adjacency (`Adj`), the maps (`Maps`: cells in insertion order) and the group alignments (`Groups`). The fixtures hold the same three
structures from Mermaid's own database for all 229 files of the corpora that Mermaid accepts, and the test compares them one for one.

## What Mermaid's renderer does with it

What [the view](architecture-view.md) does in its place is on its own page. Source: `architectureRenderer.ts`, `svgDraw.ts`, `architectureStyles.ts`, `architectureIcons.ts` and the theme files, at 12.4.1, with
`cytoscape-fcose` 2.2.0. Sizes are in Mermaid's pixels; the options are those of `ArchSettings` and the defaults are the constants.

**The layout is a force layout, not a grid.** Mermaid puts the nodes in cytoscape as compound nodes (a group is the parent of what is in it) and runs fcose with
`quality: "proof"`, `randomize` (false), `nodeSeparation` (75), `numIter` (2500), `animate: false`, `nodeDimensionsIncludeLabels: false`, `styleEnabled: false`.
The spatial maps only give it constraints:

- *Alignment constraints:* in each map, the nodes that share an x are one vertical constraint and those that share a y one horizontal constraint, but only nodes of one
  group, or of two groups that `Groups` says are aligned on that axis, or when either is in no group; nodes of two other groups are kept apart in separate
  constraints. A constraint of one node is dropped. Every constraint that holds a member of an `align` statement is dropped; the statements then add their own:
  `align row a b c` makes one horizontal constraint (a shared y), `align column` a vertical one.
- *Relative placement constraints:* from each map, breadth-first from the cell (0, 0): every pair of nodes in cells that touch (left, right, above, below) is
  constrained to stand so, with a gap of `idealEdgeLengthMultiplier * iconSize` (1.5 x 80 = 120). The pair does not need an edge: a node that sits next to another in
  the grid is constrained to it. A cell holds one id in this step: of two nodes in one cell the later is the one that has constraints. `align` adds a chain,
  `a` left of `b` left of `c` (or above) with that same gap, and skips the pairs the heuristic would add again.
- *Contradictory edges* (a ring the sides cannot close, two nodes in one cell, an alignment that fights an edge) are not detected anywhere: fcose is handed
  constraints it cannot all meet. A failure inside fcose (a `RangeError` from `calcGrid`) becomes the error "Architecture layout failed: a declared `align row|column`
  directive likely contradicts the edge directions, or two declared alignments overlap on a shared node" and nothing is drawn.
- *Unconnected nodes* are maps of their own with no constraint between maps. Mermaid always hands fcose an alignment constraint object, even an empty one, and fcose
  then turns tiling and component packing off (packing also needs a layout-utilities plugin Mermaid does not register). So separate components are kept apart only by
  the repulsion (4500) and pulled together by gravity (0.25): nothing sets their places.
- *Edge lengths and springs:* an edge between two nodes with the same parent (both in one group, or both in none) is `idealEdgeLengthMultiplier * iconSize` long (120)
  with the elasticity `edgeElasticity` (0.45); an edge between nodes of different parents is `0.5 * iconSize` (40) with an elasticity of 0.001.
- *Reproducibility:* Mermaid wraps each run in a mulberry32 generator seeded with `seed` (1; 0 leaves `Math.random` alone, and the layout then differs from run to run).
  The layout runs twice: after the first run the edges that bend (sides on two axes) are given their segment weights from the nodes' places, and it runs again.

**Sizes.** A service is `iconSize` x `iconSize` (80) in the layout; its title hangs below it and is not part of that size. A group is a compound node with `padding` (40)
round what it holds, grown by the room of the titles (`compound-sizing-wrt-labels: include`). A junction is an invisible `iconSize` square. The gaps are the ones
above; fcose's own nesting factor (0.1), gravity (0.25) and repulsion (4500) are its defaults.

**Services.**

- A service with an icon draws it in `iconSize` x `iconSize`. The built-in icons are `database`, `server`, `disk`, `internet`, `cloud`, `blank` and `unknown`: each is an 80 x 80
  square filled `#087ebf` with white 2 px strokes (the symbol is white) and no border, drawn in a 0-80 box scaled to `iconSize`. `unknown` is a white question mark (a 67.75 px
  glyph) and is what any name that no registered icon pack knows becomes, a name with a pack prefix (`logos:aws-s3`) included unless the page registered the pack: Mermaid
  fetches the name from the pack when it has one, and the question mark otherwise.
- A service with no icon and no icon text is a tab: `M0,s V5 Q0,0 5,0 H(s-5) Q s,0 s,5 V s Z` for the size `s`, drawn as `node-bkg`: no fill, a 2 px dashed (`8`) stroke in the group
  border colour.
- A service with an icon text is the `blank` icon with the text over it in white, centred, wrapped in a box of `iconSize`, at most `floor((iconSize - 2) / font size)` lines.
- The title is centred under the icon: its centre is `iconSize / 2` across and `iconSize` down, wrapped to a width of `1.5 * iconSize` (120), in the `architecture-service-label` text
  style at `fontSize` (16).
- A junction draws nothing.

**Groups.** A dashed rectangle (stroke `archGroupBorderColor`, the theme's primary border colour, 2 px, dash 8, no fill) at the node's bounding box moved `iconSize / 2` down and
right, and its title at its top left: the text starts 4 px right of the corner (plus the group icon, `0.75 * padding` = 30 square, which sits 1 px in from the corner and pushes the
text right by its width and down by `fontSize / 2 - 3`) and 2 px below it, wrapped to the group's width, anchored at its start.

**Edges.** An edge leaves the middle of the named side of the node's `iconSize` box (`L` the left edge's middle, `T` the top edge's middle, ...) and runs to the middle of the other
node's named side: a straight line (`M start L mid L end`) when the sides are on one axis, a line with one right-angle bend when they are not (the bend is at the target's x and the source's y when the source side is `L` or `R`, and at the source's x and
the target's y when it is `T` or `B`; a bend between nodes that happen to share an x or a y is straight). Edge width
`archEdgeWidth` (3), colour `archEdgeColor` (the theme's line colour), no fill. A head is a filled triangle of side `iconSize / 6` (13.3) in the line colour, outside the node and pointing into it, its tip 2 px inside the end point (a head on an `L` side points right,
on a `T` side down). Mermaid moves the end point of an edge that has `{group}` out by `padding + 4` (44) in the direction of its side, and by 18 more for a bottom side (the
height of a service's title), so it reaches the border of the group instead of the node; an end that is a junction and has no `{group}` is moved `iconSize / 2` towards the junction's middle so the
lines meet at its centre. An edge's title is centred on the line's midpoint: a horizontal edge's is horizontal, wrapped to the edge's length; a vertical edge's is turned 90 degrees
(-90), wrapped to the length over 1.5; a bent edge's is turned 45 degrees, in the direction that follows the bend (`-x * y * 45` with the factors (1,1) for `LT` and `TL`, (1,-1)
for `BL` and `LB`, (-1,-1) for `BR` and `RB`, (-1,1) for the others), wrapped to half the horizontal run.

**Titles.** The diagram's own title is not drawn (the renderer says so: "Add title support for architecture diagrams"); `accTitle` and `accDescr` go to the page's accessibility
text. The view box is fitted to the drawing with `padding` (40) round it.

**What a drawing of the model has to decide itself:** nothing in the database fixes pixel positions, only the maps, the group alignments and the sizes above. The view replaces
the springs by columns and rows.

## Settings

`architecture.iconSize`, `padding`, `fontSize`, `randomize`, `nodeSeparation`, `idealEdgeLengthMultiplier`, `edgeElasticity`, `numIter` and `seed` are read from front matter and
`%%{init}%%` directives (the directive wins) into `GraphData.Arch`, in Mermaid's pixels; `useMaxWidth` is left out. The writer never writes them.

## Testing

`diagram/mermaid/testdata/corpus/mermaid-12.4.1/architecture/` holds 89 inputs: the 6 fences of `architecture.md`, the 21 texts of `architecture.spec.ts` and `svgDraw.spec.ts`,
the 26 of the grammar's own test, the 20 `.mmd` files of the end-to-end suite, the 13 diagrams of the demo pages and the three of the examples package (`index.tsv` says where
each came from). Mermaid rejects 20 of them. `testdata/corpus/architecture-odd/` holds 229 inputs written for what those leave out; Mermaid rejects 90 and reads 139. 108 files hold raw
statements: every text Mermaid rejects, but the two it does not detect as an architecture diagram (`Architecture-Beta`, and text before the header), and no text it reads.

`architecture_conformance_test.go` compares the reader with the fixtures of `testdata/conformance/architecture/` (Mermaid's own database: the groups, services, junctions, edges and
hints, the title and accessibility text, the options, and the adjacency, spatial maps and group alignments `getDataStructures` gives) for all 318 files, and `diagram.ArchSpatial` with the
last three. For a text Mermaid rejects it requires a raw statement, and for an error of the database the statement the message names. `architecture_test.go` has a test per rule
above, the edit table (`testdata/edits/architecture/*.mmd` with golden `*.edited.mmd`: 73 edits, each held to the lines it names), CRLF, no final newline, a document written from
code, the edits the format cannot say, a mutation test over every architecture diagram of both corpora, and two fuzz targets (`FuzzArchParse`, `FuzzArchEdit`).
A random differential test against Mermaid (over 20,000 generated texts, about half of them diagrams Mermaid accepts: groups, services, icons, titles in every quoting, `in`,
edges on every pair of sides with arrows, titles and `{group}`, alignments, and single statements made of random tokens) was run by hand when the reader was written; it found no case
where the reader and the database part.
