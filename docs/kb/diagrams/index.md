# Diagrams

The `diagram` package is glimmer's format-neutral model of a diagram and the
contract a text format implements to read and write it. This page covers the
model and the codec contract. Codecs live beside the package (`diagram/mermaid`
is the first) and drawing lives in `diagram/view`; each has its own page. Every
kind the Mermaid codec reads is drawn.

## Why a model

The model holds meaning, not syntax. A codec maps text to a `Doc` and back; a
view draws a `Doc`. Nothing in the model names a text format. A fact only one
format has goes in `Extras` under that format's namespace.

Two promises shape the design:

- **Nothing is dropped.** A statement a codec cannot read is kept as a
  `RawStatement`; a header it cannot place gives `KindUnsupported` and the whole
  body is one raw statement.
- **Untouched text is written back byte for byte.** The codec keeps a `Source`
  map beside the model, and only statements whose facets changed are re-emitted.

## The document

A `Doc` carries a `Kind` (flowchart, state, class, er, sequence, mindmap, c4,
block, architecture, pie, xychart, sankey, gantt, or unsupported), an optional
`Sub` for a kind-level variant, titles, a `Direction`, named `Classes` (with
`ClassOrder`, since a map has none), `Extras`, `Raw` statements and the
`Source` map.

Exactly one payload pointer is set, chosen by `Kind`: `GraphData` for the
node-and-edge kinds, otherwise `Sequence`, `Pie`, `XY`, `Sankey` or `Gantt`.
`Doc.Validate` reports a mismatch and the other structural faults: duplicate or
empty ids, an edge to an unknown id, an unknown or cyclic group parent, a
`ClassOrder` that disagrees with `Classes`, and a source map with a gap.
`Doc.Clone` deep-copies everything, source map included.

A `GraphData` holds `Nodes`, `Edges` and `Groups` in declaration order. A node has a
`Shape`, a label, classes, an inline `Style`, an optional `Link`, a manual `Pos`
(nil means auto layout) and one optional kind payload (`ClassData`,
`EntityData`, `C4Data`, `ArchData`, `MindData`, `BlockData`). An edge has end
ids, labels, a `LineKind`, a `Marker` at each end and an architecture `Side`.
A group nests through `Parent` and has a `GroupRole`.

`Sequence` is the first payload that is not a graph: participants, boxes and an ordered body
of items (messages, notes, activations, autonumbers, create and destroy, and fragments that
hold their own items); it is deep-copied by `Doc.Clone` and checked by `Doc.Validate`.

