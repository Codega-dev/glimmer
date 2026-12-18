# Block diagrams in the Mermaid codec

`diagram/mermaid/block_*.go` reads and writes `block` and `block-beta`. The reader follows `block.jison` and
`blockDB.ts` at Mermaid 12.4.1: `block_lex.go` is the jison rule table, `block_parse.go` the grammar,
`block_read.go` the database walk that builds the model, `block_write.go` the writer. [The block
view](block-view.md) draws it.

## The model

A block is a `Node`, a nested block a `Group` of role `GroupBlock`, a `space` a `Node` that says so. Every block has a
place among all blocks of the text (`BlockData.Seq`, from 1, in the order the database lists them), which is how a
block's neighbours are ordered: `diagram.BlockTree(g)` gives the blocks of every block, in order.

| Mermaid | Model |
| --- | --- |
| a block | `Node`, key = its id; `Label` is the text, or the id when it has none |
| no brackets, or brackets the database has no type for (`("x"]`, `(-"x"-)`) | `Shape` `""` |
| `["x"]` `("x")` `(("x"))` `((("x")))` `>"x"]` | `ShapeRect`, `ShapeRound`, `ShapeCircle`, `ShapeDoubleCircle`, `ShapeAsymmetric` |
| `{"x"}` `{{"x"}}` `(["x"])` `[["x"]]` `[("x")]` | `ShapeDiamond`, `ShapeHexagon`, `ShapeStadium`, `ShapeSubroutine`, `ShapeCylinder` |
| `[/"x"/]` `[\"x"\]` `[/"x"\]` `[\"x"/]` | `ShapeLeanRight`, `ShapeLeanLeft`, `ShapeTrapezoid`, `ShapeTrapezoidAlt` |
| `<["x"]>(up, left)` | `ShapeBlockArrow`, `Block.Dirs` = `up`, `left` as written (`x` and `y` stay `x` and `y`) |
| `:2` after a block | `Block.Span` (0 when there is none, which reads as 1) |
| `space`, `space:3` | a `Node` with `Block.Space`, `Block.Span` the width, id `space:0`, `space:1`, ... |
| `block:g["T"]:2 ... end` | a `Group` (`Label` `T`, `Block.Span` 2) holding the blocks written inside it |
| `block ... end` | a `Group` with `Block.Anon` and the id `block:0`, `block:1`, ...: neither can be written as an id |
| `columns 3`, `columns auto` | `Block.Columns` of the nested block it is in (`BlockColumnsAuto` for `auto`, 0 for no statement), or `GraphData.Block.Columns` at the top |
| `A --> B` (and `---`, `--x`, `--o`, `<-->`, `==>`, `-.->`, `-..->`) | an `Edge`, key `e0`, `e1`, ... in text order; `Line` solid, thick (`=`) or dotted (`.-`); `ToMarker` arrow, cross or circle; `FromMarker` arrow for `<`; `MinLen` the length (`--->` is 2) |
| `A -- "text" --> B` | the same with `Label` |
| `classDef a fill:#f96,...` | `Doc.Classes["a"]`; a name given twice adds to the class |
| `class A,B a` | `Classes` of each block that has it; the name is the rest of the line, trimmed, so `class A a b` gives the one class `a b`, as the database keeps it |
| `style A fill:...` | the block's `Style`; the last statement wins |
| `block.padding` | `GraphData.Block.Padding` |

`Doc.Validate` holds a block diagram to it: every group a block, spans and columns not negative or below `auto`, arrow
directions only the six words, no label or shape on a space, and no edge to a space or a block with no id.

### How the database treats an id that comes twice

A block is placed where its id is first named. A later mention changes its label (when it gives one that is not the id)
and its shape (when it gives one); its span, arrows and place are the first mention's. The reader does the same and gives
a later mention the facets it wins, so an edit to a label patches the statement that set it last.

### What is raw

A statement Mermaid rejects, or accepts and ignores or garbles, is raw: the editor flags it, the writer keeps it, and the
rest of the diagram still reads, where Mermaid would reject the whole text.

