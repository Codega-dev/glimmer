# Round-trip corpus

Inputs for the Mermaid codec's tests. Every file is read by `TestCorpus_SpansCover`,
which requires a gap-free source map, `Write(Parse(s)) == s` and a valid model, as
the file is, with CRLF line endings, and without its final newline.

- `wiki/` holds the 32 distinct diagrams of a real wiki: 29 flowcharts, one state
  diagram, one class diagram and one sequence diagram (`wiki-01.mmd` to
  `wiki-32.mmd`). They are **anonymised**: glimmer is a public repository and holds
  no consumer concepts, so every word of every label and every identifier is
  replaced by an invented word of the same length and capitalisation, URLs are
  `example.invalid`, and anchors are `.#section-N`. Everything else is as the
  wiki had it: quoting, `<br>`, `<sup>`, `&`, `;`, `\n`, `%%` lines, the init
  directive, indentation, trailing blanks and the odd leading blank line. A
  letter `x` or `o` stays where the original had one at the edge of a word,
  because Mermaid lexes `--no-->` as the link `o-->`. Node, edge, subgraph, link
  and style counts were checked against Mermaid 12.4.1 on the originals and on
  these files and are identical. `TestWikiCorpus_Anonymised` checks the folder
  against a deny-list of hashed names; `TestWikiCorpus_Census` pins the counts.
- `mermaid-12.4.1/` holds Mermaid's own examples at the pinned release; see its README.
- `gantt-schedule/` holds 122 inputs written for this codec, not taken from Mermaid: the Gantt
  scheduler is the one place where a corpus of Mermaid's own examples says little (a handful of
  cases), so these cover every duration unit and fraction, forward references and cycles,
  `excludes` and `includes` in every form, many date formats and the date strings Mermaid falls
  back to, and the lines Mermaid rejects. `gantt-schedule/index.tsv` says what each is for. Mermaid
  decides what each means: the conformance fixtures are written from its database.
- `mindmap-odd/` holds inputs written for the mindmap reader's corners (not Mermaid's); see the README
  above.
- `c4-quirks/` holds 77 inputs written for this codec, one for each habit of Mermaid's C4 lexer and database:
  comments and braces in odd places, names written twice, named arguments in every place, styles for names that
  do not exist, the layout configuration, entity codes. `c4-quirks/index.tsv` says what each is for. Mermaid
  rejects 23 of them; the conformance fixtures are written from its database.
- `block-odd/` holds inputs written for the block reader's corners (not Mermaid's); see the README above.
- `architecture-odd/` holds 229 inputs written for the architecture reader's corners (not Mermaid's): the header (the keyword the detector
  takes and the grammar does not, a statement on its line), ids that Chevrotain's token order splits or that are keywords, every spelling of
  a title and of an icon and of an icon text, `in` before and after its group and in itself, ids used twice, every pair of sides, arrows,
  edge titles, `{group}` ends inside one group and across two, edges to a group, to a node declared later and to itself, rings the sides
  cannot satisfy, alignments of every shape, the title and accessibility statements, comments and blocks the grammar hides, the options
  in front matter and in a directive, and a few large ones. `architecture-odd/index.tsv` says what each is for. Mermaid rejects 90 of them
  and reads 139; the conformance fixtures are written from its database.
