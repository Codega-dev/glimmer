// Package charts is glimmer's plotting platform: one Chart widget whose
// configuration covers time series, scatter plots with regression, error
// bands, histograms, stacked areas and bars.
//
// The architecture is a stack, not a catalogue of widgets:
//
//   - data.Frame is the columnar contract. Every source shape glimmer already
//     speaks adapts into it, so binding a chart to a table a Tree reads needs
//     no new backend.
//   - stats supplies the transforms — regression with confidence and
//     prediction intervals, rolling windows, binning rules, quantiles,
//     decimation — as pure functions over float slices.
//   - Layer binds frame columns to one of eight marks (line, area, band, dot,
//     bar, rule, funnel, sankey), optionally through a Stat and an
//     Uncertainty.
//   - A chart *type* is a catalog.Variant that pre-populates layers. There is
//     no LineChart type and no ScatterChart type, because a statistic that
//     composes onto any mark makes them unnecessary — and because every
//     library that grew a type per combination ended up with fifty of them.
//
// Scatter3D stands beside Chart rather than among its variants. It reads the
// same frames and colours them from the same palette, but it has a camera, a
// depth order and a selection where Chart has scales, layers and a crosshair.
//
// Chart is configured through the host. The Layer slice is an internal
// representation that serializes as plain data; the Go API exists to be driven
// by the wizard, not to be the authoring surface.
//
// Variants shipped: TimeSeries, Area, StackedArea, Bar, StackedBar, Flow,
// Funnel, SalesFunnel, Scatter, ScatterRegression, ErrorBand, Histogram,
// Sparkline. Flow and Funnel are one mark with Branches set to All or
// Main path — same fields, same property panel, no second widget. Sankey,
// WorkflowFlow and FunnelClassic are retired names kept only so a document
// saved under one of them still resolves: chartVariantAliases
// (variants.go) defines each as Flow's or Funnel's recipe, patched where
// the old name differed (FunnelClassic's dwell readout stays off).
//
// Beyond the variants, plain fields shape a chart: Layer.Arc (sector labels, minimum
// share, percent rounding, legend columns and side), Chart.Horizontal (the plot turned a
// quarter), Chart.LinesOnTop, Chart.LineCasing, Layer.Values and Layer.LabelBy (values and texts written on
// marks), Layer.NoLegend and Chart.FullNumbers. Each one's zero value is the chart
// without it.
//
// **invariant:** every mark is painted through a sub-surface clipped to the
// plot rect, so no series can paint into the axis gutters or beyond the
// widget's own bounds however far it is zoomed.
// **invariant:** a series keeps its palette slot and its legend visibility
// across refreshes — both key off the series' identity (frame, column, group
// value), never its position in a response.
// **invariant:** a chart never draws more samples than its plot has room for:
// above the point budget a series is decimated, and the default decimation
// keeps each bucket's extremes so no spike is lost.
// **invariant:** a flow's pillars and bands share one linear scale, and a
// pillar is its stage's volume (max of stock, inflow, outflow), so every
// band tiles within its pillar and the eye can audit it — never a
// per-column or square-root normalization that makes a quiet window's
// trickle paint as fat as a busy window's dominant flow, and never a band
// overhanging into the legend or the next column.
package charts
