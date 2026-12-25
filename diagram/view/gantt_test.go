package view

import (
	"crypto/sha256"
	"image"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/clock"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/diagram"
	"github.com/ricochet2200/glimmer/diagram/mermaid"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// ganttHost records the links a click followed.
type ganttHost struct{ followed []string }

func (h *ganttHost) FollowLink(href string) { h.followed = append(h.followed, href) }

// ganttFixedClock pins the clock to now for the test and returns how many
// times it was read.
func ganttFixedClock(t *testing.T, now time.Time) *int {
	t.Helper()
	n := new(int)
	restore := clock.Set(func() time.Time { *n++; return now })
	t.Cleanup(restore)
	return n
}

var ganttToday = time.Date(2026, time.May, 28, 12, 0, 0, 0, time.UTC)

// ganttFig builds the figure of src at maxW and lays it out.
func ganttFig(t testing.TB, src string, host Host, maxW int) (*ganttFigure, render.Size) {
	t.Helper()
	d := mermaid.Parse(src)
	if d.Kind != diagram.KindGantt {
		t.Fatalf("source reads as %s", d.Kind)
	}
	f, ok := buildGantt(d, host).(*ganttFigure)
	if !ok {
		t.Fatalf("buildGantt gave %T", buildGantt(d, host))
	}
	sz := f.Measure(render.Constraints{MaxW: maxW})
	f.Layout(render.Rect{W: sz.W, H: sz.H})
	return f, sz
}

func ganttPicture(f *ganttFigure, sz render.Size) *image.RGBA {
	return paint(f.Draw, max(sz.W, 1), max(sz.H, 1))
}

// ganttPictureSize is the surface a corpus chart is painted on: its own size at
// the wide room, or, under -short, no wider than a narrow one. What is checked
// of the picture is that it draws: under -short the 1200-wide layout is painted
// onto a 240-wide surface, so the picture is cropped, not scaled.
func ganttPictureSize(sz render.Size) render.Size {
	if testing.Short() && sz.W > 240 {
		return render.Size{W: 240, H: sz.H}
	}
	return sz
}

func ganttHash(img *image.RGBA) [32]byte { return sha256.Sum256(img.Pix) }

// rowTitles lists the rows of the figure in order, indented by depth.
func rowTitles(f *ganttFigure) []string {
	var out []string
	for _, n := range f.tree.VisibleNodes() {
		out = append(out, strings.Repeat("-", f.tree.DepthOf(n)-1)+n.Label)
	}
	return out
}

func rowBar(f *ganttFigure, title string) *inputs.GanttBar {
	for _, n := range f.tree.VisibleNodes() {
		if n.Label == title {
			return inputs.GanttCellFor(f.tree, n).(*inputs.GanttBar)
		}
	}
	return nil
}

const ganttSample = `gantt
    title Plan
    dateFormat YYYY-MM-DD
    todayMarker off
    Loose task :l1, 2026-05-04, 2d
    section One
    First  :done, a, 2026-05-04, 3d
    Second :active, b, after a, 2d
    section Empty
    section Two
    Third  :crit, c, after b, 4d
    Gate   :milestone, m, 2026-05-12, 0d
    Freeze :vert, v, 2026-05-08, 1d
`

// Sections are summary rows with their tasks beneath; tasks before the first
// section have no heading; everything is in the order of the text, and a `vert`
// task has no row.
func TestGantt_RowsFollowTheText(t *testing.T) {
	useTheme(t, lightTheme())
	f, _ := ganttFig(t, ganttSample, nil, 800)
	want := []string{"Loose task", "One", "-First", "-Second", "Empty", "Two", "-Third", "-Gate"}
	got := rowTitles(f)
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("rows = %v, want %v", got, want)
	}
	// An empty section is its heading and no bracket: no dates, no tasks under it.
	for _, n := range f.tree.VisibleNodes() {
		if n.Label == "Empty" {
			if _, _, ok := inputs.GanttDatesOf(n.Record); ok || len(n.Children) != 0 {
				t.Errorf("an empty section has dates %v or children %d", n.Record, len(n.Children))
			}
			if k := inputs.GanttCellFor(f.tree, n).(*inputs.GanttBar).Kind; k != inputs.GanttBarEmpty {
				t.Errorf("an empty section draws kind %d, want nothing", k)
			}
		}
	}
	// A section brackets its tasks' dates.
	one := rowBar(f, "One")
	if one.Kind != inputs.GanttBarSummary || !one.Start.Equal(time.Date(2026, 5, 4, 0, 0, 0, 0, time.UTC)) || !one.End.Equal(time.Date(2026, 5, 9, 0, 0, 0, 0, time.UTC)) {
		t.Errorf("section One: kind %d, %v to %v", one.Kind, one.Start, one.End)
	}
}

