package charts

import (
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// newTestScatter lays a chart out away from the window's origin, where
// coordinates in the wrong frame show.
func newTestScatter(frames ...data.Frame) *Scatter3D {
	s := NewScatter3D("s3")
	s.Layout(render.Rect{X: 130, Y: 70, W: 460, H: 420})
	s.SetFrames(frames...)
	return s
}

// sixPoints has one point per axis direction, a missing one, and groups.
func sixPoints() data.Frame {
	nan := math.NaN()
	return data.NewFrame("p",
		data.NumberField("x", []float64{-5, 5, 0, 0, 0, 0, nan}),
		data.NumberField("y", []float64{0, 0, -5, 5, 0, 0, 1}),
		data.NumberField("z", []float64{0, 0, 0, 0, -5, 5, 1}),
		data.StringField("kind", []string{"a", "a", "b", "b", "c", "c", "d"}),
		data.StringField("name", []string{"p0", "p1", "p2", "p3", "p4", "p5", "p6"}),
		data.NumberField("w", []float64{1, 2, 3, 4, 5, 6, 7}),
	)
}

func drawScatter(s *Scatter3D) *canvas.CPUSurface {
	surf := canvas.NewCPUSurface(700, 560)
	s.Draw(surf)
	return surf
}

// screenOf is where row i is drawn, in the window.
func screenOf(t *testing.T, s *Scatter3D, i int) render.Point {
	t.Helper()
	s.ensure()
	pr := s.project(s.geometry())
	if isNaN32(pr.depth[i]) {
		t.Fatalf("row %d is not visible", i)
	}
	return render.Point{X: int(math.Round(float64(pr.x[i]))) + s.Bounds().X, Y: int(math.Round(float64(pr.y[i]))) + s.Bounds().Y}
}

func press(s *Scatter3D, at render.Point, m core.Modifiers) {
	s.OnMouseDown(&core.MouseEvent{Pos: at, Button: core.MouseButtonLeft, Modifiers: m})
}

func release(s *Scatter3D, at render.Point, m core.Modifiers) {
	s.OnMouseUp(&core.MouseEvent{Pos: at, Button: core.MouseButtonLeft, Modifiers: m})
}

func clickAt(s *Scatter3D, at render.Point, m core.Modifiers) {
	press(s, at, m)
	release(s, at, m)
	s.OnClick(&core.MouseEvent{Pos: at, Button: core.MouseButtonLeft, Modifiers: m})
}

func dragFrom(s *Scatter3D, from, to render.Point, m core.Modifiers) {
	press(s, from, m)
	s.OnMouseMove(&core.MouseMoveEvent{Pos: to})
	release(s, to, m)
}

func TestScatter3DReadsTheChannels(t *testing.T) {
	s := newTestScatter(sixPoints())
	s.LabelBy, s.ColorBy = "name", "kind"
	if s.Len() != 7 {
		t.Fatalf("Len = %d, want 7", s.Len())
	}
	p, ok := s.Point(3)
	if !ok || p != (ScatterPoint{Index: 3, X: 0, Y: 5, Z: 0, Group: "b", Label: "p3"}) {
		t.Errorf("Point(3) = %+v, %v", p, ok)
	}
	if _, ok := s.Point(6); ok {
		t.Error("a row without a coordinate is a point")
	}
	// The group of a row that is not drawn has no legend entry.
	if n := len(s.pts.groups); n != 3 {
		t.Errorf("%d groups, want 3", n)
	}
	// A named channel leaves the unnamed ones to the other columns.
	s.Z = "x"
	if p, _ := s.Point(1); p.Z != 5 || p.X != 0 {
		t.Errorf("with Z from x: %+v, want x from y and z from x", p)
	}
	s.Z = "missing"
	if _, ok := s.Point(0); ok {
		t.Error("a channel naming no column still places points")
	}
}

func TestScatter3DFramesAreGroups(t *testing.T) {
	a, b := sixPoints(), sixPoints()
	a.Name, b.Name = "first", "second"
	s := newTestScatter(a, b)
	if p, ok := s.Point(7); !ok || p.Group != "second" || p.X != -5 {
		t.Errorf("row 7 = %+v, %v; want the second frame's first row", p, ok)
	}
}

// TestScatter3DEqualScale: distances compare across axes only at one scale.
func TestScatter3DEqualScale(t *testing.T) {
	s := newTestScatter(data.NewFrame("p",
		data.NumberField("x", []float64{0, 100}), data.NumberField("y", []float64{0, 1}), data.NumberField("z", []float64{0, 10})))
	if s.pts.half != [3]float64{1, 1, 1} {
		t.Errorf("filled box = %v", s.pts.half)
	}
	s.EqualScale = true
	s.ensure()
	if s.pts.scale[0] != s.pts.scale[1] || s.pts.scale[1] != s.pts.scale[2] {
		t.Errorf("scales %v differ", s.pts.scale)
	}
	if h := s.pts.half; h[0] != 1 || h[1] >= h[2] || h[2] >= h[0] {
		t.Errorf("box %v does not follow the ranges", h)
	}
}

func TestScatter3DClickSelectsAndClears(t *testing.T) {
	s := newTestScatter(sixPoints())
	var got [][]int
	var clicked []int
	s.SubscribeSelectionChanged(func(rows []int) { got = append(got, rows) })
	s.SubscribePointClicked(func(p ScatterPoint) { clicked = append(clicked, p.Index) })
	clickAt(s, screenOf(t, s, 1), 0)
	clickAt(s, screenOf(t, s, 4), core.ModShift)
	clickAt(s, screenOf(t, s, 1), core.ModShift) // toggles it off again
	clickAt(s, screenOf(t, s, 5), 0)
	clickAt(s, render.Point{X: 160, Y: 470}, 0) // nothing there
	want := [][]int{{1}, {1, 4}, {4}, {5}, {}}
	if !slices.EqualFunc(got, want, slices.Equal[[]int]) {
		t.Errorf("selections %v, want %v", got, want)
	}
	if !slices.Equal(clicked, []int{1, 4, 1, 5}) {
		t.Errorf("clicked %v", clicked)
	}
}

func TestScatter3DBoxSelection(t *testing.T) {
	s := newTestScatter(sixPoints())
	p := screenOf(t, s, 1)
	from, to := render.Point{X: p.X - 9, Y: p.Y - 9}, render.Point{X: p.X + 9, Y: p.Y + 9}
	cam := s.cam
	dragFrom(s, from, to, core.ModAlt)
	if !slices.Equal(s.Selected(), []int{1}) {
		t.Fatalf("Alt-drag selected %v, want [1]", s.Selected())
	}
	if s.cam != cam {
		t.Error("a box selection moved the view")
	}
	whole := [2]render.Point{{X: 151, Y: 120}, {X: 570, Y: 470}}
	dragFrom(s, whole[0], whole[1], core.ModAlt)
	if len(s.Selected()) != 6 {
		t.Fatalf("a box round everything selected %v", s.Selected())
	}
	dragFrom(s, from, to, core.ModAlt|core.PrimaryModifier())
	if !slices.Equal(s.Selected(), []int{0, 2, 3, 4, 5}) {
		t.Errorf("after taking 1 out: %v", s.Selected())
	}
	dragFrom(s, from, to, core.ModAlt|core.ModShift)
	if len(s.Selected()) != 6 {
		t.Errorf("after adding 1 again: %v", s.Selected())
	}
	// A canceled press, which is how a pinch starts, selects nothing.
	s.Drag = ScatterSelect
	press(s, from, 0)
	s.OnMouseMove(&core.MouseMoveEvent{Pos: to})
	s.OnMouseUp(&core.MouseEvent{Pos: to, Button: core.MouseButtonLeft, Canceled: true})
	if len(s.Selected()) != 6 || s.press.on {
		t.Errorf("a canceled box left %v, press %v", s.Selected(), s.press.on)
	}
	dragFrom(s, from, to, 0)
	if !slices.Equal(s.Selected(), []int{1}) {
		t.Errorf("Drag = select: %v, want [1]", s.Selected())
	}
}

func TestScatter3DDragTurnsAndPans(t *testing.T) {
	s := newTestScatter(sixPoints())
	a := render.Point{X: 300, Y: 300}
	was := s.cam
	dragFrom(s, a, render.Point{X: 350, Y: 300}, 0)
	if s.cam.yaw >= was.yaw || s.cam.pitch != was.pitch || s.cam.target != was.target {
		t.Errorf("drag right: %+v from %+v", s.cam, was)
	}
	dragFrom(s, a, render.Point{X: 300, Y: 3000}, 0)
	if s.cam.pitch != math.Pi/2 {
		t.Errorf("pitch %v, want straight down", s.cam.pitch)
	}
	s.cam = was
	before := screenOf(t, s, 0)
	dragFrom(s, a, render.Point{X: 330, Y: 280}, core.ModShift)
	after := screenOf(t, s, 0)
	if s.cam.yaw != was.yaw || absInt(after.X-before.X-30) > 6 || absInt(after.Y-before.Y+20) > 6 {
		t.Errorf("Shift-drag by (30,-20) moved a point from %v to %v", before, after)
	}
	if len(s.Selected()) != 0 {
		t.Error("a drag selected something")
	}
}

// TestScatter3DZoomKeepsThePoint: what is under the pointer stays there.
func TestScatter3DZoomKeepsThePoint(t *testing.T) {
	s := newTestScatter(data.NewFrame("p",
		data.NumberField("x", []float64{0, 1, 0.5}), data.NumberField("y", []float64{0, 1, 0.5}), data.NumberField("z", []float64{0, 1, 0.5})))
	s.move(s.cam.pan(60, -35, s.geometry().view.focal))
	at := screenOf(t, s, 2) // lies at the target's depth or near it
	dist := s.cam.dist
	ev := &core.WheelEvent{Pos: at, DY: 3}
	s.OnWheel(ev)
	if now := screenOf(t, s, 2); absInt(now.X-at.X) > 4 || absInt(now.Y-at.Y) > 4 {
		t.Errorf("the point under the wheel went from %v to %v", at, now)
	}
	if s.cam.dist >= dist || !ev.Handled {
		t.Errorf("dist %v from %v, handled %v", s.cam.dist, dist, ev.Handled)
	}
	s.OnWheel(&core.WheelEvent{Pos: at, DY: 10000})
	if s.cam.dist <= 0 || math.IsInf(s.cam.dist, 0) {
		t.Errorf("dist %v has no floor", s.cam.dist)
	}
}

func TestScatter3DPinch(t *testing.T) {
	s := newTestScatter(sixPoints())
	dist := s.cam.dist
	before := screenOf(t, s, 0)
	ev := &core.PinchEvent{Center: render.Point{X: 360, Y: 300}, Scale: 1, Pan: render.Point{X: 20}}
	s.OnPinch(ev)
	if now := screenOf(t, s, 0); absInt(now.X-before.X-20) > 4 || s.cam.dist != dist || !ev.Handled {
		t.Errorf("two fingers moved 20: point from %v to %v", before, now)
	}
	s.OnPinch(&core.PinchEvent{Center: render.Point{X: 360, Y: 300}, Scale: 1.5})
	if math.Abs(s.cam.dist-dist/1.5) > 1e-9 {
		t.Errorf("dist %v, want %v", s.cam.dist, dist/1.5)
	}
}

func TestScatter3DKeys(t *testing.T) {
	s := newTestScatter(sixPoints())
	home := s.cam
	key := func(k core.Key, m core.Modifiers) bool {
		ev := &core.KeyEvent{Key: k, Modifiers: m}
		s.OnKeyDown(ev)
		return ev.Handled
	}
	key(core.KeyArrowRight, 0)
	key(core.KeyArrowUp, 0)
	if s.cam.yaw <= home.yaw || s.cam.pitch <= home.pitch {
		t.Errorf("arrows: %+v", s.cam)
	}
	key(core.KeyArrowLeft, core.ModShift)
	if s.cam.target == home.target {
		t.Error("Shift with an arrow did not pan")
	}
	d := s.cam.dist
	key(core.KeyEqual, 0)
	if s.cam.dist >= d {
		t.Error("plus did not come closer")
	}
	key(core.KeyMinus, 0)
	if math.Abs(s.cam.dist-d) > 1e-9 {
		t.Error("minus did not undo plus")
	}
	if key(core.KeyEscape, 0) {
		t.Error("Escape with nothing selected was taken from the page")
	}
	s.Select([]int{1})
	if !key(core.KeyEscape, 0) || len(s.Selected()) != 0 {
		t.Error("Escape did not clear the selection")
	}
	key(core.KeyHome, 0)
	runFlight(s)
	if s.cam != home {
		t.Errorf("Home: %+v, want %+v", s.cam, home)
	}
}

func runFlight(s *Scatter3D) {
	for i := 0; i < 1000 && s.flight.left > 0; i++ {
		s.Update()
	}
}

// TestScatter3DFocusOn flies to a place and rests there: a finished flight
// draws nothing more.
func TestScatter3DFocusOn(t *testing.T) {
	s := newTestScatter(sixPoints())
	s.EqualScale = true
	s.FocusOn(5, 0, 0, 1)
	runFlight(s)
	g := s.geometry()
	pr := s.project(g)
	if math.Abs(float64(pr.x[1])-g.view.cx) > 1 || math.Abs(float64(pr.y[1])-g.view.cy) > 1 {
		t.Errorf("the point is at (%v, %v), want the middle", pr.x[1], pr.y[1])
	}
	// A reach of 1 all round takes a quarter of the plot.
	s.SetMarkers(SphereMarker{X: 5, Radius: 1})
	if m := s.placedMarkers(g)[0]; math.Abs(4*m.a/float64(min(g.plot.W, g.plot.H))-0.5) > 0.02 {
		t.Errorf("marker radius %v in a plot of %v", m.a, g.plot)
	}
	gen := s.gen
	s.Update()
	s.Update()
	if s.gen != gen {
		t.Error("the chart repaints at rest")
	}
}

func TestScatter3DLegendHidesGroups(t *testing.T) {
	s := newTestScatter(sixPoints())
	s.ColorBy = "kind"
	at := func(i int) render.Point {
		r := s.legendEntries(s.geometry())[i].rect
		return render.Point{X: r.X + 5 + 130, Y: r.Y + 5 + 70}
	}
	drawScatter(s)
	p := screenOf(t, s, 0)
	s.Select([]int{0})
	clickAt(s, at(0), 0)
	if !s.GroupHidden("a") || len(s.project(s.geometry()).order) != 4 {
		t.Fatal("a click on the key did not hide its group")
	}
	if !slices.Equal(s.Selected(), []int{0}) {
		t.Error("hiding a group changed the selection")
	}
	s.OnMouseMove(&core.MouseMoveEvent{Pos: p})
	if s.hover == 0 {
		t.Error("a hidden point can be hovered")
	}
	// The toggle outlives new data.
	s.SetFrames(sixPoints())
	if !s.GroupHidden("a") {
		t.Error("new data showed the hidden group again")
	}
	s.OnDoubleClick(&core.MouseEvent{Pos: at(1), Button: core.MouseButtonLeft})
	if s.GroupHidden("b") || !s.GroupHidden("a") || !s.GroupHidden("c") {
		t.Error("a double-click did not show the group alone")
	}
	s.OnDoubleClick(&core.MouseEvent{Pos: at(1), Button: core.MouseButtonLeft})
	if len(s.hidden) != 0 {
		t.Error("a second double-click did not show all")
	}
}

// TestScatter3DLegendCountsWhatDoesNotFit: many groups never push the plot out.
func TestScatter3DLegendCountsWhatDoesNotFit(t *testing.T) {
	var x []float64
	var names []string
	for i := 0; i < 80; i++ {
		x = append(x, float64(i))
		names = append(names, fmt.Sprintf("A group called %d", i))
	}
	s := newTestScatter(data.NewFrame("p", data.NumberField("x", x), data.NumberField("y", x), data.NumberField("z", x), data.StringField("g", names)))
	s.ColorBy = "g"
	s.ensure()
	g := s.geometry()
	es := s.legendEntries(g)
	last := es[len(es)-1]
	if want := fmt.Sprintf("+%d more", 80-len(es)+1); last.group != -1 || last.label != want {
		t.Errorf("last entry %+v, want %q", last, want)
	}
	if g.plot.H < 420/2 {
		t.Errorf("the key left the plot %d high", g.plot.H)
	}
}

// TestScatter3DHoverReadout: the card is up while the pointer is on a point
// and leaves with it, and neither draws the points again.
func TestScatter3DHoverReadout(t *testing.T) {
	s := newTestScatter(sixPoints())
	s.LabelBy, s.ColorBy, s.DetailBy = "name", "kind", "kind"
	drawScatter(s)
	gen := s.gen
	s.OnMouseMove(&core.MouseMoveEvent{Pos: screenOf(t, s, 5)})
	texts := func() []string {
		var out []string
		for _, r := range s.PaintedText() {
			out = append(out, r.Text)
		}
		return out
	}
	if ts := texts(); !slices.Contains(ts, "p5") || !slices.Contains(ts, "z") {
		t.Errorf("read-out missing: %v", ts)
	}
	for _, r := range s.PaintedText() {
		if !s.Bounds().ContainsRect(r.Box) {
			t.Errorf("%q leaves the chart: %v", r.Text, r.Box)
		}
	}
	s.OnHover(&core.HoverEvent{Entered: false})
	if slices.Contains(texts(), "p5") {
		t.Error("the read-out stayed when the pointer left")
	}
	if s.gen != gen {
		t.Error("hovering dropped the kept picture")
	}
}

// TestScatter3DDrawsFarToNear: a near point covers a far one behind it.
func TestScatter3DDrawsFarToNear(t *testing.T) {
	s := newTestScatter(sixPoints())
	s.ShowAxes = false
	s.cam = camera3{yaw: 0, dist: s.cam.dist} // looking along -x: row 1 in front of row 0
	pr := s.project(s.geometry())
	at := func(row int32) int { return slices.Index(pr.order, row) }
	if at(0) != 0 || at(1) != 5 {
		t.Errorf("order %v, want row 0 first and row 1 last", pr.order)
	}
	if got := s.pick(s.geometry(), render.Point{X: int(pr.x[1]), Y: int(pr.y[1])}, snapPx); got != 1 {
		t.Errorf("picked %d, want the nearer row 1", got)
	}
}

// TestScatter3DSelectionFollowsTheRows covers the type's selection invariant.
func TestScatter3DSelectionFollowsTheRows(t *testing.T) {
	s := newTestScatter(sixPoints())
	s.Select([]int{5, 1, 1, 6, 99, -1})
	if !slices.Equal(s.Selected(), []int{1, 5}) {
		t.Errorf("Select kept %v, want the drawn rows 1 and 5", s.Selected())
	}
	n := 0
	s.SubscribeSelectionChanged(func(rows []int) { n += 1 + len(rows) })
	s.Select([]int{5, 1})
	if n != 0 {
		t.Error("selecting the same rows is a change")
	}
	s.SetFrames(sixPoints())
	if n != 1 || len(s.Selected()) != 0 {
		t.Errorf("new data: %d signals, selection %v", n, s.Selected())
	}
}

func TestScatter3DRowsWithin(t *testing.T) {
	s := newTestScatter(sixPoints())
	if got := s.RowsWithin(5, 0, 0, 7.1); !slices.Equal(got, []int{1, 2, 3, 4, 5}) {
		t.Errorf("RowsWithin = %v", got)
	}
}

// TestScatter3DMarkerOutline: under unequal scales a sphere of data units is
// an ellipsoid, and its outline is where its points end.
func TestScatter3DMarkerOutline(t *testing.T) {
	s := newTestScatter(data.NewFrame("p",
		data.NumberField("x", []float64{0, 10}), data.NumberField("y", []float64{0, 40}), data.NumberField("z", []float64{0, 20})))
	s.SetMarkers(SphereMarker{X: 5, Y: 20, Z: 10, Radius: 2})
	g := s.geometry()
	m := s.placedMarkers(g)[0]
	sin, cos := math.Sincos(m.angle)
	most := 0.0
	r := rand.New(rand.NewPCG(1, 2))
	for i := 0; i < 20000; i++ {
		v := [3]float64{r.NormFloat64(), r.NormFloat64(), r.NormFloat64()}
		n := norm3(v) / 2
		x, y, _ := g.view.project(s.pts.toScene(5+v[0]/n, 20+v[1]/n, 10+v[2]/n))
		dx, dy := x-m.x, y-m.y
		u, w := (dx*cos+dy*sin)/m.a, (-dx*sin+dy*cos)/m.b
		most = math.Max(most, math.Hypot(u, w))
	}
	// Perspective bulges the near side a little.
	if most < 0.98 || most > 1.12 {
		t.Errorf("the farthest point of the sphere lies at %v of its outline", most)
	}
}

// TestScatter3DViewInsideTheCloud: with the camera among the points nothing
// behind it is drawn and no line or colour goes wild.
func TestScatter3DViewInsideTheCloud(t *testing.T) {
	s := newTestScatter(PreviewCloudFrame())
	s.SetMarkers(SphereMarker{X: 40, Y: 40, Z: 5, Radius: 30})
	for _, pitch := range []float64{-math.Pi / 2, 0, 1, math.Pi / 2} {
		s.move(camera3{yaw: 1, pitch: pitch, dist: 0.05})
		drawScatter(s)
		for _, i := range s.proj.order {
			if s.proj.depth[i] <= 0 {
				t.Fatalf("row %d is drawn from behind the camera", i)
			}
		}
	}
}

// TestScatter3DEmpty: no data, no channel, no room.
func TestScatter3DEmpty(t *testing.T) {
	s := NewScatter3D("e")
	s.Layout(render.Rect{W: 300, H: 200})
	drawScatter(s)
	if ts := s.PaintedText(); len(ts) != 1 || ts[0].Text != "Not connected to data" {
		t.Errorf("unbound: %v", ts)
	}
	s.SetFrames()
	if ts := s.PaintedText(); len(ts) != 1 || ts[0].Text != "No data" {
		t.Errorf("no rows: %v", ts)
	}
	clickAt(s, render.Point{X: 100, Y: 100}, 0)
	s.OnWheel(&core.WheelEvent{Pos: render.Point{X: 100, Y: 100}, DY: 1})
	s.SetFrames(data.NewFrame("one", data.NumberField("x", []float64{3}), data.NumberField("y", []float64{3}), data.NumberField("z", []float64{3})))
	s.Layout(render.Rect{W: 30, H: 20})
	drawScatter(s)
	s.Layout(render.Rect{W: 300, H: 200})
	drawScatter(s)
	if got := len(s.project(s.geometry()).order); got != 1 {
		t.Errorf("%d points, want the one", got)
	}
}

// TestScatter3DGroupColors: a shared scale carries colours between charts.
func TestScatter3DGroupColors(t *testing.T) {
	scale := NewColorScale()
	scale.Assign([]string{"z", "c"})
	s := newTestScatter(sixPoints())
	s.ColorBy, s.Colors = "kind", scale
	s.ensure()
	if got, want := s.GroupColor("c"), theme.SeriesColor(0); got != want {
		t.Errorf("GroupColor(c) = %v, want the slot it already had, %v", got, want)
	}
}

func TestFoldText(t *testing.T) {
	got := foldText("one two\n\nthree   four five six seven", 60, 2)
	if len(got) != 2 {
		t.Fatalf("folded to %q", got)
	}
	for _, l := range got {
		if w := render.MeasureUITextWidthSmall(l); w > 60 {
			t.Errorf("%q is %d wide", l, w)
		}
	}
	if r := []rune(got[1]); r[len(r)-1] != '…' {
		t.Errorf("cut text %q does not say so", got[1])
	}
	if got := foldText("short", 60, 2); !slices.Equal(got, []string{"short"}) {
		t.Errorf("foldText(short) = %q", got)
	}
}

func BenchmarkScatter3DDrag(b *testing.B) {
	for _, n := range []int{10_000, 50_000} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			s := NewScatter3D("b")
			s.Layout(render.Rect{W: 900, H: 700})
			s.SetFrames(randomCloud(n))
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				c := s.cam
				c.yaw += 0.01
				s.move(c)
				s.project(s.geometry())
			}
		})
	}
}

