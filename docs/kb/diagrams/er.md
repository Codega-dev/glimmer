# Entity relationship diagrams in the Mermaid codec

`diagram/mermaid/er_*.go` reads and writes `erDiagram`. The reader follows
`erDiagram.jison` and `erDb.ts` at Mermaid 12.4.1: `er_lex.go` is the jison rule table,
`er_parse.go` the grammar, `er_read.go` the database walk that builds the model,
`er_write.go` the writer. Nothing draws it yet: an `erDiagram` fence shows as source,
under the note every undrawn kind gets (`view.Draws(diagram.KindER)` is false).

## The model

The model is what Mermaid's renderer is given, not the statements.

| Mermaid | Model |
| --- | --- |
| entity | `Node` named as written (quotes dropped); the alias, when it has one, is the `Label`, else the name is |
| attribute | `Node.Entity.Attributes`: `Type` (with a trailing `?` when optional), `Name`, `Keys` (`PK`, `FK`, `UK` as written), `Comment` |
| relationship | `Edge` (key `e0`, `e1`, ... in text order); `FromMarker` is the cardinality written first, beside the `From` entity, `ToMarker` the second |
| cardinality | `MarkerOne`, `MarkerZeroOrOne`, `MarkerOneOrMore`, `MarkerZeroOrMore`; `u` is `MarkerMDParent`, which the model gained for it |
| `--`, `to`, and the dotted `..`, `.-`, `-.`, `optionally to` | `LineSolid` (identifying) and `LineDotted` (non-identifying; Mermaid draws it dashed) |
| role | the edge `Label`; `""` is an empty label |
| subgraph | `Group` with `GroupPlain`; its title is the `Label` (the id when there is none); nested as Mermaid nests it |
| `direction` | `Doc.Direction` for the last one at the top level, `Group.Direction` for the last in a subgraph; unset when there is none |
| classDef, class, `:::`, style | `Doc.Classes`, `Node.Classes` and `Node.Style` (`Group.Classes` and `Group.Style` for a subgraph) |
| accTitle, accDescr | `Doc.AccTitle`, `Doc.AccDescr` (the last of each) |

Every entity name and role draws as Markdown in Mermaid (`labelType` is `markdown`); the
model keeps the text as written and the view will read it so.

The cardinalities have a word form each (`one or zero`, `zero or more`, `many(0)`, `only one`,
`1+`, `0+`, ...) and so does the line (`to`, `optionally to`); the source map keeps how a
statement was spelled, and the model keeps what it says. `1` is a cardinality when white
space and a word follow it and an entity name otherwise, and `u` a cardinality only before
`.`, `-` or `|`; the lexer decides, as Mermaid's does.

Mermaid's database has habits the reader keeps:

- An entity named like a subgraph is that subgraph: it is not a node, and what was said of
  it (attributes, alias) is not modelled.
- The statements inside a subgraph run before the subgraph exists. `A ||--o{ B` in
  `subgraph A` joins two entities named A and B, and `class`, `style` and a relationship
  name a subgraph only when it was closed before them.
- A `class` or `style` of a name nothing declared yet does nothing. It is raw.
- An alias counts the first time one is given; a later mention of the entity may give it
  one when it had none. Styles accumulate over statements; so do the styles of a class.
- A style is a run of words joined with nothing between them, so `stroke-dasharray: 5 5` is
  `stroke-dasharray:55`, and a value with a `.`, `(` or `%` is a lexical error, which makes
  the statement raw.
- An entity belongs to the innermost subgraph that lists it; nothing can contain itself.
  The value of a `class`, `style`, `classDef` and `accTitle` statement counts as a name the
  subgraph lists (the database holds it so), which can pull an entity in.
- A line with `direction LR` anywhere in it is a direction statement, so it cannot follow
  `erDiagram` on the header line.
- Two subgraphs of one id are one group in the model, with the first one's title.

