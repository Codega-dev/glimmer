package inputs

import (
	"time"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/theme"
)

// GanttTaskSource serves tasks as rows of a tree, grid columns cols, with the
// positional work-breakdown codes and predecessor cells the Gantt Record
// contract carries. It is the in-memory source behind BuildGanttFigure.
func GanttTaskSource(tasks []*GanttTask, cols []TreeColumn) *SliceSource[*GanttTask] {
	index := map[string]string{}
	blockedBy := map[string][]string{}
	var walk func(list []*GanttTask, path []int)
	walk = func(list []*GanttTask, path []int) {
		for i, task := range list {
			p := append(append([]int(nil), path...), i)
			index[task.ID] = GanttWBSCode(p)
			for _, b := range task.Blocks {
				blockedBy[b] = append(blockedBy[b], task.ID)
			}
			walk(task.Children, p)
		}
	}
	walk(tasks, nil)
	return &SliceSource[*GanttTask]{
		Items: tasks,
		Cols:  cols,
		Key:   func(t *GanttTask) RowKey { return RowKey(t.ID) },
		Row: func(task *GanttTask) Row {
			r := GanttRow(task, index[task.ID], index)
			if bb := blockedBy[task.ID]; len(bb) > 0 {
				r.Record[GanttRecordBlockedBy] = append([]string(nil), bb...)
				r.Record["predecessors"] = GanttPredecessors(bb, index)
				r.Texts[5] = r.Record["predecessors"].(string)
			}
			return r
		},
		Kids: func(t *GanttTask) []*GanttTask { return t.Children },
	}
}

// GanttFigureOptions is what a Gantt figure shows beyond its tasks. The zero
// value is a plain chart: the task list beside bars, no lines, no shading.
type GanttFigureOptions struct {
	// NameTitle heads the task column; empty reads "Task".
	NameTitle string

	// Exclude shades the days it names.
	Exclude *GanttExclusion

	// Tick and TickFormat fix the header's cell interval and label layout.
	Tick       GanttInterval
	TickFormat string
	// TickLabel writes the header labels itself and wins over TickFormat; see
	// GanttTimescale.TickLabel.
	TickLabel func(t time.Time) string

	// Markers are vertical lines at a date, with an optional label.
	Markers []GanttMarker

	// ShowToday draws the today line at Today, or at the clock's date when
	// Today is zero.
	ShowToday bool
	Today     time.Time
	// TodayColor, TodayWidth and TodaySolid dress the today line: the warning
	// tone, one pixel, dashed by default.
	TodayColor theme.ColorValue
	TodayWidth float64
	TodaySolid bool

	// WeekStartsOn is the day week cells begin on; nil is Monday.
	WeekStartsOn *time.Weekday

	// Cover lists dates the timeline must reach beyond the tasks' own range,
	// such as a marker's: the range grows to take them in.
	Cover []time.Time

	// BottomAxis repeats the time axis under the rows.
	BottomAxis bool

	// CriticalTasks marks rows critical by ID.
	CriticalTasks map[RowKey]bool

	// Dependencies draws an arrow from each task to the tasks it blocks.
	Dependencies bool
}

