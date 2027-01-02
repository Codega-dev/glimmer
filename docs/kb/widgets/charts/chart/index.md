# Chart

Part of `charts` — package overview: [../index.md](../index.md).

Plot with statistics — time series, scatter with regression, error bands, histograms. One family; chart types are variants. The variant pictures show the chart's own preview sample, the same one a host shows for an unbound chart.

<!-- seeded from the catalog summary; not yet written up -->

## Touch

A finger cannot hover, so on touch a tap shows the read-out at the tapped
point until the next tap elsewhere; the hover leave the dispatcher sends as
the finger lifts does not clear it. Tapping where there is no data clears the
read-out, as moving there with a mouse would. A Sankey band is tapped to
select it.

## Stroke style

`Layer.Stroke` picks how a layer's line is stroked: `StrokeSolid` (the zero
value, the line as it always was), `StrokeDashed` or `StrokeDotted`. It applies
to the line of a line layer, the top edge of an area and a band that degrades to
a line; other marks ignore it. A designer picks a style, not a dash array: the
patterns live in one place (`strokePattern`) as `Space` multiples.

Use a dashed or dotted stroke for a comparison or a forecast: the previous
period beside this one, a projection past today. It reads as a reference, not a
second measurement, which is why the solid line stays the measured series.

The dashes are anti-aliased and come from the canvas stroker (`canvas.DashPath`),
so the CPU rasterizer and the GPU draw the same pattern. The pattern runs on
across vertices (a dash bends round a corner and is stroked once) and restarts at
a gap in the data, because each contiguous run is dashed on its own.

The legend key follows the stroke: a dashed or dotted series shows a `Space(4)`
line sample in its colour and pattern instead of the dot, so two series that
differ only by stroke have different keys. Solid series keep the dot. The
readout card keeps its dots.

`SetBaselineFrames` is read by the funnel and the flow only. A line chart does
not draw a baseline from it: the y domain does not include the baseline frames,
so a comparison is a second layer over the other period's data with `Stroke`
set to `StrokeDashed`.

## Donut and pie

Parts of one whole read as a ring. "Donut" and "Pie" are Chart variants over one
mark, `MarkArc` (String `"arc"`); the only difference is `Layer.InnerRadius`, the
hole as a fraction of the outer radius, clamped to [0, 0.9] and read only by the
arc: the Donut recipe sets 0.68, the Pie leaves 0.

