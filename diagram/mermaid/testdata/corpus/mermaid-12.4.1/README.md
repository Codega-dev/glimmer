# Mermaid 12.4.1 examples

Inputs taken from the `mermaid-js/mermaid` repository at tag `mermaid@12.4.1`, the
release the codec is pinned to. Mermaid is MIT licensed; its licence is in
`LICENSE-mermaid`.

`flowchart/` holds 349 distinct inputs, numbered `001.mmd` onward in the order of
`flowchart/index.tsv`, which says where each came from:

- 116 are the `mermaid-example` and `mermaid` fences of
  `packages/mermaid/src/docs/syntax/flowchart.md`;
- the rest are the string arguments of `parse(...)` in the flowchart parser specs under
  `packages/mermaid/src/diagrams/flowchart/parser/` (`flow*.spec.js`,
  `subgraph.spec.js`; 233 inputs). Arguments built from other values (`${...}`, `.repeat`) are
  left out, `cleanupComments(...)` is dropped (the codec removes comments itself),
  and the one input that is a swimlane diagram (`swimlane-beta`) is a detector case
  instead (`TestDetect_AllKeywords`).

Nine inputs are invalid in Mermaid 12.4.1 itself (the specs expect an error or
the line is commented out upstream); `mermaidRejects` in `corpus_test.go` lists each
with its reason, and the reader makes exactly one raw statement of each. Every
other file reads with no raw statement.

`state/` holds 119 distinct inputs in the order of `state/index.tsv`: the 22
`mermaid-example` and `mermaid` fences of `packages/mermaid/src/docs/syntax/stateDiagram.md`
and the string arguments of the state specs under `packages/mermaid/src/diagrams/state/`
(`state-parser`, `state-style`, `stateDiagram`, `stateDiagram-v2`, the nesting, colour
index, note edge and note node specs; 97 inputs). Three are invalid in Mermaid 12.4.1
(`024`, `025`, `075`); `stateRejects` in `state_test.go` lists them. A few more read
with raw statements the database does nothing with (`stateRaw`).

`er/` holds 162 distinct inputs in the order of `er/index.tsv`: the 25 `mermaid-example` fences
of `packages/mermaid/src/docs/syntax/entityRelationshipDiagram.md`, and the string arguments of
the parser specs under `packages/mermaid/src/diagrams/er/` (`parser/erDiagram.spec.js`,
`parser/subgraph.spec.js` and `erDb-containment-cycle.spec.ts`; 137 inputs). An argument built
from other values is kept when every value is a `const` string of the enclosing function (the
spec builds most of its entity and attribute cases that way) and left out otherwise (the loop
over punctuation characters, say). Four are invalid in Mermaid 12.4.1 (`027`, `028`, `029`,
`101`); `erRejects` in `er_test.go` lists them. No input is accepted and left raw.

`class/` holds 427 distinct inputs in the order of `class/index.tsv`: the 38 `mermaid-example` and
`mermaid` fences of `packages/mermaid/src/docs/syntax/classDiagram.md` and the string
arguments of the class specs under `packages/mermaid/src/diagrams/class/` (`classDiagram.spec.ts`,
`classDiagram-styles.spec.js`, `classDb-containment-cycle.spec.ts`, `parser/class.spec.js`;
389 inputs, 150 of them the keyword cases: each of 50 tokens of the grammar in the text of a
note, in the text of a `note for`, and straight after `note`). Mermaid 12.4.1 rejects 50 of
them (the ones straight after `note`, which the spec lists as errors); `TestClassCorpus_Raw` reads each fixture's `ok` and
requires a raw statement for those and none for the others.

`sequence/` holds 181 distinct inputs in the order of `sequence/index.tsv`: the 38 `mermaid-example`
fences of `packages/mermaid/src/docs/syntax/sequenceDiagram.md`, and the string arguments of the specs
under `packages/mermaid/src/diagrams/sequence/` (`sequenceDiagram.spec.js`, 128 inputs, and the
participant-keyword and band specs, 15). An argument built from other values is kept when every value is
a `const` string of the enclosing function, and the three cases of `keywordActors.spec.ts` that loop over
a name are kept once per name. Seven are invalid in Mermaid 12.4.1 (`055`, `078`, `144`, `145`, `146`,
`157`, `158`); `seqRejects` in `sequence_test.go` lists them. No input is accepted and left raw.

