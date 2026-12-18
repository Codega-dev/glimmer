# Sequence diagrams in the Mermaid codec

`diagram/sequence.go` is the sequence model; `diagram/mermaid/sequence_*.go` reads and
writes `sequenceDiagram`. The reader follows `sequenceDiagram.jison` and `sequenceDb.ts` at
Mermaid 12.4.1: `sequence_lex.go` is the jison rule table, `sequence_parse.go` the grammar,
`sequence_read.go` the database walk that builds the model, `sequence_write.go` the writer.
The editor does not draw sequence diagrams yet: the fence shows the source, as it does for any
kind that has a reader and no drawing, and `view.Summary` says what the diagram holds
("Sequence diagram, 3 participants, 7 messages"). Where everything in the drawing goes is worked
out already, on [sequence diagram layout](sequence-layout.md).

## The model

A sequence diagram is a script, not a graph, so `Doc.Sequence` is its own payload: the
participants, the boxes, and an ordered body.

| Mermaid | Model |
| --- | --- |
| `participant`, `actor`, a name in a message or note | `Participant`, in the order first named; `Key` `p0`, `p1`, ... in that order |
| alias (`as Alice`, or `alias` in `@{ }`) | `Participant.Label`; the id when there is none |
| `actor`, `@{ "type": "database" }` | `Participant.Kind`: `participant`, `actor`, `boundary`, `control`, `entity`, `database`, `collections`, `queue`, or any other word as written |
| `box COLOR name ... end` | `SeqBox` (`ID` `b0`, ...) and `Participant.Box`; `Color` as written, empty when the text said none |
| `link`, `links`, `properties` | `Participant.Links`, `Participant.Properties` (the value is its JSON text, so a string keeps its quotes) |
| `details` | `Participant.Details`, the element id, kept and never read: a document has no page to look it up in |
| a message | `SeqMessage`: `From`, `To`, `Text`, `Line` (solid or dotted), `Head`, `Ends`, `Central`, `Activate`, `Deactivate` |
| `note left of`, `right of`, `over A` and `over A,B` | `SeqNote` with a `Placement` and one or two `Participants` |
| `activate`, `deactivate` | `SeqActivation` with `On` |
| `autonumber`, `autonumber N`, `autonumber N M`, `autonumber off` | `SeqAutonumber` |
| `create participant`, `destroy` | `SeqCreate`, `SeqDestroy` items |
| `loop`, `alt`, `opt`, `par`, `par_over`, `critical`, `break`, `rect` | `SeqFragment`; `else`, `and` and `option` sections are `SeqBranch`es |
| `title`, `title:` (and the front matter's), `accTitle`, `accDescr` | `Doc.Title`, `AccTitle`, `AccDescr` |
| `:wrap:` and `:nowrap:` marks | the `Wrap` field beside each text |

**Arrows.** `Line` is solid or dotted and `Head` is the arrow (`->>`), none (`->`), a cross
(`-x`), the open head (`-)`) or one of four half arrows: a barb above or below the line, solid
(`-|\`, `-|/`) or as a stick (`-\\`, `-//`). `Ends` says which end carries it: `EndsTo` for
the forward spellings, `EndsFrom` for the reverse ones (`/|-`, `\|-`, `//-`, `\\-`), and
`EndsBoth` for `<<->>` and `<<-->>`. `->>+B` and `->>-B` set `Activate` (the target is
activated) and `Deactivate` (the sender is). `->>()B`, `()->>B` and `()->>()B` set `Central`
to `CentralTo`, `CentralFrom` and `CentralBoth`.

**Why fragments nest.** A fragment holds its items and its branches holds theirs, where
Mermaid's database has a flat list with a start, an else and an end marker. A layout recurses
over a fragment to give it its rows and its depth, and the writer closes it with the `end` it
opened; with markers in one list both would have to match them back up, and a list can say a
diagram that is not one (an `end` with no beginning). The model cannot. A fragment's
statements are the group of its key in the source map, so a message added to it goes before
its `else` or `end`.

**Create and destroy are items.** What matters to a drawing is the row where a participant
appears or ends, and an item has a row; the participant's kind and alias stay its own. A
`create participant X as Xena` statement is both: it declares the participant and is the
`SeqCreate`.

Mermaid's database has habits the reader keeps:

- A participant is made by the first statement that names it, and its place in the list is
  that statement's. A later `participant A as Other` replaces the alias, the kind, and clears
  the links and properties; a later `participant A` or `actor A` with no alias changes nothing,
  not even the kind, and neither does a first `@{ "type": ... }` once the participant exists.
- Text is trimmed, a leading `wrap:` or `nowrap:` (after an optional colon) is a mark and not
  text, and `#59;` and the like stay as written in `Text.Raw`.
- `title` takes the rest of the line as it is, spaces and all, and a `title` statement replaces the front matter's. A `title` with nothing after it takes the next line, as the lexer's `\s` can be a line break.
- `autonumber N` has a step of 1; a bare `autonumber` has neither a start nor a step.
- A box's first word is its colour only when the browser accepts it as one (`rgb(...)`,
  `hsl(...)`, a CSS name); otherwise the whole text is its title. The test fixtures ask jsdom's
  style parser, which stands in for `CSS.supports`.
- `#` starts a comment wherever the lexer is between tokens, so a hex colour after `rect` is a
  comment and the label is empty; a `;` ends the statement, so a text cannot hold one.
- A statement is ended by a line break or a `;`, but the white space before a line break can
  swallow it: a last line with a space after it still ends at the end of the text.
- A participant's name can hold spaces, and runs to the end of the line, so
  `participant A as B` is the participant `A` with the alias `B` but `participant A B as C`
  is one participant with a long name.

## What Mermaid rejects, and what it ignores

Mermaid's database raises an error in a few places, and the whole diagram is rejected. The
reader keeps the statement that raises it as a raw statement and carries on, so the rest of the
diagram still reads:

- deactivating a participant that is not active (`deactivate A`, or the `-` shorthand): the
  statement is raw;
- `create` of a participant that already exists: raw;
- the message after a `create` or `destroy` that does not name its participant: that message is
  raw, and the pending create or destroy is cleared so that one fault does not make every
  message after it raw;
- a participant declared in two boxes: the second declaration is raw.

Statements the grammar accepts and the database does nothing with are raw too: a `link`,
`links` or `properties` whose JSON does not parse (it still names its participant), a stray
character the lexer cannot place (the grammar reads it as an empty line), and an empty
`accDescr { }`. A statement the grammar rejects (`participant` metadata that is not YAML, a
message with no `:`, a `<` or `:` in a participant id, an `end` with no fragment, a fragment
that never ends) is raw as well. An activation, create or destroy that names a participant
nothing declared is kept as it is: Mermaid reads it, without declaring anyone.

## Statements

Kinds of the source map: `header`, `participant` (`participant` and `actor` lines, also inside
a box), `create` and `destroy`, `message`, `note`, `activate`, `deactivate`, `autonumber`,
`links`, `link`, `properties`, `details`, `title`, `accTitle`, `accDescr`, `subgraph` (the
header line of a fragment or a box), `branch` (an `else`, `and` or `option` line) and
`subgraph-end` (an `end`), beside the framing kinds. Several can share a line, separated by
`;`. What is inside a fragment or a box has the key of its fragment or the id of its box as its
`Group`, the branch lines and the `end` too, so indentation and insertion follow the nesting.

The refs are `participant:KEY` with the parts `id` (every statement that names the
participant), `decl` (the statement that set its kind and alias last), `box`, `links`, `props`
and `details`; `item:KEY` with `decl` (everything the item says), `at` (the container it sits
in) and `end`; `group:KEY` for a fragment's or box's header; `box:ID` with `decl` and `end`; and
`doc` with `title`, `accTitle` and `accDescr`. Renaming a participant changes `id` and nothing
else, which re-emits every statement that names it and no other.

## Canonical forms

| Element | Form |
| --- | --- |
| header | `sequenceDiagram` |
| participant | `participant ID`, `actor ID`, `participant ID@{ "type": "database" } as Alias` |
| message | `From->>To: text`; `+` or `-` before the target, `()` around the arrow for a central connection |
| note | `Note over A,B: text`, `Note left of A: text`, `Note right of A: text` |
| activation | `activate A`, `deactivate A` |
| autonumber | `autonumber`, `autonumber off`, `autonumber 5`, `autonumber 5 2` |
| create, destroy | `create participant X as Alias`, `destroy X` |
| fragment | `loop label` ... `else label` ... `end`, indented four spaces inside |
| box | `box COLOR name` with its participants indented, then `end` |
| links, properties | `links A: {"Docs": "https://..."}`, `properties A: {"k": 3}` |
| title | `title text`, `accTitle: text`, `accDescr: text` or a block |
| text | `#` that is not an entity code is written `#35;`, `;` as `#59;`, a line break as `<br/>` |

An edit patches the statement it is about and keeps the rest of its spelling: a new message
text replaces the text token and keeps the spacing of the colon and any trailing comment; a new
participant id replaces the id wherever a statement names it; a new alias replaces the word
after `as` (or adds ` as ...`, or removes it); a new fragment label replaces the rest of its
line. A change of arrow, of shorthand, of a note's placement or number of participants, or of a
participant's kind re-spells the statement, keeping its indentation and `;`.

New items go after the last statement of the item before them in the model, or before the item
after them, or at the end of their container (before the `else` or `end` of a fragment). A new
participant is declared where the order participants are first named in stays the model's: after
the line that names the one before it. Taking out or moving a line that names a participant first
can change that order, and the writer then declares the participants in front of the line that
now does, so that the order is kept.

## What it does not write

- An item moved to another container, items reordered, a participant moved to another box: the
  writer falls back to the canonical text of the whole document.
- A participant id that Mermaid's lexer would read differently (one with `:`, `,`, `;`, `<`,
  `>`, `@` or a leading dash), a text that starts with `wrap:` and is not a mark, and a
  `rect` colour with `#` or `;` in it.
- A `title` or accessibility title edited in the front matter.

## Testing

`sequence_test.go`: the corpus's raw statements, a test per construct, the edit table
(`testdata/edits/sequence/*.mmd` with golden `*.edited.mmd`, each case naming the exact lines it
may remove and add), fixed point, CRLF and no-final-newline, raw statements kept, the document
written from code, and a mutation test over every sequence diagram of the corpus.
`sequence_conformance_test.go` compares the reader with the fixtures of
`testdata/conformance/sequence/`, generated by `gen.mjs` from Mermaid's own database:
participants, boxes, the message list the renderer walks and where each created and destroyed
participant sits in it.
