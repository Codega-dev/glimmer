# Pie, XY and sankey charts in the Mermaid codec

`diagram/mermaid` reads and writes `pie`, `xychart` (and `xychart-beta`) and `sankey` (and
`sankey-beta`). The readers follow Mermaid 12.4.1: `pie.langium` and `pieDb.ts` for the pie
chart, `xychart.jison` and `xychartDb.ts` for the XY chart, `sankey.jison`, `sankeyDB.ts` and
`sankeyUtils.ts` for the sankey diagram. The model is in `diagram/charts.go`. Nothing here
draws: [the pie and XY chart views](chart-view.md) draw the first two, and a sankey diagram,
until it has a view, shows in an editor as its source, under a note, as any undrawn kind does.
`view.Summary` says what each holds ("Pie chart, 3 slices", "XY chart, 2 series, 12 points",
"Sankey diagram, 5 nodes, 4 links").

The files are `pie_read.go` and `pie_write.go`; `xychart_lex.go` (the jison rule table),
`xychart_parse.go` (the grammar), `xychart_read.go` and `xychart_write.go`;
`sankey_read.go` and `sankey_write.go`; and `settings.go`, the one reader of the options a
diagram carries in front matter or an init directive, which the sequence reader uses too, so a
setting reads the same for every kind.

## What the model holds

A chart's model holds what the text wrote. What a renderer derives from it is computed on
request, so a written value and a derived one are never mixed. A number keeps its value and
the text it was written as (`1.50`, `+4`, `.5`), so an edited document keeps every digit the
author typed that the edit did not touch.

### Pie

```go
type Pie struct {
	ShowData bool
	Slices   []*PieSlice // Key, Label, Value (never negative), Text (the number as written)
	Settings PieSettings
}
```

`showData` after the keyword is `ShowData`. A slice is `"label" : number`, the label
double- or single-quoted with `\"`, `\\`, `\n` and the other escapes resolved. The title,
`accTitle` and `accDescr` (a line, or a braced block) are the document's. A slice's value is
read as written: a zero and `-0` are fine, `007`, `1.`, `.5`, `1e3` and `+1` are not numbers
in this grammar.

### XY chart

```go
type XYChart struct {
	Orientation  XYOrientation // the word after the header: "", "vertical", "horizontal"
	XAxis, YAxis XYAxis       // Title, the last statement's data, and the Earlier ones it replaced
	Series       []*XYSeries   // Key, Kind (bar or line), Name, Points
	Settings     XYSettings
}
```

An axis is its `Title` and, when the text gave one, its data: categories (x only) or a
range, each with how many series came before the statement (`After`). `XYChart.Resolve()`
works out what Mermaid's database works out: the x range from the length of the first series
when the text gave none, the y range from the values of every series, the x value of each
point on a linear axis (written as JavaScript prints it), data cut to the categories of a
band axis, and a series keeping the axis it saw when an axis statement comes after it. A
point is `Value` and `Text`, with an optional quoted `Label` (`line [540 "PaLM", 65]`);
Mermaid keeps labels of a `bar` and does not draw them.

### Sankey

```go
type Sankey struct {
	Links    []*SankeyLink // Key, Source, Target, Value, ValueText (the third field as written)
	Settings SankeySettings
}
```

