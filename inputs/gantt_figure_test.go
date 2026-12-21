package inputs

import (
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

func ganttFigureTasks() []*GanttTask {
	d := func(m time.Month, n int) *time.Time { return ganttPtr(time.Date(2026, m, n, 0, 0, 0, 0, time.UTC)) }
	return []*GanttTask{
		{ID: "disc", Title: "Discovery", Start: d(6, 1), End: d(6, 12), Children: []*GanttTask{
			{ID: "int", Title: "Customer interviews", Start: d(6, 1), End: d(6, 8), StateType: GanttStateDone},
			{ID: "syn", Title: "Synthesis workshop", Start: d(6, 8), End: d(6, 12), Blocks: []string{"api"}},
		}},
		{ID: "dev", Title: "Development", Start: d(6, 12), End: d(7, 3), Children: []*GanttTask{
			{ID: "api", Title: "Service API", Start: d(6, 12), End: d(6, 26), Critical: true},
			{ID: "rc", Title: "Release candidate", Start: d(7, 3), End: d(7, 3)},
			{ID: "idea", Title: "Unscheduled idea"},
		}},
	}
}

// ganttFigureAt builds the figure and lays it out the way a host would: measure
// at the width on offer, then lay out at what that asked for, capped to it.
func ganttFigureAt(t *testing.T, tasks []*GanttTask, o GanttFigureOptions, width int) *Tree {
	t.Helper()
	useLightTheme(t)
	tt := BuildGanttFigure("fig", tasks, o)
	nat := tt.Measure(render.Constraints{MaxW: width, MaxH: 4000})
	if nat.W > width {
		nat.W = width
	}
	tt.Layout(render.Rect{X: 10, Y: 10, W: nat.W, H: nat.H})
	return tt
}

func TestGanttFigureShowsEveryRowAndNoControls(t *testing.T) {
	tt := ganttFigureAt(t, ganttFigureTasks(), GanttFigureOptions{}, 640)
	var labels []string
	for _, n := range tt.visible {
		labels = append(labels, n.Label)
	}
	if len(labels) != 7 {
		t.Fatalf("rows = %v, want every section and task (7)", labels)
	}
	if !tt.ReadOnly || tt.Editable || tt.Deletable || tt.Insertable || tt.ResizableColumns || tt.ShowSort || tt.ShowFilter {
		t.Errorf("figure left a control on: %+v", struct{ RO, E, D, I, R, S, F bool }{tt.ReadOnly, tt.Editable, tt.Deletable, tt.Insertable, tt.ResizableColumns, tt.ShowSort, tt.ShowFilter})
	}
	if tt.Selection != SelectionNone || tt.OverflowY.scrolls() || tt.OverflowX.scrolls() || tt.scrollsAny() {
		t.Error("figure scrolls or selects")
	}
	// Sized to its rows: the Tree is exactly as tall as header plus rows.
	want := tt.headerH()
	for i := range tt.visible {
		want += tt.rowHOf(i)
	}
	if got := tt.Bounds().H; got != want+tt.bottomChromeH()+tt.topBandH() {
		t.Errorf("height = %d, want header + rows = %d", got, want)
	}
	if tt.TimelineScale == nil || tt.TimelineFit == nil || tt.TimelineCol != 1 || tt.FrozenCols != 1 {
		t.Errorf("timeline not wired: scale=%v fit=%v col=%d frozen=%d", tt.TimelineScale, tt.TimelineFit, tt.TimelineCol, tt.FrozenCols)
	}
}

func TestGanttFigureFillsItsWidthAndNeverScrollsSideways(t *testing.T) {
	for _, w := range []int{800, 640, 420, 320, 240} {
		tt := ganttFigureAt(t, ganttFigureTasks(), GanttFigureOptions{}, w)
		if got := tt.Bounds().W; got != w {
			t.Errorf("offered %d px, the figure is %d wide", w, got)
		}
		widths := tt.columnWidths()
		total := 0
		for _, cw := range widths {
			total += cw
		}
		if total > tt.Bounds().W {
			t.Errorf("at %d px the columns total %d: the figure would scroll", w, total)
		}
		// The whole range is on screen: first start and last finish inside the timeline column.
		scale, col := tt.TimelineScale, widths[tt.TimelineCol]
		start, end := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC), time.Date(2026, 7, 3, 0, 0, 0, 0, time.UTC)
		if x0, x1 := scale.XFor(start), scale.XFor(end); x0 < 0 || x1 > col {
			t.Errorf("at %d px the range runs [%d, %d] of a %d px timeline", w, x0, x1, col)
		}
		if tt.ScrollX != 0 {
			t.Errorf("ScrollX = %d", tt.ScrollX)
		}
	}
}

