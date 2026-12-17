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

The other kinds add their own folders (`state/`, `class/`, ...) beside `flowchart/`.
