# The Mermaid codec

`diagram/mermaid` reads and writes Mermaid text as a `diagram.Doc`. It follows
one pinned release, Mermaid 12.4.1, down to the quirks of its grammar files.
This page covers writing; reading is described in the package comment. Nothing
here is drawn: `diagram/view` is a separate package.

## What Write does

`Write(d)` has four cases, from most to least faithful.

1. **Untouched.** No facet differs from `Source.Orig`: the text comes back byte
   for byte, CRLF, tabs, trailing spaces, a missing final line break and raw
   statements included.
2. **Spliced.** A statement none of whose refs changed is copied. A statement
   with a changed ref is re-emitted from the model between its own indentation
   and terminator (`;` stays `;`, a CRLF stays a CRLF). A statement whose
   elements are gone is dropped. What no statement says is added.
3. **Canonical.** A `Doc` with no `Source` is written from nothing: front matter
   if it has a title, the header, groups with their nodes, the other nodes, the
   edges, then classes, styles, clicks and `linkStyle`.
4. **Fall-back.** The spliced text is parsed again and compared with the model.
   If they differ (an edit the text cannot say, such as a group that moved to a
   new parent) the document is written canonically, the raw statements and
   unknown `%% glimmer:` records kept at the end. This is a net, not a plan: no
   edit in the test corpus reaches it.

## Which statements change

A facet is a `(Elem, Part)` pair as the refs of a statement name it. A kind's
writer values every facet of a document as a string; a statement is re-emitted
when one of its refs differs between the model and `Orig`, or for a reason of
its own:

- a `linkStyle` whose edge numbers moved;
- a statement that mentions a node that left the group the statement sits in;
- the first statement that mentions a node whose label, shape or data changed
  when no statement owns those;
- a `subgraph` header with no explicit id, after a group came or went (an
  anonymous subgraph is named by how many closed before it, so the header is
  written with its id);
- a link that spells an edge id nobody has now (Mermaid ignored the duplicate;
  once the first holder is gone, the duplicate would take the id).

How an edit reaches the text, for the flowchart:

| Edit | Result |
| --- | --- |
| label, shape, data of a node | the statement that declares it is re-emitted (`A[One]` becomes `A[Uno]`); a node declared bare gets the decoration on its first mention |
| edge label, arrow, id | the chain that declares the edge is re-emitted |
| edge removed | the chain splits: contiguous intact links stay chained, the vertices that kept a label or shape or `:::class` stay on their own, a bare vertex is added back at the end only if nothing mentions it |
| node removed | its mentions, edges, `style`, `class` and `click` entries go |
| class added or removed | an inline `:::c` or `class X c` that is still wanted stays; the rest are dropped and new ones added as `class X c` |
| style of a node, group or classDef | the first statement whose declarations stop matching the model writes the rest, so changing a colour changes the line that had it; new declarations are added as `style X ...` or `classDef N ...` |
| link, tooltip | `click` statements are re-emitted per id; new ones added |
| edge style, interpolation | `linkStyle` statements are renumbered by the edges' order in the output and re-emitted per distinct style |
| direction | the header (`graph TD;` keeps its `;`) and `direction` lines in groups |
| group label, direction | the `subgraph` header, the `direction` line |
| group added | a `subgraph ... end` block with its direction, members and nested groups, at the end of its parent's body |
| group removed | its header and `end` go; the body stays where it is |
| node moved to another group | its mentions in the old group go (edges that named it move to the top level), and it is added to the end of the new group's body |
| positions | see below |

