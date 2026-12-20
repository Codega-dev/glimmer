package charts

import (
	"time"

	"github.com/ricochet2200/glimmer/stats"
	"github.com/ricochet2200/glimmer/theme"
)

// Mark is the geometry a layer draws. Nine marks cover the whole chart
// vocabulary: a "chart type" is a named combination of marks plus a stat, not
// a distinct widget, which is why adding a statistic never adds a mark.
type Mark int

const (
	// MarkLine connects consecutive samples. Interpolation is a Layer.Step
	// choice, not a separate mark.
	MarkLine Mark = iota
	// MarkArea is MarkLine with the space to the baseline filled. Stacking is
	// a Layer.Stack choice.
	MarkArea
	// MarkBand fills between a low and a high value per sample. Every
	// uncertainty overlay — confidence interval, standard-deviation ribbon,
	// percentile envelope, min/max range — renders as this one mark, which is
	// why it is first-class rather than a special case of area.
	MarkBand
	// MarkDot places one marker per sample: the scatter substrate, and the
	// point overlay on a sparse line.
	MarkDot
	// MarkBar draws a rectangle per sample from the baseline. Histogram bins
	// and categorical bars are the same mark over different x scales.
	MarkBar
	// MarkRule draws a straight reference line across the plot — a threshold,
	// a target, an annotation at an instant.
	MarkRule
	// MarkFunnel draws the funnel presentation of a flow: one horizontal
	// bar per stage in frame order (share of entry, on one linear scale)
	// plus the lost wedge between steps — the flow diagram with Branches
	// set to MainPath. The bar is what advanced, the wedge everything
	// that left; switch back to ShapeFlow to see where the lost sessions
	// actually went. Percentages read of the previous stage.
	//
	// A funnel shows a COHORT flowing through: each stage holds a subset
	// of the previous one, so widths never grow downstream. A per-state
	// inventory snapshot (items sitting in each stage) is not a cohort
	// — states refill independently and a later stage routinely outweighs
	// an earlier one. Bind inventory to a Sankey flow, not here.
	MarkFunnel
	// MarkSankey draws a flow diagram over two frames: pillar height is
	// the stage's current inventory and ribbon width the in-window move
	// count on one shared linear scale, so the bands entering a pillar
	// sum to its height. Exits repeat at the layer they left from —
	// including moves back to an earlier stage, which leave by the
	// return lane in Warning rather than looping back. See sankey.go
	// for the frame contract.
	MarkSankey
	// MarkArc draws parts of one whole as sectors of a ring; Layer.InnerRadius
	// 0 is a pie, above 0 a donut.
	//
	// The sector rule: if the layer's X binds a string column, one sector per
	// row in frame order, valued by Y; otherwise one sector per resolved
	// series (its legend label), valued by the sum of its finite Y values.
	// NaN, zero and negative values draw no sector and are left out of the
	// total, the legend and TextSummary. Sectors run clockwise from 12
	// o'clock, sector i in theme.SeriesColor slot i. A chart whose visible
	// layers are all MarkArc draws no axes, grid, crosshair or zoom.
	MarkArc
)

// String returns the lowercase mark name used in serialized specs.
func (m Mark) String() string {
	switch m {
	case MarkArea:
		return "area"
	case MarkBand:
		return "band"
	case MarkDot:
		return "dot"
	case MarkBar:
		return "bar"
	case MarkRule:
		return "rule"
	case MarkFunnel:
		return "funnel"
	case MarkSankey:
		return "sankey"
	case MarkArc:
		return "arc"
	}
	return "line"
}

// ParseMark maps a serialized mark name back to its value, falling back to
// MarkLine for anything unrecognised so an unknown spec still renders.
func ParseMark(s string) Mark {
	switch s {
	case "area":
		return MarkArea
	case "band":
		return MarkBand
	case "dot":
		return MarkDot
	case "bar":
		return MarkBar
	case "rule":
		return MarkRule
	case "funnel":
		return MarkFunnel
	case "sankey":
		return MarkSankey
	case "arc":
		return MarkArc
	}
	return MarkLine
}

