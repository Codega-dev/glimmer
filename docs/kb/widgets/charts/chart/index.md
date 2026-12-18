# Chart

Part of `charts` — package overview: [../index.md](../index.md).

Plot with statistics — time series, scatter with regression, error bands, histograms. One family; chart types are variants.

<!-- seeded from the catalog summary; not yet written up -->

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

## Empty state

`EmptyTitle`, with `EmptyIcon`, `EmptyHint` and `EmptyAction`, configures the
`EmptyState` the chart shows in place of its plot — the same fields Tree
carries, with the same meaning. Nothing shows while `EmptyTitle` is empty
(the state is off by default): the chart keeps painting "No data", or
"Not connected to data" when unbound. When set, the state fills the chart
only while the chart is bound to a source, loading has finished and the plot
holds no data — an unbound chart keeps "Not connected to data", and a chart
still waiting on its source keeps whatever it painted before.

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
"Connect source" button.

The generated variant pages (`donut.md`, `pie.md`) come from `cmd/variant-shots`.

## Labels on marks

Chart text that sits on marks — Sankey captions and band labels, the funnel's count beside a bar and its lost label, the threshold rule's label — is cut out of them by a halo `Space(1.5)` wide (3px clear of the glyph edge at base spacing) in the panel colour, the same `Chart.Fill` override that paints the panel, so it vanishes on the ground; text that does not sit on marks (the inside-bar funnel count, the donut centre, legends, axes, titles, the tooltip card) gets no halo.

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