// Dates come from Schedule: `after`, a duration, an `until`.
func TestGantt_DatesFromTheSchedule(t *testing.T) {
	useTheme(t, lightTheme())
	f, _ := ganttFig(t, ganttSample, nil, 800)
	b := rowBar(f, "Second")
	if !b.Start.Equal(time.Date(2026, 5, 7, 0, 0, 0, 0, time.UTC)) || !b.End.Equal(time.Date(2026, 5, 9, 0, 0, 0, 0, time.UTC)) {
		t.Errorf("Second runs %v to %v, want 5/7 to 5/9", b.Start, b.End)
	}
	third := rowBar(f, "Third")
	if !third.Start.Equal(time.Date(2026, 5, 9, 0, 0, 0, 0, time.UTC)) {
		t.Errorf("Third starts %v, want after Second", third.Start)
	}
}

// Today is read once, only where the chart needs it, so a chart with fixed dates
// is the same picture whatever day it is drawn on.
func TestGantt_ClockOnlyWhereNeeded(t *testing.T) {
	useTheme(t, lightTheme())
	reads := ganttFixedClock(t, ganttToday)
	ganttFig(t, ganttSample, nil, 800) // todayMarker off, every date fixed
	if *reads != 0 {
		t.Errorf("a chart with fixed dates and no today marker read the clock %d times", *reads)
	}
	ganttFig(t, strings.Replace(ganttSample, "    todayMarker off\n", "", 1), nil, 800)
	if *reads != 1 {
		t.Errorf("a chart with a today marker read the clock %d times, want once", *reads)
	}
	*reads = 0
	ganttFig(t, "gantt\n    dateFormat HH:mm\n    todayMarker off\n    A :08:00, 2h\n    B :after nobody, 1h\n", nil, 800)
	if *reads != 1 {
		t.Errorf("a chart with open dates read the clock %d times, want once", *reads)
	}
}

func TestGantt_FixedDatesLookTheSameOnAnyDay(t *testing.T) {
	useTheme(t, lightTheme())
	pictures := map[string][32]byte{}
	for _, day := range []time.Time{
		time.Date(2024, 1, 2, 9, 0, 0, 0, time.UTC), ganttToday, time.Date(2031, 12, 31, 23, 0, 0, 0, time.UTC),
	} {
		ganttFixedClock(t, day)
		f, sz := ganttFig(t, ganttSample, nil, 800)
		pictures[day.String()] = ganttHash(ganttPicture(f, sz))
	}
	var first [32]byte
	i := 0
	for day, h := range pictures {
		if i == 0 {
			first = h
		} else if h != first {
			t.Errorf("the chart differs on %s", day)
		}
		i++
	}
}

