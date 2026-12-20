package inputs

import (
	"image"
	"image/color"
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// drawBar paints one bar of the given kind and look on a 200 x 30 cell.
func drawBar(t *testing.T, kind GanttBarKind, look GanttLook, critical bool) *image.RGBA {
	t.Helper()
	useLightTheme(t)
	scale := NewGanttTimescale(ganttDayAt(2024, 6, 1), 20)
	b := NewGanttBar("b", scale)
	b.Kind, b.Look, b.Critical, b.Scheduled = kind, look, critical, true
	b.Start, b.End = ganttDayAt(2024, 6, 2), ganttDayAt(2024, 6, 8)
	if kind == GanttBarMilestone {
		b.End = b.Start
	}
	b.Layout(render.Rect{W: 200, H: 30})
	s := canvas.NewCPUSurface(200, 30)
	b.Draw(s)
	return s.Image()
}

func countInk(img *image.RGBA, c color.RGBA) int {
	n := 0
	for y := 0; y < img.Bounds().Dy(); y++ {
		for x := 0; x < img.Bounds().Dx(); x++ {
			if img.RGBAAt(x, y) == c {
				n++
			}
		}
	}
	return n
}

func samePixels(a, b *image.RGBA) bool {
	for i := range a.Pix {
		if a.Pix[i] != b.Pix[i] {
			return false
		}
	}
	return true
}

// The three looks of a bar differ in their drawing, in one ink as in many: the
// done bar is filled and carries a check, the active one is outlined, and a
// critical one is told from the same look in the plain colour.
func TestGanttLooksDifferInShape(t *testing.T) {
	for _, kind := range []GanttBarKind{GanttBarTask, GanttBarMilestone} {
		plain := drawBar(t, kind, GanttLookPlain, false)
		active := drawBar(t, kind, GanttLookActive, false)
		done := drawBar(t, kind, GanttLookDone, false)
		crit := drawBar(t, kind, GanttLookDone, true)
		for name, img := range map[string]*image.RGBA{"active": active, "done": done} {
			if samePixels(plain, img) {
				t.Errorf("kind %d: %s looks like the plain bar", kind, name)
			}
		}
		if samePixels(active, done) || samePixels(done, crit) {
			t.Errorf("kind %d: looks are not told apart", kind)
		}
		// Grey the three to luminance: the shapes still differ without any colour.
		gray := func(img *image.RGBA) []uint8 {
			out := make([]uint8, 0, 200*30)
			for i := 0; i < len(img.Pix); i += 4 {
				out = append(out, uint8((int(img.Pix[i])*299+int(img.Pix[i+1])*587+int(img.Pix[i+2])*114)/1000))
			}
			return out
		}
		eq := func(a, b []uint8) bool {
			for i := range a {
				if a[i] != b[i] {
					return false
				}
			}
			return true
		}
		if eq(gray(plain), gray(active)) || eq(gray(plain), gray(done)) || eq(gray(active), gray(done)) {
			t.Errorf("kind %d: two looks are the same picture in greys", kind)
		}
	}
	// A hollow diamond has no ink at its centre; a solid one has.
	tk := theme.Active().Tokens
	hollow := drawBar(t, GanttBarMilestone, GanttLookActive, false)
	solid := drawBar(t, GanttBarMilestone, GanttLookPlain, false)
	cx, cy := 20, 15
	if hollow.RGBAAt(cx, cy) == tk.Primary || solid.RGBAAt(cx, cy) != tk.Primary {
		t.Errorf("hollow centre %v, solid centre %v, want only the solid one in %v", hollow.RGBAAt(cx, cy), solid.RGBAAt(cx, cy), tk.Primary)
	}
}

func TestGanttLookReachesBarsThroughTheRecord(t *testing.T) {
	useLightTheme(t)
	d := func(n int) *time.Time { return ganttPtr(ganttDayAt(2024, 6, n)) }
	tasks := []*GanttTask{
		{ID: "a", Title: "A", Start: d(1), End: d(3), Look: GanttLookActive},
		{ID: "b", Title: "B", Start: d(2), End: d(5), Look: GanttLookDone},
		{ID: "c", Title: "C", Start: d(2), End: d(5)},
	}
	tt := ganttFigureAt(t, tasks, GanttFigureOptions{}, 600)
	for i, want := range []GanttLook{GanttLookActive, GanttLookDone, GanttLookPlain} {
		bar := GanttCellFor(tt, tt.visible[i]).(*GanttBar)
		if bar.Look != want {
			t.Errorf("row %d look = %d, want %d", i, bar.Look, want)
		}
	}
}

// A task with no dates keeps its row and a mark: the cell says it is not
// placed, the tooltip gives the reason, and no bar can be hit or dragged.
func TestGanttUnplacedRowKeepsAMarkAndTheReason(t *testing.T) {
	useLightTheme(t)
	d := func(n int) *time.Time { return ganttPtr(ganttDayAt(2024, 6, n)) }
	tasks := []*GanttTask{
		{ID: "a", Title: "A", Start: d(1), End: d(3)},
		{ID: "b", Title: "B", Unplaced: "it waits on a task with no dates", Start: d(1), End: d(9)},
	}
	tt := ganttFigureAt(t, tasks, GanttFigureOptions{}, 600)
	if len(tt.visible) != 2 {
		t.Fatalf("%d rows, want both", len(tt.visible))
	}
	if _, _, ok := GanttDatesOf(tt.visible[1].Record); ok {
		t.Error("an unplaced row kept the dates it was given")
	}
	bar := GanttCellFor(tt, tt.visible[1]).(*GanttBar)
	if bar.Kind != GanttBarUnplaced {
		t.Fatalf("kind = %d, want the unplaced mark", bar.Kind)
	}
	if got := bar.Tip(); got != "Not placed: it waits on a task with no dates" {
		t.Errorf("tooltip = %q", got)
	}
	if !bar.HitRect().IsEmpty() {
		t.Error("an unplaced row has a bar to grab")
	}
	// It draws something, in the warning tone.
	bar.Layout(render.Rect{W: 200, H: 30})
	s := canvas.NewCPUSurface(200, 30)
	bar.Draw(s)
	if countInk(s.Image(), theme.Active().Tokens.Warning) == 0 {
		t.Error("an unplaced row draws no mark")
	}
}

// A label function wins over the layout and puts its text in the header.
func TestGanttTickLabelWritesTheHeader(t *testing.T) {
	useLightTheme(t)
	scale := NewGanttTimescale(ganttDayAt(2024, 6, 1), 60)
	scale.TickFormat = "Mon"
	scale.TickLabel = func(t time.Time) string { return "d" + t.Format("2") }
	_, lower := scale.HeaderTiers(0, 300)
	if len(lower) == 0 || lower[0].Label != "d1" || lower[1].Label != "d2" {
		t.Fatalf("lower tier = %+v, want the function's labels", lower)
	}
	// With no layout at all the function still makes the header choose cells by
	// room, so a long label gets a wider cell.
	scale = NewGanttTimescale(ganttDayAt(2024, 6, 1), 20)
	scale.TickLabel = func(t time.Time) string { return t.Format("Monday, 2 January") }
	_, lower = scale.HeaderTiers(0, 600)
	if len(lower) == 0 || lower[0].W < render.MeasureUITextWidthSmall("Wednesday, 29 September") {
		t.Errorf("cells are %d px for a long label: %+v", lower[0].W, lower[0])
	}
}

func TestGanttTodayLineStyle(t *testing.T) {
	useLightTheme(t)
	tasks := []*GanttTask{{ID: "a", Title: "A"}, {ID: "b", Title: "B"}}
	scale := NewGanttTimescale(ganttDayAt(2024, 6, 1), 40)
	red := theme.ColorValue{Literal: color.RGBA{R: 200, A: 255}}
	cfg := &GanttOverlayConfig{ShowToday: true, Today: ganttDayAt(2024, 6, 4), TodayColor: red, TodayWidth: 3, TodaySolid: true}
	tt := ganttClassicTree(t, tasks, scale, cfg)
	img := ganttDraw(tt).Image()
	x := tt.columnLeft(tt.TimelineCol) + 3*40
	y := tt.bodyTop() + tt.rowYOf(1) + 8
	reddish := func(img *image.RGBA) int {
		n := 0
		for dx := -4; dx <= 4; dx++ {
			if c := img.RGBAAt(x+dx, y); int(c.R) > int(c.G)+60 {
				n++
			}
		}
		return n
	}
	if got := reddish(img); got < 3 {
		t.Errorf("a solid 3 px red line has %d red pixels across at its row", got)
	}
	cfg.TodayWidth = 1
	if got := reddish(ganttDraw(tt).Image()); got >= 3 {
		t.Errorf("a 1 px line has %d red pixels across", got)
	}
	cfg.TodayWidth = 3
	// Dashed, the line has gaps down its length.
	cfg.TodaySolid = false
	img = ganttDraw(tt).Image()
	gaps := 0
	for yy := tt.bodyTop(); yy < tt.bodyTop()+60; yy++ {
		if img.RGBAAt(x, yy) != red.Literal {
			gaps++
		}
	}
	if gaps == 0 {
		t.Error("a dashed today line is solid")
	}
}

func TestGanttBottomAxisAddsABandThatDrawsTheHeader(t *testing.T) {
	d := func(n int) *time.Time { return ganttPtr(ganttDayAt(2024, 6, n)) }
	tasks := []*GanttTask{{ID: "a", Title: "A", Start: d(1), End: d(20)}}
	one := ganttFigureAt(t, tasks, GanttFigureOptions{}, 600)
	two := ganttFigureAt(t, tasks, GanttFigureOptions{BottomAxis: true}, 600)
	if got, want := two.Bounds().H-one.Bounds().H, two.headerH(); got != want || want == 0 {
		t.Fatalf("the axis band adds %d px, want one header (%d)", got, want)
	}
	band := two.axisFooterRect()
	if band.Bottom() != two.Bounds().Bottom() || band.W != two.Bounds().W {
		t.Errorf("band %+v is not the foot of %+v", band, two.Bounds())
	}
	s := canvas.NewCPUSurface(two.Bounds().Right()+10, two.Bounds().Bottom()+10)
	two.Draw(s)
	top := two.Bounds()
	topHeader := image.Rect(top.X+top.W/2, top.Y+2, top.X+top.W-4, top.Y+two.headerH()-2)
	foot := image.Rect(top.X+top.W/2, band.Y+2, top.X+top.W-4, band.Bottom()-2)
	inkIn := func(r image.Rectangle) int {
		bg := s.Image().RGBAAt(r.Min.X, r.Min.Y)
		n := 0
		for y := r.Min.Y; y < r.Max.Y; y++ {
			for x := r.Min.X; x < r.Max.X; x++ {
				if s.Image().RGBAAt(x, y) != bg {
					n++
				}
			}
		}
		return n
	}
	if inkIn(foot) == 0 || inkIn(topHeader) == 0 {
		t.Errorf("header ink: top %d, foot %d, want both drawn", inkIn(topHeader), inkIn(foot))
	}
	// Rows stop above the band.
	if last := two.bodyTop() + two.rowYOf(len(two.visible)); last > band.Y {
		t.Errorf("rows end at %d, below the band at %d", last, band.Y)
	}
}

func TestTreeRowPointerShowsThePointerOverAcceptedRows(t *testing.T) {
	d := func(n int) *time.Time { return ganttPtr(ganttDayAt(2024, 6, n)) }
	tasks := []*GanttTask{{ID: "a", Title: "A", Start: d(1), End: d(3)}, {ID: "b", Title: "B", Start: d(1), End: d(3)}}
	tt := ganttFigureAt(t, tasks, GanttFigureOptions{}, 600)
	tt.RowPointer = func(k RowKey) bool { return k == "a" }
	var shape core.CursorShape
	prev := core.CursorSetter
	core.CursorSetter = func(s core.CursorShape) { shape = s }
	t.Cleanup(func() { core.CursorSetter = prev })
	move := func(row int) {
		tt.handleMouseMove(&core.MouseMoveEvent{Pos: render.Point{X: tt.Bounds().X + 20, Y: tt.bodyTop() + tt.rowYOf(row) + tt.rowHOf(row)/2}})
	}
	move(0)
	if shape != core.CursorShapePointer {
		t.Errorf("over an accepted row the cursor is %d", shape)
	}
	move(1)
	if shape != core.CursorShapeDefault {
		t.Errorf("over another row the cursor is %d", shape)
	}
	move(0)
	tt.handleHover(&core.HoverEvent{Entered: false, Pos: render.Point{X: -50, Y: -50}})
	if shape != core.CursorShapeDefault {
		t.Errorf("after leaving the cursor is %d", shape)
	}
}

func TestGanttWeekCellsBeginOnTheChosenDay(t *testing.T) {
	useLightTheme(t)
	// 2024-06-05 is a Wednesday.
	w := ganttAtTime(time.UTC, 2024, 6, 5, 9, 0)
	for _, c := range []struct {
		start time.Weekday
		want  string
	}{{time.Monday, "2024-06-03"}, {time.Sunday, "2024-06-02"}, {time.Wednesday, "2024-06-05"}, {time.Saturday, "2024-06-01"}} {
		if got := ganttRungStart(w, ganttRung{GanttUnitWeek, 1}, c.start).Format("2006-01-02"); got != c.want {
			t.Errorf("weeks starting %v: the cell of %s begins %s, want %s", c.start, w.Format("2006-01-02"), got, c.want)
		}
	}
	sun := time.Sunday
	scale := NewGanttTimescale(ganttDayAt(2024, 6, 1), 10)
	scale.Tick = GanttInterval{Count: 1, Unit: GanttUnitWeek}
	scale.WeekStartsOn = &sun
	_, lower := scale.HeaderTiers(0, 200)
	if len(lower) < 2 || lower[1].X != scale.XFor(ganttDayAt(2024, 6, 2)) {
		t.Errorf("week cells %+v do not begin on Sunday 6/2", lower)
	}
}

func TestGanttFigureCoverWidensTheRangeAndNoDatesBlanksTheHeader(t *testing.T) {
	d := func(n int) *time.Time { return ganttPtr(ganttDayAt(2024, 6, n)) }
	tasks := []*GanttTask{{ID: "a", Title: "A", Start: d(10), End: d(12)}}
	tt := ganttFigureAt(t, tasks, GanttFigureOptions{Cover: []time.Time{ganttDayAt(2024, 6, 2), ganttDayAt(2024, 6, 28)}}, 600)
	if f := tt.TimelineFit; f.Start != ganttDayAt(2024, 6, 2) || f.End != ganttDayAt(2024, 6, 28) {
		t.Errorf("fit %v to %v, want 6/2 to 6/28", f.Start, f.End)
	}
	if tt.TimelineScale.NoHeader {
		t.Error("a dated chart has no header")
	}
	none := ganttFigureAt(t, []*GanttTask{{ID: "a", Title: "A", Unplaced: "no date"}}, GanttFigureOptions{}, 600)
	if !none.TimelineScale.NoHeader || none.TimelineFit != nil {
		t.Error("a chart with no date draws a header")
	}
	s := canvas.NewCPUSurface(700, 300)
	none.Draw(s) // must not panic
}

// A parent whose children all fall on one day is a bracket, not a diamond: a
// diamond is a task of no length.
func TestGanttParentOfOneDayIsABracket(t *testing.T) {
	d := ganttPtr(ganttDayAt(2024, 6, 5))
	tasks := []*GanttTask{{ID: "p", Title: "P", Start: d, End: d, Children: []*GanttTask{
		{ID: "c", Title: "C", Start: d, End: d},
	}}}
	tt := ganttFigureAt(t, tasks, GanttFigureOptions{}, 600)
	if k := GanttCellFor(tt, tt.visible[0]).(*GanttBar).Kind; k != GanttBarSummary {
		t.Errorf("the parent is kind %d, want a summary bracket", k)
	}
	if k := GanttCellFor(tt, tt.visible[1]).(*GanttBar).Kind; k != GanttBarMilestone {
		t.Errorf("the child is kind %d, want a diamond", k)
	}
}
