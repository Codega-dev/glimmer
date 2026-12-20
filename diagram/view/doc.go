// Package view draws a [diagram.Doc]: the read-only picture of a diagram that a
// document embeds.
//
// [Build] returns the widget for a document and [Summary] a one-line reading of
// it for an assistive surface. A [Host] is what the diagram asks of whatever
// shows it (today: follow a link). Each diagram kind registers its own builder
// from its own file's init (flowchart.go draws a flowchart, state.go a state
// diagram and er.go an entity relationship diagram, each as a read-only
// graphs.Graph, c4.go a C4 diagram on the same graph in Mermaid's rows (c4_rows.go), sequence.go a sequence diagram, painted from the geometry
// of sequence_layout.go, and pie.go, xychart.go and sankey.go a pie, an XY chart and a
// sankey diagram, each a charts.Chart inside chartfigure.go's figure, gantt.go a Gantt chart,
// the read-only Gantt figure of package inputs, mindmap.go a mindmap, painted from the
// geometry of mindmap_layout.go, and block.go a block diagram, a read-only graphs.Graph whose
// nodes stand where the column grid of block_layout.go puts them, and architecture.go an
// architecture diagram, the same in the columns and rows arch_place.go works out); C4, block and
// architecture diagrams have their lines from one router, route.go, which sizes the gaps between
// their boxes. Every kind the Mermaid codec reads has a drawing. This package
// holds what every kind shares:
// the shape node, the rich label, the theme defaults, the link behaviour and
// the layout spacing that leaves room for edge labels.
//
// The package is a widget package for every styling rule. A diagram's own
// styles (classDef, style) draw as the raw colours they name, held as
// theme.ColorValue literals by the model (decision 2); every part a diagram
// leaves unstyled reads the theme's tokens, so it is light or dark with the
// page (decision 2b). Its node widgets are unexported and the package exports
// no New constructor: a diagram is a document embed, not a designer widget, so
// it has no catalog entry and no variants.
//
// **invariant:** a part draws raw colour only when the document set it; every
// other colour is a theme token read at draw time, so a theme switch needs no
// rebuild.
// **invariant:** every widget measures to its natural size under
// render.Constraints and draws on the CPU surface, so a Word export can
// snapshot it unchanged.
// **invariant:** only a sankey figure answers the pointer's hover (a node's
// card), and only a Gantt figure takes a click (on a task with an address); no
// figure takes a key or a wheel turn that belongs to the page.
// **invariant:** the view never runs a link callback, and calls Host.FollowLink
// only from a click on a node's outline or on a Gantt task that has an address.
package view