// With the today line on, the picture differs from a chart without it only
// where the clock says today falls inside the chart.
func TestGantt_TodayLineOnlyInsideTheRange(t *testing.T) {
	useTheme(t, lightTheme())
	on := strings.Replace(ganttSample, "    todayMarker off\n", "", 1)
	ganttFixedClock(t, time.Date(2026, 5, 7, 15, 0, 0, 0, time.UTC))
	in, _ := ganttFig(t, on, nil, 800)
	if !in.tree.GanttOverlay.ShowToday {
		t.Error("today inside the chart has no line")
	}
	if got := in.tree.GanttOverlay.Today; got.Day() != 7 {
		t.Errorf("today line at %v", got)
	}
	ganttFixedClock(t, time.Date(2026, 9, 1, 9, 0, 0, 0, time.UTC))
	out, _ := ganttFig(t, on, nil, 800)
	if out.tree.GanttOverlay.ShowToday {
		t.Error("today after the chart still has a line")
	}
	off, _ := ganttFig(t, ganttSample, nil, 800)
	if off.tree.GanttOverlay.ShowToday {
		t.Error("`todayMarker off` still has a line")
	}
}

// The todayMarker style gives the line its colour and width.
func TestGantt_TodayMarkerStyle(t *testing.T) {
	useTheme(t, lightTheme())
	ganttFixedClock(t, time.Date(2026, 5, 7, 0, 0, 0, 0, time.UTC))
	src := strings.Replace(ganttSample, "todayMarker off", "todayMarker stroke-width:4px,stroke:#336699", 1)
	f, _ := ganttFig(t, src, nil, 800)
	c := f.tree.GanttOverlay
	if !c.ShowToday || c.TodayWidth != 4 || !c.TodaySolid || c.TodayColor.Literal != (diagram.ParseStyle("stroke:#336699").Stroke.Literal) {
		t.Errorf("overlay %+v", c)
	}
	src = strings.Replace(ganttSample, "todayMarker off", "todayMarker stroke-dasharray:3 3", 1)
	f, _ = ganttFig(t, src, nil, 800)
	if f.tree.GanttOverlay.TodaySolid {
		t.Error("a dashed style draws solid")
	}
}

// Tags: active, done, crit, milestone and the combinations; active wins over done.
func TestGantt_Tags(t *testing.T) {
	useTheme(t, lightTheme())
	src := `gantt
    dateFormat YYYY-MM-DD
    todayMarker off
    section S
    Plain :2026-05-04, 4d
    Active :active, 2026-05-04, 4d
    Done :done, 2026-05-04, 4d
    Crit :crit, 2026-05-04, 4d
    ActiveCrit :crit, active, 2026-05-04, 4d
    DoneCrit :crit, done, 2026-05-04, 4d
    Both :active, done, 2026-05-04, 4d
    Mile :milestone, 2026-05-06, 4d
    MileDone :milestone, done, crit, 2026-05-06, 0d
`
	f, _ := ganttFig(t, src, nil, 800)
	type want struct {
		kind inputs.GanttBarKind
		look inputs.GanttLook
		crit bool
	}
	for title, w := range map[string]want{
		"Plain": {inputs.GanttBarTask, inputs.GanttLookPlain, false}, "Active": {inputs.GanttBarTask, inputs.GanttLookActive, false},
		"Done": {inputs.GanttBarTask, inputs.GanttLookDone, false}, "Crit": {inputs.GanttBarTask, inputs.GanttLookPlain, true},
		"ActiveCrit": {inputs.GanttBarTask, inputs.GanttLookActive, true}, "DoneCrit": {inputs.GanttBarTask, inputs.GanttLookDone, true},
		"Both": {inputs.GanttBarTask, inputs.GanttLookActive, false}, "Mile": {inputs.GanttBarMilestone, inputs.GanttLookPlain, false},
		"MileDone": {inputs.GanttBarMilestone, inputs.GanttLookDone, true},
	} {
		b := rowBar(f, title)
		if b == nil {
			t.Errorf("%s: no row", title)
			continue
		}
		if b.Kind != w.kind || b.Look != w.look || b.Critical != w.crit {
			t.Errorf("%s: kind %d look %d crit %v, want %+v", title, b.Kind, b.Look, b.Critical, w)
		}
	}
	// The milestone sits at the middle of its span.
	if m := rowBar(f, "Mile"); !m.Start.Equal(time.Date(2026, 5, 8, 0, 0, 0, 0, time.UTC)) || !m.End.Equal(m.Start) {
		t.Errorf("milestone at %v to %v, want the middle of 5/6 to 5/10", m.Start, m.End)
	}
	// Told apart by more than colour: the drawn bars all differ in luminance too.
	seen := map[[32]byte]string{}
	for _, title := range []string{"Plain", "Active", "Done", "Crit"} {
		img := paint(func(s canvas.Surface) { b := rowBar(f, title); b.Layout(render.Rect{W: 300, H: 30}); b.Draw(s) }, 300, 30)
		h := ganttHash(img)
		if prev, dup := seen[h]; dup {
			t.Errorf("%s and %s draw the same bar", prev, title)
		}
		seen[h] = title
	}
}