// Stat is a transform applied to a layer's data before it is drawn. The
// transform composes with any mark: a regression under a dot layer is a
// scatter trend line, under a line layer it is a smoothed trend.
type Stat int

const (
	// StatNone draws the bound columns as they arrive.
	StatNone Stat = iota
	// StatLinReg fits an ordinary-least-squares line, replacing the layer's
	// samples with the fitted line and (when an Uncertainty is set) its
	// confidence or prediction band.
	StatLinReg
	// StatRolling replaces y with a trailing-window reduction — a moving
	// average being the common case.
	StatRolling
	// StatBins histograms y, replacing the layer's data with bin centres and
	// counts. Paired with MarkBar it is a histogram.
	StatBins
	// StatEWMA replaces y with an exponentially weighted moving average.
	StatEWMA
	// StatCumSum replaces y with its running total.
	StatCumSum
)

// String returns the lowercase stat name used in serialized specs.
func (s Stat) String() string {
	switch s {
	case StatLinReg:
		return "linreg"
	case StatRolling:
		return "rolling"
	case StatBins:
		return "bins"
	case StatEWMA:
		return "ewma"
	case StatCumSum:
		return "cumsum"
	}
	return "none"
}

// ParseStat maps a serialized stat name back to its value.
func ParseStat(s string) Stat {
	switch s {
	case "linreg":
		return StatLinReg
	case "rolling":
		return StatRolling
	case "bins":
		return StatBins
	case "ewma":
		return StatEWMA
	case "cumsum":
		return StatCumSum
	}
	return StatNone
}

// Uncertainty is the single knob that turns a plain series into one carrying
// its own error margin. It names the *statistic*, not the geometry: whichever
// value is chosen, the result renders as a band around the series.
//
// The vocabulary follows the two clearest precedents in the field — seaborn's
// unified errorbar parameter and Vega-Lite's extent enum — because a named
// statistic on a generic construct is what lets any layer carry uncertainty
// without a parallel family of "…WithError" chart types.
//
// Where the numbers come from depends on what is bound. If a layer binds Lo
// and Hi columns, those win: the server (or an earlier transform) already
// computed the interval. Otherwise the band is derived — from the regression
// fit for a StatLinReg layer, from a rolling window over the series
// otherwise, or from a bound spread column when the query asked for one
// (see data.SeriesQuery.Aggregates).
type Uncertainty int

const (
	UncertaintyNone Uncertainty = iota
	// UncertaintySD is mean ± one sample standard deviation.
	UncertaintySD
	// UncertaintySEM is mean ± one standard error of the mean.
	UncertaintySEM
	// UncertaintyCI is the confidence interval for the mean response at
	// Layer.Level (0.95 unless set).
	UncertaintyCI
	// UncertaintyPI is the prediction interval for a new observation —
	// always wider than the confidence interval, and the honest choice when
	// the reader is asking "where would the next point land".
	UncertaintyPI
	// UncertaintyMinMax is the full envelope: nothing is hidden, which makes
	// it the right default for monitoring data where a spike matters more
	// than a mean.
	UncertaintyMinMax
	// UncertaintyIQR is the inter-quartile range, p25–p75.
	UncertaintyIQR
	// UncertaintyP5P95 is the 5th–95th percentile band.
	UncertaintyP5P95
)

// String returns the lowercase name used in serialized specs and the
// host's dropdown.
func (u Uncertainty) String() string {
	switch u {
	case UncertaintySD:
		return "sd"
	case UncertaintySEM:
		return "sem"
	case UncertaintyCI:
		return "ci"
	case UncertaintyPI:
		return "pi"
	case UncertaintyMinMax:
		return "minmax"
	case UncertaintyIQR:
		return "iqr"
	case UncertaintyP5P95:
		return "p5p95"
	}
	return "none"
}

// ParseUncertainty maps a serialized name back to its value.
func ParseUncertainty(s string) Uncertainty {
	switch s {
	case "sd":
		return UncertaintySD
	case "sem":
		return UncertaintySEM
	case "ci":
		return UncertaintyCI
	case "pi":
		return UncertaintyPI
	case "minmax":
		return UncertaintyMinMax
	case "iqr":
		return UncertaintyIQR
	case "p5p95":
		return UncertaintyP5P95
	}
	return UncertaintyNone
}

