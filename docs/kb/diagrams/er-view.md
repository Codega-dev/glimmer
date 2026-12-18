# The entity relationship view

A `diagram.Doc` of kind ER is drawn by `view.Build` as a read-only
`graphs.Graph` in the Figure variant, the same figure a flowchart and a state
diagram use (see [the flowchart view](flowchart.md) for fitting, edge lines and
`Host`). This page covers what an entity relationship diagram adds: the entity
card, the cardinality markers, and how the layout makes room for them. The model
it reads is on [entity relationship diagrams in the Mermaid codec](er.md).

![Customers, orders and line items, with an entity that has no attributes](../../shots/er-basic.png)

## Elements

| Model | Drawn |
|---|---|
| entity | a flat card: its name centred over a rule, then one row per attribute |
| attribute | a row of aligned columns: type, name, keys, comment |
| entity with no attributes | the name box alone |
| relationship | an orthogonal line with a cardinality marker at each end, its role on the line |
| identifying (`--`, `to`) | solid |
| non-identifying (`..`, `optionally to`) | dashed |
| role | the line's label; an empty role has no label |
| relationship to the same entity | a loop out of the right side, its label above it |
| several relationships between two entities | separate lines side by side, each with its own markers |
| subgraph | a group around its members, its title at the top left, nested as written |
| `direction` | the layout direction of the diagram, or of one subgraph |

## The entity card

The card is `uml.Card` with `Flat` set, so it looks like a class box in a
[figure](../widgets/uml/index.md): the theme's surface and hairline outline, the
name centred, and the attribute rows left-aligned under a rule. The name is the
card's `HeaderContent`, a Markdown label, so `**bold**` and `*italic*` in a name or
alias apply.

The attribute rows are one table. Its columns, left to right, are the type, the
name, the keys (`PK`, `FK`, `UK`, joined by commas) and the comment. Every cell of
a column starts at one x, and a column is as wide as its widest cell. A column that
no attribute of that entity uses has no width and no gap, so an entity with no
keys and no comments is two columns wide. A comment is at most `Space(50)` wide (the
Markdown wrap width) and wraps beyond that; its row grows to hold every line and the
shorter cells of the row sit at its top, so nothing is clipped. The type and
comment are in the theme's muted ink and the name in its text ink.

![All four columns, a long comment wrapped over two lines](../../shots/er-attributes.png)

## Cardinality markers

Each end of a relationship takes the marker of the cardinality written on that
side: exactly one (two bars), zero or one (a bar and a ring), one or more (a crow's
foot and a bar) and zero or more (a crow's foot and a ring). The ring is hollow,
and the line stops short of it, so the line never runs through it.

`u`, Mermaid's parent cardinality, has no marker. Mermaid 12.4.1 asks for a marker
named `md_parent` that its renderer never defines, so the line ends bare at the
entity; the view does the same, instead of inventing a symbol the reference lacks.
The model keeps the cardinality, so the text writes back as it was.

![Every cardinality at both ends, solid and dashed, and the parent cardinality](../../shots/er-cardinalities.png)

## Room for the markers

A crow's foot reaches 20 px or more from its entity, and a line has one at each
end, so the default gap between layers would leave no line between them. The view
adds the reach of the widest pair of markers to the gap between layers, on top of
what the role's label needs (see "Spacing for edge labels" on
[the diagram view](view.md)).

Two or more lines that end on one side of an entity must not draw their markers
over one another. `graphs` spreads such ports until the markers clear (the wide
markers: triangles, diamonds, the lollipop, and the cardinalities), and for lines
that run straight and side by side, which have no lane to slide, a graph with a
cardinality marker asks the router for a spacing of one marker plus a gap. A mid
label keeps off the boxes the markers draw in, so a role sits on the stretch of
line between them. Where three or more lines join one pair of entities, `graphs`
moves them apart until the label of a line between two others fits between them
(`spreadLabelledBundles`); only where the narrower entity has no room for that do
the lines stay close and the label sit on its neighbours.

![One entity with a line to itself, two relationships between one pair, and an empty role](../../shots/er-self-parallel.png)

## Subgraphs, direction and colours

A subgraph is a group, built as a flowchart's is, and a group's title is an obstacle
to routes and labels (see [graphs](../widgets/graphs/index.md)). A group is added
after the one that holds it, whatever order the codec lists them in. An entity
joins the group that lists it. A `direction` in a subgraph lays its members out
that way.

![Nested subgraphs, one running left to right, and a relationship between groups](../../shots/er-subgraphs.png)

`classDef`, `class`, `:::` and `style` colour an entity as they colour a flowchart
node: the `default` class, the entity's classes, then its own `style`, with unset
parts following the theme. `fill` is the card's fill, `stroke` and `stroke-width`
its outline, and `color` the ink of its name and every cell; a fill with no `color`
draws in the more readable of the theme's two inks. A dashed outline is not drawn
on a card. A role is plain text on the line, as a flowchart's edge label is: its
Markdown is read (`**x**` shows as x) but a line has one face, so it is not bold.

![classDef, class and style colours, and Markdown in an entity name and a role](../../shots/er-styled.png)

A denser schema, with eight entities:

![Eight entities, keys and relationships of every cardinality](../../shots/er-schema.png)

## What is not drawn

A statement the reader could not take is kept raw and not drawn. When there are
some, a muted line under the diagram counts them, as for a flowchart. Raw
statements change nothing else: the rest of the diagram draws as if they were not
there.

## Testing

`diagram/view/er_test.go` builds every entity relationship diagram of the Mermaid
corpus in both themes, checks the entities are finite and disjoint, and audits the
labels (none on a label, a line or a node, and no line through a group title), and
has a test per element above. `graphs/port_spread_test.go` covers the spreading
for 2, 3 and 6 lines on one side, and `graphs/group_title_test.go` the group
titles. The scenes are `er-*` in `cmd/widget-shots/diagramshots`.