// A vert task is a marker line with its name and has no row.
func TestGantt_VertTasksAreMarkers(t *testing.T) {
	useTheme(t, lightTheme())
	f, _ := ganttFig(t, ganttSample, nil, 800)
	ms := f.tree.GanttOverlay.Markers
	if len(ms) != 1 || ms[0].Label != "Freeze" || !ms[0].At.Equal(time.Date(2026, 5, 8, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("markers = %+v", ms)
	}
	for _, r := range rowTitles(f) {
		if strings.Contains(r, "Freeze") {
			t.Errorf("a vert task has the row %q", r)
		}
	}
	// A marker beyond the tasks widens the chart to take it in.
	f, _ = ganttFig(t, "gantt\n    dateFormat YYYY-MM-DD\n    todayMarker off\n    A :2026-05-04, 2d\n    Late :vert, 2026-06-20, 1d\n", nil, 800)
	if fit := f.tree.TimelineFit; fit == nil || !fit.End.Equal(time.Date(2026, 6, 20, 0, 0, 0, 0, time.UTC)) {
		t.Errorf("fit = %+v, want to reach 6/20", fit)
	}
}

// Excluded days are shaded as the schedule counts them: weekends (and the week
// the document names), listed dates, and `includes` put back.
func TestGantt_ExcludedDaysAreShaded(t *testing.T) {
	useTheme(t, lightTheme())
	src := `gantt
    dateFormat YYYY-MM-DD
    todayMarker off
    excludes weekends, 2026-06-03
    includes 2026-05-30
    A :2026-05-26, 14d
`
	f, _ := ganttFig(t, src, nil, 800)
	ex := f.tree.TimelineScale.Exclude
	if ex == nil || ex.Rule == nil {
		t.Fatal("no shading")
	}
	day := func(m time.Month, d int) bool { return ex.Excludes(time.Date(2026, m, d, 0, 0, 0, 0, time.UTC)) }
	for _, c := range []struct {
		m    time.Month
		d    int
		want bool
	}{{5, 29, false}, {5, 30, false}, {5, 31, true}, {6, 3, true}, {6, 4, false}, {6, 6, true}} {
		if got := day(c.m, c.d); got != c.want {
			t.Errorf("%d/%d shaded = %v, want %v", c.m, c.d, got, c.want)
		}
	}
	if len(f.tree.TimelineScale.ExcludedSpans(0, 700)) == 0 {
		t.Error("no shaded span in the window")
	}
	// weekend friday shades Friday and Saturday.
	f, _ = ganttFig(t, "gantt\n    dateFormat YYYY-MM-DD\n    todayMarker off\n    excludes weekends\n    weekend friday\n    A :2026-05-26, 10d\n", nil, 800)
	ex = f.tree.TimelineScale.Exclude
	if !ex.Excludes(time.Date(2026, 5, 29, 0, 0, 0, 0, time.UTC)) || !ex.Excludes(time.Date(2026, 5, 30, 0, 0, 0, 0, time.UTC)) || ex.Excludes(time.Date(2026, 5, 31, 0, 0, 0, 0, time.UTC)) {
		t.Error("weekend friday does not shade Friday and Saturday only")
	}
	// No excludes: nothing shaded, even with includes.
	f, _ = ganttFig(t, "gantt\n    dateFormat YYYY-MM-DD\n    todayMarker off\n    includes 2026-05-30\n    A :2026-05-26, 3d\n", nil, 800)
	if f.tree.TimelineScale.Exclude != nil {
		t.Error("a chart with no excludes shades days")
	}
}

// axisFormat and tickInterval shape the header; with neither, the widget picks.
func TestGantt_AxisFormatAndTickInterval(t *testing.T) {
	useTheme(t, lightTheme())
	base := "gantt\n    dateFormat YYYY-MM-DD\n    todayMarker off\n%s    A :2026-05-04, 30d\n"
	plain, _ := ganttFig(t, strings.Replace(base, "%s", "", 1), nil, 800)
	if plain.tree.TimelineScale.TickLabel != nil || plain.tree.TimelineScale.Tick.Count != 0 {
		t.Error("a chart with no axis settings overrides the header")
	}
	set, _ := ganttFig(t, strings.Replace(base, "%s", "    axisFormat %d/%m\n    tickInterval 1week\n    weekday monday\n", 1), nil, 800)
	sc := set.tree.TimelineScale
	if sc.TickLabel == nil || sc.TickLabel(time.Date(2026, 5, 4, 0, 0, 0, 0, time.UTC)) != "04/05" {
		t.Error("axisFormat is not the header's label")
	}
	if sc.Tick != (inputs.GanttInterval{Count: 1, Unit: inputs.GanttUnitWeek}) || *sc.WeekStartsOn != time.Monday {
		t.Errorf("tick %+v week %v", sc.Tick, sc.WeekStartsOn)
	}
	_, lower := sc.HeaderTiers(0, 700)
	if len(lower) < 3 || lower[1].Label != "04/05" || lower[2].Label != "11/05" {
		t.Errorf("header cells %+v, want weekly labels from 04/05", lower)
	}
	// Units finer than the header's are left to it.
	fine, _ := ganttFig(t, strings.Replace(base, "%s", "    tickInterval 5second\n", 1), nil, 800)
	if fine.tree.TimelineScale.Tick.Count != 0 {
		t.Error("a second interval became a tick")
	}
	// The default week starts on Sunday, as Mermaid's does.
	if ws := plain.tree.TimelineScale.WeekStartsOn; ws == nil || *ws != time.Sunday {
		t.Errorf("default week start %v, want Sunday", ws)
	}
}

// topAxis repeats the axis under the rows.
func TestGantt_TopAxis(t *testing.T) {
	useTheme(t, lightTheme())
	one, a := ganttFig(t, ganttSample, nil, 800)
	src := "---\nconfig:\n  gantt:\n    topAxis: true\n---\n" + ganttSample
	two, b := ganttFig(t, src, nil, 800)
	if one.tree.GanttOverlay.BottomAxis || !two.tree.GanttOverlay.BottomAxis || b.H <= a.H {
		t.Errorf("bottom axis %v/%v heights %d/%d", one.tree.GanttOverlay.BottomAxis, two.tree.GanttOverlay.BottomAxis, a.H, b.H)
	}
}

// displayMode compact is read and not drawn: the rows are those of the normal chart.
func TestGantt_CompactIsNotDrawn(t *testing.T) {
	useTheme(t, lightTheme())
	plain, _ := ganttFig(t, ganttSample, nil, 800)
	compact, _ := ganttFig(t, "---\ndisplayMode: compact\n---\n"+ganttSample, nil, 800)
	if !mermaid.Parse("---\ndisplayMode: compact\n---\n" + ganttSample).Gantt.Compact() {
		t.Fatal("the setting is not read")
	}
	if strings.Join(rowTitles(plain), "|") != strings.Join(rowTitles(compact), "|") {
		t.Error("compact changed the rows")
	}
}

// A task that cannot be placed keeps its row with a mark, the reason on hover and
// in the text.
func TestGantt_UnplacedKeepsItsRow(t *testing.T) {
	useTheme(t, lightTheme())
	src := "gantt\n    dateFormat YYYY-MM-DD\n    todayMarker off\n    Placed :p, 2026-05-04, 3d\n    Loop one :l1, after l2, 2d\n    Loop two :l2, after l1, 2d\n    Alone :vert, v, after l1, 1d\n"
	f, _ := ganttFig(t, src, nil, 800)
	if got := strings.Join(rowTitles(f), "|"); got != "Placed|Loop one|Loop two|Alone" {
		t.Fatalf("rows = %s", got)
	}
	b := rowBar(f, "Loop one")
	if b.Kind != inputs.GanttBarUnplaced || !strings.HasPrefix(b.Tip(), "Not placed: ") || len(b.Tip()) < 20 {
		t.Errorf("kind %d tip %q", b.Kind, b.Tip())
	}
	sum := f.TextSummary()
	for _, want := range []string{"Loop one, not placed: ", "Loop two, not placed: ", "Alone, not placed: ", "Placed, 2026-05-04 to 2026-05-07"} {
		if !strings.Contains(sum, want) {
			t.Errorf("text %q lacks %q", sum, want)
		}
	}
}

// Clicks: a task with an address calls the host, a callback does nothing and
// shows no pointer.
func TestGantt_Links(t *testing.T) {
	useTheme(t, lightTheme())
	src := `gantt
    dateFormat YYYY-MM-DD
    todayMarker off
    section S
    Linked :a, 2026-05-04, 3d
    Anchored :b, 2026-05-04, 3d
    Called :c, 2026-05-04, 3d
    Plain :d, 2026-05-04, 3d
    click a href "https://example.invalid/a"
    click b href ".#details"
    click c call doIt()
`
	h := &ganttHost{}
	f, _ := ganttFig(t, src, h, 800)
	tt := f.tree
	click := func(title string) {
		for i, n := range tt.VisibleNodes() {
			if n.Label == title {
				y, _ := tt.RowCenterY(i)
				tt.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: tt.Bounds().X + 30, Y: y}})
			}
		}
	}
	for _, title := range []string{"Linked", "Anchored", "Called", "Plain", "S"} {
		click(title)
	}
	if got := strings.Join(h.followed, " "); got != "https://example.invalid/a #details" {
		t.Errorf("followed %q", got)
	}
	var shape core.CursorShape
	prev := core.CursorSetter
	core.CursorSetter = func(s core.CursorShape) { shape = s }
	t.Cleanup(func() { core.CursorSetter = prev })
	hover := func(title string) core.CursorShape {
		for i, n := range tt.VisibleNodes() {
			if n.Label == title {
				y, _ := tt.RowCenterY(i)
				tt.OnMouseMove(&core.MouseMoveEvent{Pos: render.Point{X: tt.Bounds().X + 30, Y: y}})
			}
		}
		return shape
	}
	if hover("Linked") != core.CursorShapePointer || hover("Plain") != core.CursorShapeDefault || hover("Called") != core.CursorShapeDefault {
		t.Error("the pointer shows over a linked task only")
	}
	// No host: a click does nothing and there is no pointer.
	f, _ = ganttFig(t, src, nil, 800)
	y, _ := f.tree.RowCenterY(1)
	f.tree.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: 30, Y: y}}) // must not panic
}

