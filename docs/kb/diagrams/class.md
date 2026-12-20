# Class diagrams in the Mermaid codec

`diagram/mermaid/class_*.go` reads and writes `classDiagram` and `classDiagram-v2`
(Mermaid 12.4.1 draws both with the same code, so they read the same). The reader follows
`classDiagram.jison`, `classDb.ts` and `classTypes.ts`: `class_lex.go` is the jison rule
table, `class_parse.go` the grammar, `class_read.go` the database walk that builds the
model, `class_write.go` the writer. Nothing here draws; [the class view](class-view.md) does.
The parser is the state and entity relationship parsers' token cursor (`tokparse.go`) with the
class lexer's delimiters: a quote, a backtick or a tilde that the lexer takes without a token
of its own is part of the token's span.

## The model

The model is what Mermaid's renderer is given (`classDb.getData`), not the statements.

| Mermaid | Model |
| --- | --- |
| class | `Node` named by its name without the generic, `Label` the name unless `class A["label"]` gave another, `Group` its namespace, `Class` a `ClassData` |
| `Square~Shape~` | `ClassData.Generic` = `Shape`; the view shows `Square<Shape>` (`Label` plus `<` + generic + `>`) |
| attribute or method | `ClassData.Members` entry, in source order (see below) |
| `<<interface>>` | `ClassData.Annotations`, however it was written |
| `namespace A.B {` | `Group` with `GroupNamespace`, id `A.B`, parent `A`, `Label` the last part or the `["label"]`; `A` is made too with the extra `implicit` |
| nested `namespace` | the same, the inner id qualified by the outer (`Outer.Inner`) |
| relation | `Edge` (key `e0`, `e1`, ... in the order Mermaid lists them), `FromMarker` at the first class, `ToMarker` at the second, `FromLabel` and `ToLabel` the quoted cardinalities, `Label` the text after the colon |
| `<\|--`, `*--`, `o--`, `-->`, `..>`, `..\|>`, `--`, `..` | `MarkerTriangleOpen`, `MarkerDiamondFilled`, `MarkerDiamondOpen`, `MarkerArrow`, and `LineSolid` or `LineDotted` |
| `Foo ()-- Bar` | a `ShapeInterface` node `interface0` (label `Foo`, in the order they come) and an edge from it to `Bar` with `FromMarker` = `MarkerLollipop`; a lollipop beside another end is an ordinary end |
| note | `ShapeNote` node `note0`, ... (label the text, `Group` its namespace), the extra `note-of` naming its class, and a dotted edge (key `n0`, ...) from the note to the class when the class exists |
| `direction` | `Doc.Direction`, the last one; unset when there is none |
| classDef, `:::`, `cssClass` | `Doc.Classes`, `Node.Classes` (duplicates kept), `Node.Style` from `style` |
| `click`, `link`, `callback` | `Node.Link` (`Href`, `Target` as written, `Callback` as `fn` or `fn(args)`), `Node.Tooltip` |

A member keeps its text and the parts read from it, so the view need not parse:

```go
type ClassMember struct {
	Key        string // "m0", "m1", ...; empty for a member added in code
	Text       string // as written, trimmed: "+deposit(amount) bool"
	Method     bool   // a ")" after the first character, as Mermaid decides
	Visibility string // "+", "-", "#", "~" or ""
	Name       string // the attribute's text, or the method's name
	Params     string
	ReturnType string
	Classifier string // "$" static, "*" abstract, or ""
}
```

`Display()` is the text a class box shows (`~pack() List~int~` is `~pack() : List<int>`),
and `diagram.GenericText` turns `~T~` into `<T>` for any other text. A view draws the
attributes, then the methods, in the order they were written; an abstract member in
italics and a static one underlined. `Text` is what the writer says: an editor that
changes a member sets `Text` (and the parts, which `ParseClassMember` reads from it). A
member added in code with only parts and no `Text` is written from the parts.

A class in a namespace has `Node.Group` set to the namespace's id. When a namespace is named
like a class, note or interface (`namespace A { class A }`), its id is `A-namespace`, as
Mermaid names it in its layout, so every id of the model is its own; the name the text gave
it is the extra `ns`. A group made in code takes its qualified name as its id (`Outer.Inner`,
parent `Outer`).

Mermaid's database has habits the reader keeps: a class is made by its first mention and
keeps that mention's generic; `class A:::c`, `cssClass`, `style`, `click` and `link` do
nothing for a class that is not there yet; a class name that starts with a digit takes no
`cssClass`, `:::` or link; the lexer skips spaces, so `Class 01` is the class `Class01`;
`Class : <<x>>` is an attribute (its text is sanitised before it is classified) and only a
`<<x>>` in a body, or the annotation statements, make an annotation.

