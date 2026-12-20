# Mindmaps in the Mermaid codec

`diagram/mermaid/mindmap_*.go` reads and writes `mindmap`. The reader follows `mindmap.jison` and
`mindmapDb.ts` at Mermaid 12.4.1: `mindmap_lex.go` is the jison rule table, `mindmap_parse.go` the
grammar, `mindmap_read.go` the database walk that builds the model, `mindmap_write.go` the writer.
[The mindmap view](mindmap-view.md) draws it.

## The model

The tree is the graph: a node for each box and an edge from each parent to each child, in the
order the text gave them. The root is the one node no edge enters.

| Mermaid | Model |
| --- | --- |
| a node | `Node` with the key `m0`, `m1`, ... in text order (the id an author writes need not be unique, so it is not the key) |
| the id before the shape (`root` in `root((Root))`) | `Node.Mind.Ident`; a node with no shape has its text for an id, so `Ident` is the label's text as written |
| the text | `Node.Label`; `Markdown` is set for `"`...`"` |
| no shape | `Shape` `""` |
| `[` `]` | `ShapeRect` |
| `(` `)` | `ShapeRound` |
| `((` `))` | `ShapeCircle` |
| `))` `((` | `ShapeMindBang` |
| `)` `(` and `(` with any closer but `)` | `ShapeMindCloud` |
| `{{` `}}` | `ShapeHexagon` |
| `-)` and `(-` | `Shape` `""`: Mermaid's database gives them the type of no shape |
| `::icon(name)` | `Node.Mind.Icon`, as written; kept and never drawn |
| `:::a b` | `Node.Classes` (`a`, `b`) |
| the parent | an `Edge` from the parent, key `e0`, `e1`, ... in text order |
| `mindmap.colorBy`, `padding`, `maxNodeWidth` | `GraphData.Mind` (`MindSettings`) |

`diagram.MindTree(g)` reads the tree out of a graph (root, parent, children, depth and the
parent-first order a text lists them in); `Doc.Validate` holds a mindmap to it: no group, one root,
every other node entered by exactly one edge, no cycle.

### How a node finds its parent

The reader does what `mindmapDb.addNode` does, to the letter:

- The first node is the root; its indentation is the base, and every other node's level is its own
  indentation less that.
- A node's parent is the last node before it whose level is lower. The step has no width: `B` at 12
  spaces and `C` at 10 under `A` at 8 are siblings, because the last node indented less than `C` is `A`.
- A level counts characters, so a tab is one, as a space is.
- A node whose level is 0 or less has no parent: it is a second root, and Mermaid rejects it.

### What is raw

A statement Mermaid rejects, or accepts and ignores, is raw: the editor flags it, the writer keeps
it, and the rest of the diagram still reads, where Mermaid would reject the whole text.

- A line the grammar does not accept: a shape left open, two statements on one line (`a[b] c[d]`), `a[]`
  (a shape with no text), a stray `}`, a node whose text starts with the word `mindmap`.
- A node that would be a second root (and the lines of its own branch, which have no parent either
  while they are less indented than the root).
- `::icon(x)` or `:::x` with no node before it, or after a node that was raw, and an icon left open at
  the end of the text.
- `:::` and `::icon()` with nothing after them, which the lexer reads and the database ignores.
- A blank line of spaces right after the header (`mindmap` and then `   `), or after a line that ends in
  a comment: the grammar has no way to end the statement that blank line is. That blank line is the raw
  statement; the line after it reads.

A mindmap with no node at all (`mindmap` and nothing more) is an error to Mermaid's grammar. No line is
at fault, so none is raw: it reads as an empty diagram.

Two facts about the lexer matter to anyone writing a mindmap and are kept as they are. A node with no shape
takes everything to the end of its line as its text, so `a %% note` is a node called `a %% note`; only a
comment after a shape (`a(a) %% note`) is a comment. And text can run over several lines inside a shape,
`a[one` `two]`, which is one statement.

## Statements

Kinds of the source map: `header`, `node`, `icon` and `class`, with `comment` and `blank` between
them. A statement runs from the first byte of its line (its indentation included) through its line
break; a statement with a shape that spans lines runs through the last. `mindmap root` puts the header and
a node on one line, and they are two statements.

The refs are `node:K` with the parts `decl`, `label`, `shape` and `ident` for a node's own line, `icon` for an
icon line and `classes` for a class line. When a node has several icon lines (or class lines), the last is the one
that counts and the only one that declares the facet; the earlier ones are statements with no ref.

