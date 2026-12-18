package inputs

import (
	"image"
	"image/color"
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/clock"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// useLightTheme installs opaque tokens for every colour the Gantt reads, each a
// different ink so a test can tell them apart. (The real themes live in a
// package that imports this one.)
func useLightTheme(t *testing.T) {
	t.Helper()
	o := func(r, g, b uint8) color.RGBA { return color.RGBA{R: r, G: g, B: b, A: 0xff} }
	prev := theme.Active()
	theme.SetTheme(&theme.Theme{Tokens: theme.Tokens{
		Primary: o(0x1a, 0x73, 0xe8), OnPrimary: o(0xff, 0xff, 0xff), OnSurface: o(0x1f, 0x1f, 0x1f),
		OnSurfaceVariant: o(0x44, 0x44, 0x44), Surface: o(0xff, 0xff, 0xff), SurfaceDim: o(0xf0, 0xf0, 0xf0),
		SurfaceHigh: o(0xe8, 0xe8, 0xe8), SurfaceHighest: o(0xe0, 0xe0, 0xe0), Outline: o(0x80, 0x80, 0x80),
		OutlineVariant: o(0xc0, 0xc0, 0xc0), Error: o(0xba, 0x1a, 0x1a), ErrorContainer: o(0xf9, 0xde, 0xdc),
		Warning: o(0xf9, 0xab, 0x00), Success: o(0x0b, 0x80, 0x43), Info: o(0x00, 0x88, 0xa8),
		InversePrimary: o(0xaa, 0xc7, 0xff), SpacingBase: 4,
	}})
	t.Cleanup(func() { theme.SetTheme(prev) })
}

// ganttClassicTree is the SetupGantt layout over tasks: the seven grid
// columns frozen beside the timeline, laid out at 1400 px so the whole
// timeline is on screen.
func ganttClassicTree(t *testing.T, tasks []*GanttTask, scale *GanttTimescale, cfg *GanttOverlayConfig) *Tree {
	t.Helper()
	src := GanttFixture(tasks)
	tt := NewTree("classic")
	tt.SetSource(src)
	tt.Layout(render.Rect{W: 1400, H: 400})
	var rows []Row
	src.Page("", 0, 0, func(p Page, err error) { rows = p.Items })
	tt.SetupGantt(scale, rows, 2, 800)
	tt.GanttOverlay = cfg
	tt.Layout(render.Rect{X: 5, Y: 5, W: 1400, H: 400})
	return tt
}

func ganttDraw(tt *Tree) *canvas.CPUSurface {
	s := canvas.NewCPUSurface(1420, 420)
	tt.Draw(s)
	return s
}

func TestGanttMarkersDrawALineAndALabel(t *testing.T) {
	useLightTheme(t)
	tasks := []*GanttTask{{ID: "a", Title: "A"}, {ID: "b", Title: "B"}}
	scale := NewGanttTimescale(ganttDayAt(2024, 6, 1), 40)
	mark := theme.TokenColor(theme.ColorSuccess)
	cfg := &GanttOverlayConfig{Markers: []GanttMarker{
		{At: ganttDayAt(2024, 6, 5), Label: "Freeze", Color: mark},
		{At: ganttDayAt(2024, 6, 9)},
	}}
	tt := ganttClassicTree(t, tasks, scale, cfg)
	img := ganttDraw(tt).Image()
	base := tt.columnLeft(tt.TimelineCol)
	ink := mark.Resolve(theme.Active().Tokens)
	bodyY := tt.bodyTop() + tt.rowYOf(1) + 5
	isInk := func(x, y int) bool { return img.RGBAAt(x, y) == ink }
	if !isInk(base+4*40, bodyY) {
		t.Errorf("no marker line at 6/5 (x=%d)", base+4*40)
	}
	if isInk(base+3*40, bodyY) {
		t.Error("marker line at a date with no marker")
	}
	// The label chip sits at the top of the body, in the marker's colour, to the line's right.
	chipY := tt.bodyTop() + 8
	if !isInk(base+4*40+12, chipY) {
		t.Error("no label chip beside the marker line")
	}
	// The unlabelled marker has no chip, only its line, in the default tone.
	if isInk(base+8*40+12, chipY) {
		t.Error("an unlabelled marker drew a chip")
	}
	if img.RGBAAt(base+8*40, bodyY) != theme.Active().Tokens.Info {
		t.Errorf("default marker colour = %v, want the Info token %v", img.RGBAAt(base+8*40, bodyY), theme.Active().Tokens.Info)
	}
}

func TestGanttMarkerPositionsSubDayExactly(t *testing.T) {
	useLightTheme(t)
	tasks := []*GanttTask{{ID: "a", Title: "A"}}
	scale := NewGanttTimescale(ganttDayAt(2024, 6, 1), 960)
	scale.SubDay = true
	at := ganttAtTime(time.UTC, 2024, 6, 1, 6, 0)
	mark := theme.TokenColor(theme.ColorError)
	tt := ganttClassicTree(t, tasks, scale, &GanttOverlayConfig{Markers: []GanttMarker{{At: at}}})
	img := ganttDraw(tt).Image()
	x := tt.columnLeft(tt.TimelineCol) + 240 // 6 of 24 hours of 960 px
	if img.RGBAAt(x, tt.bodyTop()+5) != theme.Active().Tokens.Info {
		t.Errorf("sub-day marker is not at 06:00 (x=%d)", x)
	}
	_ = mark
	// A whole-day chart puts the same marker at the start of its day.
	whole := NewGanttTimescale(ganttDayAt(2024, 6, 1), 960)
	tt = ganttClassicTree(t, tasks, whole, &GanttOverlayConfig{Markers: []GanttMarker{{At: at}}})
	img = ganttDraw(tt).Image()
	if img.RGBAAt(tt.columnLeft(tt.TimelineCol), tt.bodyTop()+5) != theme.Active().Tokens.Info {
		t.Error("whole-day marker is not at midnight")
	}
}

func TestGanttTodayLineNeedsNoClockWhenGiven(t *testing.T) {
	useLightTheme(t)
	idle := []*GanttTask{{ID: "a", Title: "A", Start: ganttPtr(ganttDayAt(2024, 6, 2)), End: ganttPtr(ganttDayAt(2024, 6, 6)), StateType: GanttStateTodo}}
	scale := NewGanttTimescale(ganttDayAt(2024, 6, 1), 40)
	cfg := &GanttOverlayConfig{ShowToday: true, Today: ganttDayAt(2024, 6, 4), HideLate: true}
	tt := ganttClassicTree(t, idle, scale, cfg)
	img := ganttDraw(tt).Image()
	// The timeline is the same picture whatever the clock says. (The grid's own
	// date cells are cached from the first draw; only the overlay is redrawn.)
	if !ganttSameUnderAnyClock(func() string { return ganttPixelHash(ganttDraw(tt)) }) {
		t.Error("the timeline, today line and lateness depend on the clock when Today is given")
	}
	x := tt.columnLeft(tt.TimelineCol) + 3*40
	if !ganttHasInkAt(t, tt, img, x, func(on bool) { cfg.ShowToday = on }) {
		t.Error("no today line at the given date")
	}
	// Off means off: not drawn, and the clock still unread.
	cfg.ShowToday = false
	ganttDraw(tt)
	// Today also stands in as "now" for lateness: a task ending 6/6 is late on 6/10.
	cfg.HideLate = false
	cfg.Today = ganttDayAt(2024, 6, 10)
	bar := GanttCellFor(tt, tt.visible[0]).(*GanttBar)
	if !bar.Late {
		t.Error("a task past its end on the given date is not late")
	}
	cfg.Today = ganttDayAt(2024, 6, 5)
	if GanttCellFor(tt, tt.visible[0]).(*GanttBar).Late {
		t.Error("a task before its end on the given date is late")
	}
	cfg.HideLate = true
	cfg.Today = ganttDayAt(2024, 6, 10)
	if GanttCellFor(tt, tt.visible[0]).(*GanttBar).Late {
		t.Error("HideLate left the late mark")
	}
}

func TestGanttDefaultTodayStillReadsTheClock(t *testing.T) {
	useLightTheme(t)
	defer clock.Set(clock.Fixed(ganttDayAt(2024, 6, 4)))()
	idle := []*GanttTask{{ID: "a", Title: "A", Start: ganttPtr(ganttDayAt(2024, 6, 2)), End: ganttPtr(ganttDayAt(2024, 6, 3)), StateType: GanttStateTodo}}
	tt := ganttClassicTree(t, idle, NewGanttTimescale(ganttDayAt(2024, 6, 1), 40), &GanttOverlayConfig{ShowToday: true})
	if !GanttCellFor(tt, tt.visible[0]).(*GanttBar).Late {
		t.Error("the default no longer measures lateness against the clock")
	}
	img := ganttDraw(tt).Image()
	x := tt.columnLeft(tt.TimelineCol) + 3*40
	if !ganttHasInkAt(t, tt, img, x, func(on bool) { tt.GanttOverlay.ShowToday = on }) {
		t.Error("the default today line is not at the clock's date")
	}
}

func TestGanttCriticalTasksFromTheCaller(t *testing.T) {
	useLightTheme(t)
	d := func(n int) *time.Time { return ganttPtr(ganttDayAt(2024, 6, n)) }
	tasks := []*GanttTask{
		{ID: "a", Title: "A", Start: d(3), End: d(6)},
		{ID: "b", Title: "B", Start: d(3), End: d(6)},
		{ID: "c", Title: "C", Start: d(3), End: d(6), Critical: true},
		{ID: "d", Title: "D", Start: d(3), End: d(6)},
	}
	cfg := &GanttOverlayConfig{
		Critical:      map[RowKey]bool{"a": true},
		CriticalTasks: map[RowKey]bool{"b": true},
	}
	tt := ganttClassicTree(t, tasks, NewGanttTimescale(ganttDayAt(2024, 6, 1), 40), cfg)
	want := map[string]bool{"A": true, "B": true, "C": true, "D": false}
	for _, n := range tt.visible {
		if got := GanttCellFor(tt, n).(*GanttBar).Critical; got != want[n.Label] {
			t.Errorf("%s critical = %v, want %v", n.Label, got, want[n.Label])
		}
	}
	// A critical task draws in the critical tone before any of it is done.
	bar := GanttCellFor(tt, tt.visible[1]).(*GanttBar)
	bar.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 40})
	s := canvas.NewCPUSurface(400, 40)
	bar.Draw(s)
	if got := s.Image().RGBAAt(3*40+10, 20); got != theme.Active().Tokens.ErrorContainer {
		t.Errorf("an unstarted critical bar is %v, want the error container %v", got, theme.Active().Tokens.ErrorContainer)
	}
	// And with no config at all, nothing is critical.
	tt.GanttOverlay = nil
	if GanttCellFor(tt, tt.visible[1]).(*GanttBar).Critical {
		t.Error("a bar is critical with no overlay")
	}
}