The payloads are filled in as each kind arrives. The chart payloads (`Pie`, `XYChart`,
`Sankey`) hold what the text wrote, with the number text beside each value and derived
ranges worked out by `XYChart.Resolve`. `Gantt` holds sections and tasks with their start and
end as written; `Gantt.Schedule` works out the dates. `EntityData` is the first with
content: an entity's attributes (`EntityAttribute`: type, name, keys, comment), in
the order the source gives them. The entity relationship cardinalities are
`Marker`s (`MarkerOne`, `MarkerZeroOrOne`, `MarkerOneOrMore`, `MarkerZeroOrMore`
and `MarkerMDParent`). `MindData` (a mindmap node's id as written and its icon name) and
`GraphData.Mind` (the mindmap's options) are the mindmap's; the tree itself is the graph's edges,
which `diagram.MindTree` reads and `Doc.Validate` holds to one root and no cycle. `BlockData` (a block's
column span, a nested block's columns, a `space`, a block arrow's directions and the block's place in the
text), `Group.Block` (the same for a nested block) and `GraphData.Block` (the top level's columns and the
padding) are the block diagram's: a nested block is a `Group` of role `GroupBlock`, and `diagram.BlockTree`
lists the blocks of every block in order.
`ArchData` (a service's icon or icon text, or that a node is a junction), `Group.Arch` (a group's icon), `Edge.FromGroup`/`ToGroup`
(`{group}`), `GraphData.Aligns` (`align row` and `align column`) and `GraphData.Arch` (the options) are the architecture diagram's: an edge
names the side of each node it uses (`Edge.FromSide`, `ToSide`), and `diagram.ArchSpatial` works out from the sides the grid cell each node stands in.

## Text

A `Text` is a label's raw string plus a `Markdown` flag. `Lines()` is the display
reading, used only by the view:

- line breaks: `<br>` in any case or spacing, a literal `\n`, a real newline;
- inline tags: `<b>`/`<strong>`, `<i>`/`<em>`, `<sup>`, `<sub>`, and
  `<a href>` as a link run; any other tag is dropped and its text kept;
- entities: HTML (`&amp;`, `&#35;`) and Mermaid codes (`#quot;`, `#35;`);
- in a markdown string, `**x**`/`__x__` bold and `*x*`/`_x_` italic.

glimmer draws no HTML, so this is the whole of it.

## Styles and colours

A `Style` keeps every declaration as written (`Decls`) and parses the drawn
properties out of them: `fill`, `stroke`, `stroke-width`, `stroke-dasharray`,
`color`, `font-weight`, `font-style`. Everything else stays in `Decls` and is
not drawn; in particular `font-size` cannot be, because glimmer text reads a
role, never a size. A value that does not parse leaves its field nil.
`fill:none` and `stroke:none` parse to transparent. `s.Over(base)` layers `s` on
`base`; a node resolves theme default, then `default` class, then its classes in
order, then its own style.

Colours parse to `theme.ColorValue{Literal: c}`: CSS names, `#rgb`, `#rgba`,
`#rrggbb`, `#rrggbbaa`, `rgb()`/`rgba()` and `hsl()`/`hsla()` in comma or space
syntax, and `transparent`. A diagram's own colours are content, not theme
tokens, so they are literals, built from data (the CSS names are a table of hex
strings), which is why the `raw-color` rule never has a constant to flag here.
Parts of a diagram with no explicit style draw from the glimmer theme, not from
any theme the source text names.

## Extras

`Extras` is `map[namespace]map[key]string`. `Set` is copy-on-write and returns
a new `Extras`; `Clone` deep-copies. A nil `Extras` is empty.

## The source map

```go
type Source struct { Codec, Text string; Stmts []Stmt; Orig *Doc }
type Stmt   struct { Start, End int; Kind string; Refs []Ref; Group string }
type Ref    struct { Elem, Part string }
```

`Stmts` partition `Text` exactly: each span runs from the first byte of a
line's indentation through its terminator, and `Source.Check` asserts there is
no gap and no overlap. `Refs` name the model facets a statement declares
(`Elem` `node:A`, `edge:e3`, `group:sg1`, `class:hot`, `doc`; `Part` `decl`,
`label`, `shape`, `style`, `classes`, `link`, `pos`). `Orig` is a deep copy of
the model as parsed, so the writer can compare each facet against it.

## Codecs

```go
type Codec interface {
	Name() string
	Sniff(src string) bool
	Parse(src string) *Doc
	Write(d *Doc) string
	Capabilities() Capabilities
}
```

`Parse` never fails. `Write` follows six rules:

1. An untouched document writes back identically: `Write(Parse(s)) == s`.
2. A statement none of whose refs changed is copied byte for byte.
3. A statement with a changed ref is re-emitted canonically, keeping its
   indentation and terminator. A facet declared by several statements is
   re-emitted in the one that set its final value.
4. A removed element drops out of every statement that mentioned it; a
   statement left empty goes with its terminator.
5. An element with no statement is written canonically at the end of its
   group's body, or the end of the top level.
6. A `Doc` with a nil `Source`, or one from another codec, is written
   canonically.

`Capabilities` says which kinds the codec handles, how it stores positions
(`PositionsNone`, `PositionsComment`, `PositionsNative`) and whether `Write`
re-emits edits. A codec registers itself from `init` with `diagram.Register`;
`Lookup` finds one by name and `All` returns them sorted, as a copy the caller
may change. A duplicate name panics at start-up.

## See also

- [The Mermaid codec](mermaid.md): how the Mermaid codec writes an edited
  document, the canonical forms and the edit-to-statement mapping.
- [The diagram view](view.md): the shapes, labels, theme defaults, links and
  layout spacing every kind's drawing builds on.
- [State diagrams in the Mermaid codec](state.md): the state reader and writer, the model
  mapping and the statements left raw.
- [Entity relationship diagrams in the Mermaid codec](er.md): the ER reader and writer,
  the model mapping, subgraphs and the statements left raw.
- [Sequence diagrams in the Mermaid codec](sequence.md): the sequence model (participants,
  boxes, nested fragments, messages with every arrow form), the reader and writer, and what
  Mermaid's database rejects.
- [Sequence diagram layout](sequence-layout.md): the geometry a sequence diagram is drawn
  from, how columns, frames and rows are placed, and where it differs from Mermaid.
- [The sequence view](sequence-view.md): how a sequence diagram is drawn from its layout: a symbol
  per participant kind, every head, fragments, boxes and fills with readable ink, settings, links.
- [The entity relationship view](er-view.md): how an entity relationship diagram is
  drawn: entities as cards with aligned attribute columns, crow's-foot markers,
  identifying and non-identifying lines, subgraphs and colours.
- [C4 diagrams in the Mermaid codec](c4.md): the five headers, every element, boundary and relation macro,
  the styles and layout configuration, the statements left raw and the differences from Mermaid.
- [The C4 view](c4-view.md): how a C4 diagram is drawn: cards in their outlines, dashed boundaries, labelled
  relations, Mermaid's row-wrap placement, styles, and why it is the placement.
- [Class diagrams in the Mermaid codec](class.md): the class reader and writer, the model
  mapping and the statements left raw.
- [Pie, XY and sankey charts in the Mermaid codec](charts.md): the three chart readers and
  writers, what each model holds, the options read from front matter and directives, and the
  statements left raw.
- [The pie, XY and sankey chart views](chart-view.md): how a pie, an XY chart and a sankey
  diagram are drawn on a `charts.Chart`: slices and percents, legends, bars and lines in
  statement order, both orientations, data labels, a sankey's columns, ribbons, colours and
  hover card, and where each differs from Mermaid.
- [Gantt charts in the Mermaid codec](gantt.md): the Gantt model (sections, tasks with their start
  and end as written), the schedule that works out the dates exactly as Mermaid does and with no
  clock or time zone, the date and axis formats, and the statements left raw.
- [The Gantt view](gantt-view.md): how a Gantt chart is drawn: sections as brackets with their tasks
  beneath, the tags told apart by shape, excluded days shaded, markers, the today line, the axis
  settings, tasks that cannot be placed, links, and where it differs from Mermaid.
- [Mindmaps in the Mermaid codec](mindmap.md): the mindmap model (the tree as edges, the id a node is
  written with, icons and classes), how a node finds its parent whatever the indentation, what is raw,
  and how an edit adds, removes and moves a branch.
- [The mindmap view](mindmap-view.md): how a mindmap is drawn: a two-sided tidy tree read clockwise, branches
  in palette colours that fade and thin with depth, every shape, wrapped labels, and what is kept and not drawn.
- [Block diagrams in the Mermaid codec](block.md): the block model (blocks, nested blocks, spaces, spans, columns,
  arrows, edges), how the database treats an id that comes twice, what is raw, and how an edit patches a label, a span, a
  shape, the columns, an edge's label, or adds and removes a block in a nested block.
- [Architecture diagrams in the Mermaid codec](architecture.md): the architecture model (services, junctions, groups, edges by side,
  `{group}` ends, alignments), the order in which Mermaid's database applies the statements, what its lexer does to an id, what is raw, how an
  edit patches a title, an icon, a side, an arrowhead or a parent, `diagram.ArchSpatial`, and what Mermaid's renderer does with the placement.
- [The architecture view](architecture-view.md): how an architecture diagram is drawn: services in columns and rows worked out from the sides, the groups and the
  alignments, what gives way when they contradict each other, icons, junctions, lines on the sides named, the options, and where it differs from Mermaid.
- [The block view](block-view.md): how a block diagram is drawn: a column grid with spans, spaces and nested blocks, every
  shape and block arrow, edges routed round the blocks, styles as written, and where it differs from Mermaid.
- [The line router](routing.md): how the lines of every kind with boxes but the mind map are drawn: what it is given, straight lines first and the rest round
  them, gaps sized from what passes through, how a grid and a lattice keep their promises, named sides and groups as ends, and how it is tested.
- [The class view](class-view.md): how a class diagram is drawn: boxes with
  stereotypes, members and generics, every relation end, namespaces as packages,
  notes, lollipops, colours and links.
- [The state view](state-view.md): how a state diagram is drawn: states, composites,
  regions, notes, bars and choices.
- [The flowchart view](flowchart.md): how a flowchart becomes a read-only graph
  figure, and what the editor's `mermaid` fence shows.
- [Testing and conformance](../testing-and-conformance.md): the doc and
  invariant gate this package passes.
- [GLFM](../glfm.md): the document format that fence-embeds a diagram.
