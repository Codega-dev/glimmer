# Charts

The `charts` package is glimmer's plotting platform: **one `Chart` widget**
whose configuration covers time series, scatter plots with regression, error
bands, histograms, stacked areas and bars. A chart *type* is a variant, not a
widget — which is why adding a statistic never adds a widget. The one plot
beside it is **[Scatter3D](scatter3d/index.md)**, points in three dimensions,
which shares the data contract and the colours and nothing else: it has a camera
where a chart has axes.

[Widget reference](index.md) · [../index.md](../index.md)

## The stack

| Tier | Where | What it does |
|---|---|---|
| Chart types | `catalog.Variant` | Named layer recipes: `TimeSeries`, `Scatter`, `ScatterRegression`, `ErrorBand`, `Histogram`, … |
| Marks + channels | `charts.Layer` | Six marks (line, area, band, dot, bar, rule) bound to frame columns |
| Statistics | `stats` | Regression with confidence/prediction intervals, rolling windows, binning rules, quantiles, decimation |
| Data | `data.Frame` | Aligned typed columns; every existing source shape adapts into it |

`Chart` is meant to be configured **through the designer**. The `Layer` slice is
an internal representation that serializes as plain data; the Go API exists to be
driven by the binding wizard, not to be the authoring surface.

## Binding data

A chart binds to a `data.FrameSource`. Three adapters cover every source glimmer
already speaks, so binding a chart to a table a Tree reads needs no new backend:

```go
c := charts.NewChart("cpu")
charts.ApplyChartVariant(c, "TimeSeries")

c.SetSeriesSource(src)                       // a bucketed time-series source
c.SetRowSource(rows, data.RowFrameSpec{...}) // a paged row source (scatter)
c.SetFrames(frames...)                       // literal frames (previews, tests)
```

`Update()` drains an async source on the UI goroutine each frame, so a placed
chart refreshes without the consumer wiring `OnUpdate` by hand.

## Uncertainty is one knob

Any layer that carries a value can carry its error margin. The vocabulary names
the *statistic*, not the geometry — whichever you pick renders as a band:

```go
c.Layers = []charts.Layer{{
    Mark:        charts.MarkLine,
    Uncertainty: charts.UncertaintySD,   // or SEM, CI, PI, MinMax, IQR, P5P95
}}
```

Where the numbers come from, in order of preference:

1. **Bound `Lo`/`Hi` columns** — the server already computed the interval.
2. **A bound `Spread` (and `Count`) column** — the honest path on server-bucketed
   data, where the raw observations never reached the client. Ask for it with
   `SeriesQuery.Aggregates` (`avg`, `stddev`, `count`), because spread is
   unrecoverable once the server has collapsed each bucket to one number.
3. **A rolling estimate** over the series itself, when nothing better is bound.

A regression layer bands with its own confidence or prediction interval instead.

## Statistics compose onto any mark

```go
// Scatter with a least-squares fit and its 95% confidence band.
c.Layers = []charts.Layer{
    {Mark: charts.MarkDot, X: "x", Y: "y"},
    {Mark: charts.MarkLine, X: "x", Y: "y",
     Stat: charts.StatLinReg, Uncertainty: charts.UncertaintyCI, Level: 0.95},
}
```

`StatLinReg`, `StatRolling`, `StatEWMA`, `StatCumSum` and `StatBins` all layer
onto whichever mark you pair them with. A regression's r² appears in the legend,
because it is the number that says whether the line means anything.

## Time handling

- Ticks step the **calendar**, not a fixed duration, so a daily tick stays at
  local midnight across a daylight-saving transition.
- Labels stay short; the range as a whole is named on a context line beneath the
  axis.
- `Location` picks the zone (nil = local).
- **Semantic zoom:** drag across the plot to narrow it. With `AutoBucket` the
  chart derives the aggregation interval from its own pixel width and re-queries,
  so zooming asks for finer data rather than magnifying the same points — and the
  readout says what it grouped by.

## Gaps

`NullGap` breaks the line (the honest default), `NullConnect` joins across,
`NullZero` substitutes zero, and `NullConnectUnder` closes only gaps shorter than
a threshold — so a missed scrape heals over while a real outage stays visible.

## Interaction

Crosshair with a readout listing **every series at one position** (sorted by
value, headed by the timestamp); drag-to-zoom with double-click to reset;
wheel zoom; legend click to toggle and double-click to isolate. A completed
brush publishes `RangeSelected`, so "brush one chart, filter another" is wiring
rather than chart code.

## Performance

Static content is rasterised once into a per-widget cached layer; only the
crosshair and its readout redraw on a mouse move. Above a point budget a series
is decimated — **min/max by default, so a one-sample spike survives at any zoom
level**; a fitted or smoothed layer uses shape-preserving decimation instead,
because its meaning is its curve rather than its extremes.

## Theming

