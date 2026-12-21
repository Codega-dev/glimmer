# The state view

A `diagram.Doc` of kind state is drawn by `view.Build` as a read-only
`graphs.Graph` in the Figure variant, the same figure a flowchart uses (see
[the flowchart view](flowchart.md) for fitting, edge lines and markers, and
`Host`). This page covers what a state diagram adds: how each model element is
drawn, and how the layout keeps notes beside their states and regions apart.
The model it reads is on [state diagrams in the Mermaid codec](state.md).

![A request moving through review: start and end dots, labelled transitions, a self-transition and a state with three descriptions](../../shots/state-basic.png)

## Elements

| Model | Drawn |
|---|---|
| state | a rounded box with its label |
| state with several descriptions | the first as a title, a rule across the box, the rest below it |
| `[*]` start | a filled dot; one per scope (the diagram, each composite) |
| `[*]` end | a ringed dot, one per scope |
| composite | a group: chrome around its members, its label at the top left, each composite in its own direction |
| concurrency region (`--`) | a frameless group with no title; a dashed divider is drawn across the gap between one region and the next |
| fork, join | a bar across the flow: wide in a top-down diagram, upright in a left-to-right one, as the direction of the state's own composite says |
| choice | a small diamond with no text |
| note | the note shape (folded corner) beside its state, joined by a dotted edge, on the side `note-pos` names |
| transition | an orthogonal edge with an arrow, its label on the line |
| self-transition | a loop out of the right side of the state, its label beside the loop |
| transition to or from a composite | an edge that ends on the composite's chrome |

![A composite inside a composite, each with its own start and end, and transitions to and from the outer one](../../shots/state-nested.png)

Raw statements are never drawn; the diagram draws what the reader understood and
a muted line under it counts the lines left out.

## Regions

A composite with `--` has one region group per section. A region draws no frame
and reserves no header row: it is its members and the padding around them, so
the composite's own frame is the only box. Regions with no edge between them lay
out one after another along the composite's flow (stacked in a top-down
composite, side by side in a left-to-right one), and the divider is a dashed
line along the middle of the gap, running on to the composite's frame. The
graph does this with two node fields: `Frameless` and `Divided`
(see [graphs](../widgets/graphs/index.md)).

![A composite with two concurrency regions and the dashed divider between them](../../shots/state-regions.png)

## Notes

A note is laid out with its state as one unit, so it can never land on another
node. A state that has notes is wrapped, with them, in a frameless group that
flows left to right; the dotted edge goes from the state to a note on its right
and from a note to the state on its left (as the reader builds it), which puts
each note on the side the document names. Two more things keep the state in
line with the states above and below it, because the layout centres the whole
unit:

- with notes on one side only, an empty *room* the size of the notes (a
  `Phantom` node: it takes space in the layout and is nothing else) sits on the
  other side;
- with notes on both sides, both are drawn as wide as the wider.

A note on a composite is wrapped the same way. The composite keeps the direction
it had.

![Notes on either side of a state, joined by a dotted link](../../shots/state-notes.png)

## Fork, join and choice

A bar is a fixed-size solid shape. In a left-to-right composite it stands
upright, because the flow direction used is that of the composite the state is
in, not the diagram's.

![A fork and a join across a top-down flow](../../shots/state-fork-join.png)

## Colours

States take colours as flowchart nodes do: the `default` class, the state's
classes, then its `style`; unset parts follow the theme. A composite's `fill`,
`stroke` and `stroke-dasharray` colour its chrome. A title over a custom fill and
no `color` is drawn in the more readable of the theme's two inks, in either
theme. Start, end, fork and choice have no inside, so they draw in the fill, else
the stroke, else the theme's text tone.

![classDef, class and style colours on states and a composite](../../shots/state-styled.png)

## Layout

`stateGraph` adds the start dots first, then the other states, then the composites,
so the layout's cycle breaking begins where the flow begins: a state that
returns to an earlier one is the edge drawn backward, never the way in. Every
node and every composite header has an even width and height, so nodes the
layout centres on one line share an exact centre and the edge between them is a
straight line, not a one pixel jog. [The line router](routing.md) sets the gaps and draws
the lines, as it does for [a flowchart](flowchart.md). The graph pads a region, so two regions stand a
padding apart on either side of their divider, which runs on to the composite's frame however wide
labels make it.

States that go back and forth run two lines side by side, each with its label on it: next to each
other where the states are wide enough, else one after the other along the lines. A line may go
straight on through a fork or a join, from where another ended on the other side of the bar.

## Testing

`diagram/view/state_test.go` builds every state diagram of both corpora in both
themes, checks the nodes are finite and disjoint, and has a test per element
above. `layered_rules_test.go` holds the lines to the rules of [the line router](routing.md).
`graphs/frameless_test.go` covers `Frameless`, `Divided` and `Phantom`.
The scenes are `state-*` in `cmd/widget-shots/diagramshots` (named `state-*`, not
`diagram-state-*`, for the reason the flowchart scenes are `flowchart-*`).
