package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// ganttInkFor is the ink of tt as the overlay sees it.
func ganttInkFor(tt *Tree) *ganttInk {
	return tt.ganttInkOf(tt.columnLeft(tt.TimelineCol), tt.columnWidths()[tt.TimelineCol])
}

// A dependency arrow does not run through the label beside the bar it leaves;
// one whose plain elbow is clear keeps it.
func TestGanttArrowKeepsOffLabels(t *testing.T) {
	useLightTheme(t)
	long := "A name far too long for a bar of one day"
	tasks := []*GanttTask{
		{ID: "a", Title: long, Start: ganttPtr(ganttDayAt(2024, 6, 3)), End: ganttPtr(ganttDayAt(2024, 6, 4)), Blocks: []string{"b"}},
		{ID: "b", Title: "B", Start: ganttPtr(ganttDayAt(2024, 6, 20)), End: ganttPtr(ganttDayAt(2024, 6, 24)), Blocks: []string{"c"}},
		{ID: "c", Title: "C", Start: ganttPtr(ganttDayAt(2024, 6, 26)), End: ganttPtr(ganttDayAt(2024, 6, 28))},
	}
	tt := ganttClassicTree(t, tasks, NewGanttTimescale(ganttDayAt(2024, 6, 1), 20), &GanttOverlayConfig{})
	ink := ganttInkFor(tt)
	end := func(i int) render.Point {
		r := ink.rows[i]
		return render.Point{X: r.shape.Right(), Y: r.cell.Y + r.cell.H/2}
	}
	start := func(i int) render.Point {
		r := ink.rows[i]
		return render.Point{X: r.shape.X, Y: r.cell.Y + r.cell.H/2}
	}
	if ink.rows[0].label.IsEmpty() {
		t.Fatal("the long name is not beside its bar")
	}
	down := ink.arrow(0, end(0), start(1))
	if n := ink.labelsOn(down); n != 0 {
		t.Errorf("the arrow %v runs through %d labels (%v)", down, n, ink.rows[0].label)
	}
	if p := down[0]; !ink.rows[0].shape.ContainsPoint(render.Point{X: p.X, Y: p.Y - 1}) || down[len(down)-1] != start(1) {
		t.Errorf("the arrow %v does not join the bar %v and %v", down, ink.rows[0].shape, start(1))
	}
	a, b := end(1), start(2)
	mid := max((a.X+b.X)/2, a.X+4)
	plain := []render.Point{a, {X: mid, Y: a.Y}, {X: mid, Y: b.Y}, b}
	for i, p := range ink.arrow(1, a, b) {
		if p != plain[i] {
			t.Errorf("a clear arrow changed: point %d is %v, want %v", i, p, plain[i])
		}
	}
	// A target that starts before the bar ends, above it, is still reached
	// from its left and clear of the label.
	back := ink.arrow(0, end(0), render.Point{X: ink.rows[0].shape.X, Y: start(1).Y})
	if n := ink.labelsOn(back); n != 0 {
		t.Errorf("the arrow back %v runs through %d labels", back, n)
	}
}