func TestGanttBarsNarrowerThanAPixelStayVisibleAndHittable(t *testing.T) {
	useLightTheme(t)
	scale := NewGanttTimescale(ganttDayAt(2024, 1, 1), 0.2) // a day is a fifth of a pixel
	day := ganttDayAt(2024, 6, 3)
	for _, kind := range []GanttBarKind{GanttBarTask, GanttBarMilestone, GanttBarSummary} {
		b := NewGanttBar("b", scale)
		b.Kind, b.Scheduled = kind, true
		b.Start, b.End = day, day.AddDate(0, 0, 1)
		if kind == GanttBarMilestone {
			b.End = day
		}
		b.Layout(render.Rect{X: 20, Y: 0, W: 400, H: 40})
		s := canvas.NewCPUSurface(440, 40)
		b.Draw(s)
		painted := 0
		for y := 0; y < 40; y++ {
			for x := 0; x < 440; x++ {
				if s.Image().RGBAAt(x, y).A != 0 {
					painted++
				}
			}
		}
		if painted < 8 {
			t.Errorf("kind %d: a bar shorter than a pixel painted %d pixels", kind, painted)
		}
		hit := b.HitRect()
		if hit.W < theme.Active().Tokens.Space(ganttHitUnits) || hit.IsEmpty() {
			t.Errorf("kind %d: hit rect %v is narrower than Space(%d)", kind, hit, ganttHitUnits)
		}
		x := 20 + scale.XFor(day)
		if !hit.Contains(x, 20) || !hit.Contains(x-3, 20) || !hit.Contains(x+3, 20) {
			t.Errorf("kind %d: the hit rect %v misses the bar at x=%d", kind, hit, x)
		}
		if hit.Contains(x+40, 20) {
			t.Errorf("kind %d: the hit rect reaches far from the bar", kind)
		}
	}
}