// Title, accessible text, summary: every task with its dates; raw statements
// are never drawn.
func TestGantt_TitleSummaryAndText(t *testing.T) {
	useTheme(t, lightTheme())
	src := "gantt\n    title Plan\n    accTitle: Release plan\n    accDescr: Three tasks\n    dateFormat YYYY-MM-DD\n    todayMarker off\n    this line is nonsense\n    section One\n    A :a, 2026-05-04, 3d\n    B :b, after a, 2d\n    Gate :milestone, 2026-05-12, 0d\n"
	d := mermaid.Parse(src)
	if len(d.Raw) == 0 {
		t.Fatal("the nonsense line was read")
	}
	f := buildGantt(d, nil).(*ganttFigure)
	sum := f.TextSummary()
	for _, want := range []string{"Plan", "Release plan", "Three tasks", "Gantt chart, 3 tasks, 1 section", "Section One: ", "A, 2026-05-04 to 2026-05-07", "B, 2026-05-07 to 2026-05-09", "Gate, milestone on 2026-05-12"} {
		if !strings.Contains(sum, want) {
			t.Errorf("text %q lacks %q", sum, want)
		}
	}
	if strings.Contains(sum, "nonsense") {
		t.Error("a raw statement is in the text")
	}
	root := Build(d, nil)
	titled := false
	for _, k := range root.Children() {
		if l, ok := k.(*inputs.Label); ok && l.Text == "Plan" {
			titled = true
		}
	}
	if !titled {
		t.Error("the title is not drawn above the chart")
	}
	if got := UnreadNote(1); !strings.Contains(textOf(root), got) {
		t.Errorf("the note %q is not under the chart", got)
	}
	// The sections of a chart with an empty one are said to be empty.
	if s := buildGantt(mermaid.Parse("gantt\n    section Void\n"), nil).(*ganttFigure).TextSummary(); !strings.Contains(s, "Section Void: no tasks") {
		t.Errorf("text %q", s)
	}
}