// A marker's chip sits in the first row where it covers nothing: not on the
// bracket or bar of the first, nor on another marker's chip.
func TestGanttMarkerChipCoversNothing(t *testing.T) {
	useLightTheme(t)
	day := func(d int) *GanttTask {
		return &GanttTask{ID: string(rune('a' + d)), Title: "T", Start: ganttPtr(ganttDayAt(2024, 6, d)), End: ganttPtr(ganttDayAt(2024, 6, d+1))}
	}
	tasks := []*GanttTask{
		{ID: "s", Title: "S", Start: ganttPtr(ganttDayAt(2024, 6, 1)), End: ganttPtr(ganttDayAt(2024, 6, 28)), Children: []*GanttTask{day(1), day(2), day(27)}},
	}
	at := ganttDayAt(2024, 6, 14)
	tt := ganttFigureAt(t, tasks, GanttFigureOptions{Markers: []GanttMarker{{At: at, Label: "One"}, {At: at, Label: "Two"}, {At: at, Label: "Three"}}}, 700)
	ganttDraw(tt) // lays the overlay out as a frame does
	ink := ganttInkFor(tt)
	x := tt.columnLeft(tt.TimelineCol) + tt.TimelineScale.XFor(at)
	for i := 0; i < 3; i++ {
		c := ink.chip(x, tt.bodyTop(), 2, render.Size{W: 40, H: 18}, tt.Bounds())
		if n := ink.covered(c); n != 0 {
			t.Errorf("chip %d at %v covers %d pixels", i, c, n)
		}
		if c.Intersect(ink.rows[0].cell).H > 0 {
			t.Errorf("chip %d at %v is in the row of the bracket", i, c)
		}
		if i == 2 && c.Right() > x+2+40 {
			t.Errorf("chip %d strayed from its line: %v", i, c)
		}
		ink.chips = append(ink.chips, c)
	}
	// The picture agrees: the bracket shows no chip over it.
	img := ganttDraw(tt).Image()
	sum := theme.Active().Tokens.OnSurfaceVariant
	r := ink.rows[0].shape
	for px := x + 3; px < x+30; px++ {
		if img.RGBAAt(px, r.Y+1) != sum {
			t.Fatalf("the bracket is covered at x=%d: %v", px, img.RGBAAt(px, r.Y+1))
		}
	}
}

// The bracket of a section that is all one instant is as wide as a diamond; one
// with a span of its own keeps it.
func TestGanttBracketOfAnInstantSpansADiamond(t *testing.T) {
	useLightTheme(t)
	b := NewGanttBar("b", NewGanttTimescale(ganttDayAt(2024, 6, 1), 20))
	b.Kind, b.Scheduled = GanttBarSummary, true
	cell := render.Rect{W: 400, H: 30}
	b.Start, b.End = ganttDayAt(2024, 6, 5), ganttDayAt(2024, 6, 5)
	shape, _ := b.inkIn(cell)
	if want := 2 * milestoneHalf(b.barHeight()); shape.W != want || shape.X+shape.W/2 != b.Scale.XFor(b.Start) {
		t.Errorf("the bracket of an instant is %v, want %d wide about x=%d", shape, want, b.Scale.XFor(b.Start))
	}
	b.End = ganttDayAt(2024, 6, 9)
	if shape, _ = b.inkIn(cell); shape.X != 80 || shape.W != 80 {
		t.Errorf("the bracket of four days is %v", shape)
	}
}

// On a dark page a critical bar stands out at least as a bar of the accent
// does, its label reads on it, and it is not the tone of a done one; on a light
// page it is the error container.
func TestGanttCriticalTrackStandsOutOnADarkPage(t *testing.T) {
	useLightTheme(t)
	tk := theme.Active().Tokens
	if got := ganttCriticalTrack(tk); got != tk.ErrorContainer {
		t.Errorf("light: %v, want the error container %v", got, tk.ErrorContainer)
	}
	tk.Surface, tk.SurfaceDim = render.Darken(tk.Surface, 0.86), render.Darken(tk.Surface, 0.92)
	tk.OnSurface = render.Lighten(tk.OnSurface, 0.88)
	tk.Error = render.Lighten(tk.Error, 0.6)
	tk.ErrorContainer = render.MixRGB(tk.Surface, tk.Error, 0.22)
	got := ganttCriticalTrack(tk)
	if r, was := render.ContrastRatio(got, tk.Surface), render.ContrastRatio(tk.ErrorContainer, tk.Surface); r < 2 || r <= was {
		t.Errorf("dark: %v is %.2f against the page, the container %.2f", got, r, was)
	}
	if r := render.ContrastRatio(got, tk.OnSurface); r < render.TextContrastMin {
		t.Errorf("a label reads on %v at %.2f", got, r)
	}
	if r := render.ContrastRatio(got, tk.Error); r < 2 {
		t.Errorf("%v is too near the done tone %v (%.2f)", got, tk.Error, r)
	}
}
