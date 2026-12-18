# The sequence view

A `diagram.Doc` of kind sequence is drawn by `view.Build` as one figure that paints the
geometry of [the sequence layout](sequence-layout.md). The model it reads is on
[sequence diagrams in the Mermaid codec](sequence.md). The figure fits the width it is given
like a flowchart, takes clicks on participants, and draws on a CPU surface, so a Word export
snapshots it unchanged.

![Three participants, a title, replies drawn dotted and a message to self](../../shots/sequence-basic.png)

## Elements

| Model | Drawn |
|---|---|
| participant, `actor`, `boundary`, `control`, `entity`, `database`, `collections`, `queue` | a symbol of its own kind: a box, a stick figure, a circle with a bar, a circle with an arrow, a circle over a line, a cylinder, two sheets, a cylinder on its side. The label is in the box kinds and under the figures. An unknown kind draws as a participant |
| footer | the same head again at the bottom, unless `mirrorActors` is off or the participant was destroyed |
| lifeline | a hairline, broken behind a text that lies across it |
| activation | a narrow bar in the node fill with an outline, nested bars half a bar to the right; one nothing closes runs to the end |
| message | a line from head to head, solid, or dashed for a dotted one (`-->>`), with its text above it |
| head | filled arrow, none, cross, async (open chevron), the four half heads (a filled or a stick barb above or below), at either end or both |
| central connection | a ring on the lifeline, the head ending at it |
| message to self | a loop out to the right and back, its text beside it |
| autonumber | a badge in the primary colour at the start of the line, its number in the on-primary ink |
| note | a flat box in the node look with a folded top right corner |
| fragment | a frame with a tab holding the keyword, the label in brackets, and a dashed divider with its label for each further section |
| `rect` | a fill behind its rows, as written; a translucent colour keeps its transparency |
| `box` | a frame around its participants, filled as written, with its title |
| `create` | the head stands at the row of the message that makes it, and the line ends at it |
| `destroy` | a cross at the end of the lifeline, and no footer |

![Every participant symbol, with its footer](../../shots/sequence-kinds.png)

![Every line and head, solid and dotted, both ends, a central connection and messages to self](../../shots/sequence-arrows.png)

## Painting the geometry

The figure does not build a `graphs.Graph`. A graph lays out and routes its own edges, and
every position here is already decided: lifelines break behind texts, heads stand on bars, a
message and its text are fixed together. To put that into a graph would mean sizing a node
to each element and then making the router and the label placer return the same lines. What
a figure needs from a graph (fitting to the width, panning, clicks, the CPU surface) is a
page of code, so `seqFigure` is its own widget and `seqPainter` paints the layout.

The painter places nothing. Every rectangle, line and text is where `layoutSequence` says;
if something is missing or wrong in a position, the fix is in the layout, with a test there.
The settings (below) reach the layout as options, which is where they act.

**Fitting.** The figure measures to the whole diagram at the zoom that fits the width, never
above 1 and never below a half, at its full height. Under half it keeps the half and the
reader drags it sideways, as a flowchart does; the wheel is left to the page. A figure that
fits is centred.

**Layers.** The shapes are painted once at the diagram's own size into a layer, and the layer
is composited at the zoom. A zoom of 1 is a pixel for pixel copy. Texts are not part of that
layer when the zoom is not 1: each word is drawn again at the zoom, with an em that is the
zoom times its own, at the place the arrangement at the diagram's size gave it. A letter
scaled down from a raster is soft, and one drawn at its size is not, so the text stays sharp
at every scale. The words never reflow, so a text always fills the box the layout made for
it. Both layers are kept until the theme, the zoom or the surface changes.

![The kinds diagram given less width than it needs, scaled with its text drawn at the size it shows](../../shots/sequence-scaled.png)

## Colour

Everything the document did not colour reads the theme: the node fill and outline for heads,
bars, tabs and notes, `OnSurfaceVariant` for message lines and heads, `Outline` for lifelines
and frames, `Primary` for a badge. A `rect` and a `box` the document did colour are drawn as
written.

What lies on one of those fills takes the ink that reads on it, by the rule a flowchart node
uses for a custom fill (`inkOn`): texts, lines, lifelines and frame borders. Fills stack, so
the ground at a point is the page with each fill over it in paint order, a translucent one
judged as it shows. A line or a text that crosses the edge of a fill changes colour there, since
no one ink may read on both sides. Participant
heads, notes and tabs keep their own look whatever is under them.

![Boxes and rect fills, with the ink that reads on each](../../shots/sequence-boxes.png)

## Settings

Three settings of Mermaid's `sequence` config, and `wrap`, are read by the codec from the
front matter's `config:` and from `%%{init}%%` directives, a directive over the front matter,
into `Sequence.Settings`. The text is not changed and the writer emits nothing new.

| Setting | Default | Effect |
|---|---|---|
| `wrap` | off | a text wraps unless marked `nowrap:` |
| `mirrorActors` | on | off leaves out the footer heads; the lifelines end where they would have |
| `showSequenceNumbers` | off | every message is numbered from 1, and `autonumber off` does not turn it off |
| `hideUnusedParticipants` | off | a participant no message starts or ends at is left out, with the notes, bars and the rest that name it |

Other keys of the config (`actorMargin`, `width`, themes and the like) are kept in the text
and do not change the drawing, as the colours of a Mermaid theme do not.

![Settings from the front matter: no mirrored heads, numbers, an unused participant left out, wrapping](../../shots/sequence-config.png)

## Links

A participant's `link` and `links` follow when its head or its footer is clicked, through
`Host.FollowLink`, with the same reading of `#` as the other kinds: `.#frag` and `#frag` are
the anchor `#frag`, and the host owns what that means. A participant with one link follows it
on a click. A participant with several opens glimmer's menu at the click, a row for each in the
order given, and a row follows its link. A press that travels is a drag of the figure, not a
click. The pointer shows over a head that has a link. A text link run inside a label is drawn in
the link tone and is not clickable, as in the other kinds.

`properties` and `details` are kept in the model and not drawn: a document has no page to look
up the element a `details` names. Raw statements are never drawn; the muted note under the
figure counts them.

## Where it differs from Mermaid

Mermaid's own differences are in [the layout page](sequence-layout.md). The drawing adds:

| Mermaid 12.4.1 | Here | Why |
|---|---|---|
| participants coloured by role, a dark badge | the theme's node look, a primary badge | colours of an unstyled part are the theme's |
| curved self-message arrow | a square loop | glimmer's orthogonal lines |
| links in a menu that appears on hover | a click follows one link, or opens a menu | a figure has hover for the pointer only |
| `properties` and `details` | kept, not drawn | there is no page to read them from |

## Testing

`sequence_test.go` builds every sequence diagram of both corpora in both themes, at its
natural size and at half the width, and checks each element on a picture: the symbols differ
by kind, a bar is filled, the heads at the ends the model gives, dotted and solid lines, the
central ring, notes, frames and dividers, fills as written with their transparency, the ink
over them, created and destroyed participants, the settings, the links and drag, and that text
at a half zoom is crisper than a scaled copy of the full size one. The `sequence-*` scenes of
`cmd/widget-shots/diagramshots` show each element in light and dark.