// BuildGanttFigure builds the Tree for a Gantt chart shown as a figure: the
// GanttFigure variant, read-only, every row expanded, the timeline fitted to
// whatever width it is given, sized to its rows with no scrolling of its own.
//
// Sections are tasks with Children and draw as summary brackets over the dates
// the caller gives them; tasks draw as bars (milestones as diamonds when start
// equals end, rows without dates as nothing). A task with a time of day makes
// the chart a sub-day one: the header gains hour and minute cells, bars carry
// their times, and tooltips show them, while a chart of whole days reads
// exactly as the Gantt variant does. Bars carry no lateness mark: a figure is
// the same picture whenever it is drawn.
//
// A task's Look dresses its bar (active outlined, done filled with a check, both
// also on a milestone); Unplaced gives a row with no dates its mark and the
// reason on hover. The date range is the tasks' own, first start to last
// finish, widened to cover the dates in Cover; with no date at all the header
// stays blank. Subscribe to
// SubscribeRowClicked to follow a click on a task; the RowActivated carries the
// task's ID as its Key.
//
// **invariant:** the Tree is ReadOnly and reads no clock unless ShowToday is
// set with no Today.
func BuildGanttFigure(id string, tasks []*GanttTask, o GanttFigureOptions) *Tree {
	tt := NewTree(id)
	tt.OverflowX = OverflowVisible // a figure has no scrolling of its own
	tt.OverflowY = OverflowVisible // a figure has no scrolling of its own
	if err := catalog.ApplyVariant(tt, "Tree", "GanttFigure"); err != nil {
		panic(err)
	}
	tk := theme.Active().Tokens
	title := o.NameTitle
	if title == "" {
		title = "Task"
	}
	// Names and bars share the width 2:3, each never narrower than a legible
	// column: a narrow figure wraps its names and shortens its bars instead of
	// scrolling.
	cols := []TreeColumn{{
		Title: title, Field: GanttRecordTitle, ValueKind: "string",
		Sizing: ColumnStretch, Flex: 2, MinWidth: tk.Space(ganttFigureNameMinUnits),
	}}
	src := GanttTaskSource(tasks, cols)
	rowOf := src.Row
	src.Row = func(t *GanttTask) Row {
		r := rowOf(t)
		r.Texts = []string{t.Title}
		return r
	}
	tt.SetSource(src)

	start, end, dated, timed := ganttTaskRange(tasks)
	for _, c := range o.Cover {
		if !dated || c.Before(start) {
			start = c
		}
		if !dated || c.After(end) {
			end = c
		}
		dated = true
		timed = timed || GanttHasTime(c)
	}
	scale := NewGanttTimescale(start, 1)
	scale.SubDay = timed
	if timed {
		scale.Origin = start
	}
	scale.Tick, scale.TickFormat, scale.TickLabel, scale.Exclude = o.Tick, o.TickFormat, o.TickLabel, o.Exclude
	scale.WeekStartsOn = o.WeekStartsOn
	scale.NoHeader = !dated
	tt.SetColumns(append(append([]TreeColumn(nil), tt.Columns()...), TreeColumn{
		Title: "Timeline", Sizing: ColumnStretch, Flex: 3, MinWidth: tk.Space(ganttFigureTimelineMinUnits),
	}))
	gridCols := len(tt.Columns()) - 1
	tt.TimelineScale, tt.TimelineCol = scale, gridCols
	tt.SetFrozenCols(gridCols)
	tt.CellFor = func(node *TreeNode, col int) core.Widget {
		if col == tt.TimelineCol {
			return GanttCellFor(tt, node)
		}
		return tt.defaultCellFor(node, col)
	}
	if dated {
		tt.TimelineFit = &GanttFit{Start: start, End: end}
	}
	cfg := &GanttOverlayConfig{
		ShowToday: o.ShowToday, Today: o.Today,
		TodayColor: o.TodayColor, TodayWidth: o.TodayWidth, TodaySolid: o.TodaySolid,
		BottomAxis: o.BottomAxis,
		Markers:    o.Markers, CriticalTasks: o.CriticalTasks,
		HideLate: true, Tips: true, Labels: GanttLabelTimes,
	}
	if o.Dependencies {
		cfg.Edges = ganttEdgesOf(tasks)
	}
	tt.GanttOverlay = cfg
	expandAllRows(tt, tasks)
	return tt
}

// Figure column floors, in Space units: enough for a short word per line of a
// name, and for a timeline that still shows a bar.
const (
	ganttFigureNameMinUnits     = 22
	ganttFigureTimelineMinUnits = 16
)

// expandAllRows opens every section, outermost first, so a figure shows all its
// rows.
func expandAllRows(tt *Tree, tasks []*GanttTask) {
	for _, t := range tasks {
		if len(t.Children) == 0 {
			continue
		}
		tt.ExpandKey(RowKey(t.ID))
		expandAllRows(tt, t.Children)
	}
}

// ganttTaskRange is the first start and last finish over the dated tasks, and
// whether any task has a time of day.
func ganttTaskRange(tasks []*GanttTask) (start, end time.Time, dated, timed bool) {
	var walk func(list []*GanttTask)
	walk = func(list []*GanttTask) {
		for _, t := range list {
			if t.Start != nil && t.End != nil {
				if !dated || t.Start.Before(start) {
					start = *t.Start
				}
				if !dated || t.End.After(end) {
					end = *t.End
				}
				dated = true
				if GanttTaskHasTime(*t.Start, *t.End) {
					timed = true
				}
			}
			walk(t.Children)
		}
	}
	walk(tasks)
	return start, end, dated, timed
}

// ganttEdgesOf lists a blocks arrow for every dependency among tasks.
func ganttEdgesOf(tasks []*GanttTask) []GanttEdge {
	var edges []GanttEdge
	var walk func(list []*GanttTask)
	walk = func(list []*GanttTask) {
		for _, t := range list {
			for _, b := range t.Blocks {
				edges = append(edges, GanttEdge{From: RowKey(t.ID), To: RowKey(b)})
			}
			walk(t.Children)
		}
	}
	walk(tasks)
	return edges
}
