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

## ER fixtures

`../er/mermaid-12.4.1/er/<file>.json` for all 162 files of `mermaid-12.4.1/er` (4 rejected by
Mermaid: `{"ok": false, ...}`; the wiki corpus has no entity relationship diagram). They hold what
`ErDB` holds after parsing: `entities` (name, alias, attributes, class names without the `default`
every entity starts with, styles), `relationships` (ends by name, role, the two cardinalities, the
type), `subgraphs` (as listed, inner first: id, title, member names, direction, classes, styles),
`nodes` (what `getData()` hands the renderer: name, whether it is a group, the parent), the class
table, the direction and the accessibility text. `TestConformance_ER` normalises, and does not count
as differences:

- **Names.** Mermaid gives an entity an id (`entity-NAME-N`); the model's id is the name, and a
  relationship is compared by the names of its ends.
- **Label text.** As for the flowchart: entity codes and quote style are compared after unescaping.
- **Subgraph members.** The model holds each entity's group, not the list of members, so the list
  (which also holds the words `class`, `style` and `classDef` and the values of `accTitle` statements
  that sit in a subgraph) is checked through the parent of each name.
- **Two subgraphs of one id.** Mermaid has two group nodes; the model has one group, with the
  first one's title and direction, so those two are not compared for such an id.
- **Style entries with no property.** `classDef a fill,:#f9f` makes Mermaid keep `:#f9f`;
  `diagram.ParseStyle` drops it, so the test drops it from Mermaid's side.
- **Direction.** Mermaid reports `TB` when nothing says; the model leaves it unset.

## Sequence fixtures

`../sequence/<corpus dir>/<file>.json` for the 1 sequence diagram of the wiki corpus and all 181
files of `mermaid-12.4.1/sequence` (7 rejected by Mermaid: `{"ok": false, ...}`). They hold what
`SequenceDB` holds after parsing: `actors` (in the order they were made: id, description, type,
wrap, the index of its box, links, properties), `boxes` (name, fill, wrap, member ids), `messages`
(the whole list the renderer walks: arrows, notes, activations, fragment boundaries and autonumber
statements, each with its type number, ends, text, wrap, `activate`, `placement` and
`centralConnection`), and `created` and `destroyed` (each participant with its index in that list),
beside the title and the accessibility text. `TestConformance_Sequence` projects the model to the same
list (a `+` shorthand is a message and an `activate` signal, a central connection one signal per end,
a fragment a start, its sections and an end) and compares; the only normalisation is the entity and
quote clean-up of the other kinds, and no file differs.

Mermaid asks the browser whether the first word of a `box` is a colour (`CSS.supports`). jsdom has no
such function, and the fallback Mermaid then takes compares a colour with its own re-serialisation, which
rejects `rgb(1,2,3)`. `gen.mjs` gives jsdom's window a `CSS.supports` that asks its style parser, which is
what a browser does for the colours of the corpus.

`gen.mjs` is deterministic: a rerun leaves every fixture of every kind byte for byte as it was.
(The state fixtures once held the random id Mermaid gives the last region of a composite inside
the label of a start node; the label is now renamed like the id, which changed that one field in
nine state fixtures.)

## Class fixtures

