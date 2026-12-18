# The class view

A `diagram.Doc` of kind class is drawn by `view.Build` as a read-only
[`uml.Diagram`](../widgets/uml/index.md) in the Figure variant, wrapped in the same
figure a flowchart, a state diagram and an entity relationship diagram use (see
[the flowchart view](flowchart.md) for fitting, `Host` and the muted note that counts
lines the reader could not take). This page covers what a class diagram adds: the
class box, the relation ends, namespaces, notes, lollipops and links. The model it
reads is on [class diagrams in the Mermaid codec](class.md).

![Three classes, inheritance and a labelled association with cardinalities](../../shots/class-basic.png)

## Elements

| Model | Drawn |
|---|---|
| class | a box: its stereotype lines, its label with the generic as `<T>`, a rule, its attributes, a rule, its methods |
| annotation (`<<interface>>`) | a stereotype line above the name, as «interface», one line each |
| attribute, method | one row, as `ClassMember.Display()` says it, in source order |
| abstract member (`*`) | the row in italics |
| static member (`$`) | the row underlined |
| class with no attributes (or no methods) | that compartment, and its rule, left out |
| relation | an orthogonal line with the decoration of each end, its label on the line |
| cardinality | beside its end of the line, off the line and clear of the marker |
| `..` lines | dashed |
| relation to the same class | a loop out of the right side, its label beside the loop |
| several relations between two classes | separate lines side by side, each with its own ends |
| `Foo ()-- Bar` | the name Foo, a ball on the line, then Bar |
| namespace | a package around its classes, its title at the top left, nested as written |
| note | the note shape (folded corner) with its text, on `\n` lines |
| note for a class | a note tied to the class by a dashed line with no decoration |
| `direction` | the layout direction of the diagram (top to bottom when there is none) |

![Abstract members in italics, static ones underlined, generics, annotations and a class with nothing in it](../../shots/class-members.png)

Raw statements are never drawn; the diagram draws what the reader understood and a
muted line under it counts the lines left out.

## The class box

The box is `uml.Card` with `Flat` set (see [the entity relationship view](er-view.md)
for the same card): the theme's surface and hairline outline, the stereotype lines and
name centred, the rows left-aligned. The attributes come first, then the methods,
each in the order written, whatever order the text mixed them in. A member shows as
Mermaid's `getDisplayDetails` writes it: `+deposit(amount) : bool`, `~pack() : List<int>`;
`~T~` generics read as `<T>`, and an entity such as `#quot;` as the character it names.

The label is the class's label (`class A["label"]`), and a generic follows it:
`Square~Shape~` is `Square<Shape>`.

## Relations

Each end takes the decoration the text puts there:

| Text | Ends |
|---|---|
| `<\|--` / `--\|>` | hollow triangle |
| `*--` / `--*` | filled diamond |
| `o--` / `--o` | hollow diamond |
| `-->` / `<--` / `..>` / `<..` | open arrowhead |
| `--` / `..` | none |
| `<\|--\|>`, `<-->` | one at each end |

A line with `..` is dashed; the realization `..\|>` is a dashed line with a triangle.
A quoted cardinality sits beside its own end of the line.

![Every relation kind, solid and dashed, each named on its line](../../shots/class-relations.png)

![A loop, two lines between one pair, cardinalities and a lollipop interface](../../shots/class-relations-more.png)

A lollipop's interface is a node of its own (shape `interface`): its name, with the
ball drawn at the end of the line that leaves it, on whichever side that is.

### Room

The layout is `uml.Diagram.ArrangeCompact`: the gap between layers holds the markers
at both ends, the cardinalities and the label of the longest line, a lane for each
line of the busiest class (a class with six lines gets seven lanes, so the router does
not run one through a box), and room beside a class for its loop and the loop's
label. Parts no relation joins are a layer apart, not the layout's wide gap. Markers
are painted over the labels, so a label on a short last stretch cannot hide its
arrowhead, and a label prefers a spot clear of its own heads.

## Namespaces

A namespace is a package, added after the namespace that holds it whatever order the
reader lists them in. Its title is its label, the name as the text gave it where the
id had to change (`namespace A { class A }` has the id `A-namespace`). A class or a
note joins the package of its namespace. A namespace with nothing in it is a box
around its title, as an empty subgraph or composite is.

![Namespaces, one inside another, a namespace named like a class, and relations across them](../../shots/class-namespaces.png)

## Notes

A note is a node. A note for a class is tied to it by the dashed line the reader
makes for it; a free note has no line, and a note inside a namespace sits in its
package.

![A free note, a note for a class and a note in a namespace](../../shots/class-notes.png)

## Colours

`classDef`, `class`, `cssClass`, `:::` and `style` colour a class as they colour a
flowchart node and an entity: the `default` class, the class's own, then its `style`,
with unset parts following the theme. `fill` is the box's fill, `stroke` and
`stroke-width` its outline, and `color` the ink of every row; a fill and no `color`
draws in the more readable of the theme's two inks, in either theme. A `classDef`
applies to every class that names it, wherever the classDef is written (Mermaid applies
it only to classes that already have the name). A dashed outline is not drawn on a box.

![classDef, class and style colours, a link and a callback](../../shots/class-styled.png)

## Links

A class with a `link` or a `click` to an address follows it on a click: the view calls
`Host.FollowLink` with the address, `.#frag` and `#frag` both as `#frag`, and the host
decides what a heading anchor or an address means (see [the diagram view](view.md)).
The pointer shows over the class and its tooltip appears. A callback is kept in the
model and does nothing: no click, no pointer; its tooltip still shows.

## Title and summary

`Doc.Title` draws above the diagram in the Title role. `Summary` reads title,
accessible title and description, then `Class diagram, 3 nodes, 2 edges` (notes and
lollipop names count as nodes), and the figure's `TextSummary` gives the same to an
assistive surface.

A diagram with many lines to one class, drawn from the anonymised wiki corpus:

![A class diagram of the wiki corpus, left to right](../../shots/class-wiki.png)

## Testing

`diagram/view/class_test.go` builds every class diagram of both corpora in both themes
(finite, disjoint node bounds), audits their labels (none on a label or node, a line
only where `classLabelFallbacks` says, one diagram), checks no line runs through a
namespace title and no two markers draw over each other, and has a test per element
above. `uml/class_look_test.go` covers what the view needed of the figure: `ClassLook`,
nested packages, stacked stereotypes, a tooltip with no link, `ArrangeCompact`, loops
and lanes. `graphs` covers the audit's marker count and markers over labels. The
scenes are `class-*` in `cmd/widget-shots/diagramshots`.
