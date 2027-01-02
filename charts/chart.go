package charts

import (
	"image/color"
	"math"
	"time"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/icons/material"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// Chart is glimmer's plotting widget: one widget family whose configuration —
// a list of Layers over a bound FrameSource — covers every chart type. A
// "line chart" and a "scatter plot with a regression band" differ only in
// their layers, which is why a new statistic never needs a new widget.
//
// Chart is configured through the host rather than through Go. The Layer
// slice is an internal representation that serializes as plain data; the
// expected authoring path is the data-binding wizard, with catalog variants
// supplying the named chart types.
//
// Variants shipped: TimeSeries, Area, StackedArea, PercentArea, Bar,
// StackedBar, Flow, Funnel, SalesFunnel, StepLine, Scatter,
// ScatterRegression, ErrorBand, Histogram, Trend, Sparkline. Flow and
// Funnel are one mark with Branches set to All or Main path. Sankey,
// WorkflowFlow and FunnelClassic are retired aliases of Flow/Funnel, kept
// so a document saved under the old name still resolves (variants.go).
//
// **invariant:** after Layout, every mark is painted inside the plot rect —
// the plot is drawn through a clipping sub-surface, so a zoomed-in series
// cannot paint over the axis gutters or a neighbouring widget.
// **invariant:** resolved reflects the most recent successful query. A failed
// query leaves it untouched, so the chart keeps rendering its last good frame
// instead of blanking.
// **invariant:** a series keeps its palette slot and its legend toggle across
// refreshes: both are keyed by the series' identity (frame, column, group),
// never by its position in a response.
//
// On touch a tap shows the read-out at the tapped point until the next tap
// elsewhere, because a finger cannot hover: the leave the dispatcher sends
// when it lifts does not clear it. A Sankey band is tapped to select it.
type Chart struct {
	*core.BaseWidget

	// Fill overlays the derived panel colour; zero follows the theme. The plot
	// paints its panel directly rather than through ResolveStyle, so there is
	// no derived Style to memoise.
	Fill theme.ColorValue

	// Query is the request re-fired on every refresh. The host's wizard
	// writes it; zooming rewrites its Range and Bucket.
	Query data.SeriesQuery

	// Layers is the chart's composition. Painted in order, so an earlier
	// layer sits beneath a later one.
	Layers []Layer

	// Title labels the chart; XTitle and YTitle label the axes. An axis title
	// is drawn horizontally above the axis rather than rotated along it —
	// rotated type is harder to read and the horizontal form is what every
	// dashboard converged on.
	Title, XTitle, YTitle string

	// XScale, YScale and Y2Scale choose each axis' mapping. XScale is
	// inferred from the bound column when left at ScaleTime with no time
	// column present.
	XScale, YScale, Y2Scale ScaleKind

	// LinThresh is the half-width of a symlog axis' linear region.
	LinThresh float64

	// YMin, YMax pin the value axis. NaN (the zero value after New) means
	// "fit the data".
	YMin, YMax float64

	// Location is the time zone the x axis labels in. Nil means local time.
	// A dashboard shared across regions pins this to UTC.
	Location *time.Location

	ShowLegend    bool
	ShowGrid      bool
	ShowCrosshair bool
	ShowXAxis     bool
	ShowYAxis     bool
	// ShowTooltip pins a card listing every series' value at the crosshair.
	ShowTooltip bool
	// ZoomX enables drag-to-zoom and wheel-zoom on the position axis — the
	// defining time-series gesture.
	ZoomX bool

	// Spacing multiples. Each resolves through theme Space at draw time, so a
	// global grid retune moves the whole chart and a per-instance override
	// stays legible in the property panel.
	TickLenMult     float64
	TickGapMult     float64
	AxisGapMult     float64
	LegendGapMult   float64
	PlotInsetMult   float64
	TooltipPadMult  float64
	LineWidthMult   float64
	PointRadiusMult float64

	// BarPad is the fraction of a bar's slot left as gutter.
	BarPad float64

	// FullNumbers writes the tick labels of numeric axes in full ("11000", not
	// "11k"), as a chart of exact figures wants.
	FullNumbers bool

	// LinesOnTop paints lines and dots over every other mark, whatever the order
	// of the layers; among themselves, and among the other marks, layers keep
	// their order. Colours and the legend still follow the layer order.
	LinesOnTop bool

	// LineCasing outlines each line in the panel colour, half a grid unit wide,
	// wherever the chart also has bars, so a line stays readable across a bar of
	// a similar colour. A chart with no bars draws its lines as ever.
	LineCasing bool

	// Horizontal turns the plot a quarter turn: the position axis (XScale,
	// ShowXAxis, XTitle) runs down the left, first position at the top, and the
	// value axis (YScale, ShowYAxis, YTitle) runs along the bottom. Bars grow
	// rightward and lines run top to bottom. A horizontal chart has no
	// crosshair, drag-zoom or second value axis.
	Horizontal bool

	// PointsPerPixel caps drawn samples relative to plot width before
	// decimation kicks in. Decimation is on by default: nobody should ever
	// render a million points naively, and min/max decimation preserves the
	// envelope exactly so no spike is lost to it.
	PointsPerPixel float64

	// MaxDots is the sample count above which per-point markers are dropped.
	// Markers are dropped for a second reason as well: samples sitting closer
	// than three marker diameters (six times PointRadiusMult's pixels) read as
	// a band of ink rather than as dots, so a dense series draws its line
	// alone.
	MaxDots int

	// VariantName is the chart type in force — the name a host picked and
	// a saved document stores. Setting it through ApplyChartVariant swaps the
	// layer recipe while keeping the channel bindings.
	VariantName string

	// AutoBucket derives the query's bucket from the plot's pixel width, so
	// zooming refines the server-side aggregation instead of just magnifying
	// the same points.
	AutoBucket bool

	// EmptyIcon, EmptyTitle, EmptyHint and EmptyAction configure the
	// EmptyState the chart shows in place of its plot: its icon name
	// ("inbox" by default, set by NewChart; empty hides the icon), bold
	// title, muted hint (empty hides it) and Filled action label (empty
	// hides the button; its icon is theme.IconAdd). Data, like any other
	// label. Nothing shows while EmptyTitle is empty — the chart keeps
	// painting "No data" or "Not connected to data". When set, the empty
	// state fills the chart only while the chart is bound to a source,
	// loading has finished and the plot holds no data; see chart_empty.go.
	// An unbound chart keeps "Not connected to data". Clicking its action
	// publishes EmptyAction (SubscribeEmptyAction).
	EmptyIcon   string
	EmptyTitle  string
	EmptyHint   string
	EmptyAction string

	// KeepEmptyPlot keeps an empty plot drawn: a chart with no data still
	// draws its grid and axes, paints no empty message, and keeps its plot
	// gestures. Set in code, for a chart whose empty axes are the point —
	// an XY diagram with no series, following Mermaid. The configured
	// EmptyState is unaffected.
	KeepEmptyPlot bool

	// Colors, when shared between charts, makes a series' NAME carry its
	// colour instead of its position — so one plugin reads the same on every
	// panel of a dashboard. Nil colours by position, which is right for a
	// chart standing alone. Set in code, like a cursor-sync group: it is a
	// relationship between widgets, not a property of one.
	Colors *ColorScale

	source   data.FrameSource
	unsub    func()
	fetch    data.FetchState
	dataTick int
	frames   []data.Frame
	resolved []series

	// empty is the owned empty-state widget, built on first use
	// (emptyStateFor) and parented to the chart; emptyAction re-publishes
	// its button's click.
	empty   *inputs.EmptyState
	dataErr *inputs.DataError
	// loading is true while a bound source's query is in flight; the empty
	// state stays hidden until it lands.
	loading bool

	// hiddenKeys survives refreshes so a legend toggle is not undone by new
	// data arriving.
	hiddenKeys map[string]bool

	// xDomain overrides the fitted position domain while zoomed, and
	// baseRange remembers the query range to restore on reset.
	xDomain   *[2]float64
	baseRange *data.Range

	// Interaction state.
	crosshairX  float64
	crosshairOn bool
	// crosshairCat is the hovered category slot on a band-scaled axis, or -1.
	// A categorical position has no numeric coordinate (strings read as NaN),
	// so the slot index rides alongside the numeric crosshair rather than
	// being squeezed through it.
	crosshairCat int
	// legendHot is the legend entry under the cursor, or -1. It exists so the
	// key looks like the control it is.
	legendHot int
	// arcHot is the hot sector of an arc chart, or -1.
	arcHot int
	// sankeyHotSeries/sankeyHot name the hovered flow ribbon (resolved
	// series index, link index within it), or -1/-1. A flow diagram has
	// no samples to read out, so hover keeps the touched band lit and
	// drops the rest to 12%.
	sankeyHotSeries int
	sankeyHot       int
	// sankeyHotNode is the hovered node of a general flow in that series, or -1.
	sankeyHotNode int
	// flowSelLink/flowSelPillar pin the highlight: a click sticks the
	// hovered band or pillar and publishes FlowSelected/StageSelected so
	// a designed page can wire it to a filtered table. -1 clears.
	flowSelLink   int
	flowSelPillar int
	// baselineFrames carries the compared window: the same two frames
	// (stages plus links) for the other period, bound through the same
	// SetSource seam. One shape, two periods — the funnel overlays a
	// caret plus a filled gap, the flow traces a dashed outline.
	baselineFrames []data.Frame
	dragging       bool
	dragFromPx     float64
	dragToPx       float64

	lastGeom geom
	haveGeom bool

	rangeSelected core.Publisher[data.Range]
	pointClicked  core.Publisher[PointEvent]
	zoomChanged   core.Publisher[data.Range]
	flowSelected  core.Publisher[FlowSelected]
	stageSelected core.Publisher[StageSelected]
	emptyAction   core.Publisher[struct{}]
}

// FlowSelected identifies a clicked band: the move it carries.
type FlowSelected struct {
	From  string
	To    string
	Count float64
}

// StageSelected identifies a clicked pillar: the stage it carries.
type StageSelected struct {
	Stage string
	Count float64
}

// PointEvent identifies a clicked sample: which series, and where.
type PointEvent struct {
	Series string
	Index  int
	X      float64
	Y      float64
	// Time is X read as a timestamp, meaningful on a time axis.
	Time time.Time
}

// NewChart constructs an unbound chart with time-series defaults: a line
// layer, a legend, a grid, a crosshair, and drag-to-zoom.
func NewChart(id string) *Chart {
	c := &Chart{
		BaseWidget:    core.NewBaseWidget(id),
		Layers:        []Layer{{Mark: MarkLine}},
		XScale:        ScaleTime,
		YScale:        ScaleLinear,
		Y2Scale:       ScaleLinear,
		YMin:          math.NaN(),
		YMax:          math.NaN(),
		ShowLegend:    true,
		ShowGrid:      true,
		ShowCrosshair: true,
		ShowTooltip:   true,
		ShowXAxis:     true,
		ShowYAxis:     true,
		ZoomX:         true,
		AutoBucket:    true,

		EmptyIcon: material.Inbox,

		TickLenMult:     1,
		TickGapMult:     1,
		AxisGapMult:     2,
		LegendGapMult:   2,
		PlotInsetMult:   3,
		TooltipPadMult:  2,
		LineWidthMult:   0.5,
		PointRadiusMult: 0.5,
		BarPad:          0.2,

		PointsPerPixel: 4,
		MaxDots:        400,
		LinThresh:      1,

		hiddenKeys:      map[string]bool{},
		legendHot:       -1,
		arcHot:          -1,
		crosshairCat:    -1,
		sankeyHotSeries: -1,
		sankeyHot:       -1,
		sankeyHotNode:   -1,
		flowSelLink:     -1,
		flowSelPillar:   -1,
	}
	// A chart below this size cannot show an axis label, let alone data. The
	// widget owns its floor so a shrinking parent layout never crushes it
	// into illegibility. Flow variants raise it further in ApplyChartVariant
	// (stages × pillar width plus the gutters a band needs).
	c.SetMinSize(chartMinWidth, chartMinHeight)
	c.Focusable = true
	c.installInteraction()
	return c
}

const (
	chartMinWidth  = 160
	chartMinHeight = 96
	// The size a chart asks for when a layout offers it no bound at all —
	// large enough that axis labels and a legend have room, small enough to
	// sit in a dashboard cell.
	chartNaturalWidth  = 420
	chartNaturalHeight = 240
)

// ── Binding ─────────────────────────────────────────────────────────────────

// SetSource binds a frame source. Passing nil detaches.
func (c *Chart) SetSource(src data.FrameSource) {
	if c.unsub != nil {
		c.unsub()
		c.unsub = nil
	}
	c.source = src
	if src == nil {
		c.loading = false
		c.frames, c.resolved = nil, nil
		c.Repaint()
		return
	}
	c.unsub = src.Changes().Subscribe(func(data.Change[data.Frame]) { c.Refresh() })
	c.Refresh()
}

// SetSeriesSource binds a bucketed time-series source, adapting it to frames.
// This is the path a server-backed metric takes.
func (c *Chart) SetSeriesSource(src data.SeriesSource[float64]) {
	if src == nil {
		c.SetSource(nil)
		return
	}
	c.SetSource(data.SeriesFrames(src))
}

// SetRowSource binds a paged row source, projecting the named columns into a
// frame. This is how a scatter plot reads the same server table a Tree does.
func (c *Chart) SetRowSource(src data.PagedSource[data.Row], spec data.RowFrameSpec) {
	if src == nil {
		c.SetSource(nil)
		return
	}
	c.SetSource(data.RowFrames(src, spec))
}

// SetFrames binds literal frames — previews, shots, and tests.
func (c *Chart) SetFrames(frames ...data.Frame) {
	c.SetSource(data.StaticFrames(frames...))
}

// Source returns the bound source, or nil.
func (c *Chart) Source() data.FrameSource { return c.source }

// DataState reports the bound source's load state.
func (c *Chart) DataState() (data.State, error) { return c.fetch.Get() }

// Frames returns the frames behind the current render, for a consumer that
// wants to show the data as a table - the "what is actually being plotted"
// escape hatch that makes a transform chain trustworthy.
func (c *Chart) Frames() []data.Frame { return c.frames }

// Clear drops the bound frames so the chart reads as empty: "No data" when
// bound, or its EmptyState when EmptyTitle is set. It is the skip-policy
// half of a driven filter, without touching the source - the next Refresh
// re-queries normally. Goal rules persist: a threshold describes the plot,
// not the data.
func (c *Chart) Clear() {
	c.frames = nil
	c.rebuild()
	c.Repaint()
}

// Refresh re-runs the active query.
func (c *Chart) Refresh() {
	if c.source == nil {
		return
	}
	q := c.Query
	if c.AutoBucket {
		if b := c.autoBucketFor(q.Range); b > 0 {
			q.Bucket = b
		}
	}
	c.loading = true
	c.fetch.Begin()
	c.source.QueryFrames(q, func(frames []data.Frame, err error) {
		c.loading = false
		if err != nil {
			c.fetch.Fail(err)
			c.Repaint()
			return
		}
		c.fetch.Succeed()
		c.frames = frames
		c.rebuild()
		c.Repaint()
	})
}

// rebuild re-resolves the render series from the current frames.
func (c *Chart) rebuild() {
	c.resolved = resolveFrames(c.frames, bindArcX(c.frames, c.Layers), c.hiddenKeys)
	// Fresh data may move every ribbon; a hovered index from the old
	// layout would brighten a stranger until the cursor next moves.
	c.sankeyHotSeries, c.sankeyHot, c.sankeyHotNode = -1, -1, -1
	if c.Colors != nil {
		names := make([]string, 0, len(c.resolved))
		for i := range c.resolved {
			// A rule paints in the threshold colour, so it takes no slot and
			// must not push the shared scale past one entry.
			if c.resolved[i].layer.Mark != MarkRule {
				names = append(names, c.resolved[i].label)
			}
		}
		c.Colors.Assign(names)
	}
	c.haveGeom = false
}

// SetLayers replaces the composition and re-resolves.
func (c *Chart) SetLayers(layers []Layer) {
	c.Layers = layers
	c.rebuild()
	c.Repaint()
}

// AddLayer appends one layer.
func (c *Chart) AddLayer(l Layer) {
	c.Layers = append(c.Layers, l)
	c.rebuild()
	c.Repaint()
}

// Update pumps the bound source's Poll each frame so results from background
// queries land on the UI goroutine before Draw, then runs the per-frame hook.
func (c *Chart) Update() {
	if p, ok := c.source.(data.Poller); ok {
		p.Poll()
	}
	if c.waitingData() {
		c.dataTick++
	}
	if c.OnUpdate != nil {
		c.OnUpdate()
	}
}

// ── Signals ─────────────────────────────────────────────────────────────────

// SubscribeRangeSelected registers a handler for a completed brush — the
// gesture that lets one chart filter another without either knowing about the
// other. Returns an unsubscribe handle.
func (c *Chart) SubscribeRangeSelected(fn func(data.Range)) func() {
	return c.rangeSelected.Subscribe(fn)
}

// SubscribePointClicked registers a handler for a clicked sample.
func (c *Chart) SubscribePointClicked(fn func(PointEvent)) func() {
	return c.pointClicked.Subscribe(fn)
}

// SubscribeZoomChanged registers a handler for a zoom or reset.
func (c *Chart) SubscribeZoomChanged(fn func(data.Range)) func() {
	return c.zoomChanged.Subscribe(fn)
}

// SubscribeFlowSelected registers a handler for a clicked band: the move
// it carries, for filtering a table below the chart.
func (c *Chart) SubscribeFlowSelected(fn func(FlowSelected)) func() {
	return c.flowSelected.Subscribe(fn)
}

// SubscribeStageSelected registers a handler for a clicked pillar.
func (c *Chart) SubscribeStageSelected(fn func(StageSelected)) func() {
	return c.stageSelected.Subscribe(fn)
}

// SelectFlow pins the given band (link index in the first Sankey series)
// and publishes FlowSelected. Pass -1 to clear the pin.
func (c *Chart) SelectFlow(link int) {
	c.flowSelLink = link
	c.flowSelPillar = -1
	if link < 0 || len(c.resolved) == 0 || c.resolved[0].sankey == nil ||
		link >= len(c.resolved[0].sankey.links) {
		c.Repaint()
		return
	}
	fl := c.resolved[0].sankey.links[link]
	nd := c.resolved[0].sankey.nodes
	c.flowSelected.Publish(FlowSelected{From: nd[fl.from].name, To: nd[fl.to].name, Count: fl.value})
	c.Repaint()
}

// SelectStage pins the given pillar (node index in the first Sankey
// series) and publishes StageSelected. Pass -1 to clear the pin.
func (c *Chart) SelectStage(node int) {
	c.flowSelPillar = node
	c.flowSelLink = -1
	if node < 0 || len(c.resolved) == 0 || c.resolved[0].sankey == nil ||
		node >= len(c.resolved[0].sankey.nodes) {
		c.Repaint()
		return
	}
	nd := c.resolved[0].sankey.nodes[node]
	c.stageSelected.Publish(StageSelected{Stage: nd.name, Count: nd.value})
	c.Repaint()
}

// flowLayer returns the first flow layer (Sankey or Funnel marks), or
// nil. Flow presentation fields live on the layer so variants carry
// them and the resolver reads them without a chart thread-through; the
// catalog specs above proxy the widget surface onto it.
func (c *Chart) flowLayer() *Layer {
	if c == nil {
		return nil
	}
	for i := range c.Layers {
		if c.Layers[i].Mark == MarkSankey || c.Layers[i].Mark == MarkFunnel {
			return &c.Layers[i]
		}
	}
	return nil
}

// SetBaselineFrames binds the compared window: the same two frames for
// the other period. The funnel overlays a caret plus a filled gap, the
// flow traces a dashed outline — a reference, never a second series. Line
// charts ignore it: the y domain does not include the baseline, so a line
// compared against a previous period binds that period as its own layer with
// Layer.Stroke set to StrokeDashed.
func (c *Chart) SetBaselineFrames(frames ...data.Frame) {
	c.baselineFrames = frames
	c.Repaint()
}

// baselineFor resolves the baseline frames through the same layer as s,
// for the compare overlay/trace. Nil when no baseline is bound.
func (c *Chart) baselineFor(s series) *series {
	if len(c.baselineFrames) == 0 {
		return nil
	}
	got := resolveLayer(c.baselineFrames, s.layer)
	if len(got) == 0 {
		return nil
	}
	return &got[0]
}

// flowMinSize floors the widget at stages × pillar width plus the
// gutters a band needs to stay distinguishable, so a shrinking parent
// layout stops rather than painting slivers. The host never sets a
// min by hand; Hints.Preferred stays whatever Measure returns and
// Hints.Max unbounded.
func (c *Chart) flowMinSize(stages int) {
	tk := theme.Active().Tokens
	pillar := tk.Space(flowNodeWidthDefault)
	gutter := tk.Space(6)
	w := stages*pillar + (stages-1)*gutter + tk.Space(8)
	if w < chartMinWidth {
		w = chartMinWidth
	}
	h := tk.Space(45)
	if h < chartMinHeight {
		h = chartMinHeight
	}
	if w > c.Hints.Min.W || h > c.Hints.Min.H {
		c.SetMinSize(w, h)
	}
}

// ── Layout ──────────────────────────────────────────────────────────────────

// Layout records the chart's rect. The chart has no child widgets of its
// own; its internal geometry is derived at draw time from the bounds and
// the data. The one exception is the owned empty state, which is laid out
// in its centred slot while it is shown.
func (c *Chart) Layout(r render.Rect) {
	if c.Bounds() != r {
		c.haveGeom = false
	}
	c.SetBounds(r)
	c.layoutEmptyState()
	c.layoutDataError()
}

// Measure reports the chart's natural size.
//
// A chart states its natural height and grows only when its host gives it a
// vertical stretch weight. Reporting the offered height as natural would let
// the first chart in a vertical stack claim all the room before stretch
// weights are considered, pushing later siblings out.
//
// The widget's own minimum still floors the result even under a tighter
// constraint: a chart squeezed below its floor cannot show an axis label, let
// alone data, so reporting the honest floor lets the parent scroll or clip
// rather than silently rendering something illegible.
func (c *Chart) Measure(cs render.Constraints) render.Size {
	w := cs.MaxW
	if w <= 0 {
		w = c.Hints.Preferred.W
		if w <= 0 {
			w = chartNaturalWidth
		}
	}
	// A chart states its natural height and grows only when its host gives
	// it a vertical stretch weight. Max is applied before Min so a widget
	// whose own floor exceeds the cap stays legible.
	h := c.Hints.Preferred.H
	if h <= 0 {
		h = chartNaturalHeight
	}
	if cs.MaxH > 0 && h > cs.MaxH {
		h = cs.MaxH
	}
	if c.Hints.Max.W > 0 && w > c.Hints.Max.W {
		w = c.Hints.Max.W
	}
	if c.Hints.Max.H > 0 && h > c.Hints.Max.H {
		h = c.Hints.Max.H
	}
	if w < c.Hints.Min.W {
		w = c.Hints.Min.W
	}
	if h < c.Hints.Min.H {
		h = c.Hints.Min.H
	}
	return render.Size{W: w, H: h}
}

// ── Draw ────────────────────────────────────────────────────────────────────

// Draw paints the chart: static content through the per-widget surface cache,
// cursor-tracking overlays straight onto the parent surface.
//
// The split is what keeps a dense chart responsive. Marks, axes and the legend
// only change when the data or the scales do, so they are rasterised once and
// stamped; the crosshair and its tooltip move every frame and would otherwise
// force a full re-rasterisation of every series on every mouse motion.
func (c *Chart) Draw(s canvas.Surface) {
	b := c.Bounds()
	if b.W <= 0 || b.H <= 0 {
		return
	}
	tok := theme.Active().Tokens
	st := chartPaletteFor(theme.Active().Tokens)
	g := c.geometry()

	c.DrawCachedSelf(s, func(layer canvas.Surface) {
		p := painter{s: layer}
		c.paintStatic(p, g, tok, st)
	})

	// Overlays draw at the widget's own origin, through the same local
	// geometry the cached layer used.
	ov := painter{s: s, dx: float64(b.X), dy: float64(b.Y)}
	c.paintOverlay(ov, g, tok, st)
	c.drawEmptyState(s)
	c.drawDataError(s)
}

// paintStatic paints everything that survives a mouse move.
func (c *Chart) paintStatic(p painter, g geom, tok theme.Tokens, st chartPalette) {
	b := c.Bounds()
	local := render.Rect{W: b.W, H: b.H}

	surface := c.Fill.Or(chartSurfaceFill(tok))
	p.roundedRect(local, theme.ShapeRadius(c.Shape(), local.W, local.H), surface)

	if c.Title != "" {
		p.textBold(c.Title, g.titleAt.X, g.titleAt.Y, tok.OnSurface)
	}

	// A configured empty state replaces the plot — axes, grid, series and
	// the "No data" text alike — with the owned widget, which Draw paints.
	// An unconfigured chart paints exactly what it always did.
	if c.emptyStateShown() {
		return
	}

	if c.waitingData() {
		c.paintDataWaiting(p, g, tok)
		return
	}
	if c.failedData() {
		c.paintDataError(p, g, tok)
		// The retry button is a live child painted after the cached layer,
		// not part of the static paint: Draw paints it via drawDataError.
		return
	}
	if !c.plotHasContent() {
		if msg := c.emptyMessage(); msg != "" {
			c.paintEmpty(p, g, tok)
		}
		return
	}

	if !rectValid(g.plot) {
		return
	}

	if c.arcOnly() {
		c.paintArc(p, g, st, tok)
		return
	}

	if c.ShowGrid {
		c.paintGrid(p, g, st, tok)
	}
	c.paintAxes(p, g, st, tok)

	// Marks are clipped to the plot so nothing escapes into the gutters.
	// Dot markers get their own clip widened by the marker radius plus 1px
	// on the left and right: a sample on the plot edge would otherwise
	// paint half a marker. Lines and bands keep the tight clip.
	clip := p.clip(g.plot)
	dotR := float64(spaceOr(tok, c.PointRadiusMult, 0.5))
	pad := int(dotR + 1)
	wide := g.plot
	if c.Horizontal {
		wide.Y -= pad
		wide.H += 2 * pad
	} else {
		wide.X -= pad
		wide.W += 2 * pad
	}
	dots := p.clip(wide)
	clip.swap, dots.swap = c.Horizontal, c.Horizontal
	c.paintSeries(clip, dots, g, st)
	if c.hasValueLabels() {
		c.paintValueLabels(p.clip(g.plot), g, tok)
	}

	if c.ShowLegend {
		c.paintLegend(p, g, st, tok)
	}
}

// paintEmpty explains an empty plot instead of leaving a blank panel,
// painting the text emptyMessage() decided, centred in the chart's bounds
// in small UI text. It paints nothing when the text does not fit: when
// the text is wider than the bounds less Space(2) on each side, or the
// small UI text line is taller than the bounds — a Sparkline in a narrow
// table cell therefore stays a bare panel.
func (c *Chart) paintEmpty(p painter, g geom, tok theme.Tokens) {
	msg := c.emptyMessage()
	if msg == "" {
		return
	}
	b := c.Bounds()
	w := render.MeasureUITextWidthSmall(msg)
	if w > b.W-2*tok.Space(2) {
		return
	}
	if render.UITextHeightSmall > b.H {
		return
	}
	p.text(msg, (b.W-w)/2, b.H/2, tok.OnSurfaceVariant)
}

// paintSeries paints each visible series' band, mark and markers. Lines and
// bands go through p, clipped to the plot; dot markers go through dotP,
// whose clip is widened by the marker radius so edge samples paint whole.
func (c *Chart) paintSeries(p painter, dotP painter, g geom, st chartPalette) {
	tk := theme.Active().Tokens
	lineW := float64(spaceOr(tk, c.LineWidthMult, 0.5))
	dotR := float64(spaceOr(tk, c.PointRadiusMult, 0.5))
	bandA := st.BandAlpha
	if bandA == 0 {
		bandA = defaultBandAlpha
	}
	areaA := st.AreaAlpha
	if areaA == 0 {
		areaA = defaultAreaAlpha
	}

	barGroups, barIndex := c.barGrouping()
	casing, ground := 0.0, color.RGBA{}
	if c.LineCasing && c.hasBars() {
		casing = float64(max(1, tk.Space(0.5)))
		ground = c.Fill.Or(chartSurfaceFill(tk))
	}

	passes := 1
	if c.LinesOnTop {
		passes = 2
	}
	for pass := 0; pass < passes; pass++ {
		for i := range c.resolved {
			s := c.resolved[i]
			if s.hidden || s.len() == 0 {
				continue
			}
			if c.LinesOnTop && (s.layer.Mark == MarkLine || s.layer.Mark == MarkDot) != (pass == 1) {
				continue
			}
			ys := g.yFor(s.yAxis)
			col := c.seriesColor(s, st, tk)

			if s.layer.Mark == MarkRule {
				c.paintRule(p, g, s, ys, st)
				continue
			}

			// A sankey lays itself out from the plot rect rather than
			// projecting samples through the scales, so it skips decimation
			// and projection with the rule above rather than inside the
			// generic path.
			if s.layer.Mark == MarkSankey {
				hot, node := -1, -1
				if c.sankeyHotSeries == i {
					hot, node = c.sankeyHot, c.sankeyHotNode
				}
				if c.flowSelLink >= 0 {
					hot = c.flowSelLink
				}
				if c.flowSelPillar >= 0 && node < 0 {
					node = c.flowSelPillar
				}
				c.paintSankeyAtNode(p, g, s, col, hot, node)
				continue
			}

			s = decimateSeries(s, c.pointBudget(g))
			pr := projectSeries(s, g.xs, ys)

			if s.hasBand() {
				p.paintBand(pr, col, bandA)
			}
			switch s.layer.Mark {
			case MarkArea:
				p.paintArea(pr, s, ys, col, areaA)
				p.paintLine(pr, lineW, s.layer.Stroke, col)
			case MarkBand:
				// A standalone band mark has already been filled above; when no
				// bounds resolved it degrades to a line so the layer is not
				// silently invisible.
				if !s.hasBand() {
					p.paintLine(pr, lineW, s.layer.Stroke, col)
				}
			case MarkBar:
				rects := barRects(s, g.xs, ys, barIndex[s.srcKey], barGroups, c.BarPad)
				p.paintBars(rects, col)
			case MarkFunnel:
				c.paintFunnel(p, g, s, col)
			case MarkDot:
				for _, d := range pr.dots {
					if casing > 0 {
						dotP.circle(d[0], d[1], dotR+1+casing, ground)
					}
					dotP.circle(d[0], d[1], dotR+1, col)
				}
			default:
				if casing > 0 {
					p.paintLine(pr, lineW+2*casing, StrokeSolid, ground)
				}
				p.paintLine(pr, lineW, s.layer.Stroke, col)
				dotP.paintDots(pr, dotR, col, c.MaxDots)
			}
		}
	}
}

// hasBars reports whether a visible series is drawn as bars.
func (c *Chart) hasBars() bool {
	for _, s := range c.resolved {
		if !s.hidden && s.len() > 0 && s.layer.Mark == MarkBar {
			return true
		}
	}
	return false
}

// paintRule draws a constant reference line across the plot with an inline
// value tag. Dotted red, always: a threshold is chrome, not data, and one
// visual language for every goal line beats per-chart styling.
func (c *Chart) paintRule(p painter, g geom, s series, ys scale, st chartPalette) {
	tk := theme.Active().Tokens
	col := st.ThresholdLine
	if col.A == 0 {
		col = tk.Error
	}
	w := float64(spaceOr(tk, c.LineWidthMult, 0.5))
	dot := w
	gap := 2.5 * w
	if !s.layer.Horizontal {
		y := ys.project(s.layer.Value)
		if math.IsNaN(y) {
			return
		}
		p.dashedLine(float64(g.plot.X), y, float64(g.plot.X+g.plot.W), y, w, dot, gap, col)
		lw := render.MeasureUITextWidthSmall(s.label)
		// A full line height of clear space separates the label from the line;
		// the halo around the label reaches Space(1.5)/2 past its glyphs, so
		// the baseline clears the line by that much too. Near the plot top the
		// label drops below the line instead of leaving the plot.
		capH := render.UICapHeightSmall()
		haloR := int(tk.Space(1.5) / 2)
		ly := int(y) - tk.Space(1) - haloR
		if ly-capH-haloR < g.plot.Y {
			ly = int(y) + tk.Space(1) + capH + haloR
		}
		// The label sits over the series it thresholds: the
		// panel-colour halo cuts it out.
		p.halo(s.label, g.plot.X+g.plot.W-lw, ly, haloFaceSmall, c.Fill.Or(chartSurfaceFill(tk)))
		p.text(s.label, g.plot.X+g.plot.W-lw, ly, col)
		return
	}
	x := g.xs.project(s.layer.Value)
	if math.IsNaN(x) {
		return
	}
	p.dashedLine(x, float64(g.plot.Y), x, float64(g.plot.Y+g.plot.H), w, dot, gap, col)
}

// pointBudget is the sample count above which a series is decimated.
func (c *Chart) pointBudget(g geom) int {
	ppp := c.PointsPerPixel
	if ppp <= 0 {
		ppp = 4
	}
	n := int(float64(g.plot.W) * ppp)
	if n < 64 {
		n = 64
	}
	return n
}

// barGrouping counts the bar series sharing the plot and assigns each a slot,
// so grouped bars sit side by side rather than on top of one another.
func (c *Chart) barGrouping() (int, map[string]int) {
	idx := map[string]int{}
	n := 0
	for _, s := range c.resolved {
		if s.hidden || s.layer.Mark != MarkBar || s.layer.Stack != StackNone {
			continue
		}
		idx[s.srcKey] = n
		n++
	}
	if n == 0 {
		n = 1
	}
	return n, idx
}

// seriesColor is the colour a series paints in: its palette slot, or the
// threshold colour for a rule, which is chrome rather than data.
//
// A chart with a single series takes the theme's Primary instead of the first
// categorical slot. A categorical palette exists to keep several series apart;
// with nothing to tell apart it only makes the chart look like it belongs to a
// different theme than the page around it.
func (c *Chart) seriesColor(s series, st chartPalette, tok theme.Tokens) color.RGBA {
	if s.layer.Mark == MarkRule {
		if st.ThresholdLine.A != 0 {
			return st.ThresholdLine
		}
		return tok.Error
	}
	// A shared scale answers both questions at once: which slot this series
	// takes, and whether the GROUP is showing a single thing. Asking the
	// individual chart instead is what put one plugin in the accent colour on
	// the panel where it was alone and in a categorical slot on the panel
	// where it had company.
	if c.Colors != nil {
		if c.Colors.Len() == 1 {
			return tok.Primary
		}
		return theme.SeriesColor(c.Colors.Slot(s.label))
	}
	if c.singleSeries() {
		return tok.Primary
	}
	return theme.SeriesColor(s.colorIdx)
}

// singleSeries reports whether exactly one palette-coloured series is drawn.
// Rules take the threshold colour rather than a palette slot, so they neither
// count towards the total nor lose the chart its Primary.
func (c *Chart) singleSeries() bool {
	n := 0
	for i := range c.resolved {
		if c.resolved[i].colorIdx >= 0 {
			n++
			if n > 1 {
				return false
			}
		}
	}
	return n == 1
}

// spaceOr resolves a spacing multiple, falling back when unset.
func spaceOr(tk theme.Tokens, mult, fallback float64) int {
	if mult <= 0 {
		mult = fallback
	}
	v := tk.Space(mult)
	if v < 1 {
		v = 1
	}
	return v
}

const (
	// defaultBandAlpha and defaultAreaAlpha apply when the theme leaves them
	// unset. A band is the same series with less certainty, so it is the
	// series colour at low opacity rather than a hue of its own.
	defaultBandAlpha = 0x38
	defaultAreaAlpha = 0x50
)

// Preview populates the chart with a deterministic sample so a host-placed
// chart shows its shape before it is bound to anything.
//
// When the layers already name their channels — a chart configured against a
// server that isn't reachable from the host — the sample takes THOSE
// column names, so the preview shows the composition that was authored, error
// band included. A generic sample would bind to nothing and render an empty
// pair of axes, which reads as "this configuration is broken" rather than as
// "there is no server here".
func (c *Chart) Preview() {
	if c.source != nil {
		return
	}
	// A variant with unbound layers previews its own shape: the generic time
	// sample would leave a sankey empty and dress telemetry as a funnel.
	if fr := previewFixtureFor(c.VariantName); fr != nil && !layersNameChannels(c.Layers) {
		c.frames = fr
	} else {
		c.frames = previewFramesFor(c.Layers)
	}
	c.rebuild()
}