func TestGanttFigureKeepsNamesReadableWhenNarrow(t *testing.T) {
	tk := ganttFigureAt(t, ganttFigureTasks(), GanttFigureOptions{}, 300)
	widths := tk.columnWidths()
	if min := tk.effMinWidth(0); widths[0] < min {
		t.Errorf("name column = %d px, below its floor %d", widths[0], min)
	}
	// The floor is a legible column: wider than a few characters.
	if widths[0] < render.MeasureUITextWidth("Release")+2*tk.cellPad() {
		t.Errorf("name column %d px cannot hold a word", widths[0])
	}
	wide := ganttFigureAt(t, ganttFigureTasks(), GanttFigureOptions{}, 800)
	// Narrower means names wrap onto more lines, never cut: rows grow.
	if tk.Bounds().H <= wide.Bounds().H {
		t.Errorf("narrow figure is %d tall, wide %d: names did not wrap", tk.Bounds().H, wide.Bounds().H)
	}
	if rows := tk.rowHOf(1); rows <= wide.rowHOf(1) {
		t.Errorf("a long name's row is %d px narrow and %d wide", rows, wide.rowHOf(1))
	}
}

func TestGanttFigureRefitsWhenTheWidthChanges(t *testing.T) {
	tt := ganttFigureAt(t, ganttFigureTasks(), GanttFigureOptions{}, 800)
	wide := tt.TimelineScale.PixelsPerDay
	tt.Layout(render.Rect{X: 10, Y: 10, W: 400, H: tt.Bounds().H})
	if narrow := tt.TimelineScale.PixelsPerDay; narrow >= wide {
		t.Errorf("ppd %v at 400 px, %v at 800", narrow, wide)
	}
}

func TestGanttFigureClickOnATaskReachesTheHost(t *testing.T) {
	tt := ganttFigureAt(t, ganttFigureTasks(), GanttFigureOptions{}, 640)
	var got []string
	tt.SubscribeRowClicked(func(ev RowActivated) { got = append(got, string(ev.Key)) })
	press := func(x, y int) {
		tt.handleMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: x, Y: y}})
	}
	rowY := func(i int) int { return tt.bodyTop() + tt.rowYOf(i) + tt.rowHOf(i)/2 }
	left := tt.columnLeft(tt.TimelineCol)
	press(left+tt.TimelineScale.XFor(time.Date(2026, 6, 4, 0, 0, 0, 0, time.UTC)), rowY(1)) // on the interviews bar
	press(20, rowY(4))                                                                      // on a name
	// The release candidate is an instant on a month-wide chart.
	press(left+tt.TimelineScale.XFor(time.Date(2026, 7, 3, 0, 0, 0, 0, time.UTC)), rowY(5))
	if want := []string{"int", "api", "rc"}; len(got) != 3 || got[0] != want[0] || got[1] != want[1] || got[2] != want[2] {
		t.Errorf("clicks reported %v, want %v", got, want)
	}
	if tt.SelectedNode() != nil {
		t.Error("a figure selected a row")
	}
}

func TestGanttFigureAcceptsNoEditingOrDragging(t *testing.T) {
	tt := ganttFigureAt(t, ganttFigureTasks(), GanttFigureOptions{}, 640)
	// A caller who sets the switches back after the figure was built still gets a figure.
	tt.Editable, tt.ResizableColumns, tt.RowReorder = true, true, RowReorderFlat
	if tt.columnResizable(0) || tt.rowsReorderable() || tt.cellEditable(0) {
		t.Error("a ReadOnly Tree let a flag re-enable editing, resizing or reordering")
	}
	tt.columns[0].Sortable = true
	press := func(x, y int) bool {
		ev := &core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: x, Y: y}}
		tt.handleMouseDown(ev)
		return ev.Handled
	}
	if press(20, tt.headerTop()+5); tt.SortColumn == 0 && tt.SortDir != SortNone {
		t.Error("a header press sorted a figure")
	}
	tt.pressHandleNode = tt.visible[0]
	if p := tt.StartDrag(render.Point{X: 20, Y: 60}); p != nil {
		t.Error("a figure started a row drag")
	}
	key := &core.KeyEvent{Key: core.KeyArrowDown}
	tt.handleKey(key)
	if key.Handled || tt.SelectedNode() != nil {
		t.Error("the keyboard moved a figure's selection")
	}
	activated := 0
	tt.SubscribeActivated(func(RowActivated) { activated++ })
	tt.handleDoubleClick(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: 20, Y: tt.bodyTop() + 5}})
	if activated != 0 {
		t.Error("a double click activated a row of a figure")
	}
	// No bar is draggable.
	for _, n := range tt.visible {
		if bar, ok := tt.cellFor(n, tt.TimelineCol).(*GanttBar); !ok || bar.Editable {
			t.Errorf("row %q: timeline cell %T editable=%v", n.Label, tt.cellFor(n, tt.TimelineCol), ok && bar.Editable)
		}
	}
}

