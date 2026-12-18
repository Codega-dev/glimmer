# Sequence diagram layout

`layoutSequence` in `diagram/view` turns a `diagram.Sequence` into geometry: where every
box, line, bar and text goes. It draws nothing: [the sequence view](sequence-view.md) paints
what the result says and computes no position of its own. The model it reads is on
[sequence diagrams in the Mermaid codec](sequence.md).

```go
l := layoutSequence(doc.Sequence, seqOptions{
	Space:   newSeqSpace(theme.Active().Tokens),
	Measure: seqLabelMeasurer{},
})
```

The function is pure: the same diagram, spacing and measurer give the same result, and the
diagram is not changed. Spacing is a `seqSpace`, resolved from a theme's grid as `Space`
multiples. `seqLabelMeasurer` measures with the rich label the view draws, so a box is the
size its text takes; tests use a fixed-width one. `Wrap` is the diagram's default for a text
with no `wrap:` or `nowrap:` mark. The other options are the diagram's settings
(`sequence.mirrorActors`, `showSequenceNumbers` and `hideUnusedParticipants` of Mermaid's
config): `NoFooter` leaves out the mirrored heads, `NumberAll` numbers every message from 1
whatever `autonumber off` says, and `HideUnused` leaves out a participant no message starts or
ends at, and what names it.

## The result

Everything is in pixels from the diagram's top left corner.

| Field | Holds |
| --- | --- |
| `Participants` | per participant: `Header`, `Footer`, the lifeline's `X`, `Top`, `Bottom` and the `Segments` of it to draw, `Cross` for a destroyed one |
| `Boxes` | the frame of each `box`, with its title |
| `Fragments` | the frame of each fragment, its `Tab` (the keyword), `Label` and `Dividers`; a `rect` has only the frame |
| `Bars` | the activations, outer before nested |
| `Messages` | `From`, `To`, `Text` and `Badge` (the number); `LoopX` for a message to self |
| `Notes` | the box and the text in it |
| `Rows` | the steps down the page, in reading order |
| `Size` | the whole, with its margin |

Every element names its model item (`Message`, `Note`, `Fragment`, `Opened`, ...). Boxes and
frames come in the order they paint. Between kinds, paint boxes, `rect` fills, lifelines,
bars, frame borders, notes, messages, then heads.

A message's end has an `Edge`, what the line attaches to, and an `X`, where the drawn line
stops. They differ when a number or a central circle stands on the edge. `Head` is the
decoration that end carries.

## How it works

The horizontal comes first, because nothing in it depends on a row.

1. **Columns** (`sequence_columns.go`). One walk over the script, with the bars open at each
   step, measures every text and asks for room: two heads side by side, a message or note
   between neighbours, a message to self, a note beside a lifeline, and the margins of the
   frames around each. A text over several columns shares what it lacks evenly among the gaps
   it spans.
2. **Frames.** From the inside out, a fragment is as wide as what its items draw, plus a
   margin.
3. **Rows** (`sequence_rows.go`). A second walk with a cursor that only moves down. Each item
   takes the rows under the last one, so nothing has to be checked against what came before.

The time is linear in the items, plus the participants each message and fragment spans.

## Rules

`seqLayout`'s godoc lists the invariants, and the tests hold every diagram to them. In short:
rows go strictly down the page, no text meets another text or a message line, and a frame is
strictly inside the one around it.

- **Activation bars.** A nested bar is half a bar to the right of the one under it. An
  `activate` or `deactivate` directly after a message of that participant belongs to the
  message, so it draws as `+` and `-` do. A bar nothing closes runs to the lifeline's end.
- **Create and destroy.** The line that creates a participant ends at its symbol. The line
  that destroys one has the cross under it, and that participant has no footer. Either takes
  effect only at the next message, and only if that message names the participant.
- **Text over a lifeline** breaks it. A text that would lie on an open bar moves to the
  nearest clear stretch; when none is wide enough it stays centred, over the bar.
- **An empty fragment** is as wide as the rest of its parent, or as all the participants.
- **A box whose participants are split by others** is one frame per stretch, with the title on
  the first.

## Where it differs from Mermaid

| Mermaid 12.4.1 | Here | Why |
| --- | --- | --- |
| a text over several columns, or on a note over two, can be wider than its span | the columns widen | it ran over its neighbours |
| text is drawn across lifelines and bars | the lifeline breaks, the text avoids bars | legibility |
| a message to self has its text centred on the lifeline | beside it, over the loop | the line ran through the text |
| a created participant's box can reach up into the row above | its row is as tall as the box | overlap |
| a destroyed participant gets a footer box in mid page | a cross under the line | UML's sign, and the box overlapped |
| a bar nothing closes is not drawn | it runs to the end | the text says it is active |
| an empty fragment has no position and breaks the drawing | it has a frame | it is valid text |
| a participant is at least 150 px wide, 50 px apart | 80 px and 32 px | the Body text is smaller |

`par_over` is drawn as `par`, as Mermaid's renderer does. The numbers are Mermaid's too: a
message with no number shown still counts, so a later `autonumber` carries on from it.

## Testing

`sequence_layout_test.go` checks the invariants on every sequence diagram of both corpora (the
real labels and a fixed-width face, wrapped and not, on four grid sizes) and on generated
diagrams, some of which no reader would make. `sequence_layout_cases_test.go` has a test per
rule above.