`../class/<corpus dir>/<file>.json` for the 1 class diagram of the wiki corpus and all 427
files of `mermaid-12.4.1/class` (50 rejected by Mermaid: `{"ok": false, ...}`). They hold
what the class database keeps: `classes` (id, generic, label, css classes, annotations,
attributes and methods with their parsed parts and display text, namespace, link, link
target, callback flag, tooltip, and the styles of the class's own `style` statements), `relations`,
`notes`, `interfaces` (the lollipop ends), `namespaces` and the `classDefs`. A class's `styles` in the
database also hold the classDef lines that came after the class had the name; the script
records the `style` statements separately, by wrapping `setCssStyle` once, so the two can be
told apart. `TestConformance_Class` normalises, and does not count as differences:

- **Markup.** Mermaid sanitises the text of a member, a label and a note (`<b>` stays,
  `<script>` goes, `List<int>` loses `<int>`); the model keeps the text as written. The corpus
  has no such text, and the test compares after unescaping HTML.
- **Link URLs.** A bare host gets a trailing slash, a line break goes, and an address
  Mermaid does not trust becomes `about:blank`; the model keeps the address as written.
- **`clickable` and `default`.** Mermaid adds both to a class's css classes; the model keeps
  only the names the diagram gave, and `Node.Link != nil` says clickable.
- **A class in two namespaces.** Mermaid lists it in each and the class's `parent` is the
  last; the model has the one parent.
- **Link target.** Mermaid says `_blank` when none was given; the model leaves it empty.
- **Cardinality `none`.** Mermaid's word for no cardinality is no text in the model.
- **Style declarations.** A `classDef` entry with no property name (`pill :#f9f`) is dropped
  by the model, which keeps `prop:value` pairs.
- **Accessibility text.** A line break in `accDescr` takes the white space after it.

## Pie, XY chart and sankey fixtures

`../pie/mermaid-12.4.1/pie/`, `../xychart/mermaid-12.4.1/xychart/` and
`../sankey/mermaid-12.4.1/sankey/` hold all 15, 70 and 14 files of the corpus (2, 19 and 0 rejected
by Mermaid: `{"ok": false, ...}`; the reader keeps a raw statement for each). The pie fixture holds
the title, the flag, the accessibility texts and the slices in order; the XY chart's holds what
`getXYChartData()` returns (both axes with the ranges and categories the database derived, every plot
with its `[x, y]` data and its point labels) and the orientation as the database holds it; the
sankey's holds the nodes in the order they were met and the links, a value that `parseFloat` could
not read as `null`.

Each also holds `config`, the options Mermaid's configuration gives the renderer for that text, which
the other kinds do not need. The script calls `render()` first for these kinds (it fails under jsdom,
which has no stylesheets, but only after it has merged the front matter's `config:` and the init
directives into the configuration) and parses under that configuration, since a database reads its
defaults when it is cleared. `TestConformance_Pie`, `_XYChart` and `_Sankey` compare the model's
settings with it, a default counting as a match for an option the document did not set, and do not
count as differences:

- **The title in front matter.** The database gets it from `render()` only; a document with one is
  compared on everything but its title.
- **Label text and entity codes.** As for the flowchart: both sides are compared after unescaping.
- **Sankey rows with no number.** The database keeps a link whose value is `NaN`; the model holds no
  such link, the row is a raw statement, and the node list is compared without the names only that
  row used.
- **Empty `accDescr { }` in an XY chart.** Accepted and ignored by Mermaid, a raw statement here.
- **A second slice with a label the pie already has.** Ignored by Mermaid, raw here (no file of the
  corpus has one; `TestPieRead_RawStatements` does).

## Gantt fixtures

`../gantt/mermaid-12.4.1/gantt/` and `../gantt/gantt-schedule/` hold all 79 and 122 files of the two
Gantt corpus folders (3 rejected by Mermaid: `{"ok": false, ...}`; 33 it parses and cannot
schedule, which have a `scheduleError` and no tasks). A fixture holds the title and accessibility
texts, `dateFormat`, `axisFormat`, `tickInterval`, `todayMarker`, `excludes`, `includes`, the weekday
and `inclusiveEndDates` as the database holds them, the section names, the links, and every task:
id, name, section, tags, classes and what `getTasks()` makes of its dates (`start`, `end`, the
`renderEnd` a bar is drawn to, `manualEnd`), a task Mermaid leaves without dates having `null`. It
also holds `config`, as for the charts above.

Mermaid reads the clock and the time zone to schedule: a date format with no year takes today's,
an unknown id means today, and dayjs works in local time. `gen.mjs` sets `TZ=UTC` and gives Mermaid
a `new Date()` of 2030-06-15T09:30:00Z, and `TestConformance_Gantt` schedules at that date.
`ganttDb` also never empties its table of task ids (`clear()` leaves it), so an id an earlier
diagram defined answers to `after` in a later one; each Gantt file is therefore read by a fresh
`node` process, which makes the gantt run take two to three minutes. `node gen.mjs gantt`
writes only that kind. `TestConformance_Gantt` projects the model and its schedule to the same
shape and compares, and does not count as differences:

- **Names.** Mermaid keeps the white space round a task's name and a section's; the model trims.
- **A `click` for an id Mermaid does not find.** Mermaid accepts it and does nothing; it is a raw
  statement here.
- **A task Mermaid cannot schedule because of its fields.** A task with only tags or more than three
  fields is raw here; Mermaid fails on it (at parse for tags only, when scheduling for more fields).
- **Link URLs.** As for the flowchart.

No file differs otherwise.

`units.mjs` writes `../../../../testdata/gantt_dayjs.json` and `gantt_axis_d3.json` (run it with
`TZ=UTC node units.mjs`): strict dayjs parses and formats, the engine's `Date` parses, dayjs duration
additions and d3 time formats, which `diagram/gantt_time_test.go` compares one by one.

## Mindmap fixtures

`../mindmap/mermaid-12.4.1/mindmap/` and `../mindmap/mindmap-odd/` hold all 89 and 63 files of the two corpus
folders (2 and 27 rejected by Mermaid: `{"ok": false, ...}`). They hold the tree the database keeps: for each
node its authored id, its text, its shape type, its icon, its classes and the level it was given (the indentation
less the root's), with the children inside it, and the three options of the `mindmap` section of the configuration
(`colorBy`, `padding`, `maxNodeWidth`), as for the charts. `TestConformance_Mindmap` normalises, and does not count as
differences:

- **Line breaks in text.** DOMPurify turns every `<br/>` and `<br />` into `<br>`; the model keeps what was written.
- **Entity codes and quote style.** As for the flowchart: both sides are compared after unescaping.
- **Options.** A default counts as a match for an option the document did not set.
- **`:::` and `::icon()` with nothing after them.** Mermaid reads and ignores them; here they are raw statements.
- **A mindmap with no node.** `mindmap` and a line break is an error to the grammar (a document wants a statement);
  no line is at fault, so none is raw and it reads as an empty diagram.

`node gen.mjs mindmap` (any kind names) limits a run to those kinds; with none, every kind is regenerated.

## C4 fixtures

`../c4/mermaid-12.4.1/c4/` and `../c4/c4-quirks/` hold all 199 and 77 files of the two corpus folders (23 of the
second rejected by Mermaid: `{"ok": false, ...}`). A fixture holds the header word, the title and accessibility texts,
the shapes per row and boundaries per row, and every shape, boundary (the built-in `global` one left out) and relation in the
order the database lists them, with the text objects Mermaid wraps (`{ text }`) flattened. `c4Db` keeps the
accessibility description between diagrams (its `clear()` does not reset it), so the generator reads each C4 file in a
process of its own, as it does for Gantt. `TestConformance_C4` compares the model with it and does not count as differences:

- **Label and entity text.** As for the flowchart.
- **Title.** Mermaid's C4 grammar gives `accTitle` to the diagram title; the model keeps the two apart, and the test takes
  whichever statement came last.
- **A label made of a named argument.** Mermaid's label is then an object; the model's label is empty.
- **Texts the model does not tell from none.** `null` and `""` are one.

The files that differ on purpose are listed in `c4ConformanceKnown` with the reason (relations to names nothing declares,
an element and a boundary of one name, a boundary inside itself, a renamed alias, an unquoted last argument, a named label or type
of a relation); the files Mermaid rejects and the reader reads whole are in `c4Lenient` (an empty boundary, words after the header, no statements).

## Block fixtures

`../block/mermaid-12.4.1/block/` and `../block/block-odd/` hold all 134 and 157 files of the two corpus folders
(0 and 47 rejected by Mermaid: `{"ok": false, ...}`). They hold the database after `setHierarchy`: the blocks as the
hierarchy keeps them (a nested block's blocks inside it), each with its id, text, type, span, columns, arrow
directions, classes and styles; the top level's columns; the edges in order with both heads, the stroke and the
pattern; the classes; and `block.padding` of the configuration. Mermaid names an anonymous nested block and every
`space` with a random id, and splits `space:N` into N blocks that share one text: the projection writes a nested block
as `<block>` and the N as one `{"space": N}` entry, so the output is the same on every run. A block the database holds
that no block's children lead to is listed under `hidden` (a `class` statement that named an id before it was declared
makes one, and the declaration after it is never drawn). `TestConformance_Block` normalises, and does not count as
differences:

- **Text.** As for the mindmap: line breaks, entity codes and quote style are compared after unescaping.
- **Spans.** The database gives a block an edge named no span, and a span of 1 to the others; the model holds none for
  both, which reads as 1.
- **`columns`.** A `columns 0` is raw here: Mermaid's renderer fails on it. A nested block with no `columns` and one
  with `columns auto` draw alike; the fixture keeps the difference and so does the model.
- **Edges to hidden blocks.** Not compared: Mermaid does not draw them either.
- **A block with no id.** What a chain of three blocks (`A --> B --> C`) makes of its first: such a file must hold a
  raw statement.
- **What Mermaid accepts and the reader keeps raw.** `columns 0`, a `space` of 0, a `class` that names no block, a `style`
  with nothing in it, and the header, the `end` and the lines of a nested block that repeats an id. The test names each
  pattern (`blockIgnorable`).

## Architecture fixtures

`../architecture/<corpus dir>/<file>.json` for the 89 files of `mermaid-12.4.1/architecture` and the 229 of `architecture-odd` (110 rejected by
Mermaid: `{"ok": false, ...}`; two of them are not detected as an architecture diagram at all, and the error says so). They hold what the
database keeps after parsing, as `getGroups`, `getServices`, `getJunctions`, `getEdges` and `getLayoutHints` give it (a missing icon, title or
parent is `null`), the title and accessibility text, the options of the `architecture` configuration, and the three structures the database
works out for the renderer from the edges (`getDataStructures`): `adj`, each node's links by pair of sides in the order Mermaid keeps them;
`maps`, the spatial maps with their cells (id, x, y) in insertion order; and `groupAlignments`, how groups that edges join are aligned.
`TestConformance_Architecture` holds the reader to the first set and `diagram.ArchSpatial` to the second. A text the database rejects holds its
error, and the reader must have made a statement raw: the one the message names, for an error of the database. The test accepts one
difference: Mermaid leaves a front matter `title:` out of this kind's database (its title is only that of a `title` statement), and the
model keeps it as the document's title.
