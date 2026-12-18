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

The other kinds add their own folders beside `flowchart/`.