`pie/` holds 15 distinct inputs in the order of `pie/index.tsv`: the 2 `mermaid-example` fences of
`packages/mermaid/src/docs/syntax/pie.md` and the string arguments of `parser.parse` in
`packages/mermaid/src/diagrams/pie/pie.spec.ts` (13 inputs). Two are invalid in Mermaid 12.4.1 (`012`,
`014`: a negative value); `pieRejects` in `pie_test.go` lists them.

`xychart/` holds 70 distinct inputs in the order of `xychart/index.tsv`: the 8 `mermaid-example` fences of
`packages/mermaid/src/docs/syntax/xyChart.md` and the `str` inputs of
`packages/mermaid/src/diagrams/xychart/parser/xychart.jison.spec.ts` (62 inputs, each a `str` the spec
parses). Nineteen are invalid in Mermaid 12.4.1 (the spec lists them as errors); `xyRejects` in `xychart_test.go`
lists each with its reason.

`sankey/` holds 14 distinct inputs in the order of `sankey/index.tsv`: the 8 `mermaid-example` fences of
`packages/mermaid/src/docs/syntax/sankey.md` and the 6 texts `packages/mermaid/src/diagrams/sankey/parser/sankey.spec.ts`
parses: `energy.csv` (from the same folder) under `sankey-beta` and `sankey`, the two `__proto__` cases, and
the issue #7528 sample under both headers. The spec builds each text in code (`'sankey-beta\n\n ' + data`,
`` `${syntax}${diagram}` ``); they are written out here as they would be built. Mermaid accepts all 14.

`gantt/` holds 79 distinct inputs in the order of `gantt/index.tsv`: the 11 `mermaid-example` and
`mermaid` fences of `packages/mermaid/src/docs/syntax/gantt.md`, the strings
`packages/mermaid/src/diagrams/gantt/parser/gantt.spec.js` parses (34 inputs), and the scheduling cases of
`packages/mermaid/src/diagrams/gantt/ganttDb.spec.ts` (40 inputs). The database spec calls
`setDateFormat`, `addSection` and `addTask` instead of parsing text; those calls are written out as
the text that makes them (`    test1 :id1,2013-01-01,2d`). Mermaid accepts all 79 when it parses,
and cannot schedule two (`ridiculous years`, `excluding everything`).

`mindmap/` holds 89 distinct inputs in the order of `mindmap/index.tsv`: the 15 `mermaid-example` and `mermaid`
fences of `packages/mermaid/src/docs/syntax/mindmap.md`; the 31 string inputs of the specs under
`packages/mermaid/src/diagrams/mindmap/` (`mindmap.spec.ts`, and `mindmapColors.spec.ts`, whose two
built-in-code texts are written out as the spec builds them); the 37 `.mmd` files of Mermaid's end-to-end
suites (`e2e/diagrams/mindmap`, `e2e/diagrams/grid` and `e2e/platform/dev-diagrams`: the layered one
there is the same text twice and is kept once); the diagrams of the two rendering specs
(`e2e/rendering/mindmap`); the two of the demo page `demos/mindmap.html`; and the two of the examples
package. A page's `<pre class="mermaid">` text is dedented and trimmed as `mermaid.run` does before it
parses it. The 20 diagrams of `e2e/platform/mindmap-layouts.html` are left out: the page indents the
fence of their front matter, which Mermaid rejects as written. Two inputs are invalid in Mermaid 12.4.1
(`020`, `021`: a second root); `mindRejects` in `mindmap_test.go` lists them with the number of raw
statements each makes. No input is accepted and left raw but the `:::` and `::icon()` with nothing after them,
which Mermaid ignores.

`c4/` holds 199 distinct inputs in the order of `c4/index.tsv`: the 6 `mermaid-example` fences of
`packages/mermaid/src/docs/syntax/c4.md`, the string arguments of `parse(...)` in the parser specs under
`packages/mermaid/src/diagrams/c4/parser/` (154 inputs; a spec that loops over the six macros of a level
is written out once for each, and `c4NamedAttributes.spec.ts` builds its cases in loops, which are written out
as they would be built), the 32 `.mmd` files of `e2e/diagrams/c4/`, the five `<pre class="mermaid">` blocks of
`demos/c4context.html` and the two examples of `packages/examples/src/examples/c4.ts`. Mermaid accepts all of them.

