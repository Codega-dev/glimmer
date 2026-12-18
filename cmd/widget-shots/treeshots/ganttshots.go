package treeshots

import (
	"time"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/scenes"
)

// The Gantt shots register straight with the scenes registry, like
// tree-empty-state, rather than through All(): TestTreeVariants names every
// All() shot, and these are specimens of the Gantt options, not of a variant.
// Every date is fixed, so no shot reads the clock.
func init() {
	for _, s := range ganttShots() {
		s := s
		scenes.Register(s.Name, s.W, s.H, func() core.Widget { return savedOverlayTree{s.Make()} })
	}
}

func ganttAt(y int, m time.Month, d, h, min int) *time.Time {
	t := time.Date(y, m, d, h, min, 0, 0, time.UTC)
	return &t
}

func ganttDays(m time.Month, from, to int) (*time.Time, *time.Time) {
	return ganttAt(2026, m, from, 0, 0), ganttAt(2026, m, to, 0, 0)
}

// ganttShots lists the Gantt specimens, all on the 660x420 canvas the Tree
// family shares. The wide figure takes the canvas's width; the narrow one is
// held to a phone column by a width hint.
func ganttShots() []Shot {
	return []Shot{
		{
			Name: "tree-gantt-sub-day", W: 660, H: 420,
			Desc:   "A Gantt figure of one release day: tasks with times of day, a section bracket, a milestone, and a today line given by date.",
			Expect: "The header has hour cells (every 3 hours or finer) under the day name. Bars carry their times (\"08:00 – 10:15\") and the milestone its time; the Morning section's bracket spans its tasks; a dashed line marks 11:00.",
			Make:   ganttSubDay,
		},
		{
			Name: "tree-gantt-excluded-days", W: 660, H: 420,
			Desc:   "A Gantt figure over five weeks with weekends and one listed holiday excluded.",
			Expect: "Light bands run the full height of the timeline over every Saturday and Sunday and over the 19th; bars cross the bands unchanged; the header is unshaded.",
			Make:   ganttExcluded,
		},
		{
			Name: "tree-gantt-markers", W: 660, H: 420,
			Desc:   "A Gantt figure with two labelled vertical markers, a today line, and a fixed weekly tick with a caller's label format.",
			Expect: "Two solid marker lines with their labels on chips at the top of the body, a dashed today line, and header cells one week wide labelled like \"Jun 8\".",
			Make:   ganttMarkers,
		},
		{
			Name: "tree-gantt-critical", W: 660, H: 420,
			Desc:   "The editable Gantt layout (SetupGantt) with a computed critical path plus one task the caller marked critical.",
			Expect: "The chain Design, Build, Launch and its arrows paint in the error tone; Docs, marked critical by the caller, does too although nothing depends on it; Research stays in the primary tone.",
			Make:   ganttCritical,
		},
		{
			Name: "tree-gantt-figure-wide", W: 660, H: 420,
			Desc:   "A read-only Gantt figure at the canvas width: sections, tasks, a milestone, critical tasks, excluded weekends, a marker and a today line.",
			Expect: "Names on the left, bars on the right, no carets, no selection; the figure is as tall as its rows and fills the width.",
			Make:   func() *inputs.Tree { return ganttFigure("tree-gantt-figure-wide", 0) },
		},
		{
			Name: "tree-gantt-figure-narrow", W: 660, H: 420,
			Desc:   "The same read-only Gantt figure held to 320 px.",
			Expect: "Names wrap onto more lines instead of being cut, the timeline shortens, nothing scrolls.",
			Make:   func() *inputs.Tree { return ganttFigure("tree-gantt-figure-narrow", 320) },
		},
	}
}

func ganttSubDay() *inputs.Tree {
	day := func(h, m int) *time.Time { return ganttAt(2026, time.June, 3, h, m) }
	tasks := []*inputs.GanttTask{
		{ID: "morning", Title: "Morning", Start: day(8, 0), End: day(12, 30), Children: []*inputs.GanttTask{
			{ID: "build", Title: "Build", Start: day(8, 0), End: day(10, 15), StateType: inputs.GanttStateDone},
			{ID: "smoke", Title: "Smoke test", Start: day(10, 15), End: day(10, 45), StateType: inputs.GanttStateInProgress},
			{ID: "review", Title: "Review", Start: day(10, 45), End: day(12, 30)},
		}},
		{ID: "afternoon", Title: "Afternoon", Start: day(13, 0), End: day(16, 30), Children: []*inputs.GanttTask{
			{ID: "deploy", Title: "Deploy", Start: day(13, 0), End: day(13, 20)},
			{ID: "live", Title: "Go live", Start: day(14, 0), End: day(14, 0)},
			{ID: "watch", Title: "Watch", Start: day(14, 0), End: day(16, 30)},
		}},
	}
	return inputs.BuildGanttFigure("tree-gantt-sub-day", tasks, inputs.GanttFigureOptions{
		ShowToday: true, Today: *day(11, 0),
	})
}

func ganttExcluded() *inputs.Tree {
	d := func(m time.Month, day int) *time.Time { return ganttAt(2026, m, day, 0, 0) }
	tasks := []*inputs.GanttTask{
		{ID: "plan", Title: "Plan", Start: d(time.June, 1), End: d(time.June, 12), StateType: inputs.GanttStateDone},
		{ID: "build", Title: "Build", Start: d(time.June, 10), End: d(time.June, 26), StateType: inputs.GanttStateInProgress},
		{ID: "test", Title: "Test", Start: d(time.June, 22), End: d(time.July, 3)},
		{ID: "ship", Title: "Ship", Start: d(time.July, 3), End: d(time.July, 3)},
	}
	return inputs.BuildGanttFigure("tree-gantt-excluded-days", tasks, inputs.GanttFigureOptions{
		Exclude: &inputs.GanttExclusion{
			Weekends: true,
			Dates:    []time.Time{*d(time.June, 19)},
		},
	})
}