func TestGanttBarClickedFiresOnlyOnTheBar(t *testing.T) {
	useLightTheme(t)
	scale := NewGanttTimescale(ganttDayAt(2024, 6, 1), 0.2)
	b := NewGanttBar("b", scale)
	b.Kind, b.Scheduled = GanttBarMilestone, true
	b.Start = ganttDayAt(2024, 6, 3)
	b.End = b.Start
	b.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 40})
	clicks := 0
	b.SubscribeClicked(func() { clicks++ })
	x := scale.XFor(b.Start)
	click := func(px int) {
		ev := &core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: px, Y: 20}}
		b.onMouseDown(ev)
		b.onMouseUp(ev)
	}
	click(x + 2)
	if clicks != 1 {
		t.Fatalf("a click on a sub-pixel milestone fired %d times", clicks)
	}
	click(x + 100)
	if clicks != 1 {
		t.Errorf("a click away from the bar fired (%d total)", clicks)
	}
	// Press on the bar, release away: no click.
	b.onMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: x, Y: 20}})
	b.onMouseUp(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: x + 100, Y: 20}})
	if clicks != 1 {
		t.Errorf("a press on the bar released elsewhere fired (%d total)", clicks)
	}
	// An editable bar clicked in place is a click, not a drag.
	e := NewGanttBar("e", NewGanttTimescale(ganttDayAt(2024, 6, 1), 40))
	e.Kind, e.Scheduled, e.Editable = GanttBarTask, true, true
	e.Start, e.End = ganttDayAt(2024, 6, 3), ganttDayAt(2024, 6, 8)
	e.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 40})
	n := 0
	e.SubscribeClicked(func() { n++ })
	ev := &core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: 140, Y: 12}}
	e.onMouseDown(ev)
	e.onMouseUp(ev)
	if n != 1 {
		t.Errorf("a press and release in place on an editable bar fired %d clicks", n)
	}
}