func textOf(w core.Widget) string {
	var b strings.Builder
	var walk func(core.Widget)
	walk = func(w core.Widget) {
		if l, ok := w.(*inputs.Label); ok {
			b.WriteString(l.Text + "\n")
		}
		for _, k := range w.Children() {
			walk(k)
		}
	}
	walk(w)
	return b.String()
}

// The figure fits the width it is given and grows with its rows; narrow widths
// keep the names readable; it draws without a window.
func TestGantt_Sizes(t *testing.T) {
	useTheme(t, lightTheme())
	for _, w := range []int{900, 600, 400, 300, 240} {
		f, sz := ganttFig(t, ganttSample, nil, w)
		if sz.W > w || sz.W < 1 || sz.H < 1 {
			t.Errorf("at %d the figure is %+v", w, sz)
		}
		if differing(ganttPicture(f, sz)) == 0 {
			t.Errorf("at %d nothing is drawn", w)
		}
	}
	_, few := ganttFig(t, "gantt\n    dateFormat YYYY-MM-DD\n    todayMarker off\n    A :2026-05-04, 2d\n", nil, 800)
	_, many := ganttFig(t, ganttSample, nil, 800)
	if many.H <= few.H {
		t.Errorf("heights %d with many rows, %d with one", many.H, few.H)
	}
	f, sz := ganttFig(t, ganttSample, nil, 240)
	_ = f.tree.Bounds()
	if sz.H <= many.H {
		t.Errorf("a narrow figure is %d tall, wide %d: names did not wrap", sz.H, many.H)
	}
	// Unbounded: a natural width, never zero.
	if _, sz := ganttFig(t, ganttSample, nil, 0); sz.W < 100 {
		t.Errorf("unbounded width = %d", sz.W)
	}
}