`block/` holds 134 distinct inputs in the order of `block/index.tsv`: the 30 `mermaid-example` and `mermaid`
fences of `packages/mermaid/src/docs/syntax/block.md`; the 28 string inputs of the specs under
`packages/mermaid/src/diagrams/block/` (`parser/block.spec.ts`, whose strings are the text of each `block.parse`,
and `blockColorIndex.spec.ts`); the 58 `.mmd` files of Mermaid's end-to-end suite `e2e/diagrams/block`, the four
of `e2e/platform/dev-diagrams/layout-tests/block-diagrams` and the diagram of the rendering spec
`e2e/rendering/block`; the 11 of the demo page `demos/block.html` (a twelfth is a flowchart and is left out), and
the two of the examples package. A page's `<pre class="mermaid">` text is dedented and trimmed as `mermaid.run`
does before it parses it. Mermaid accepts all 134, and so does the reader, with no raw statement. The specs'
`blockDB.spec.ts` and `layout.spec.ts` build blocks in code and have no text; `block.spec.ts`'s two prototype
property cases (`__proto__` and `constructor` as ids) are written out in `../block-odd`.

`architecture/` holds 89 distinct inputs in the order of `architecture/index.tsv`: the 6 `mermaid-example` fences of
`packages/mermaid/src/docs/syntax/architecture.md`; the 20 texts of `architecture.spec.ts` that are diagrams (the
three reserved-word cases are written out once for each of `align`, `row` and `column`, the three words the spec loops over) and
the one of `svgDraw.spec.ts`; the 26 texts of the grammar's own test, `packages/parser/tests/architecture.test.ts` (the title-with-
non-ASCII-characters case is written out once for each of its eight titles); the 20 `.mmd` files of Mermaid's end-to-end suite
`e2e/diagrams/architecture`; the 11 `<pre class="mermaid">` blocks of `demos/architecture.html` and the two of
`demos/dev/architecture-randomize.html` (the one of `e2e/platform/architecture-external.html` is the demo's, so it is kept once); and
the three examples of the examples package. A page's text is dedented and trimmed as `mermaid.run` does before it parses it, and
a spec's template string is taken as the program builds it (`\"` is a backslash and a quote). Mermaid rejects 20 of the 89: 13 texts of the
grammar's own test, which never reaches the database, name a group that is not there; the three reserved words; the three texts of
the spec that expect an error; and the demo's split-direction example, whose two services are never declared.

The other kinds add their own folders beside `flowchart/`.

`../mindmap-odd/` is not Mermaid's: it holds 63 inputs written for the corners the inputs above leave out
(tabs and mixed indentation, uneven steps, a second root, the header with a trailing space or a blank line
after it, comments, decorations before the root and twice over, shapes with the wrong closer, text over several
lines, entities, a chain and a fan of forty). `gen.mjs` runs Mermaid on them like the rest, 27 are invalid there and
36 read, and the conformance test holds the reader to what Mermaid says of each.

`../block-odd/` is not Mermaid's: it holds 157 inputs written for the corners the inputs above leave out (every shape
and every arrow with its odd forms, labels that are not quoted or are empty, entities, spans of every size and the
places a span is not allowed, `space`, `columns` in every form and place, edges with every head, stroke and length and
a label, edges to nested blocks, nested blocks with and without an id and a title, unclosed and stray `end`s, a nested
block that repeats an id, `classDef`, `class` and `style` with ids that are not there, front matter and directives,
the statements the grammar does not have (`accTitle`, `title`, `direction`) and text with a quote or a bracket left
open). `gen.mjs` runs Mermaid on them like the rest: 47 are invalid there and 110 read, and the conformance test holds
the reader to what Mermaid says of each. What Mermaid reads and garbles (a chain of three blocks, whose first has no id;
an id used for a node and for a nested block; a block that has a link in its header) is not in the folder: the reader
keeps those raw, and `block_test.go` says each by name.
