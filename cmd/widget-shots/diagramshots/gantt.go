package diagramshots

import (
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/diagram/mermaid"
	"github.com/ricochet2200/glimmer/diagram/view"
	"github.com/ricochet2200/glimmer/scenes"
)

// The Gantt sources are invented, except the documentation example (gantt_docs),
// and sit around 2026-05-28, the day every scene is drawn on (see scenes.Render),
// so the today line shows where a scene has one.
const (
	// srcGanttBasic: two sections and a few tasks under a title, in the
	// defaults: header tiers of the widget's own, a today line, bars from
	// `after`.
	srcGanttBasic = `gantt
    title Website launch
    dateFormat YYYY-MM-DD
    section Design
    Research          :done, r1, 2026-05-04, 2026-05-15
    Wireframes        :active, w1, after r1, 12d
    Visual design     :v1, after w1, 10d
    section Build
    Front end         :f1, 2026-06-01, 18d
    Back end          :b1, 2026-06-01, 14d
    Integration       :after f1, 8d
    section Launch
    Go live           :milestone, 2026-06-26, 0d
`
	// srcGanttTags: every tag on its own and combined, one task each, and a
	// vertical marker.
	srcGanttTags = `gantt
    title Every tag
    dateFormat YYYY-MM-DD
    todayMarker off
    section Bars
    Plain             :2026-05-04, 9d
    Active            :active, 2026-05-04, 9d
    Done              :done, 2026-05-04, 9d
    Critical          :crit, 2026-05-04, 9d
    Active and critical :crit, active, 2026-05-04, 9d
    Done and critical :crit, done, 2026-05-04, 9d
    section Milestones
    Plain milestone   :milestone, 2026-05-14, 0d
    Active milestone  :milestone, active, 2026-05-14, 0d
    Done milestone    :milestone, done, 2026-05-14, 0d
    Critical milestone :milestone, crit, 2026-05-14, 0d
    Freeze            :vert, 2026-05-10, 1d
`
	// srcGanttExcludes: weekends and a holiday are skipped and shaded; a Saturday
	// is put back with includes, so one task runs over it.
	srcGanttExcludes = `gantt
    title Release train
    dateFormat YYYY-MM-DD
    axisFormat %a %d
    excludes weekends, 2026-06-04
    includes 2026-05-30
    todayMarker off
    section Sprint
    Spec            :done, s1, 2026-05-26, 3d
    Build           :active, s2, after s1, 6d
    Weekend fix     :crit, s3, 2026-05-29, 2d
    Test            :s4, after s2, 3d
    Ship            :milestone, after s4, 0d
`
	// srcGanttSubDay: a day plan in hours and minutes: the header gains hour and
	// minute cells, the times are on the bars.
	srcGanttSubDay = `gantt
    title Deploy day
    dateFormat HH:mm
    axisFormat %H:%M
    todayMarker off
    section Morning
    Build           :done, b1, 08:00, 75m
    Smoke test      :active, after b1, 30m
    Review          :r1, 10:00, 90m
    section Afternoon
    Deploy          :crit, d1, 13:00, 20m
    Go live         :milestone, 14:00, 0m
    Watch           :14:00, 150m
`
	// srcGanttMarkers: vertical markers with their labels, a styled today line,
	// a week tick interval with a date axis format, and the axis repeated below.
	srcGanttMarkers = `---
config:
  gantt:
    topAxis: true
---
gantt
    title Milestones and markers
    dateFormat YYYY-MM-DD
    axisFormat %b %d
    tickInterval 1week
    todayMarker stroke-width:3px,stroke:#d9534f
    section Plan
    Spec            :done, 2026-05-04, 14d
    Build           :active, 2026-05-18, 21d
    Beta            :2026-06-08, 14d
    Freeze          :vert, 2026-06-01, 1d
    Beta cut        :vert, crit, 2026-06-15, 1d
`
	// srcGanttUnplaced: tasks that cannot be placed keep their row and a mark: no
	// start and nothing before it, a cycle, and a date the format cannot read.
	srcGanttUnplaced = `gantt
    title What cannot be placed
    dateFormat YYYY-MM-DD
    todayMarker off
    section Found
    Placed          :p1, 2026-05-04, 10d
    Also placed     :p2, after p1, 6d
    section Lost
    Loop one        :l1, after l2, 3d
    Loop two        :l2, after l1, 3d
    Bad date        :b1, 2026-13-45, 3d
`
	// srcGanttNarrow: the basic chart in a room too narrow for it.
	srcGanttNarrow = srcGanttBasic
	// srcGanttDocs: the example of the Mermaid documentation (MIT licence, see
	// diagram/mermaid/testdata/corpus/mermaid-12.4.1/LICENSE-mermaid).
	srcGanttDocs = `gantt
    dateFormat  YYYY-MM-DD
    title       Adding GANTT diagram functionality to mermaid
    excludes    weekends
    %% (` + "`excludes`" + ` accepts specific dates in YYYY-MM-DD format, days of the week ("sunday") or "weekends", but not the word "weekdays".)

    section A section
    Completed task            :done,    des1, 2014-01-06,2014-01-08
    Active task               :active,  des2, 2014-01-09, 3d
    Future task               :         des3, after des2, 5d
    Future task2              :         des4, after des3, 5d

    section Critical tasks
    Completed task in the critical line :crit, done, 2014-01-06,24h
    Implement parser and jison          :crit, done, after des1, 2d
    Create tests for parser             :crit, active, 3d
    Future task in critical line        :crit, 5d
    Create tests for renderer           :2d
    Add to mermaid                      :until isadded
    Functionality added                 :milestone, isadded, 2014-01-25, 0d

    section Documentation
    Describe gantt syntax               :active, a1, after des1, 3d
    Add gantt diagram to demo page      :after a1  , 20h
    Add another diagram to demo page    :doc1, after a1  , 48h

    section Last section
    Describe gantt syntax               :after doc1, 3d
    Add gantt diagram to demo page      :20h
    Add another diagram to demo page    :48h
`
)