// StepMode is a line's interpolation between samples. A state-like metric
// (a queue depth, a connection count) genuinely holds its value until the next
// reading, and drawing it as a slope invents data that was never measured —
// which is why step interpolation is a first-class choice rather than a
// styling afterthought.
type StepMode int

const (
	// StepNone draws a straight segment between samples.
	StepNone StepMode = iota
	// StepBefore holds the previous value until the next sample's x.
	StepBefore
	// StepAfter jumps to the new value at the previous sample's x.
	StepAfter
	// StepMiddle switches halfway between the two samples.
	StepMiddle
)

// String returns the lowercase step name used in serialized specs.
func (s StepMode) String() string {
	switch s {
	case StepBefore:
		return "before"
	case StepAfter:
		return "after"
	case StepMiddle:
		return "middle"
	}
	return "none"
}

// ParseStep maps a serialized step name back to its value.
func ParseStep(s string) StepMode {
	switch s {
	case "before":
		return StepBefore
	case "after":
		return StepAfter
	case "middle":
		return StepMiddle
	}
	return StepNone
}

// StrokeStyle is how a layer's line is stroked. A dashed or dotted line reads
// as a reference (a previous period, a forecast), not a second measurement.
type StrokeStyle int

const (
	// StrokeSolid is the continuous line; the zero value.
	StrokeSolid StrokeStyle = iota
	// StrokeDashed strokes the line in dashes.
	StrokeDashed
	// StrokeDotted strokes the line as round dots.
	StrokeDotted
)

// String returns the lowercase stroke name used in serialized specs.
func (s StrokeStyle) String() string {
	switch s {
	case StrokeDashed:
		return "dashed"
	case StrokeDotted:
		return "dotted"
	}
	return "solid"
}

// ParseStrokeStyle maps a serialized stroke name back to its value; an unknown
// name is solid.
func ParseStrokeStyle(s string) StrokeStyle {
	switch s {
	case "dashed":
		return StrokeDashed
	case "dotted":
		return StrokeDotted
	}
	return StrokeSolid
}

// NullPolicy decides what a gap in the data looks like. The distinction
// matters more than it sounds: drawing straight through a monitoring outage
// makes the outage invisible, and drawing it as zero makes it look like a
// crash that never happened.
type NullPolicy int

const (
	// NullGap breaks the line at a missing value — the honest default.
	NullGap NullPolicy = iota
	// NullConnect skips missing values entirely, joining their neighbours.
	NullConnect
	// NullConnectUnder joins neighbours only when the gap is shorter than
	// Layer.ConnectUnder, so a missed scrape closes up but a real outage
	// still shows. Longer gaps fall back to NullGap.
	NullConnectUnder
	// NullZero substitutes zero. Correct for counters where "no event" means
	// zero events, wrong for almost everything else.
	NullZero
)

// String returns the lowercase policy name used in serialized specs.
func (n NullPolicy) String() string {
	switch n {
	case NullConnect:
		return "connect"
	case NullConnectUnder:
		return "connect-under"
	case NullZero:
		return "zero"
	}
	return "gap"
}

// ParseNullPolicy maps a serialized policy name back to its value.
func ParseNullPolicy(s string) NullPolicy {
	switch s {
	case "connect":
		return NullConnect
	case "connect-under":
		return NullConnectUnder
	case "zero":
		return NullZero
	}
	return NullGap
}

// StackMode stacks a layer's series on top of one another rather than
// overlaying them.
type StackMode int

const (
	StackNone StackMode = iota
	// StackNormal accumulates values, so the top edge is the total.
	StackNormal
	// StackPercent normalises each x position to 100%, showing composition
	// rather than magnitude.
	StackPercent
)

// String returns the lowercase stack name used in serialized specs.
func (s StackMode) String() string {
	switch s {
	case StackNormal:
		return "normal"
	case StackPercent:
		return "percent"
	}
	return "none"
}

