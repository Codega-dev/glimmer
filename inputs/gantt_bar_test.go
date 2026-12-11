package inputs

import (
	"image"
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// setGanttTestTheme installs opaque tokens so pixel-counting draws read
// stable ink (the zero theme paints fully transparent).
func setGanttTestTheme(t *testing.T) {
	t.Helper()
	opaque := func(r, g, b uint8) color.RGBA { return color.RGBA{R: r, G: g, B: b, A: 0xff} }
	prev := theme.Active()
	theme.SetTheme(&theme.Theme{Tokens: theme.Tokens{
		Primary:          opaque(0x1a, 0x73, 0xe8),
		OnPrimary:        opaque(0xff, 0xff, 0xff),
		OnSurface:        opaque(0x1f, 0x1f, 0x1f),
		OnSurfaceVariant: opaque(0x44, 0x44, 0x44),
		Surface:          opaque(0xff, 0xff, 0xff),
		SurfaceDim:       opaque(0xf0, 0xf0, 0xf0),
		SurfaceHighest:   opaque(0xe0, 0xe0, 0xe0),
		Outline:          opaque(0x80, 0x80, 0x80),
		OutlineVariant:   opaque(0xc0, 0xc0, 0xc0),
		Error:            opaque(0xba, 0x1a, 0x1a),
		Warning:          opaque(0xf9, 0xab, 0x00),
		SpacingBase:      4,
	}})
	t.Cleanup(func() { theme.SetTheme(prev) })
}

func ganttTestScale() *GanttTimescale {
	return NewGanttTimescale(ganttDayAt(2024, 6, 1), 40)
}

func ganttPaintedPixels(t *testing.T, draw func(s canvas.Surface)) int {
	t.Helper()
	setGanttTestTheme(t)
	s := canvas.NewCPUSurface(1200, 60)
	draw(s)
	img, n := s.Image(), 0
	for y := 0; y < 60; y++ {
		for x := 0; x < 1200; x++ {
			if _, _, _, a := img.At(x, y).RGBA(); a != 0 {
				n++
			}
		}
	}
	return n
}

func TestGanttBarDrawsTaskMilestoneSummary(t *testing.T) {
	scale := ganttTestScale()
	start := ganttDayAt(2024, 6, 3)
	end := ganttDayAt(2024, 6, 10)
	mk := func(kind GanttBarKind) *GanttBar {
		b := NewGanttBar("b", scale)
		b.Kind, b.Scheduled = kind, true
		b.Start, b.End = start, end
		b.LabelText, b.Progress = "Build", 40
		b.Layout(render.Rect{X: 0, Y: 0, W: 1200, H: 40})
		return b
	}
	for _, kind := range []GanttBarKind{GanttBarTask, GanttBarMilestone, GanttBarSummary} {
		if n := ganttPaintedPixels(t, mk(kind).Draw); n == 0 {
			t.Errorf("kind %d painted no pixels", kind)
		}
	}
	empty := NewGanttBar("empty", scale)
	empty.Kind, empty.Scheduled = GanttBarEmpty, false
	empty.Layout(render.Rect{X: 0, Y: 0, W: 1200, H: 40})
	if n := ganttPaintedPixels(t, empty.Draw); n != 0 {
		t.Errorf("unscheduled bar painted %d pixels, want none", n)
	}
}

func TestGanttBarMeasureFloorsIntrinsicMin(t *testing.T) {
	b := NewGanttBar("min", ganttTestScale())
	got := b.Measure(render.Constraints{MaxW: 1200, MaxH: 60})
	if got.W <= 0 || got.H <= 0 {
		t.Fatalf("measure = %+v, want positive", got)
	}
	if got.W < b.Hints.Min.W || got.H < b.Hints.Min.H {
		t.Errorf("measure %+v undercuts intrinsic min %+v", got, b.Hints.Min)
	}
}

func TestGanttSetupGanttWiring(t *testing.T) {
	tasks := ganttTestTasks()
	src := GanttFixture(tasks)
	tt := NewTree("setup")
	tt.SetSource(src)
	tt.Layout(newGanttTestBounds())
	var rows []Row
	src.Page("", 0, 0, func(p Page, err error) { rows = p.Items })
	scale := NewGanttTimescale(ganttDayAt(2024, 6, 1), 40)
	idx := tt.SetupGantt(scale, rows, 2, 600)
	if idx != 7 {
		t.Fatalf("timeline col = %d, want 7 after the 7 grid columns", idx)
	}
	if tt.TimelineCol != 7 || tt.TimelineScale != scale {
		t.Fatal("SetupGantt did not install the scale + column")
	}
	if tt.FrozenCols != 7 {
		t.Errorf("FrozenCols = %d, want the 7 grid columns pinned", tt.FrozenCols)
	}
	if !tt.timelineActiveFor(7) || tt.timelineActiveFor(0) {
		t.Error("timelineActiveFor misfires on timeline/grid columns")
	}
	if w := tt.ColumnWidths()[7]; w < 600 {
		t.Errorf("timeline width = %d, want >= fallback 600", w)
	}
	tt.Layout(newGanttTestBounds())
	// The timeline cell for a dated row builds a scheduled task bar.
	node := tt.visible[0]
	cell := tt.cellFor(node, 7)
	bar, ok := cell.(*GanttBar)
	if !ok {
		t.Fatalf("timeline cell = %T, want *GanttBar", cell)
	}
	if !bar.Scheduled {
		t.Error("dated row built an unscheduled bar")
	}
}

func TestGanttCellForKinds(t *testing.T) {
	tt := NewTree("kinds")
	tt.TimelineScale = ganttTestScale()
	tt.TimelineCol = 0
	day := ganttDayAt(2024, 6, 3)
	cases := []struct {
		name   string
		record map[string]any
		kids   bool
		want   GanttBarKind
	}{
		{"task", map[string]any{GanttRecordStart: day, GanttRecordEnd: day.AddDate(0, 0, 4)}, false, GanttBarTask},
		{"milestone", map[string]any{GanttRecordStart: day, GanttRecordEnd: day}, false, GanttBarMilestone},
		{"summary", map[string]any{GanttRecordStart: day, GanttRecordEnd: day.AddDate(0, 0, 4)}, true, GanttBarSummary},
		{"dateless", map[string]any{}, false, GanttBarEmpty},
	}
	for _, c := range cases {
		node := &TreeNode{Label: c.name, Record: c.record}
		if c.kids {
			node.Children = []*TreeNode{{Label: "kid"}}
		}
		got := GanttCellFor(tt, node).(*GanttBar).Kind
		if got != c.want {
			t.Errorf("%s: kind = %d, want %d", c.name, got, c.want)
		}
	}
}

func TestGanttTimelineHeaderPaintsWithoutBleed(t *testing.T) {
	tasks := ganttTestTasks()
	src := GanttFixture(tasks)
	tt := NewTree("hdr")
	tt.SetSource(src)
	tt.Layout(newGanttTestBounds())
	var rows []Row
	src.Page("", 0, 0, func(p Page, err error) { rows = p.Items })
	tt.SetupGantt(ganttTestScale(), rows, 2, 600)
	tt.Layout(newGanttTestBounds())
	s := canvas.NewCPUSurface(900, 400)
	keep := render.Rect{X: tt.Bounds().X, Y: tt.Bounds().Y, W: tt.Bounds().W, H: tt.Bounds().H}
	tt.Draw(s)
	img := s.Image()
	n := 0
	for y := 0; y < 400; y++ {
		for x := 0; x < 900; x++ {
			if image.Pt(x, y).In(image.Rect(keep.X, keep.Y, keep.X+keep.W, keep.Y+keep.H)) {
				continue
			}
			if _, _, _, a := img.At(x, y).RGBA(); a != 0 {
				n++
			}
		}
	}
	if n != 0 {
		t.Errorf("timeline header/body painted %d pixels outside the Tree", n)
	}
}
