# Conformance fixtures

`gen.mjs` runs Mermaid 12.4.1's own parser (under jsdom, no browser) on the flowchart
files of the round-trip corpus and writes, for each, a JSON projection of what the
parser's database holds. `TestConformance_Flowchart` (`../../../conformance_test.go`)
projects glimmer's reading of the same file to the same shape and compares them. The
Go test reads only the committed fixtures and needs no Node.

## Regenerating

Only when the Mermaid pin moves or the corpus changes, never in the gate:

    cd diagram/mermaid/testdata/conformance/gen
    npm ci
    node gen.mjs

`package.json` pins `mermaid` and `jsdom` to exact versions and `package-lock.json`
pins the rest; `node_modules` is ignored. The output is deterministic, so a rerun with
no change shows no diff. Fixtures land in `../flowchart/<corpus dir>/<file>.json`:

- `wiki/`: the 29 flowcharts of the anonymised wiki corpus (the other three files are
  not flowcharts and have no fixture). They come from already-anonymised files, so they
  hold no original names; `TestConformance_WikiFixturesAnonymised` checks that.
- `mermaid-12.4.1/flowchart/`: all 349 files. The 9 that Mermaid itself rejects hold
  `{"ok": false, "error": ...}`; the test requires our reader to keep a raw statement
  for them.

## What a fixture holds

`direction`, `accTitle`, `accDescr`; `vertices` (id, text, type, styles, classes, link,
linkTarget, tooltip) in declaration order; `subgraphVertices` (a subgraph id that was
also styled or clicked); `edges` (ends, text, type, stroke, length, user-given id,
style, classes, interpolate) in declaration order; `subgraphs` (id, title, member ids,
dir, classes) in the order Mermaid lists them, inner first; `classes` (classDef).

## Where glimmer's model differs on purpose

The test normalises these; none is a difference in what the parser reads.

- **Group order.** Mermaid lists subgraphs inner first, the model outer first. Both
  sides are sorted by id, and members are compared as sets, a nested group counting as a
  member of its parent.
- **Label text.** Mermaid's database holds the label after DOMPurify and entity
  encoding: `&` becomes `&amp;`, single-quoted attributes become double-quoted, and
  `#quot;` and `#9829;` become private placeholder characters. The model keeps the text as
  written (the view decodes it). Both sides are compared after unescaping HTML,
  quote style and placeholders.
- **Link URLs.** Mermaid's sanitizer adds a trailing slash to a bare host
  (`https://example.org` becomes `https://example.org/`). The model keeps the URL as written.
- **`clickable`.** Mermaid adds the class `clickable` to a vertex with a link or callback.
  The model does not store it: `Node.Link != nil` implies it, and the test checks that.
- **`fill:none`.** `linkStyle` appends `fill:none` to a style that sets no fill. The
  model keeps the declarations as written.
- **Style entries with no colon.** Mermaid keeps them (`style e red`); the model drops
  them (the source map keeps the text). The test drops them from Mermaid's side too.
- **`curve`.** An edge's `e1@{ curve: basis }` is Mermaid's `interpolate`; the model keeps
  it under Extras `curve`, and `linkStyle N interpolate` under Extras `interpolate`.
  A `linkStyle default interpolate` is not applied to edges by the database (it is a
  render-time default), and the model keeps it as a document extra.
- **Shapes.** A bracket form's type is compared against a table in the test; an
  `@{ shape: name }` name goes through glimmer's own table, a name it does not draw
  keeps its name in Extras `shape`.

## State fixtures

`../state/<corpus dir>/<file>.json` for the 1 state diagram of the wiki corpus and all
119 files of `mermaid-12.4.1/state` (3 rejected by Mermaid: `{"ok": false, ...}`).
They hold `db.getData()` as the renderer gets it: `nodes` (id, label, description
list, shape, isGroup, parentId, dir, classes, styles, note side), `edges` (ends,
label, whether it is a note edge), the class table, the direction and the accessibility
text. The random id Mermaid gives the last region of a composite is renamed
`divider-tail:<composite>`, a note's anchor group (`noteGroup`) is left out, and the
classes Mermaid adds itself (`statediagram-*`) are dropped. `TestConformance_State`
normalises, and does not count as differences:

- **Start and end labels.** Mermaid labels them with their ids; the model leaves them empty.
- **`<br/>` forms.** DOMPurify turns every one into `<br>`; the model keeps what was written.
- **Direction.** Mermaid reports `TB` when nothing says; the model leaves it unset.
- **Regions.** A last region has the id `divider-tail:X`; a `--` with nothing after it
  draws as a state of its own in Mermaid and is a raw statement here.
- **Duplicate classes.** `A:::c --> B` twice puts `c` on A twice; the model lists it once.
- **A note's parent.** Mermaid puts a note in an anchor group; the model puts it where the
  statement is.