// ParseStack maps a serialized stack name back to its value.
func ParseStack(s string) StackMode {
	switch s {
	case "normal":
		return StackNormal
	case "percent":
		return StackPercent
	}
	return StackNone
}

// Layer binds columns of a frame to a mark, optionally through a statistical
// transform. It is the chart's internal representation: the host's wizard
// authors it, a variant pre-populates it, and it serializes as plain data —
// no Go call is the expected authoring path.
//
// Column names are matched against the bound frame's fields. Leaving X or Y
// empty means "infer": X takes the frame's first time column (or its first
// numeric column when there is no time), Y takes each remaining numeric
// column, which is what makes a freshly bound chart draw something sensible
// before anyone has configured a channel.
type Layer struct {
	Mark Mark

	// X and Y name the position channels.
	X, Y string

	// Lo and Hi name explicit interval bounds. When both are set they take
	// precedence over Uncertainty — a server that already computed the
	// interval is more authoritative than anything derivable here.
	Lo, Hi string

	// Spread names a column carrying per-sample dispersion (a stddev column
	// returned alongside the mean by a multi-aggregate query). An SD or SEM
	// band uses it directly instead of estimating from a window.
	Spread string

	// Count names a column carrying the per-bucket sample count, which SEM
	// needs to divide the spread by.
	Count string

	// Color names a column whose distinct values split this layer into one
	// series each. A series is emergent: add a column here and ten series
	// appear with no other change.
	Color string

	// Label overrides the series name for a single-series layer.
	Label string

	// Stat is the transform applied before drawing.
	Stat Stat
	// Window is the sample count for StatRolling.
	Window int
	// Reducer is the reduction StatRolling applies.
	Reducer stats.Reducer
	// Alpha is the smoothing factor for StatEWMA, in (0,1].
	Alpha float64
	// BinRule and BinCount configure StatBins.
	BinRule  stats.BinRule
	BinCount int
	// Degree, when above 1, makes StatLinReg fit a polynomial instead of a
	// straight line.
	Degree int

	// Uncertainty selects the error band, and Level is the confidence level
	// the CI and PI variants use (0.95 when zero).
	Uncertainty Uncertainty
	Level       float64

	Step StepMode
	// Stroke is how the layer's line is stroked: the line of MarkLine, the top
	// edge of MarkArea and a MarkBand that degrades to a line; other marks
	// ignore it. Solid, the zero value, is today's line.
	Stroke StrokeStyle
	// InnerRadius is a MarkArc's hole as a fraction of the outer radius,
	// clamped to [0, 0.9]; 0 is a pie. Read only by MarkArc.
	InnerRadius float64
	// Arc is how a MarkArc layer reads and draws its sectors; the zero value
	// is the plain pie or donut. Read only by MarkArc.
	Arc ArcOptions
	// Values writes each sample's value on its mark: at the end of a bar, over
	// a line's or dot's point. LabelBy, when set, names a text column whose
	// strings are written over the points instead (a sample with an empty
	// string has no label).
	Values  ValueLabels
	LabelBy string
	// NoLegend leaves the layer's series out of the legend.
	NoLegend     bool
	Nulls        NullPolicy
	ConnectUnder time.Duration
	Stack        StackMode

	// YAxis picks the value axis: 0 is the left axis, 1 the right. A second
	// axis is how two series with incomparable units share a plot.
	YAxis int

	// Value pins a MarkRule to a constant — a threshold at 200ms. Ignored by
	// every other mark.
	Value float64
	// Horizontal selects which axis Value belongs to. False (the goal-line
	// case) draws a horizontal line at Value on the value axis; true draws
	// a vertical line at Value on the position axis, for marking an
	// instant in time.
	Horizontal bool

	// Hidden keeps the layer configured but unpainted, which is how the
	// legend's toggle works without discarding the layer's configuration.
	Hidden bool

	// FlowBranches selects which exits a flow/funnel layer draws. All
	// gives every exit its own pillar ("where did they go"); MainPath
	// collapses exits into one wedge per step ("how many survive", the
	// funnel); Top3Other pools minor exits into one grey pillar. Only
	// read by MarkSankey/MarkFunnel layers.
	Branches FlowBranches
	// FlowShape selects pillars-and-bands (ShapeFlow) or the horizontal
	// bar-and-wedge funnel (ShapeFunnel). A funnel is the flow diagram
	// with Branches set to MainPath — same fields, same property panel, no
	// second widget.
	Shape FlowShape
	// ShowDwell draws the median-time-in-stage bar under each stage
	// caption. Dwell is long-tailed, so the mean is never offered.
	ShowDwell bool
	// DwellStat selects median or median+p90 for the time-in-stage read.
	DwellStat DwellStat
	// NodeWidthMult, NodeGapMult and BandMinMult are geometry the widget
	// owns: pillar width, stacked-pillar gutter and the trace floor for
	// one move, each as a multiple of the theme spacing base.
	NodeWidthMult float64
	NodeGapMult   float64
	BandMinMult   float64
	// NodeWidthFrac, when positive, sizes flow pillars as a fraction of
	// the column width instead of the Space multiple — the chunky-pillar
	// convention (0.3). Zero keeps the Space multiple, which is what the
	// mockup's slim pillars use.
	NodeWidthFrac float64
	// SquareNodes draws flow pillars square; the capsule default reads
	// slimmer at small widths.
	SquareNodes bool
	// ShowColumnLines draws dashed guides at the column boundaries,
	// behind everything.
	ShowColumnLines bool
	// InsideLabelOver is the band thickness in pixels above which the
	// percentage and count sit inside the band; thinner bands move their
	// numbers to the target state's caption.
	InsideLabelOver float64

	// FlowMode selects what a MarkSankey layer reads: the workflow funnel's
	// two frames (the zero value) or one frame of general flows, source,
	// target and value per row. See sankey_general.go.
	FlowMode FlowMode
	// Target names the column holding each link's target in a general
	// flow; empty reads "target", else the first string column that is not
	// the source. X names the source column and Y the value column, as
	// everywhere else.
	Target string
	// FlowAlign picks how a general flow assigns columns: justify (sinks
	// reach the last column), left, right or center.
	FlowAlign FlowAlign
	// LinkColor picks how a general flow colours its ribbons: by source
	// (the zero value), by target, as a gradient between the two, or in
	// the one colour LinkFill gives.
	LinkColor LinkColorMode
	// LinkFill is the ribbon colour for LinkColorFixed; zero reads the
	// theme's outline.
	LinkFill theme.ColorValue
	// NodeFills sets the fill of general-flow nodes by name; a node it does
	// not name takes the categorical palette, and ribbons that follow a node's
	// colour follow this one. Nil (the default) colours every node from the
	// palette. The set is held by pointer so a Layer stays comparable (the
	// layout cache compares layers); replace it, never edit it in place.
	NodeFills *FlowNodeFills
	// ShowValues adds each node's flow under its name in a general flow.
	ShowValues bool
	// ValuePrefix and ValueSuffix wrap the value a general flow prints
	// ("$" and "k", say).
	ValuePrefix, ValueSuffix string
}

// level returns the confidence level to use, defaulting to the conventional
// 95%.
func (l Layer) level() float64 {
	if l.Level <= 0 || l.Level >= 1 {
		return 0.95
	}
	return l.Level
}

// window returns the rolling window size, defaulting to a span short enough to
// track the data rather than flatten it.
func (l Layer) window() int {
	if l.Window <= 0 {
		return defaultRollingWindow
	}
	return l.Window
}

// alpha returns the EWMA smoothing factor, defaulting to a moderately
// responsive value.
func (l Layer) alpha() float64 {
	if l.Alpha <= 0 || l.Alpha > 1 {
		return defaultEWMAAlpha
	}
	return l.Alpha
}

const (
	// defaultRollingWindow is a seven-sample trailing window — the "weekly
	// smoothing" instinct, and short enough to stay honest on a dense series.
	defaultRollingWindow = 7
	// defaultEWMAAlpha weights the newest sample at 30%.
	defaultEWMAAlpha = 0.3
)