Statements the grammar accepts and the database does nothing with are raw, so the editor
flags them and the writer keeps them: an empty `accDescr { }`, a `class` or `style` none of
whose names exist yet. A statement Mermaid rejects (`A xxx B : has`, `""`, an attribute
block that does not close) is raw too. The YAML of the front matter is not checked.

## Statements

Kinds of the source map: `header`, `node` (an entity with no block: `A`, `A[alias]`,
`A:::c`), `entity` (the header of an attribute block, `A[alias]:::c {`), `attribute` (one
per attribute, so an edit touches one line), `subgraph-end` (the `}` of a block, in a group of
its own that is not a model group, and the `end` of a subgraph), `edge`, `subgraph` (the
header), `direction`, `accTitle`, `accDescr`, `classDef`, `style` and `class`. A statement
can share a line with others, because the grammar needs no separator.

The refs are `node:ID`, `group:ID`, `edge:eN` and `class:NAME` with the parts `decl`, `label`
(an alias), `classes`, `style`, `attr:K` (the K-th attribute of the entity), `direction`, `end`
and, for a node, `attrs`. An attribute statement is re-emitted by the attribute it stands
for, not by its index: the old and new lists are aligned, equal attributes are kept as
written, changed ones are rewritten in place, and new ones are inserted after the one
before them.

## Canonical forms

| Element | Form |
| --- | --- |
| header | `erDiagram` |
| entity | `NAME`; `NAME[alias]`; a name is bare when the lexer reads it back as one, else quoted (`"two words"`, `"to"`, `"1"`) |
| attributes | `NAME {`, one `type name PK, FK "comment"` line each, `}`; a word is in backticks when it needs them |
| relationship | `A ||--o{ B : role`; left symbols `\|\|`, `\|o`, `}o`, `}\|`, right `\|\|`, `o\|`, `o{`, `\|{`; `--` is solid and `..` dotted; the role is bare or quoted |
| subgraph | `subgraph ID [title]` ... `end`; `[title]` only when the title is not the id |
| classDef, style | `classDef NAME prop:value,...`, `style ID prop:value,...` |
| class | `class ID a,b` at the end of the diagram, or `NAME:::a,b` for a name `class` cannot take (a number, a quoted name) |
| direction | `direction LR` (`TB`, not `TD`) |
| accTitle, accDescr | `accTitle: text`; a multi-line `accDescr {` ... `}` |

An edit patches the statement it is about and keeps the rest of its spelling: a new role
replaces the role token, so `one or zero to many` stays when only the label changes; a new
cardinality or line replaces the cardinality-and-line span; an alias replaces the bracket.
Classes only added are `class` statements and touch nothing else; any other change removes
the entity from every `:::` and `class` statement that named it and adds one `class`
statement. A statement that was the only place an entity, its group or its classes were
said, and is dropped, is made up for: the entity is named again where it belongs, before any
`class` or `style` that needs it.

## What it does not write

- An entity moved to another group, other than into a group written new. The writer falls
  back to the canonical text of the whole document.
- A name with a `"`, `%` or `\` (a quoted name cannot hold them) or a role with a `"`.
- A right-hand `u` cardinality (the lexer reads `u` as one only before `.`, `-` or `|`).
- A style value with a character outside letters, digits, `-`, `*`, `#` and `:`, and a
  `style` of a name with a space or a `.` in it.
- A bare `1` entity at the end of the text with an edit after it: the new statement would
  turn it into a cardinality, so the document is written canonically (`"1"` quoted).

## Testing

`er_test.go`: the corpus's raw statements, a test per construct, the edit table
(`testdata/edits/er/*.mmd` with golden `*.edited.mmd`, each case naming the exact lines it
may remove and add), fixed point, CRLF and no-final-newline, raw statements kept, the
document written from code, and a mutation test over every entity relationship diagram of the
corpus. `er_conformance_test.go` compares the reader with the fixtures of
`testdata/conformance/er/`, generated by `gen.mjs` from Mermaid's own database: entities,
relationships, subgraphs, the class table and the parent of each name as `getData()` decides it.