One departure: Mermaid gives a class the styles of a `classDef` only when the classDef
comes after the class has the name, so a classDef written first has no effect there. The
model keeps every classDef whatever its place, and the view applies it to every class that
names it. Mermaid's text for a `style` statement is not changed: `Node.Style` holds only the
class's own `style` lines.

Statements the grammar accepts and the database does nothing with are raw, so the editor
flags them and the writer keeps them: a bare class name, `style`, `cssClass`, `click` or
`link` for a class that does not exist at that point, and a `MEMBER` line outside a body. A
statement Mermaid rejects is raw too: an annotation on a class that is not there yet, a
method with a `)` and no `(`, a namespace with nothing in it, a name that runs on after a
generic, anything after the keyword on the header's line, a statement followed on its line
by another, and a `%%` comment after a statement (it swallows the line break the grammar
needs). Text that ends inside a string, a body or a `~` generic is raw as well.

## Statements

Kinds of the source map: `header`, `class` (a class declaration), `subgraph` (the header of
a namespace or of a class with a body, which ends in `{`), `member` (a line of a body, or
`Class : text`), `subgraph-end` (its `}`), `annotation` (`<<x>> Class`), `edge`, `note`,
`style`, `cssClass`, `classDef`, `click` (`click`, `link` and `callback` alike),
`direction`, `accTitle`, `accDescr`. A statement ends at its line break; the grammar needs one
between statements.

The refs are `node:ID`, `edge:eN`, `group:ID` and `class:NAME` with the parts `decl`,
`generic`, `label`, `classes`, `style`, `link`, `callback`, `tooltip`, `member:KEY`
and `ann:TEXT#N` (an annotation is known by its text and its number among equal ones).
Every statement that can make a class has its `decl`; the one that made it has its `generic`;
the last statement that says a label, link, callback or tooltip has it (a class that has no
label statement has its `label` on its last `class` statement); `style`, `classes`,
`classDef` and annotations are said by every statement that adds to them. The member lines
of a body, and the `}` of it, are `Stmt.Group` = a pseudo group named for the class, so a
member added to the class goes before that `}`.

## Canonical forms

| Element | Form |
| --- | --- |
| header | `classDiagram` (the keyword the source had) |
| class | `class Name~G~["label"]`, then `:::first-css-class`, then ` {` members `}` when it has members or annotations |
| name | bare when it is a run of letters, digits, `_` and `-` with single dots and no keyword; else between backticks |
| member | `+text` as `Text` says it, one per line in the body; `Name : text` outside one |
| annotation | `<<x>>` in the body; `<<x>> Name` outside one |
| relation | `A "1" <\|-- "*" B : label` |
| lollipop | `Foo ()-- Bar` |
| note | `note for Name "text"`, `note "text"` |
| namespace | `namespace A.B["label"] {` classes and notes `}`, flat and dotted |
| css class | the first with `:::`, the rest `cssClass "Name" css` |
| style, classDef | `style Name prop:value,...`, `classDef NAME prop:value,...` (after the classes; a classDef is last, so Mermaid applies it to what carries its name) |
| link | `link Name "href" "tooltip" _blank`; `click Name call fn(args) "tooltip"` |
| direction | `direction LR` |
| accTitle, accDescr | `accTitle: text`; a multi-line `accDescr {` ... `}` |

A change to a class's css classes that only adds a class adds a `cssClass` statement and
touches nothing else; a change to a style or classDef that only adds declarations adds a
statement with the new ones. Any other change is written in the first statement that holds
the facet and dropped from the later ones. New members and annotations go where they keep the
order the model has: in the body when they follow what the body holds, at the end of the
document when nothing follows them.

## What it does not write

- A class moved to another namespace, a namespace's parent changed, an empty namespace (it
  has no text), a member put between two that stay. The writer falls back to the canonical
  text of the whole document.
- A generic changed on a class whose first mention was removed.
- Text a statement cannot hold: a label or member with `:` or `;` in `Class : text`, a `{`, `}`
  or line break in a body line, a `"` in a quoted string (write it as `#quot;`), a
  property name with a hyphen first in a `style` or `classDef` (`stroke-width:4px` first is an
  error in Mermaid's grammar, so it cannot be said).
- A part of a member changed while its `Text` is not: only `Text` is written.

## Testing

`class_test.go`: the corpus in five spellings, raw statements of the corpus, a test per
construct, the edit table (`testdata/edits/class/*.mmd` with golden `*.edited.mmd`, each
case naming the exact lines it may remove and add), CRLF, no final line break, raw
statements kept, the document written from code, and a mutation test over every class
diagram of both corpora. `class_conformance_test.go` compares the reader with the fixtures
of `testdata/conformance/class/`, generated by `gen.mjs` from Mermaid's own database.
`diagram/class_test.go` holds Mermaid's `classTypes.spec.ts` member cases and the generic
parser's.