func ganttMarkers() *inputs.Tree {
	d := func(m time.Month, day int) *time.Time { return ganttAt(2026, m, day, 0, 0) }
	tasks := []*inputs.GanttTask{
		{ID: "spec", Title: "Spec", Start: d(time.June, 1), End: d(time.June, 12), StateType: inputs.GanttStateDone},
		{ID: "build", Title: "Build", Start: d(time.June, 8), End: d(time.June, 29)},
		{ID: "beta", Title: "Beta", Start: d(time.June, 22), End: d(time.July, 10)},
	}
	return inputs.BuildGanttFigure("tree-gantt-markers", tasks, inputs.GanttFigureOptions{
		Markers: []inputs.GanttMarker{
			{At: *d(time.June, 15), Label: "Freeze"},
			{At: *d(time.July, 1), Label: "Beta cut"},
		},
		ShowToday: true, Today: *d(time.June, 10),
		Tick:       inputs.GanttInterval{Count: 1, Unit: inputs.GanttUnitWeek},
		TickFormat: "Jan 2",
	})
}

func ganttCritical() *inputs.Tree {
	d := func(m time.Month, day int) *time.Time { return ganttAt(2026, m, day, 0, 0) }
	tasks := []*inputs.GanttTask{
		{ID: "research", Title: "Research", Start: d(time.June, 1), End: d(time.June, 8), StateType: inputs.GanttStateDone},
		{ID: "design", Title: "Design", Start: d(time.June, 1), End: d(time.June, 10), StateType: inputs.GanttStateInProgress, Blocks: []string{"build"}},
		{ID: "build", Title: "Build", Start: d(time.June, 12), End: d(time.June, 22), Blocks: []string{"launch"}},
		{ID: "docs", Title: "Docs", Start: d(time.June, 14), End: d(time.June, 25)},
		{ID: "launch", Title: "Launch", Start: d(time.June, 26), End: d(time.June, 26)},
	}
	src := inputs.GanttTaskSource(tasks, []inputs.TreeColumn{
		{Title: "Task", Sizing: inputs.ColumnContent, Field: inputs.GanttRecordTitle, ValueKind: "string"},
		{Title: "Duration", Sizing: inputs.ColumnContent, Field: "duration", ValueKind: "string"},
	})
	rowOf := src.Row
	src.Row = func(t *inputs.GanttTask) inputs.Row {
		r := rowOf(t)
		r.Texts = []string{t.Title, r.Record["duration"].(string)}
		return r
	}
	tt := inputs.NewTree("tree-gantt-critical")
	tt.SetSource(src)
	var edges []inputs.GanttEdge
	for _, t := range tasks {
		for _, b := range t.Blocks {
			edges = append(edges, inputs.GanttEdge{From: inputs.RowKey(t.ID), To: inputs.RowKey(b)})
		}
	}
	var rows []inputs.Row
	src.Page("", 0, 0, func(p inputs.Page, err error) { rows = p.Items })
	scale := inputs.NewGanttTimescale(*d(time.June, 1), 14)
	tt.SetupGantt(scale, rows, 1, 360)
	tt.GanttOverlay = &inputs.GanttOverlayConfig{
		Edges:         edges,
		Critical:      inputs.GanttCriticalPath(edges),
		CriticalTasks: map[inputs.RowKey]bool{"docs": true},
		HideLate:      true,
	}
	return tt
}

// ganttFigure is the read-only figure with everything on, at the canvas width
// or held to maxW pixels.
func ganttFigure(id string, maxW int) *inputs.Tree {
	d := func(m time.Month, day int) *time.Time { return ganttAt(2026, m, day, 0, 0) }
	tasks := []*inputs.GanttTask{
		{ID: "disc", Title: "Discovery", Start: d(time.June, 1), End: d(time.June, 12), Children: []*inputs.GanttTask{
			{ID: "int", Title: "Customer interviews", Start: d(time.June, 1), End: d(time.June, 8), StateType: inputs.GanttStateDone},
			{ID: "syn", Title: "Synthesis workshop", Start: d(time.June, 8), End: d(time.June, 12), StateType: inputs.GanttStateDone, Critical: true},
		}},
		{ID: "dev", Title: "Development", Start: d(time.June, 12), End: d(time.July, 3), Children: []*inputs.GanttTask{
			{ID: "api", Title: "Service API", Start: d(time.June, 12), End: d(time.June, 26), StateType: inputs.GanttStateInProgress, Critical: true},
			{ID: "ui", Title: "User interface", Start: d(time.June, 17), End: d(time.July, 1)},
			{ID: "rc", Title: "Release candidate", Start: d(time.July, 3), End: d(time.July, 3), Critical: true},
		}},
	}
	tt := inputs.BuildGanttFigure(id, tasks, inputs.GanttFigureOptions{
		Exclude:   &inputs.GanttExclusion{Weekends: true},
		Markers:   []inputs.GanttMarker{{At: *d(time.June, 24), Label: "Demo"}},
		ShowToday: true, Today: *d(time.June, 15),
	})
	if maxW > 0 {
		tt.Hints.Max.W = maxW
	}
	return tt
}