func TestGanttSetReadOnlyOffOnlyLiftsTheGates(t *testing.T) {
	tt := NewTree("ro")
	tt.Editable, tt.Selection, tt.ShowSort = true, SelectionMulti, true
	tt.SetReadOnly(true)
	if tt.Editable || tt.Selection != SelectionNone || tt.ShowSort || !tt.SuppressCaret {
		t.Error("SetReadOnly(true) left controls on")
	}
	tt.SetReadOnly(false)
	if tt.ReadOnly || tt.Editable || tt.Selection != SelectionNone {
		t.Error("SetReadOnly(false) restored what the caller must set back")
	}
}

func TestGanttFigureDrawsTheSameEveryTimeWithoutTheClock(t *testing.T) {
	opts := GanttFigureOptions{
		Exclude:   &GanttExclusion{Weekends: true},
		Markers:   []GanttMarker{{At: time.Date(2026, 6, 24, 0, 0, 0, 0, time.UTC), Label: "Demo"}},
		ShowToday: true, Today: time.Date(2026, 6, 15, 0, 0, 0, 0, time.UTC),
		CriticalTasks: map[RowKey]bool{"int": true},
		Dependencies:  true,
	}
	tt := ganttFigureAt(t, ganttFigureTasks(), opts, 640)
	draw := func() string {
		s := canvas.NewCPUSurface(700, tt.Bounds().Y+tt.Bounds().H+10)
		tt.Draw(s)
		return ganttPixelHash(s)
	}
	first := draw()
	if second := draw(); first != second {
		t.Error("the figure drew differently the second time")
	}
	// Built, laid out and drawn afresh under clocks years apart: one picture.
	if !ganttSameUnderAnyClock(func() string {
		again := BuildGanttFigure("fig2", ganttFigureTasks(), opts)
		nat := again.Measure(render.Constraints{MaxW: 640, MaxH: 4000})
		again.Layout(render.Rect{X: 10, Y: 10, W: nat.W, H: nat.H})
		s := canvas.NewCPUSurface(700, again.Bounds().Y+again.Bounds().H+10)
		again.Draw(s)
		return ganttPixelHash(s)
	}) {
		t.Error("the figure depends on the clock")
	}
	// A figure with no Today and no today line is clock-free too.
	if !ganttSameUnderAnyClock(func() string {
		plain := ganttFigureAt(t, ganttFigureTasks(), GanttFigureOptions{}, 640)
		s := canvas.NewCPUSurface(700, plain.Bounds().Y+plain.Bounds().H+10)
		plain.Draw(s)
		return ganttPixelHash(s)
	}) {
		t.Error("a plain figure depends on the clock")
	}
}

func TestGanttFigureFlagsCriticalFromTheTaskAndTheCaller(t *testing.T) {
	tt := ganttFigureAt(t, ganttFigureTasks(), GanttFigureOptions{CriticalTasks: map[RowKey]bool{"rc": true}}, 640)
	want := map[string]bool{"Service API": true, "Release candidate": true, "Customer interviews": false}
	for _, n := range tt.visible {
		w, ok := want[n.Label]
		if !ok {
			continue
		}
		if got := tt.cellFor(n, tt.TimelineCol).(*GanttBar).Critical; got != w {
			t.Errorf("%s critical = %v, want %v", n.Label, got, w)
		}
	}
}