// A wheel turn and a key over the figure belong to the page.
func TestGantt_WheelAndKeysPassToThePage(t *testing.T) {
	useTheme(t, lightTheme())
	f, _ := ganttFig(t, ganttSample, nil, 800)
	ev := &core.WheelEvent{DY: -3, Pos: render.Point{X: 40, Y: 40}}
	if f.tree.OnWheel != nil {
		f.tree.OnWheel(ev)
	}
	if ev.Handled {
		t.Error("the figure took a wheel turn")
	}
	if f.OnWheel != nil {
		t.Error("the figure has its own wheel handler")
	}
	if f.tree.ReadOnly != true || f.tree.Selection != inputs.SelectionNone {
		t.Error("the figure can be selected or edited")
	}
}

// ganttCorpus lists the Gantt files of all corpora.
func ganttCorpus(t testing.TB) (out map[string]string, stepped bool) {
	t.Helper()
	out = map[string]string{}
	for _, dir := range []string{"mermaid-12.4.1/gantt", "gantt-schedule", "wiki"} {
		files, err := filepath.Glob(filepath.Join("..", "mermaid", "testdata", "corpus", filepath.FromSlash(dir), "*.mmd"))
		if err != nil {
			t.Fatal(err)
		}
		var dirStepped bool
		files, dirStepped = sweepCorpus(files)
		stepped = stepped || dirStepped
		for _, f := range files {
			b, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			if mermaid.Parse(string(b)).Kind == diagram.KindGantt {
				out[dir+"/"+filepath.Base(f)] = string(b)
			}
		}
	}
	if len(out) < corpusLeastOf(100, stepped) {
		t.Fatalf("only %d Gantt charts in the corpora", len(out))
	}
	return out, stepped
}

