# The diagram view

`diagram/view` draws a `diagram.Doc`, read-only. This page covers the shared
foundation every kind builds on: the node shapes, the rich label, theme
defaults, links and the layout spacing that leaves room for edge labels. The
per-kind builders register from their own files and have their own pages
([flowchart](flowchart.md) is the first; [state](state-view.md), [entity relationship](er-view.md), [class](class-view.md), [C4](c4-view.md), [sequence](sequence-view.md), [charts](chart-view.md), [Gantt](gantt-view.md), [mindmap](mindmap-view.md), [block](block-view.md) and [architecture](architecture-view.md) follow).
Every kind the Mermaid codec reads has one.

```go
func Build(d *diagram.Doc, host Host) core.Widget
func Summary(d *diagram.Doc) string
func Draws(k diagram.Kind) bool
func UnreadNote(n int) string
type Host interface{ FollowLink(href string) }
```

`Build` returns the widget for a document with its `Title` above it in the Title
role. A kind with no builder yet shows its summary as a note, so `Build` never
fails; of the kinds a codec reads today none is without. `Draws` says whether a kind has a drawing, which a host asks before it
decides to show source instead. A drawn diagram with lines the reader could not
take gets a muted line under it, `UnreadNote`. `Summary` reads a document in one string for an assistive surface:
title, accessible title and description, then for example
`Flowchart, 16 nodes, 21 edges`.

The package exports no `New*` constructor and registers nothing in the catalog.
A diagram is a document embed, not a designer widget, so its node widgets are
unexported and have no variants. The package holds to the widget styling rules
all the same: geometry through `Space`, text from a role, no constant colour.

## Shapes

A node is a `shapeNode`. It draws the shape named by `Node.Shape` and composes
a label inside. Each shape is one definition (`shapes.go`) of how it sizes
around its label and what its outline is; the outline is a polygon, with curves
sampled finely, and one polygon serves the fill, the stroke, the hit test and
the edge ends.

| Group | Shapes |
|---|---|
| Boxes | rect, round, stadium, subroutine, note (folded corner) |
| Curved | cylinder, queue (a cylinder on its side), circle, double circle, ellipse |
| Polygons | diamond, hexagon, lean right, lean left, trapezoid, inverted trapezoid, asymmetric flag |
| State | start (dot), end (bullseye), fork/join bar, choice (small diamond) |
| Mindmap and C4 | bang (starburst), cloud, person |
| Block | block arrow: a box with a head on each side it points to, the sides given by the node's `Dirs` |

An unknown or empty shape draws as a rectangle, so a diagram that carries a
shape name the view cannot draw stays readable. A state's start, end, fork and
choice have a fixed size and draw no text. A fork turns upright for a
left-to-right diagram.

A node may also carry a **detail**: text drawn under a rule across the box, below
the label (a state's second and later descriptions); the box grows to hold both.
A diagram that needs nodes centred exactly on one line asks for **even** sizes,
and every node is then an even number of pixels wide and high.

`shapeNode` implements `graphs.Outliner`, so an edge ends on the diamond's edge
and not on the empty corner of its box. A click or hover counts only inside the
outline.

## Labels

The label is built from `Text.Lines()`: a column of lines, each a row of words.
Every word is a child `inputs.Label`, so it follows the theme's text roles and
reports itself to page checks.

- Body role for text. Bold and italic come from the run, or from the node's
  `font-weight` and `font-style`.
- Superscript and subscript use the Label role, the small face, shifted up or
  down; the row grows to hold the shift.
- A link run is underlined in the Primary tone.
- Each line is centred on the widest.
- A plain label never wraps: a line is one row, as Mermaid draws it. A markdown
  label wraps at `Space(50)`, Mermaid's 200 px at the default grid.

## Colours

Decision 2: a diagram's explicit styles are content, so they draw as the colours
they name. Decision 2b: everything it leaves unstyled follows the app theme,
light or dark with the page.

| Part | Unstyled | Styled |
|---|---|---|
| Fill | `SurfaceHigh` | the `fill` as written |
| Stroke | `Outline` | the `stroke` as written; `stroke-width` and `stroke-dasharray` apply |
| Text | `OnSurface` | the `color` as written; with a `fill` and no `color`, the more readable of `OnSurface` and `Surface` over it |
| State dot, fork bar | `OnSurface` | the fill, else the stroke |

Colours are read at draw time, so a theme switch needs no rebuild. A translucent
fill is judged for contrast as it shows over the page, and a fill that neither
tone reads well on (a mid grey) has the tone taken toward black or white until
it reaches the text contrast minimum. `fill:transparent` draws no fill.

A node's style resolves in Mermaid's order: the `default` class, each of its
classes in order, the `clickable` class if it has a link, then its own `style`.

## Links

A node whose `Link` has an href shows the pointer cursor over its outline, a
hover tone on its fill, and its `Tooltip` as an `inputs.ToolTip`. A click inside
the outline calls `host.FollowLink`. `.#frag` and `#frag` both become `#frag`;
any other href passes through, trimmed. The view never works out a heading id:
the host decides what an anchor means (the editor sends it to `ScrollToAnchor`).
A link with only a callback does nothing, because a callback is kept for writing
back and never run.

## Spacing for edge labels

A diagram's builder asks `arrangeSpacing` for the layered options it passes to
`Graph.AutoArrangeNested`. An edge's label sits on the stretch of edge between
its two nodes. When the gap between layers is shorter than the label plus the
margin each end needs for its arrowhead, no placement can clear the arrowhead:
there is no room. So the view sizes the gap instead of adding label avoidance to
`graphs`:

- `LayerSep` is the default (`Space(12)`, Mermaid's 50 px) or the longest
  label's extent along the flow (its height top to bottom, its width left to
  right) plus the margins, whichever is more;
- `NodeSep` is the default or half the widest label, so labels on neighbouring
  edges in one layer do not meet.

When labelled edges join the same two nodes (a state that goes back and forth),
their lines run side by side and `graphs` puts each label on the outer side of
its own line, so the pair shares one row; `NodeSep` is then the widest label. A
bundle of three or more has two outer lines, and each line between them takes a
stretch of the flow of its own.

A label drawn inside a group is backed with what shows under it: the group's
fill, and the chrome of each group around it. An unstyled edge, arrowhead or
label inside a group with a fill the document set changes to a readable tone when
the theme's colour would not read on that fill; a colour the document set is
never changed, and an edge that leaves the group keeps the theme's colour.

A diagram with no edge labels gets the defaults. `graphs` keeps labels 14 px
off each end of an edge; the view's margin is `Space(4)`, which stays above it
(a test guards the relation).

## Shots

`go run ./cmd/widget-shots -filter diagram` (and `-dark`) renders three sheets
from `view.Specimen`: `diagram-shapes` (every shape), `diagram-labels` (breaks,
styles, scripts, link, entities, markdown wrap) and `diagram-colours` (theme
defaults beside raw colours, contrast, a dashed thick border, a hovered link).