func TestGanttFigureSubDayIsOnlyForTasksWithTimes(t *testing.T) {
	at := func(h, m int) *time.Time { return ganttPtr(time.Date(2026, 6, 3, h, m, 0, 0, time.UTC)) }
	timed := []*GanttTask{{ID: "a", Title: "A", Start: at(9, 0), End: at(10, 30)}, {ID: "b", Title: "B", Start: at(10, 30), End: at(10, 30)}}
	tt := ganttFigureAt(t, timed, GanttFigureOptions{}, 640)
	if !tt.TimelineScale.SubDay {
		t.Fatal("a task with times left the chart whole-day")
	}
	if bar := tt.cellFor(tt.visible[0], 1).(*GanttBar); bar.LabelText != "09:00 – 10:30" || bar.Tip() != "A: Jun 3, 2026 09:00 – 10:30" {
		t.Errorf("timed bar label %q tip %q", bar.LabelText, bar.Tip())
	}
	if bar := tt.cellFor(tt.visible[1], 1).(*GanttBar); bar.Kind != GanttBarMilestone || bar.LabelText != "10:30" {
		t.Errorf("an instant is kind %d labelled %q", bar.Kind, bar.LabelText)
	}
	_, lower := tt.TimelineScale.HeaderTiers(0, tt.columnWidths()[1])
	if len(lower) == 0 || lower[0].Label[2] != ':' {
		t.Errorf("sub-day header cells = %v", lower)
	}

	whole := ganttFigureAt(t, ganttFigureTasks(), GanttFigureOptions{}, 640)
	if whole.TimelineScale.SubDay {
		t.Error("a whole-day figure went sub-day")
	}
	for _, n := range whole.visible {
		bar := whole.cellFor(n, 1).(*GanttBar)
		if bar.LabelText != "" {
			t.Errorf("%s: whole-day bar labelled %q", n.Label, bar.LabelText)
		}
		if bar.Tip() != "" && ganttHasClockText(bar.Tip()) {
			t.Errorf("%s: whole-day tip %q shows a time", n.Label, bar.Tip())
		}
	}
}

func ganttHasClockText(s string) bool {
	for i := 2; i < len(s); i++ {
		if s[i] == ':' && s[i-1] >= '0' && s[i-1] <= '9' && s[i-2] >= '0' && s[i-2] <= '9' {
			return true
		}
	}
	return false
}

func TestGanttFitScaleKeepsItsOtherOptions(t *testing.T) {
	useLightTheme(t)
	ex := &GanttExclusion{Weekends: true}
	s := NewGanttTimescale(ganttDayAt(2024, 6, 3), 10)
	s.Exclude, s.Tick, s.TickFormat = ex, GanttInterval{Count: 2, Unit: GanttUnitDay}, "Mon"
	s.Fit(ganttDayAt(2024, 6, 3), ganttDayAt(2024, 6, 20), 600)
	if s.Exclude != ex || s.Tick.Count != 2 || s.TickFormat != "Mon" {
		t.Error("Fit overwrote the scale's options")
	}
	if s.XFor(ganttDayAt(2024, 6, 3)) < 12 || s.XFor(ganttDayAt(2024, 6, 20)) > 600-12 {
		t.Errorf("no room for a milestone at the ends: %d..%d", s.XFor(ganttDayAt(2024, 6, 3)), s.XFor(ganttDayAt(2024, 6, 20)))
	}
	// A width or range it cannot fit leaves the scale alone.
	before := *s
	s.Fit(ganttDayAt(2024, 6, 20), ganttDayAt(2024, 6, 3), 600)
	s.Fit(ganttDayAt(2024, 6, 3), ganttDayAt(2024, 6, 20), 0)
	if s.Origin != before.Origin || s.PixelsPerDay != before.PixelsPerDay {
		t.Error("an unfittable range moved the scale")
	}
}

func TestGanttFigureVariantIsRegistered(t *testing.T) {
	useLightTheme(t)
	v, ok := catalog.LookupVariant("Tree", "GanttFigure")
	if !ok || v.Name != "GanttFigure" {
		t.Fatalf("catalog.LookupVariant(\"Tree\", \"GanttFigure\") = %+v, %v; variants=%v", v, ok, catalog.Variants("Tree"))
	}
	got := catalog.Variants("Tree")
	found := false
	for _, n := range got {
		if n == "GanttFigure" {
			found = true
		}
	}
	if !found {
		t.Fatalf("catalog.Variants(\"Tree\") = %v, want contains GanttFigure", got)
	}
	tt := BuildGanttFigure("fig", ganttFigureTasks(), GanttFigureOptions{})
	if tt.Variant() != TreeGrid {
		t.Errorf("Variant = %v, want TreeGrid; variants=%v", tt.Variant(), catalog.Variants("Tree"))
	}
	if !tt.ReadOnly {
		t.Errorf("ReadOnly = %v, want true; variants=%v", tt.ReadOnly, catalog.Variants("Tree"))
	}
}