A sankey has no node list: a node is a name a row uses, and `Sankey.Nodes()` lists them in
the order a renderer meets them (a row's source, then its target). Repeated rows, a row from a
node to itself and cycles are links like any other; the model keeps them in order and a view
has to cope with them.

## What each reader keeps

| Mermaid | Model |
| --- | --- |
| `pie`, `pie showData` | `Pie`, `ShowData` |
| `"a" : 1` | `PieSlice` |
| `xychart horizontal` | `XYChart.Orientation` (any other case of the word reads as vertical, as the database has it) |
| `x-axis "T" [a, b]`, `x-axis 1 --> 5`, `y-axis "T" 0 --> 9` | `XYAxis` title and data |
| `bar "name" [1, 2]`, `line [1 "label", 2]` | `XYSeries` |
| `a,b,5` | `SankeyLink`; a quoted name is unquoted and its doubled quotes made single |
| `title`, `accTitle`, `accDescr` | `Doc.Title`, `AccTitle`, `AccDescr` (pie and XY chart; a sankey diagram has none) |

Mermaid's databases have habits the readers keep:

- **Pie.** A second slice with a label the chart already has changes nothing: it is a raw
  statement. A negative value is an error in the database: raw. The grammar wants a line
  break after every statement, so only the header's line can hold more than one
  (`pie showData title Pets`). A `---` block anywhere in the body is hidden, as the grammar
  hides it.
- **XY chart.** Bare words run together: `x-axis Year of sale` is the title `Yearofsale`;
  only a quoted string keeps its spaces. A keyword (`bar`, `line`, `title`, `x-axis`) is
  never text. An empty string `""` is not a token at all, so it is nothing. When a title, an
  axis or a description is given twice the last wins, and an axis' title and its data win
  separately (`x-axis "T"` after `x-axis [a, b]` renames the axis and keeps the categories);
  an earlier statement is a statement with no facet. Statements can share a line, with or
  without `;`. An empty `accDescr { }` is accepted and does nothing: a raw statement. A
  one-line `accTitle:` may take the next line as its value, as the lexer's `\s*` does.
- **XY chart markdown.** The grammar has markdown strings, but their lexer rule is lost in
  12.4.1's generated lexer, so `"`text`"` reads as a plain string with its backticks, and the
  model has no markdown text here.
- **Sankey.** The text goes through `prepareTextForParsing`: the whole text is trimmed, every
  run of line breaks becomes one (inside a quoted field too) and a blank line is nothing, but
  a line of spaces is a one-field row and an error. A field is printable ASCII only (a tab or
  `é` is a lexical error, in quotes too, and so is an entity code, which Mermaid turns into
  non-ASCII text), a quote ends it, an empty quoted field is an error. The value is
  JavaScript's `parseFloat` of the third field: `12abc` is 12, `1e3` is 1000, `1 %% x` is 1.

A statement the grammar rejects is a raw statement spanning its line (a row spanning lines,
a quoted field that never closes: its first line); the rest of the chart still reads, where
Mermaid rejects the whole text. Two kinds of statement are accepted and unusable and are raw:
a sankey row whose value has no number (`parseFloat` gives NaN, or it is infinite) and an
empty `accDescr { }`. A sankey with no row at all reads as an empty diagram, which Mermaid
rejects.

## Settings

A chart may carry options in front matter (`config:`) or in an init directive
(`%%{init: {...}}%%`), merged the way Mermaid merges them (the directive wins, a directive's
top-level `config` key is moved to the diagram's own, which for an XY chart is `xychart` and
so reaches nothing, as in Mermaid). They are read into the model for a view and are never
written: front matter and directives are copied as they are, and changing a setting in the
model changes no text. A value of the wrong type is ignored.

| Chart | Kept | Left out |
| --- | --- | --- |
| pie | `textPosition`, `donutHole`, `legendPosition`, `highlightSlice` | `useWidth`, `useMaxWidth`: the page decides the width |
| xychart | `chartOrientation` (used when the header says no), `showDataLabel`, `showDataLabelOutsideBar`, `showLegend`, `showTitle` | `width`, `height`, font sizes, paddings, `plotReservedSpacePercent`, the per-axis switches (`showLabel`, `showTick`, `labelRotation`, ...): glimmer text reads a role, never a size, and a chart's size comes from the page |
| sankey | `showValues`, `linkColor`, `nodeAlignment`, `prefix`, `suffix`, `labelStyle`, `nodeColors` | `width`, `height`, `nodeWidth`, `nodePadding`, `useMaxWidth`: sizes |

Colours set in theme variables (`pie1`, `plotColorPalette`, ...) are not read: a chart is
drawn from the glimmer theme.

## Statements and edits

Statement kinds of the source map: `header`, `title`, `accTitle`, `accDescr`, `slice`
(pie), `xaxis`, `yaxis`, `series` (XY chart) and `link` (sankey), beside the framing kinds
(`frontmatter`, `directive`, `comment`, `blank`, `raw`). A `;` with nothing before it is a
`comment`. The refs are `doc` with `showData`, `orientation`, `title`, `accTitle`,
`accDescr`; `slice:pN` with `label` and `value`; `axis:x` and `axis:y` with `title` and
`data`; `series:sN` with `kind`, `name` and `points`; `link:lN` with `source`, `target` and
`value`.

An edit touches only what it names. Each re-emitted statement is read again to find the spans
of its parts and only the changed parts are replaced:

| Edit | Result |
| --- | --- |
| a slice's value or label | the number or the quoted label, in place; the other part, the quote style and the comment stay |
| a slice added or removed | a line at the end of the body, or the line goes |
| `ShowData`, the orientation word | the word is added after the keyword or removed |
| title, `accTitle`, `accDescr` | the statement's value; a title added goes on the line after the header, not into the header's line; an empty value removes the statement (a line break stays when another statement came before it on its line) |
| an XY chart's category, range or title | the bracket, the range or the title of the statement that owns it |
| a series' name, kind or one value or label | that part; adding or removing a value writes the whole bracket again |
| a sankey row's source, target or value | the field (quoted when it has a comma, a quote or edge white space, a quote doubled); a value's trailing text (`1 %% note`) stays |
| a series or a row added | a line at the end of the body; a sankey row is written at the start of its line, since a quoted first field cannot follow white space |

A change of order is not an edit the splice can make: the text is checked against the model and
written canonically. A name or label the grammar cannot hold (a double quote in an XY chart
string, `é` in a sankey field) has no spelling, and is written as best it can be.

Canonical forms: `pie` or `pie showData`; `"label" : 12.5` (a number never in exponent form);
`xychart` or `xychart horizontal` (and `-beta` when the source had it), `title "T"` (bare for
one plain word), `x-axis "T" [a, "b c"]` or `x-axis 1 --> 5`, `y-axis "T" 0 --> 9`, `bar "name"
[1, 2.5 "label"]`; `sankey`, then `source,target,value` rows.

## Testing

- **Corpus:** `testdata/corpus/mermaid-12.4.1/{pie,xychart,sankey}`: the syntax pages' examples
  and the parser specs' inputs (the sankey spec builds its texts from `energy.csv` and a sample;
  they are written out). Every file survives `Write(Parse(s)) == s` as it is, with CRLF, with
  lone CRs, with no final line break and with a blank line in front.
- **Conformance:** `testdata/conformance/{pie,xychart,sankey}`, written by `gen.mjs` from
  Mermaid's own databases; the projection includes the options Mermaid's configuration gives
  the renderer, so the settings above are checked too.
- **Edits:** golden files under `testdata/edits/{pie,xychart,sankey}`, and a mutation test per
  kind that applies random model edits to every corpus file that reads cleanly.