Series colours are the theme's categorical palette (`Tokens.Categorical`, see
Theme & tokens → Categorical palette): series *n* paints slot *n*'s **Strong**
tone, read through `theme.SeriesColor` (wrapping after ten) and registered as
the "Chart Series" palette ("Series 1 · Indigo" …). Strong holds 3:1 against
the page in both themes, and the palette's order keeps neighbouring series apart
under simulated protanopia and deuteranopia; a theme retunes every chart by
authoring the palette, never per chart. Label tags and avatars read the same
palette, so a hue means one thing across the page. A chart showing a **single**
series takes the theme's `Primary` instead: a categorical palette exists to
tell several series apart, and with nothing to tell apart it only makes the
chart look foreign to the page around it.

Charts that belong to one dashboard should share a `ColorScale`
(`c.Colors = scale`). It keys colour by the series' **name** rather than its
position, so a series reads the same on every panel — without it, a series that
is alone on one panel and second on another gets two different colours and the
reader re-learns the key per panel. The single-series rule then applies to the
scale rather than the panel: if the whole group only ever shows one series it
is still `Primary`. Slots are handed out first-come and never renumbered, so a
late arrival never shuffles the colours someone is already reading.

Chrome derives from the active theme's tokens (the plot palette in
`charts/chartstyles.go`). Spacing resolves through `tk.Space(mult)` with
per-widget multiples, so a global grid retune moves every chart.

> **A note on translucency:** bands, areas, grid lines and the selection wash
> are drawn as straight-alpha colours and composited by the canvas seam
> (`canvas.Premultiply`), so overlapping bands accumulate the way a reader
> expects. Widget code never pre-blends against an assumed ground — that is the
> seam's job, and pre-blending cannot accumulate.

## Options beyond the variants

These are plain fields on a layer or the chart. Each one's zero value is the chart without
it, so a variant that sets none draws what it always did.

**Arc charts (`Layer.Arc`, an `ArcOptions`).** A pie or donut can write each sector's share
on it (`SectorLabels`, at `LabelAt` of the radius; a label the sector is too narrow for, or
that would sit on another's, is left out), leave out sectors under a `MinShare`, round each
percent on its own (`RoundEach`) instead of making them sum to 100, pull one sector out
(`Highlight`), stroke the outer edge (`Outline`) and leave the hole of a donut empty
(`HideTotal`). The legend can show the value and the percent, the value, or only the names
(`Legend`), sit right, left, above, below or over the middle of the ring (`Side`), and with
`KeepParts` list every part in the order given, zeros and left-out sectors included, with the
colour of its position among all the parts. A part past the tenth takes a deeper shade
of its slot's tone, still a mark's 3:1 against the page, and with `NameRepeats` a part past the twentieth, whose colour repeats the first
cycle's, is named on its sector where the name fits. A legend wider than its room is cut with an
ellipsis. `Chart.HeightForWidth(w)` is the height at which an arc chart shows its whole ring
and legend at width `w`.

**Horizontal charts (`Chart.Horizontal`).** The plot turned a quarter: the position axis
(`XScale`, `ShowXAxis`, `XTitle`) runs down the left edge, first position at the top, and the
value axis (`YScale`, `ShowYAxis`, `YTitle`) along the bottom. Bars grow rightward, lines run
down. A horizontal chart has no crosshair, drag-zoom or second value axis.

**Bars, lines and labels.** Bar series stand side by side in their slot; past a least bar
width (`Space(0.75)`) the bars keep that width and spread over the slot, overlapping one another
inside their own category and nothing outside it. `Chart.LinesOnTop` paints lines and dots over
every other mark whatever the layer order, and `Chart.LineCasing` rings each line in the panel
colour where the chart has bars, so it stays visible across one. `Layer.Values` writes each value on
its mark: inside the end of a bar when it fits and beyond it when it does not, over a point
for a line. `Layer.LabelBy` names a text column written over the points instead.
`Layer.NoLegend` leaves a layer out of the key, and `Chart.FullNumbers` writes tick labels in
full (`11000`, not `11k`). A value-axis title has its own line above the axis, and a band axis
shows every label that fits its own text.

The [diagram view](../../diagrams/chart-view.md) draws Mermaid's pie and XY charts with
exactly these, and its sankey diagrams on the general flow.

## Not yet written up

These widgets have a page seeded from the catalog summary; the prose
is still to be written.

- **[Chart](chart/index.md)** — Plot with statistics — time series, scatter with regression, error bands, histograms. One family; chart types are variants.

## Choosing the window: `TimeSpanPicker`

`charts.TimeSpanPicker` (`NewTimeSpanPicker`) is the segmented control that picks
a chart's *relative* window — "last hour", "7d" — and resolves it against the
clock on every read. It is not the datetime package's `TimeRangePicker`, which
picks a start and end time-of-day; the two used to share a name and no longer
do.