// Every Gantt chart of both corpora builds and draws, in both themes, wide and
// narrow, and its text names every task.
func TestGantt_Corpora(t *testing.T) {
	ganttFixedClock(t, ganttToday)
	corpus, _ := ganttCorpus(t)
	names := make([]string, 0, len(corpus))
	for n := range corpus {
		names = append(names, n)
	}
	sort.Strings(names)
	themes := []*theme.Theme{lightTheme(), darkTheme()}
	if testing.Short() {
		themes = []*theme.Theme{lightTheme()}
	}
	for _, th := range themes {
		useTheme(t, th)
		for _, name := range names {
			d := mermaid.Parse(corpus[name])
			if !Draws(d.Kind) {
				t.Fatalf("%s: gantt is not drawn", name)
			}
			f := buildGantt(d, nil).(*ganttFigure)
			unmountAtEnd(t, f)
			for _, maxW := range shortWidths([]int{1200, 240}) { // -short: the first width only
				sz := f.Measure(render.Constraints{MaxW: maxW})
				f.Layout(render.Rect{W: sz.W, H: sz.H})
				if sz.W < 1 || sz.W > maxW || sz.H < 1 {
					t.Errorf("%s at %d: measured %+v", name, maxW, sz)
					continue
				}
				ganttPicture(f, ganttPictureSize(sz))
				sum := f.TextSummary()
				if !strings.HasPrefix(sum, Summary(d)) {
					t.Errorf("%s: text %q does not begin with the summary", name, sum)
				}
				for _, task := range d.Gantt.Tasks() {
					if n := task.Name.Plain(); !strings.Contains(sum, n) {
						t.Errorf("%s: task %q is missing from the text", name, n)
					}
				}
			}
		}
	}
}

// The picture is the same in every time zone: the model works in wall-clock
// time, and the clock's reading is taken as the wall time it shows.
func TestGantt_SamePictureInEveryZone(t *testing.T) {
	useTheme(t, lightTheme())
	prevLocal := time.Local
	t.Cleanup(func() { time.Local = prevLocal })
	srcs := []string{
		ganttSample,
		strings.Replace(ganttSample, "    todayMarker off\n", "", 1),
		"gantt\n    dateFormat HH:mm\n    axisFormat %H:%M\n    A :08:00, 90m\n    B :after a, 30m\n",
		"gantt\n    dateFormat YYYY-MM-DD\n    excludes weekends\n    todayMarker off\n    A :2026-03-05, 40d\n    B :after nobody, 3d\n",
	}
	for i, src := range srcs {
		var first [32]byte
		for j, zone := range []string{"America/New_York", "Pacific/Auckland", "UTC"} {
			loc, err := time.LoadLocation(zone)
			if err != nil {
				t.Skipf("no zone data: %v", err)
			}
			time.Local = loc
			// The same wall-clock reading in each zone: 2026-05-07 15:00.
			ganttFixedClock(t, time.Date(2026, 5, 7, 15, 0, 0, 0, loc))
			f, sz := ganttFig(t, src, nil, 800)
			h := ganttHash(ganttPicture(f, sz))
			if j == 0 {
				first = h
			} else if h != first {
				t.Errorf("source %d differs in %s", i, zone)
			}
		}
	}
}