func randomCloud(n int) data.Frame {
	r := rand.New(rand.NewPCG(3, 4))
	x, y, z := make([]float64, n), make([]float64, n), make([]float64, n)
	for i := range x {
		x[i], y[i], z[i] = r.NormFloat64(), r.NormFloat64(), r.NormFloat64()
	}
	return data.NewFrame("r", data.NumberField("x", x), data.NumberField("y", y), data.NumberField("z", z))
}

// TestScatter3DOpensOnTheWholeBox: every corner of the box is in the plot from the start,
// whatever its shape, and the box fills most of it.
func TestScatter3DOpensOnTheWholeBox(t *testing.T) {
	for _, long := range []float64{1, 10, 0.1} {
		var x, y, z []float64
		for i := range 8 {
			x = append(x, long*float64(i&1))
			y = append(y, float64(i>>1&1))
			z = append(z, float64(i>>2&1))
		}
		s := newTestScatter(data.NewFrame("corners", data.NumberField("x", x), data.NumberField("y", y), data.NumberField("z", z)))
		s.EqualScale = true
		s.ensure()
		plot := s.geometry().plot
		far := 0.0
		for i := range 8 {
			p := screenOf(t, s, i)
			dx, dy := p.X-s.Bounds().X, p.Y-s.Bounds().Y
			if dx < plot.X || dx > plot.X+plot.W || dy < plot.Y || dy > plot.Y+plot.H {
				t.Errorf("%v long: corner %d is at %v, outside %v", long, i, p, plot)
			}
			off := math.Max(math.Abs(float64(dx-plot.X)-float64(plot.W)/2), math.Abs(float64(dy-plot.Y)-float64(plot.H)/2))
			far = math.Max(far, off/(float64(min(plot.W, plot.H))/2))
		}
		if far < 0.7 {
			t.Errorf("%v long: the box takes %.0f%% of the plot", long, 100*far)
		}
	}
}