## Canonical forms

| Element | Form |
| --- | --- |
| header | `mindmap` |
| node, indentation | two spaces for the root, two more for each level; the document's own step when it has one |
| a node with no shape | its text |
| a node with a shape | `id` + the brackets and the text (`id` left out when it is the text) |
| the brackets | `[x]`, `(x)`, `((x))`, `)x(`, `))x((`, `{{x}}` |
| text that holds `(`, `)`, `]` or `}`, or a line break, or starts with `"`, or a `(` shape's text that starts with `-` | `"x"` |
| markdown | `"`x`"` |
| an icon, a class list | `::icon(name)` and `:::a b` on a line of their own at the node's indentation, after the node |

## What an edit does

An edit changes only the lines it names.

- A new label, shape or id patches that line: the text between the brackets, the brackets, the id. The
  indentation, a comment after a shape, the line break stay. A node with no shape that gets one keeps the
  rest of its line only when it has brackets for it to hang on.
- An icon or class list that changes patches its line; one added gets a line after the node's; one
  emptied loses its line (and the earlier lines it overrode).
- A node added to the tree is a new line in the place its parent and siblings give it: after the last line of
  the subtree before it, indented as its siblings are, or one step more than its parent when it is the
  first child. The step is the document's own, tabs included.
- A node removed, with its edges, takes its lines and those of every node below it. Comments and blank
  lines stay where they are.
- A branch moved (another parent, or another place among its siblings) moves its lines, each as the line
  was but for its indentation. A line is re-indented only where it must be: a node whose indentation
  already puts it under its new parent keeps it. Which lines move is the smallest set that makes the order
  right: the nodes that keep their order in text and in the model stay, and where two sets are as large,
  the branch that changed parent is the one that moves.
- Comments and blank lines are never moved with a node.

The spliced text is read back and compared with the model. If they differ, the document is written
canonically instead, with the raw statements kept; in the mutation test that happens in 0 of 992 writes.

### What it does not write

- A node's `Style`, `Link`, `Tooltip` and `Pos`: a mindmap has no statement for them. A class's style is the
  document's, not the text's.
- A node with no shape whose text holds a bracket, starts with `:::`, `::icon(`, `%%` or `mindmap`, or starts
  with a space: it has no spelling, and is written with a square bracket.
- A label with a `"` inside a quoted form, or a backtick or a `"` inside a markdown one (the lexer has no escape):
  the character becomes `'`.
- Front matter, directives and the options they set. They stay as written.
- A shape the grammar has no bracket for: written as a square one.

## Settings

`mindmap.colorBy` (`branch`, the default, or `depth`), `mindmap.padding` and `mindmap.maxNodeWidth` are read from
front matter and `%%{init}%%` directives (the directive wins) into `GraphData.Mind`; a value that is not one of
the two modes reads as unset. The layout algorithm (`layoutAlgorithm`, `layout:`) is not read.

## Testing

`diagram/mermaid/testdata/corpus/mermaid-12.4.1/mindmap/` holds 89 inputs: the 15 fences of `mindmap.md`, the
31 strings of `mindmap.spec.ts` and `mindmapColors.spec.ts`, the 37 files of Mermaid's end-to-end suites, two
diagrams of its rendering specs, two of the demo page and the two examples of the examples package
(`index.tsv` says where each came from). Two are invalid in Mermaid 12.4.1 (`020`, `021`: a second root). `testdata/corpus/mindmap-odd/` holds 63 inputs written
for what those leave out (tabs, uneven indentation, the header's odd cases, decorations, brackets that do not
match, text over several lines, entities), each checked against Mermaid's database like the rest; 27 are
invalid there and 36 read.

`mindmap_conformance_test.go` compares the reader with the fixtures of `testdata/conformance/mindmap/` (Mermaid's
own database: id, text, type, icon, classes and level of each node, and the three options). `mindmap_test.go` has
a test per rule above, the edit table (`testdata/edits/mindmap/*.mmd` with golden `*.edited.mmd`), CRLF, no final
newline, raw statements kept, a document written from code, and a mutation test over every mindmap of both
corpora. A random differential test against Mermaid (over 40,000 generated texts, half of them with the odd
things above in them) was run by hand when the reader was written; the generator is `gen.mjs`, which takes the kinds to run as arguments (`node gen.mjs mindmap`).
