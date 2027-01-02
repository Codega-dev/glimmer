package charts

import (
	"image/color"
	"math"
	"slices"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// ScatterDrag is what dragging across a Scatter3D does.
type ScatterDrag string

const (
	// ScatterRotate turns the cloud: across about the vertical axis, down
	// over the top. The default.
	ScatterRotate ScatterDrag = "rotate"
	// ScatterPan slides the cloud under the pointer.
	ScatterPan ScatterDrag = "pan"
	// ScatterSelect draws a box and selects the points inside it.
	ScatterSelect ScatterDrag = "select"
)

// Scatter3D plots points in three dimensions and lets a reader turn them.
//
// It is a widget of its own rather than a Chart variant because it shares
// none of a Chart's machinery: no layers, scales, decimation or crosshair,
// but a camera, a depth order and a selection of points. It binds the same
// data.Frame sources, takes its colours from the same palette (and the same
// ColorScale, so a dashboard's groups agree) and keys them in the same legend.
//
// A frame's numeric columns X, Y and Z place the points; unnamed channels
// take the frame's first three. ColorBy colours them: a text column makes
// groups, listed in a legend that hides and shows them, and a numeric one a
// ramp. With several frames and no ColorBy each frame is a group. SizeBy
// scales a point's area, LabelBy names it in the read-out and DetailBy adds a
// text under the name.
//
// Gestures: drag to rotate, Shift-drag or the middle button to pan, wheel to
// zoom about the pointer, Alt-drag to select a box (Drag changes what a plain
// drag does). A click selects the nearest point, a click on nothing clears;
// Shift- or Cmd/Ctrl-click toggles a point, and with Alt held Shift adds and
// Cmd/Ctrl removes. A double-click brings a point to the middle, or resets
// the view where there is none. By touch: one finger drags, two pinch and pan,
// and a tap selects and shows the read-out, which stays until the next tap
// because a finger cannot hover. From the keyboard: arrows rotate, Shift with
// arrows pans, plus and minus zoom, Home resets, Escape clears the selection.
//
// Variants shipped: Axes, Cloud.
//
// **invariant:** a point's index is its row, counted through the frames in
// order; a row with a missing coordinate keeps its index and is not drawn.
// **invariant:** the selection holds drawn rows only, ascending, and new data
// clears it: an index means nothing in another set of rows.
// **invariant:** a group keeps its colour and its legend toggle across
// refreshes, both keyed by its name.
// **invariant:** the points are drawn again only when the view, the data or a
// setting changes; hovering and dragging a box paint over the kept picture,
// and a chart nobody touches invalidates no frame.
type Scatter3D struct {
	*core.BaseWidget

	// Title labels the chart.
	Title string

	// X, Y, Z, ColorBy, SizeBy, LabelBy and DetailBy name the frame's columns
	// behind each channel; see the type's comment for what an empty one means.
	X, Y, Z                            string
	ColorBy, SizeBy, LabelBy, DetailBy string

	// Drag is what a plain drag does. A host's toolbar sets it; the
	// modifiers reach the other two whatever it says.
	Drag ScatterDrag

	// EqualScale keeps one unit as long on every axis, for coordinates that
	// share a unit (a projection, a place in space), where distance between
	// points means something. Off, every axis fills the box.
	EqualScale bool

	// Fill overlays the derived panel colour; zero follows the theme.
	Fill theme.ColorValue

	// ShowAxes draws the box's ruled back walls with tick labels and the
	// columns' names, and lists the coordinates in the read-out.
	ShowAxes    bool
	ShowLegend  bool
	ShowTooltip bool

	// Spacing multiples, resolved through theme Space at draw time.
	PointRadiusMult float64
	LegendGapMult   float64
	PlotInsetMult   float64
	TooltipPadMult  float64

	// Colors, when shared, makes a group's name carry its colour across
	// charts, as on Chart. Set in code: it relates widgets to one another.
	Colors *ColorScale

	source   data.FrameSource
	unsub    func()
	fetch    data.FetchState
	dataTick int
	loading  bool
	dataErr  *inputs.DataError
	frames   []data.Frame
	own      *ColorScale

	// pts is the resolved data; bound is the channel set it was resolved for.
	pts    points3
	bound  channels3
	hidden map[string]bool

	cam    camera3
	flight flight3
	proj   projection3
	// gen counts what the draw key cannot see: the data, the selection, the
	// markers and the legend toggles.
	gen   uint64
	cache core.SurfaceCache[scatterKey]

	markers  []SphereMarker
	selected []int
	hover    int
	hoverAt  render.Point
	legHot   int
	press    press3

	selectionChanged core.Publisher[[]int]
	pointClicked     core.Publisher[ScatterPoint]
}

// ScatterPoint is one drawn row of a Scatter3D.
type ScatterPoint struct {
	Index   int
	X, Y, Z float64
	// Group is the row's ColorBy text or its frame's name, "" where the
	// points have no groups.
	Group string
	Label string
}

// SphereMarker marks a place and a reach in the data's own coordinates: a
// translucent sphere, an ellipsoid where the axes differ in scale.
type SphereMarker struct {
	X, Y, Z float64
	Radius  float64
	Label   string
	// Color is the marker's colour; zero is the theme's text colour, which no
	// group ever has.
	Color theme.ColorValue
}

const (
	scatterMinWidth  = 200
	scatterMinHeight = 160
	// A cloud wants a square-ish room, so its natural height is above a
	// Chart's.
	scatterNaturalWidth  = 420
	scatterNaturalHeight = 360
)

// NewScatter3D constructs an unbound 3D scatter with axes, a legend and a
// read-out.
func NewScatter3D(id string) *Scatter3D {
	s := &Scatter3D{
		BaseWidget:      core.NewBaseWidget(id),
		Drag:            ScatterRotate,
		ShowAxes:        true,
		ShowLegend:      true,
		ShowTooltip:     true,
		PointRadiusMult: 0.625,
		LegendGapMult:   2,
		PlotInsetMult:   3,
		TooltipPadMult:  2,
		hidden:          map[string]bool{},
		hover:           -1,
		legHot:          -1,
		own:             NewColorScale(),
		cam:             homeCamera([3]float64{1, 1, 1}),
	}
	s.SetMinSize(scatterMinWidth, scatterMinHeight)
	s.Focusable = true
	s.installInteraction()
	s.AddUnmountCancel(func() { s.cache.Release() })
	return s
}

// ── Binding ─────────────────────────────────────────────────────────────────

// SetSource binds a frame source. Passing nil detaches.
func (s *Scatter3D) SetSource(src data.FrameSource) {
	if s.unsub != nil {
		s.unsub()
		s.unsub = nil
	}
	s.source = src
	if src == nil {
		s.loading = false
		s.setFrames(nil)
		return
	}
	s.unsub = src.Changes().Subscribe(func(data.Change[data.Frame]) { s.Refresh() })
	s.Refresh()
}

// SetRowSource binds a paged row source, projecting the named columns into a
// frame, as Chart.SetRowSource does. spec.Limit caps the rows read.
func (s *Scatter3D) SetRowSource(src data.PagedSource[data.Row], spec data.RowFrameSpec) {
	if src == nil {
		s.SetSource(nil)
		return
	}
	s.SetSource(data.RowFrames(src, spec))
}

// SetFrames binds literal frames.
func (s *Scatter3D) SetFrames(frames ...data.Frame) {
	s.SetSource(data.StaticFrames(frames...))
}

// Source returns the bound source, or nil.
func (s *Scatter3D) Source() data.FrameSource { return s.source }

// DataState reports the bound source's load state.
func (s *Scatter3D) DataState() (data.State, error) { return s.fetch.Get() }

// Refresh reads the source again. A failed read keeps the points shown.
func (s *Scatter3D) Refresh() {
	if s.source == nil {
		return
	}
	s.loading = true
	s.fetch.Begin()
	s.source.QueryFrames(data.SeriesQuery{}, func(frames []data.Frame, err error) {
		s.loading = false
		if err != nil {
			s.fetch.Fail(err)
			s.Repaint()
			return
		}
		s.fetch.Succeed()
		s.setFrames(frames)
	})
}

// setFrames takes new rows: the selection and the hover go, the view stays
// unless there was nothing to look at before.
func (s *Scatter3D) setFrames(frames []data.Frame) {
	first := s.pts.drawn == 0
	s.frames = frames
	s.resolve()
	if first {
		s.flight = flight3{}
		s.cam = homeCamera(s.pts.half)
	}
	had := len(s.selected) > 0
	s.selected, s.hover = nil, -1
	s.Repaint()
	if had {
		s.selectionChanged.Publish(nil)
	}
}

// channels returns the channel set in force.
func (s *Scatter3D) channels() channels3 {
	return channels3{s.X, s.Y, s.Z, s.ColorBy, s.SizeBy, s.LabelBy, s.DetailBy, s.EqualScale}
}

// resolve reads the frames through the channels.
func (s *Scatter3D) resolve() {
	old := s.pts.half
	s.bound = s.channels()
	s.pts = resolvePoints3(s.frames, s.bound)
	names := make([]string, len(s.pts.groups))
	for i, g := range s.pts.groups {
		names[i] = g.name
	}
	s.colorScale().Assign(names)
	if s.pts.half != old && s.cam.home {
		s.cam = homeCamera(s.pts.half)
	}
	s.gen++
}

// ensure resolves again when a channel was set since the last read.
func (s *Scatter3D) ensure() {
	if s.bound != s.channels() {
		s.resolve()
	}
}

// Update pumps the bound source and steps a running camera flight.
func (s *Scatter3D) Update() {
	if p, ok := s.source.(data.Poller); ok {
		p.Poll()
	}
	if s.waitingData() {
		s.dataTick++
	}
	if s.flight.left > 0 {
		s.cam = s.flight.step()
		s.RepaintSelf()
	}
	if s.OnUpdate != nil {
		s.OnUpdate()
	}
}

// ── Signals ─────────────────────────────────────────────────────────────────

// SubscribeSelectionChanged registers a handler for a changed selection: the
// selected rows, ascending. The slice is the handler's own.
func (s *Scatter3D) SubscribeSelectionChanged(fn func([]int)) func() {
	return s.selectionChanged.Subscribe(fn)
}

// SubscribePointClicked registers a handler for a clicked or tapped point.
func (s *Scatter3D) SubscribePointClicked(fn func(ScatterPoint)) func() {
	return s.pointClicked.Subscribe(fn)
}

// ── Points ──────────────────────────────────────────────────────────────────

// Len is the number of rows, those with a missing coordinate included.
func (s *Scatter3D) Len() int { s.ensure(); return len(s.pts.at) }

// Point returns row i, and false where there is none to draw.
func (s *Scatter3D) Point(i int) (ScatterPoint, bool) {
	s.ensure()
	if !s.pts.has(i) {
		return ScatterPoint{}, false
	}
	p := ScatterPoint{Index: i, Label: s.pts.labelOf(i)}
	p.X, p.Y, p.Z = s.pts.raw(i)
	if g := s.pts.group[i]; g >= 0 {
		p.Group = s.pts.groups[g].name
	}
	return p, true
}

// RowsWithin returns the rows no further than radius from a place, in the
// data's own coordinates, ascending.
func (s *Scatter3D) RowsWithin(x, y, z, radius float64) []int {
	s.ensure()
	var out []int
	for i := range s.pts.at {
		if !s.pts.has(i) {
			continue
		}
		px, py, pz := s.pts.raw(i)
		if (px-x)*(px-x)+(py-y)*(py-y)+(pz-z)*(pz-z) <= radius*radius {
			out = append(out, i)
		}
	}
	return out
}

// Selected returns the selected rows, ascending.
func (s *Scatter3D) Selected() []int { return slices.Clone(s.selected) }

// Select replaces the selection. Rows that are not drawn are left out.
func (s *Scatter3D) Select(rows []int) {
	s.ensure()
	next := make([]int, 0, len(rows))
	for _, i := range rows {
		if s.pts.has(i) {
			next = append(next, i)
		}
	}
	slices.Sort(next)
	next = slices.Compact(next)
	if slices.Equal(next, s.selected) {
		return
	}
	s.selected = next
	s.RepaintSelf()
	s.selectionChanged.Publish(slices.Clone(next))
}

// SetHovered pins the read-out to a row, or clears it with -1, for a host whose
// list beside the chart points at a row, and for pictures.
func (s *Scatter3D) SetHovered(i int) {
	s.ensure()
	if !s.pts.has(i) {
		i = -1
	}
	s.setHover(i)
}

// ClearSelection selects nothing.
func (s *Scatter3D) ClearSelection() { s.Select(nil) }

// GroupColor is the colour a group's points have, for a host that lists them
// beside the chart.
func (s *Scatter3D) GroupColor(name string) color.RGBA {
	if s.colorScale().Len() <= 1 {
		return theme.Active().Tokens.Primary
	}
	return theme.SeriesColor(s.colorScale().Slot(name))
}

func (s *Scatter3D) colorScale() *ColorScale {
	if s.Colors != nil {
		return s.Colors
	}
	return s.own
}

// SetMarkers replaces the marked places.
func (s *Scatter3D) SetMarkers(markers ...SphereMarker) {
	s.markers = slices.Clone(markers)
	s.RepaintSelf()
}

// ── View ────────────────────────────────────────────────────────────────────

// ResetView flies back to the view the chart opened with.
func (s *Scatter3D) ResetView() {
	s.fly(homeCamera(s.pts.half))
}

// FocusOn flies to a place, in the data's own coordinates, close enough that
// reach round it takes a quarter of the plot. A reach of 0 keeps the distance.
func (s *Scatter3D) FocusOn(x, y, z, reach float64) {
	s.ensure()
	to := s.cam
	to.home = false
	to.target = s.pts.toScene(x, y, z)
	if reach > 0 {
		to.dist = 4 * reach * slices.Max(s.pts.scale[:]) / tanHalfFOV
	}
	to.clamp(s.pts.radius())
	s.fly(to)
}

// fly starts the camera's way to a view, over the theme's long motion.
func (s *Scatter3D) fly(to camera3) {
	frames := theme.Active().Tokens.MotionDurationLong
	if frames <= 0 || !core.Shown(s) {
		s.flight = flight3{}
		s.cam = to
		s.RepaintSelf()
		return
	}
	s.flight = flight3{from: s.cam, to: to, frames: frames, left: frames}
	s.RepaintSelf()
}

// move sets the camera by hand, which ends a flight.
func (s *Scatter3D) move(c camera3) {
	s.flight = flight3{}
	c.home = false
	c.clamp(s.pts.radius())
	if c == s.cam {
		return
	}
	s.cam = c
	s.hover = -1
	s.RepaintSelf()
}

// ── Repaint ─────────────────────────────────────────────────────────────────

// Repaint and RepaintSelf drop the kept picture; repaintOver keeps it, for
// what is painted over the points.
func (s *Scatter3D) Repaint() {
	s.gen++
	s.BaseWidget.Repaint()
}

func (s *Scatter3D) RepaintSelf() {
	s.gen++
	s.BaseWidget.RepaintSelf()
}

func (s *Scatter3D) repaintOver() { s.BaseWidget.RepaintSelf() }

// ── Layout ──────────────────────────────────────────────────────────────────

// Layout records the chart's rect.
func (s *Scatter3D) Layout(r render.Rect) {
	s.SetBounds(r)
	s.layoutDataError()
}

// Measure reports the chart's natural size: the width offered and a height of
// its own, which only a stretch weight grows, as on Chart.
func (s *Scatter3D) Measure(cs render.Constraints) render.Size {
	w, h := s.Hints.Preferred.W, s.Hints.Preferred.H
	if cs.MaxW > 0 {
		w = cs.MaxW
	} else if w <= 0 {
		w = scatterNaturalWidth
	}
	if h <= 0 {
		h = scatterNaturalHeight
	}
	if cs.MaxH > 0 {
		h = min(h, cs.MaxH)
	}
	if s.Hints.Max.W > 0 {
		w = min(w, s.Hints.Max.W)
	}
	if s.Hints.Max.H > 0 {
		h = min(h, s.Hints.Max.H)
	}
	return render.Size{W: max(w, s.Hints.Min.W), H: max(h, s.Hints.Min.H)}
}

// Preview populates an unbound chart with a deterministic sample, under the
// authored column names where there are some.
func (s *Scatter3D) Preview() {
	if s.source != nil {
		return
	}
	s.setFrames([]data.Frame{previewCloud(s.channels())})
}

// PreviewCloudFrame is the sample a placed chart shows before it is bound:
// three groups of points, each with a weight and a label.
func PreviewCloudFrame() data.Frame { return previewCloud(channels3{}) }

func previewCloud(ch channels3) data.Frame {
	name := func(set, def string) string {
		if set != "" {
			return set
		}
		return def
	}
	const per = 60
	groups := []struct {
		name    string
		at      [3]float64
		spread  [3]float64
		started string
	}{
		{"North", [3]float64{22, 40, 6}, [3]float64{9, 12, 1.6}, "Sample N"},
		{"South", [3]float64{58, 22, 3}, [3]float64{12, 8, 1.2}, "Sample S"},
		{"West", [3]float64{44, 66, 9}, [3]float64{8, 9, 1.4}, "Sample W"},
	}
	// A fixed linear congruential sequence, as the flat scatter's sample.
	seed := uint32(20231)
	next := func() float64 {
		seed = seed*1664525 + 1013904223
		return float64(seed>>8)/float64(1<<24) - 0.5
	}
	bell := func() float64 { return next() + next() + next() }
	var x, y, z, weight []float64
	var group, label []string
	for _, g := range groups {
		for i := 0; i < per; i++ {
			x = append(x, math.Round(10*(g.at[0]+g.spread[0]*bell()))/10)
			y = append(y, math.Round(10*(g.at[1]+g.spread[1]*bell()))/10)
			z = append(z, math.Round(10*(g.at[2]+g.spread[2]*bell()))/10)
			weight = append(weight, 1+math.Round(20*(next()+0.5)))
			group = append(group, g.name)
			label = append(label, g.started+" "+trimFloat(float64(i+1), 0))
		}
	}
	fr := data.NewFrame("samples",
		data.NumberField(name(ch.x, "x"), x),
		data.NumberField(name(ch.y, "y"), y),
		data.NumberField(name(ch.z, "z"), z),
		data.StringField(name(ch.color, "region"), group),
		data.StringField(name(ch.label, "name"), label),
	)
	if ch.size != "" {
		fr.AddField(data.NumberField(ch.size, weight))
	} else {
		fr.AddField(data.NumberField("weight", weight))
	}
	return fr
}

// Compile-time assertion that the chart reports the text it paints.
var _ core.TextPainter = (*Scatter3D)(nil)