type ganttShot struct {
	Name, Desc, Source string
	W, H               int
}

// ganttShots lists the scenes, in stable order. The names are gantt-*: no catalog
// widget is named "gantt" (GanttBar is "ganttbar"), so the registry's one-canvas
// rule does not group them with anything, and each has the canvas it needs.
func ganttShots() []ganttShot {
	return []ganttShot{
		{"gantt-basic", "Two sections under a title, bars from `after`, a done and an active task, a milestone and the today line, in the defaults.", srcGanttBasic, 820, 492},
		{"gantt-tags", "Every tag alone and combined: plain, active (outlined), done (filled quietly with a check), critical (error tone), and the same on milestones; a `vert` line with its name.", srcGanttTags, 820, 572},
		{"gantt-excludes", "`excludes weekends` and a holiday, shaded; `includes` puts a Saturday back; `axisFormat %a %d`.", srcGanttExcludes, 820, 332},
		{"gantt-sub-day", "A day plan in hours and minutes: hour and minute header cells, times on the bars.", srcGanttSubDay, 820, 412},
		{"gantt-markers", "`vert` markers with labels, a styled today line, `tickInterval 1week` with `axisFormat %b %d`, and `topAxis` repeating the axis below.", srcGanttMarkers, 820, 296},
		{"gantt-unplaced", "Tasks that cannot be placed keep their row and a `not placed` mark; the reason is on hover and in the text summary.", srcGanttUnplaced, 820, 372},
		{"gantt-narrow", "The basic chart in a narrow room: names wrap, the timeline shortens, nothing scrolls.", srcGanttNarrow, 320, 508},
		{"gantt-docs", "The example of the Mermaid documentation.", srcGanttDocs, 900, 932},
	}
}

func init() {
	for _, s := range ganttShots() {
		s := s
		scenes.Register(s.Name, s.W, s.H, func() core.Widget {
			return view.Build(mermaid.Parse(s.Source), nil)
		})
	}
}