New statements go at the end of the body of the group they belong to, before
its `end`; at the top level they go before a trailing `%% glimmer:` block. A
statement a `class` or `click` depends on is put before the first of those, so
the vertex exists when they run. They take the indentation of the last
statement in the same body (else the header's plus four spaces) and the
document's line break; a document without a final line break stays without one.

## Positions

One `%% glimmer: pos <id> <x>,<y>` line per positioned node, in node order,
in a block at the end of the diagram. An id that is not a plain word is quoted
with `\"` and `\\` escaped. The block is rewritten only when a position
changed, a positioned node was removed or a node was positioned:

- the first existing `pos` record is replaced by the whole block, the other
  `pos` records (stale ones, for an id that is gone, included) are dropped;
- with no record, the block is added at the very end;
- records of other kinds (`via`, `size`) and malformed lines are never touched.

An edit that changes no position leaves every `pos` line, a stale one too,
alone.

## Canonical forms

| Element | Form |
| --- | --- |
| header | `flowchart TD` / `graph LR` (the keyword the source had; `TD` for an unset direction) |
| node | `ID`; with a label or shape `ID[label]`, `ID(label)`, `ID{label}`, ... the bracket syntax where the shape has one; else `ID@{ shape: name, label: "..." }` |
| label | bare when it is words, digits and ` _.,:!?+-` with no reserved word (`end`, `graph`, `class`, ...), else `"quoted"` with `"` as `#quot;`; a markdown label is `` "`text`" `` |
| edge | `A --> B`, always spaced; `A -->|label| B`; an id is `A e1@--> B`; arrow by stroke and length: `-->`, `--->`, `---`, `==>`, `-.->`, `-..->`, `~~~`, and `x`, `o`, `<` heads |
| group | `subgraph ID[label]`, or `subgraph ID` when the label is the id; a non-word id is written `subgraph "ID"[label]` |
| style | `style ID prop:value,prop:value` |
| classDef | `classDef NAME prop:value,...` (a comma inside a value is `\,`) |
| class | `class IDS name`, one class per statement |
| click | `click IDS href "url" "tooltip" target`; `click IDS call fn(args) "tooltip"`; `click IDS fn` |
| linkStyle | `linkStyle 0,2 interpolate basis stroke:red`, numbers by position in the output |
| accTitle, accDescr | `accTitle: text`; a multi-line `accDescr` is `accDescr {` ... `}` |

A double arrow needs the same head on both ends; an edge with different heads,
or a head at its start only, is written with one head at its end. A shape with
no bracket form (`note`, `fork`, ...) is written as `@{ shape: ... }`.

## What it does not write

- **Front matter, `%%{init}%%` and the title.** They are copied. Editing
  `Doc.Title` or the `frontmatter` and `init` extras of an existing document has
  no effect; a document with no source writes them.
- **A group moved under another parent.** Nesting is physical (or an edge that
  names a subgraph). The fall-back writes the document canonically.
- **A tooltip without a link.** Mermaid has no statement for it.
- **A quoted label in an ellipse shape** `(-text-)`, which takes bare text.
- **Edge order.** An edge added in code goes last; one that changes endpoints
  moves to the end. `linkStyle` numbers follow the output order, not the order
  of `GraphData.Edges`.
- A style is written from `Style.Decls`, the lossless record. Setting only the
  parsed fields (`Fill`, ...) has no effect on the text.

## Testing

`write_test.go` covers `Write(Parse(s)) == s` for both corpora in four forms
(CRLF, lone CR, no final line break, leading blank lines), the edit table
(`testdata/edits/flowchart/*.mmd` and golden `*.edited.mmd`, each case also
naming the exact lines it may remove and add, so a stray change fails), CRLF and
no-final-newline variants of every edit, raw statements, the canonical form
and a fixed-point check. `mutation_test.go` applies random edits (labels,
shapes, nodes, edges, classes, styles, links, positions, groups, moves) to every
flowchart in the corpora, in all three line-ending forms, and requires a valid
source map and a text that reads back as the edited model; `MUT_SEEDS=150`
raises the count and `MUT_DEBUG=1` prints each fall-back.

`conformance_test.go` compares the reader with Mermaid 12.4.1 itself.
`testdata/conformance/gen/gen.mjs` runs Mermaid's parser on every flowchart in the
corpora and commits a JSON projection of its database (vertices, edges, subgraphs,
classes, direction, links) per file under `testdata/conformance/flowchart/`;
`TestConformance_Flowchart` projects our reading of the same file and compares. The
test needs no Node. The generator's README says how to regenerate the fixtures when
the pin moves, and lists where the model differs from Mermaid's database on purpose
(group order, label serialisation, `clickable`, `fill:none`, `curve`).

## Adding a kind

Register a `kindWriter` from the kind's own file's `init`: `facets` (value every
facet of a document as a string, keyed by the refs the reader gives), `plan`
(the `kindPlan` that answers `dirty`, `keep`, `restate` and `adds` for one
write), `header`, `skeleton` and `signature`. The engine does the splicing, the
positions block, the placement of additions and the verification. The reader
for the kind must give every statement the refs its writer needs and nothing
more: a ref the writer does not value never makes a statement dirty.