- What the grammar does not accept: a label that is not quoted (`A[x]`) or is empty (`A[""]`) or markdown (`` A["`x`"] ``),
  a link label that is empty or not quoted, a span after the second block of an edge (`A --> B:2`) or twice (`A:2:3`),
  `space :2`, a `classDef` named in capitals `DEFAULT`, the words `default`, `linkStyle` and `interpolate` as ids,
  `accTitle`, `accDescr` (Mermaid's block grammar has no rule for them, so the whole text is an error in Mermaid), a
  stray `end`, a shape or a string left open, and a nested block with nothing in it.
- A nested block with no `end`: its header is raw, and the lines after it are read as blocks of the block around it.
- A `style` of an id no block has, or of two ids (`style A,B`): Mermaid's database fails on them.
- What the database accepts and makes nothing of: `columns 0` (its renderer fails on it), a span or a `space` of 0 or of more
  than 1000, a `class` with no name or for ids none of which is a block, a `style` with nothing in it, a chain of three or
  more blocks (`A --> B --> C` makes a block with no id), a nested block that reuses the id of another nested block, an edge in
  a nested block's header (`block:A-->B`), and a nested block's id given a shape or a label again.
- A mention of an id that an earlier `class` statement named before it was declared, or after a comma and a space
  (`class A, B x`): the database makes a hidden block of such an id, and the block declared after it is never drawn.

Where a nested block repeats an id, the database keeps the first block, but what the second holds still acts: a style, a
class, an edge between blocks that are drawn. The reader does the same: the second block's header and its `end` are raw, and
its statements read as statements of the block around it, with its new ids hidden. A node whose id a nested block takes
becomes that nested block, empty, where the node was.

## Statements

Kinds of the source map: `header`, `columns`, `space`, `node` (one block), `edge` (two blocks and the link), `subgraph` (a nested
block's header, up to its id, label and span) and `subgraph-end` (its `end`), `classDef`, `class` and `style`, with `comment`,
`blank` and `raw` between them. The grammar needs no separator and Mermaid's lexer drops line breaks, so `A B C` is three
statements on one line, and a label may run over several lines. A statement runs from the first byte of its first token to its
last, and to the end of its line when the next statement is on a later line.

The refs are `node:ID` with `decl`, `label`, `shape`, `span` and `dirs`; `group:ID` with `decl`, `label`, `span`, `columns` and `end`;
`edge:KEY` with `decl`, `label` and `line`; `class:NAME/style`; `node:ID/classes`, `/style` (and the same for a group); and
`doc/columns`. A block named again has `decl` on every statement that names it and the other facets on the one that last set
them. A block an edge names first has no span: the database drops it from an edge.

## Canonical forms

| Element | Form |
| --- | --- |
| header | the document's own keyword, else `block-beta` |
| a block | its id, then its shape with the label in double quotes (`id["x"]`, `id<["x"]>(right, down)`), then `:N` for a span above 1 |
| a block with a label of its own and no shape | a square one |
| a `"` in a label | `#quot;` |
| nested block | `block:id["title"]:span`, its `columns`, its blocks indented two spaces more, `end` |
| edge | `A --> B`, or `A -- "label" --> B`; an arrow at the start goes after the label (`-- "x" <-->`), where the database reads it |
| classDef, class, style | `classDef a fill:#f96,stroke:#333`, `class A a`, `style A fill:#f96` |
| indentation | that of the blocks already in the same block, else two spaces |

## What an edit does

An edit changes only the statements, and the parts of them, that it names. A statement is patched in place, so spacing, a
comment after it, a second block on the same line, and an edge's other end stay.

- A new label, shape, span or arrow patches the text between the brackets, the brackets, or the `:N`; a block with no brackets
  that gets a label gets a square one.
- An edge's label, stroke, heads or length patches the link (`--` and `-->` become `-- "x" -->`, and back); the two blocks stay.
- `columns`: the statement is changed in place; a block with none that gets some has a statement after its header; one that is now
  none loses its line. A `space` is resized in place.
- A block added gets a line of its own where its place gives it: ahead of the next block that has a statement, else at the end of
  the block it is in. A nested block added is written whole, with its columns and the blocks in it.
- A block removed takes its statement; an edge statement loses the block and the edge and keeps what is left (`A --> B` with `A` gone is `B`;
  with the edge gone it is `A B`). A nested block removed takes its header and its `end` and leaves what it held where it is, which is the
  block around it.
- Edges, classes and styles added go at the end, after the blocks they name. A class removed from a block goes from the `class` lines that
  gave it, ids and all; a class name a block gained gets a line.

The spliced text is read back and compared with the model. If they differ, the document is written canonically instead, with the raw statements
kept; in the mutation test that happens in 2.5 percent of the writes (48 of 1,912), nearly all of them an edit the format cannot say (the next section).

### What the writer cannot say

These edits change the model, and the text can only say the nearest thing, so the document is written whole (from the model, with its raw
statements kept at the end):

- a span on a block that only an edge has named (`A --> B` takes none);
- a label or a span on a nested block with no id;
- a block moved to another nested block, or to another place among its siblings;
- the ends of an edge changed, and a head at an edge's start that is not an arrow;
- a block added between two blocks that share a statement (`A B`: a statement is not split, so the new block would come before both);
- a nested block with nothing in it (the grammar wants a statement: it is written with `columns auto`);
- ids with a space or a bracket in them, a `class` or a `style` of an id that is not made of word characters, and an id that starts with `%%`.

### What it does not write

- Front matter, directives and the option they set (`block.padding`): they stay as written.
- A shape the grammar has no brackets for: written as a square one.
- A `LineInvisible` edge and a head at an edge's start that is not an arrow: written as a plain line.
- A node's `Link` and `Tooltip`, an edge's `ID`, style and classes, `Doc.Direction` and the accessible title and description: the grammar has no statement
  for them, so an edit to one does not reach the text (the document is not rewritten for it either, since the read-back does not hold them).
- `Pos`, as for the other kinds, goes in the `%% glimmer:` block.

## Differences from Mermaid

- Mermaid rejects the whole text at the first error; the reader keeps the statement raw and reads the rest.
- Labels are kept as written (`<br/>`, entities, markup); Mermaid sanitises them with DOMPurify, and the view draws the text as the
  other kinds do.
- `~~~` is not an invisible link: the lexer reads it as a block named `~~~`.
- A `class` names its blocks with word characters only, and its class is the rest of the line: `class A a b` is the one class `a b`, which no `classDef` names.

## Settings

`block.padding` is read from front matter and `%%{init}%%` directives (the directive wins) into `GraphData.Block.Padding`, in Mermaid's
pixels. Nothing else of the `block` section is read.

## Testing

`diagram/mermaid/testdata/corpus/mermaid-12.4.1/block/` holds 134 inputs: the 30 fences of `block.md`, the 28 strings of
`block.spec.ts` and `blockColorIndex.spec.ts`, the 63 files of Mermaid's end-to-end suites (58 of `e2e/diagrams/block`, four of the layout tests
and one of the rendering spec), the 11 diagrams of the demo page and the two of the examples package (`index.tsv` says where each came from). Mermaid
accepts all 134; the reader makes no statement of any of them raw. `testdata/corpus/block-odd/` holds 157 inputs written for what those leave out;
Mermaid rejects 47 of them and reads 110. 52 files hold raw statements: 45 of the 47 that Mermaid rejects (the other two are empty diagrams) and
7 of those it reads.

`block_conformance_test.go` compares the reader with the fixtures of `testdata/conformance/block/` (Mermaid's own database: the hierarchy with
each block's id, text, type, span, columns, directions, classes and styles, the edges, the classes and the padding). `block_test.go` has a test per
rule above, the edit table (`testdata/edits/block/*.mmd` with golden `*.edited.mmd`), CRLF, no final newline, a document written from code, and a
mutation test over every block diagram of both corpora. A random differential test against Mermaid (over 20,000 generated texts: nested blocks,
every shape and arrow, `class` and `style` with ids that are not there, and single statements made of random tokens) was run by hand when the reader
was written; it found no case where the reader and the database part, but for the label markup DOMPurify closes or drops.