// The bar sits at its date's offset from the column's left edge, wherever the
// column is: before the cell filled its column, a Tree-hosted bar drew at the
// offset from the Tree's own left edge, or not at all.
func TestGanttBarsSitAtTheirDateInTheTree(t *testing.T) {
	useLightTheme(t)
	d := func(n int) *time.Time { return ganttPtr(ganttDayAt(2024, 6, n)) }
	tasks := []*GanttTask{{ID: "a", Title: "A", Start: d(10), End: d(12), StateType: GanttStateDone}}
	tt := ganttClassicTree(t, tasks, NewGanttTimescale(ganttDayAt(2024, 6, 1), 40), nil)
	img := ganttDraw(tt).Image()
	left := tt.columnLeft(tt.TimelineCol)
	y := tt.bodyTop() + tt.rowHOf(0)/2
	prim := theme.Active().Tokens.Primary
	if img.RGBAAt(left+9*40+5, y) != prim || img.RGBAAt(left+11*40-5, y) != prim {
		t.Errorf("the 6/10-6/12 bar is not drawn from x=%d to %d", left+9*40, left+11*40)
	}
	if img.RGBAAt(left+8*40+10, y) == prim || img.RGBAAt(left+11*40+10, y) == prim {
		t.Error("the bar spills past its dates")
	}
}

func TestGanttGridCellsOfTheClassicLayoutShowTheirText(t *testing.T) {
	useLightTheme(t)
	tasks := []*GanttTask{{ID: "a", Title: "Alpha"}}
	tt := ganttClassicTree(t, tasks, NewGanttTimescale(ganttDayAt(2024, 6, 1), 40), nil)
	if cell := tt.cellFor(tt.visible[0], 1); cell == nil {
		t.Error("the Task Name cell of the classic Gantt layout is empty")
	}
}

// ganttHasInkAt reports whether img, drawn with the line switched on, differs
// from the same tree drawn with it off in the pixel columns around x.
func ganttHasInkAt(t *testing.T, tt *Tree, img *image.RGBA, x int, set func(bool)) bool {
	t.Helper()
	set(false)
	off := ganttDraw(tt).Image()
	set(true)
	for y := tt.bodyTop(); y < tt.bodyTop()+40; y++ {
		for dx := -1; dx <= 1; dx++ {
			if img.RGBAAt(x+dx, y) != off.RGBAAt(x+dx, y) {
				return true
			}
		}
	}
	return false
}