**What a sector is.** If the layer's X binds a string column, one sector per row
in frame order, valued by Y (an unbound X takes the frame's first string column).
Otherwise one sector per resolved series, labelled by its legend label and valued
by the sum of its finite Y values (how grouped series bind). NaN, zero and
negative values draw no sector and are left out of the total, the legend and the
summary. Sectors run clockwise from 12 o'clock; sector i takes
`theme.SeriesColor(i)`.

**Layout.** When every layer is `MarkArc` the chart draws no axes, grid,
crosshair or zoom, whatever `ShowXAxis`, `ShowYAxis` or `ShowGrid` say; the plot
is the whole content box. The ring's diameter is the smaller of the plot height
and the width left after the legend, at the leading side, with the legend
`Space(8)` to its trailing side, both vertically centred. When that diameter
would be under `Space(20)` the legend goes below the ring, both centred. With
`ShowLegend` off the ring is centred.

**Separators.** A constant `Space(0.5)` gap (2px at the default spacing) sits
between neighbouring sectors. It is made by insetting each sector's straight
edges by half the gap perpendicular to the edge, so nothing is painted over it
and the panel shows through. A sector too thin to survive the inset draws
nothing but stays in the legend. A single sector is a full ring with no gap.

**Centre (donut, `InnerRadius` ≥ 0.5).** The total in the Headline role over the
caption in the Caption role (the layer's `Label`, else the Y column's name). If
the caption does not fit inside 1.6 times the inner radius it is dropped; if the
total does not fit it is dropped too. A pie has no centre text. The total is
written in full with thousands separators ("1,289") where `FormatValue` would
abbreviate ("1.3k").

**Legend.** One row per drawn sector: swatch, label, value right-aligned in a
value column, and the percent right-aligned in a muted column, `Space(4)` apart.
Percents are whole numbers rounded by largest remainder so they sum to 100. The
series-toggle legend is not shown and the rows do not toggle; they only hover.

**Hover and keyboard.** The pointer over a sector, or over its legend row, makes
it the hot sector: its outer radius grows by `Space(1)` and its legend row gets
the hover state-layer pill. With `ShowTooltip` the readout card shows one row:
swatch, label, "value · percent". With focus, Left / Up and Right / Down move the
hot sector, Home / End jump, Escape clears.

**Text summary.** `Chart.TextSummary()` returns, for an arc chart, a sentence such
as "Visits: total 1,289. Direct 420 (33%), Search 315 (24%), …." and "" for any
other mark. glimmer has no accessibility API yet, so the chart only produces the
text for a host to use as an accessible description or a caption.

## General flow

The `FlowGeneral` variant draws any directed graph of flows: one `MarkSankey`
layer with `Layer.FlowMode` set to `FlowGeneral`. The workflow flow (`Flow`,
`Funnel`) stays the default mode and reads its own two frames; the general mode
reads **one frame, one row per link**. Bind `X` to the source column (default
`source`), `Target` to the target column (default `target`) and `Y` to the value
column (default `value`). A column left unbound falls back to the first string
column, the next string column and the first number column.

```go
c := charts.NewChart("flows")
charts.ApplyChartVariant(c, "FlowGeneral")
c.Layers[0].FlowAlign = charts.FlowAlignLeft // set layer fields before SetFrames
c.Layers[0].LinkColor = charts.LinkColorGradient
c.Layers[0].ValuePrefix = "$"
c.SetFrames(data.NewFrame("budget",
    data.StringField("source", []string{"Salary", "Salary", "Rent"}),
    data.StringField("target", []string{"Rent", "Food", "Landlord"}),
    data.NumberField("value", []float64{900, 400, 900}),
))
```

Setting a layer field after `SetFrames` takes effect at the next resolve: set
through the catalog fields (which re-resolve) or call `SetFrames` again.

**Layout.** A node's flow is the larger of what enters and what leaves it; its
height is that flow on one scale shared by the whole diagram, so ribbon widths
and node heights are comparable and the ribbons at a node add up to its height.
Columns come from the longest path from a source, placed by `FlowAlign`:
`FlowAlignJustify` (the default: nodes nothing leaves reach the last column),
`FlowAlignLeft`, `FlowAlignRight` or `FlowAlignCenter`; every choice puts a
link's target in a later column than its source. Within a column nodes are
ordered by repeated barycentre sweeps, keeping the order with the fewest
crossings, then relaxed toward the weighted middle of their neighbours with
collisions resolved; at each node the ribbons stack in the order of their far
ends. The result is a function of the input alone. `NodeWidthMult` and
`NodeGapMult` set the node width and the gap between nodes in a column (the
gap shrinks, never more than a third of the height, before the nodes do).

**Colour.** Nodes take the categorical palette in order of first appearance.
`LinkColor` colours ribbons by source (the default), by target, as a gradient
from source to target, or in the one colour `LinkFill` gives (unset, the theme's
outline). `NodeFills` (a `*FlowNodeFills` holding colours by node name; nil by
default, so every node is palette-coloured) sets the fill of the nodes it names, and
the ribbons that follow a node, and its hover dot, follow that fill; replace the
set rather than editing it, which keeps `Layer` comparable. `Chart.FlowColumnCounts()`
reports how many nodes each column holds, for a host that sizes the chart by its
fullest column. Ribbons are translucent so crossings show; a gradient is drawn in
opaque strips with the same strength pre-mixed over the panel, so it has no
seams but a gradient ribbon hides what is under it.

**Captions.** Each node's name sits beside it, with its flow under it when
`ShowValues` is set, written with `ValuePrefix` and `ValueSuffix` and thousands
separators. The first column prefers its left and the last its right; the
columns between prefer the side Mermaid picks (right in the left half). A
caption may reach across the ribbons of the next column but never over a node.
Larger flows choose first, and each node tries, in order: the whole caption,
then the name alone (the value goes before the name is touched), then the name
shortened with an ellipsis; within each it tries its preferred side, then the
other, each centred on the node and then slid up and down along it. A name is
left out only when every one of those spots touches a caption already placed or
leaves the plot. Captions are cut out of the ribbons by a halo, like the other
chart text on marks. Every name, shortened or left out, is in `TextSummary`.

**Hover and selection.** As in the workflow flow: the pointer over a ribbon
lights it and fades the rest, a click pins a ribbon (`FlowSelected`: source name,
target name, value) or a node (`StageSelected`: name, flow), and Tab and the
arrow keys walk them. Unlike the workflow flow, a general flow's nodes also answer
the pointer: hovering a node lights its ribbons and the nodes at their far ends,
fades the rest, and with `ShowTooltip` shows a card with the node's full name, its
flow and, when both exist, what enters and what leaves. A node a pixel or two high
has a pointer target grown to `Space(2.5)`, centred on it and stopping halfway
to its neighbours in the column (at its own edge where they touch), so a target
never covers another node; a node's own pixels always win. A hot ribbon shows a
card with "source → target" and its value. `HoverFlowNode(i)` puts the hover on a
node from code.

**Text summary.** `TextSummary()` of a general flow lists every node by full
name with its flow and in and out, then every link ("A to B 10", a return link
marked), so nothing the picture shortened or left out is missing.

**What the data may contain.**

| Data | Result | Mermaid |
|---|---|---|
| Value zero, negative, NaN or infinite | No ribbon; the row still names its nodes, so a node mentioned only by such rows is a hairline with its caption | Zero and negative values are 1px strokes, and a negative one also lowers its nodes' flow |
| Empty source or target (after trimming) | Row skipped | Parse error |
| Repeated source and target | Separate ribbons, side by side, hovered one at a time | Same |
| A link that closes a cycle, or from a node to itself | A *return link*: laid out as a loop below the nodes from the right edge of its source to the left edge of its target, in the same colour; it takes no part in column assignment or ordering, so the rest reads left to right; it counts toward both nodes' flow | Refuses the diagram ("circular link") |
| Disconnected parts | Side by side in the same columns | Same |
| One node (a zero or self link) | One node and its caption | Only by a self-link, which it refuses |
| Empty frame, or no source, target and value columns | Nothing resolves, so the chart shows its usual empty state | Parse error |

Cycles are found by a depth-first walk from the nodes nothing feeds, in row
order, so a cycle is cut at its last link; a link into a node still on the
walk's stack is the return link. A ribbon is never drawn under one pixel wide,
though the layout width (value times the scale) is what tiles its node. Return
loops are stacked shortest first, nearest the nodes, so a nested loop never
crosses the one around it; each takes a strip under the nodes sized from its
value, so a diagram with many large cycles gets a shorter plot.

Shots: `chart-flow-general-basic`, `-alignments`, `-colours`, `-values`,
`-hover`, `-node-hover`, `-dense`, `-narrow` and `-cycle`, each also in a dark theme.
The generated variant page is [flow-general.md](flow-general.md).

## Empty state

`EmptyTitle`, with `EmptyIcon`, `EmptyHint` and `EmptyAction`, configures the
`EmptyState` the chart shows in place of its plot — the same fields Tree
carries, with the same meaning. When `EmptyTitle` is empty (the state is off
by default), a chart with nothing to draw paints a short message instead:
"Not connected to data" when no source is bound, "No data" when bound to a
source whose result is empty — in every variant, arc charts included. With
it, the chart paints only its panel and title: no grid, axes, series, value
labels or legend. Gestures and the crosshair stand down too — no zoom drag,
wheel or pinch zoom, and no crosshair over the widget. A chart still loading
shows neither the message nor axes, grid or series; a chart too small for
the text shows neither the message nor the plot chrome; and a chart with
data but no room for it shows no message at all. When `EmptyTitle` is set,
the state fills the chart only while the chart is bound to a source, loading
has finished and the plot holds no data — an unbound chart keeps "Not
connected to data", and a chart still waiting on its source keeps whatever
it painted before. A chart with `KeepEmptyPlot` set skips the message and
keeps drawing its grid and axes instead, even with nothing to draw.

While shown the chart paints only its panel (and title) behind the state —
no axes, grid, legend, series or "No data" text — and the plot's gestures
stand down: no zoom drag, no wheel zoom, no crosshair over the widget. The
state is the owned `inputs.EmptyState` with id `<id>-empty`, centred in the
chart's bounds; it is listed in `Children` (and `AllChildren`) only while
shown, so its action button is reachable exactly then. Clicking the action
button publishes the nullary `EmptyAction` signal (`SubscribeEmptyAction`).
Rules are chrome, not data, so a threshold alone does not fill the plot;
series hidden through the legend still hold their samples, so hiding
everything is not empty data.

All four fields live in the catalog's data surface and `EmptyAction` in its
signals. The `chart-empty-state` shot shows a bound, loaded time series
over an empty result: inbox glyph, "No data yet", hint, and a Filled
"Connect source" button. The `chart-not-connected` shot shows an unbound
TimeSeries chart with a title, and `chart-no-data` the same chart bound
with `SetFrames()` and `EmptyTitle` left empty.

The generated variant pages (`donut.md`, `pie.md`) come from `cmd/variant-shots`.

## Labels on marks

Chart text that sits on marks — Sankey captions and band labels (the general flow's node captions too), the funnel's count beside a bar and its lost label, the threshold rule's label — is cut out of them by a halo `Space(1.5)` wide (3px clear of the glyph edge at base spacing) in the panel colour, the same `Chart.Fill` override that paints the panel, so it vanishes on the ground; text that does not sit on marks (the inside-bar funnel count, the donut centre, legends, axes, titles, the tooltip card) gets no halo.

## Point markers

A line series draws its per-sample markers only while they read as separate
dots: every consecutive pair of projected samples must be at least three marker
diameters (`6 × PointRadiusMult` in pixels) apart, and the count must be within
`MaxDots`. Where dates bunch — a band of daily samples squeezed into a narrow
plot — the markers would merge into a smear, so the series draws its line
alone. The rule is the line's alone: a `MarkDot` layer (the scatter, and the
dots of a scatter regression) paints a marker per record whatever the spacing,
since the marker is the reading there.

## Bars on a time axis

A bar layer on a time x axis widens the axis by half the end bars' slots, so the
first and last bars sit inside the plot instead of being clipped. A chart without
bars keeps the data extent; a zoom is shown as asked. A one-sample bar series in a
chart whose lines extend the axis well past the bars can still clip.

## Y-axis title

When `YTitle` is set, the title gets its own line above the plot, clear of the
legend band and the top y tick label.

## Number format

A field's `Format` drives its axis ticks (`Compact`), readout, arc legend, centre
total and text summary (`Full`); an axis whose series disagree falls back to
unit formatting; Auto (the zero value) keeps unit formatting. Ticks gain
decimals when the tick step needs them, and an axis whose compact labels would
repeat (above 1000) prints full figures. A histogram's count axis is never
formatted, while its bin labels are. A goal line (`MarkRule`) keeps plain
formatting in its tag and legend entry (`ruleLabel`, unchanged), so set the
rule's `Label` to show a formatted figure. See
[Number format](../../../number-format.md).

## Data states

While the first query from a bound source is outstanding, the plot frame
shows skeleton bars in the `Skeleton` tone and motion. A failed query
shows the error line ("Could not load data.") in the plot frame instead
of an empty plot. A reload keeps the held series painted until the new
answer arrives.
