package view

import (
	"fmt"
	"strings"
	"time"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/clock"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/diagram"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

func init() { registerBuilder(diagram.KindGantt, buildGantt) }

// ganttFigure is the widget of a Gantt chart: the read-only Gantt figure of
// package inputs, with the chart's accessible text beside it.
//
// **invariant:** the Tree is the only child and always fills the figure's
// bounds; the figure measures to at most the width it is offered and draws on
// any surface, the CPU one included. It takes no wheel turn and no key: a wheel
// turn over it scrolls the page, and a click reaches the host only on a task
// that carries an address.
type ganttFigure struct {
	*core.BaseWidget
	tree    *inputs.Tree
	summary string
}

// TextSummary is the figure's accessible text: the document's summary, then
// every section and task with its dates.
func (f *ganttFigure) TextSummary() string { return f.summary }

// Measure reports the Tree's size at the offered width: its rows' height, and
// never wider than the room, however narrow.
func (f *ganttFigure) Measure(c render.Constraints) render.Size {
	sz := f.tree.Measure(render.Constraints{MaxW: c.MaxW})
	if c.MaxW > 0 && sz.W > c.MaxW {
		sz.W = max(c.MaxW, 1)
	}
	return f.ClampToHints(sz, c)
}

// Layout gives the whole rectangle to the Tree.
func (f *ganttFigure) Layout(r render.Rect) {
	f.SetBounds(r)
	f.tree.Layout(r)
}

// Draw paints the Tree.
func (f *ganttFigure) Draw(s canvas.Surface) { f.tree.Draw(s) }

// buildGantt turns a Gantt chart into its figure.
//
// Rows follow the text. Each section is a row with a bracket over the dates of
// its tasks, and its tasks stand under it; tasks before the first section have
// no heading and stand at the top. A section with no task (or none that has
// dates) is its heading and no bracket. Dates come from [diagram.Gantt.Schedule],
// so the chart is what Mermaid works out. Today is read from the clock once, when
// the figure is built, and only when the chart needs it: for the today line
// (unless `todayMarker off`) and for a date the text leaves open.
//
// Tags: a bar is plain, active (outlined), done (filled quietly, with a check) or
// critical (the error tone, over any of those); active wins over done, as in
// Mermaid. A `milestone` task is a diamond at the middle of its span, hollow
// when active and grey when done. A task of no length also draws as a diamond.
// A `vert` task is a line down the chart at its start with its name beside the
// top, and has no row. A task that could not be placed keeps its row, a "not
// placed" mark and, on hover, the reason.
//
// Excluded days are shaded as the schedule counts them (`excludes`, `includes`,
// `weekend`). `axisFormat` and `tickInterval` label and space the date header;
// with neither, the header picks its own cells. `topAxis` repeats the axis under
// the rows. The `todayMarker` style sets the line's colour, width and dash.
// `displayMode: compact` is read and not drawn: every task keeps its own row,
// because the names stand in a column beside the bars.
//
// A click on a task with an address calls host.FollowLink; a task whose link is
// a callback does nothing and shows no pointer. The figure lists every task with
// its dates in its TextSummary.
//
// **Requires:** d.Kind is KindGantt; d.Gantt may be nil (an empty chart).
// **Ensures:** the figure measures to at most the width offered, grows with its
// rows, draws on the CPU surface; a chart with fixed dates and `todayMarker off`
// is the same picture on every day and in every time zone. Raw statements are
// not drawn.
func buildGantt(d *diagram.Doc, host Host) core.Widget {
	g := d.Gantt
	if g == nil {
		g = &diagram.Gantt{}
	}
	p := planGantt(g, clock.Now)
	tree := inputs.BuildGanttFigure("diagram.gantt", p.tasks, p.options)
	tree.SubscribeRowClicked(func(ev inputs.RowActivated) {
		if href, ok := p.hrefs[string(ev.Key)]; ok && host != nil {
			host.FollowLink(href)
		}
	})
	if len(p.hrefs) > 0 {
		tree.RowPointer = func(k inputs.RowKey) bool { _, ok := p.hrefs[string(k)]; return ok && host != nil }
	}
	f := &ganttFigure{
		BaseWidget: core.NewBaseWidget("diagram.gantt.figure"),
		tree:       tree,
		summary:    joinSummary(Summary(d), p.detail),
	}
	f.SetSelf(f)
	f.AddChild(tree)
	return f
}

// joinSummary adds a figure's account of what it draws to the document's summary.
func joinSummary(summary, detail string) string {
	if detail == "" {
		return summary
	}
	return summary + ". " + detail
}

// ganttPlan is everything the Tree needs, worked out from the model: the rows,
// the options, the address each linked row follows, and the text.
type ganttPlan struct {
	tasks   []*inputs.GanttTask
	options inputs.GanttFigureOptions
	// hrefs maps a row's key to the address its click follows; a row with a
	// callback only, or none, is not in it.
	hrefs map[string]string
	// detail lists every section and task with its dates.
	detail string
}

// ganttProbeDay is the date a first scheduling uses, to find out whether the
// chart needs today at all.
var ganttProbeDay = time.Date(2000, time.January, 1, 0, 0, 0, 0, time.UTC)

// wallTime is t's clock reading as a UTC time, the form the Gantt model and the
// timeline use: the same wall-clock reading is the same picture in every zone.
func wallTime(t time.Time) time.Time {
	y, mo, d := t.Date()
	h, mi, s := t.Clock()
	return time.Date(y, mo, d, h, mi, s, 0, time.UTC)
}

// planGantt works out the plan for g. now is read at most once, and only when
// the chart needs today.
func planGantt(g *diagram.Gantt, now func() time.Time) *ganttPlan {
	sched := g.Schedule(ganttProbeDay)
	var today time.Time
	if sched.UsedToday || g.TodayMarkerShown() {
		today = wallTime(now())
		if sched.UsedToday {
			sched = g.Schedule(today)
		}
	}
	p := &ganttPlan{hrefs: map[string]string{}}
	var (
		markers  []inputs.GanttMarker
		cover    []time.Time
		sections []string
		lo, hi   time.Time
		anyDated bool
	)
	span := func(s, e time.Time) {
		if !anyDated || s.Before(lo) {
			lo = s
		}
		if !anyDated || e.After(hi) {
			hi = e
		}
		anyDated = true
	}
	slots := sched.Slots
	i := 0
	for si, sec := range g.Sections {
		var details []string
		var rows []*inputs.GanttTask
		var secLo, secHi time.Time
		secDated := false
		for _, t := range sec.Tasks {
			slot := slots[i]
			i++
			name := t.Name.Plain()
			row := &inputs.GanttTask{
				ID:       fmt.Sprintf("t%d", i-1),
				Title:    name,
				Critical: t.Tags.Crit,
				Look:     ganttLook(t.Tags),
			}
			if t.Link != nil {
				if href := normaliseHref(t.Link.Href); href != "" {
					p.hrefs[row.ID] = href
				}
			}
			if !slot.Resolved {
				row.Unplaced = slot.Reason
				rows = append(rows, row)
				details = append(details, fmt.Sprintf("%s, not placed: %s", name, slot.Reason))
				continue
			}
			start, end := slot.Start, slot.End
			if slot.HasRenderEnd {
				end = slot.RenderEnd
			}
			switch {
			case t.Tags.Vert:
				markers = append(markers, inputs.GanttMarker{At: start, Label: name, Color: ganttMarkerColor(t.Tags)})
				cover = append(cover, start)
				span(start, start)
				details = append(details, fmt.Sprintf("%s, marker on %s", name, ganttWhen(start)))
				delete(p.hrefs, row.ID)
				continue
			case t.Tags.Milestone:
				mid := start.Add(end.Sub(start) / 2)
				start, end = mid, mid
				details = append(details, fmt.Sprintf("%s, milestone on %s%s", name, ganttWhen(slot.Start.Add(slot.End.Sub(slot.Start)/2)), ganttTagWords(t.Tags)))
			default:
				details = append(details, fmt.Sprintf("%s, %s to %s%s", name, ganttWhen(slot.Start), ganttWhen(slot.End), ganttTagWords(t.Tags)))
			}
			row.Start, row.End = &start, &end
			rows = append(rows, row)
			span(start, end)
			if !secDated || start.Before(secLo) {
				secLo = start
			}
			if !secDated || end.After(secHi) {
				secHi = end
			}
			secDated = true
		}
		if sec.Implicit {
			p.tasks = append(p.tasks, rows...)
			if len(details) > 0 {
				sections = append(sections, "Tasks before the first section: "+strings.Join(details, "; "))
			}
			continue
		}
		head := &inputs.GanttTask{ID: fmt.Sprintf("s%d", si), Title: sec.Name.Plain(), Children: rows}
		if secDated {
			head.Start, head.End = &secLo, &secHi
		}
		p.tasks = append(p.tasks, head)
		if len(details) == 0 {
			details = []string{"no tasks"}
		}
		sections = append(sections, fmt.Sprintf("Section %s: %s", sec.Name.Plain(), strings.Join(details, "; ")))
	}
	p.detail = strings.Join(sections, ". ")

	o := inputs.GanttFigureOptions{Markers: markers, Cover: cover, BottomAxis: g.ShowTopAxis()}
	if f := g.DayExcluder(); f != nil {
		o.Exclude = &inputs.GanttExclusion{Rule: f}
	}
	if g.AxisFormat != "" || g.Settings.AxisFormat != "" || g.DateFormat == "D" {
		format := g.AxisFormatResolved()
		o.TickLabel = func(t time.Time) string { return diagram.FormatAxisTime(t, format) }
	}
	if n, unit, ok := g.TickIntervalResolved(); ok {
		if u, ok := ganttUnit(unit); ok {
			o.Tick = inputs.GanttInterval{Count: n, Unit: u}
		}
	}
	ws := ganttWeekday(g.WeekStart())
	o.WeekStartsOn = &ws
	if anyDated && g.TodayMarkerShown() && ganttInRange(today, lo, hi) {
		o.ShowToday, o.Today = true, today
		ganttTodayStyle(&o, g.TodayMarkerStyle())
	}
	p.options = o
	return p
}

// ganttLook is how a task's tags dress its bar: active over done, as Mermaid
// has them.
func ganttLook(t diagram.GanttTags) inputs.GanttLook {
	switch {
	case t.Active:
		return inputs.GanttLookActive
	case t.Done:
		return inputs.GanttLookDone
	}
	return inputs.GanttLookPlain
}

// ganttMarkerColor is the colour of a `vert` line: the error tone for a critical
// one, else the marker default.
func ganttMarkerColor(t diagram.GanttTags) theme.ColorValue {
	if t.Crit {
		return theme.TokenColor(theme.ColorError)
	}
	return theme.ColorValue{}
}

// ganttWhen writes a time for the text: the day, and the time of day when it has one.
func ganttWhen(t time.Time) string {
	if inputs.GanttHasTime(t) {
		return t.Format("2006-01-02 15:04")
	}
	return t.Format("2006-01-02")
}

// ganttTagWords names the tags a task carries, for the text.
func ganttTagWords(t diagram.GanttTags) string {
	var w []string
	if t.Active {
		w = append(w, "active")
	}
	if t.Done {
		w = append(w, "done")
	}
	if t.Crit {
		w = append(w, "critical")
	}
	if len(w) == 0 {
		return ""
	}
	return ", " + strings.Join(w, ", ")
}

// ganttUnit maps a tick interval's unit to the timeline's. Seconds and
// milliseconds are finer than any cell it draws, so the header picks its own.
func ganttUnit(u string) (inputs.GanttUnit, bool) {
	switch u {
	case "minute":
		return inputs.GanttUnitMinute, true
	case "hour":
		return inputs.GanttUnitHour, true
	case "day":
		return inputs.GanttUnitDay, true
	case "week":
		return inputs.GanttUnitWeek, true
	case "month":
		return inputs.GanttUnitMonth, true
	}
	return 0, false
}

// ganttWeekday maps a lower-case day name to its weekday.
func ganttWeekday(s string) time.Weekday {
	for d := time.Sunday; d <= time.Saturday; d++ {
		if strings.EqualFold(d.String(), s) {
			return d
		}
	}
	return time.Sunday
}

// ganttInRange reports whether today falls inside the chart's dates, to the day
// for a chart with no time of day.
func ganttInRange(today, lo, hi time.Time) bool {
	if today.IsZero() {
		return false
	}
	if !inputs.GanttHasTime(lo) && !inputs.GanttHasTime(hi) {
		today = time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, time.UTC)
	}
	return !today.Before(lo) && !today.After(hi)
}

// ganttTodayStyle applies a `todayMarker` style list to the line: its stroke
// colour and width. A line the style names is solid unless it gives a dash.
func ganttTodayStyle(o *inputs.GanttFigureOptions, style string) {
	if style == "" {
		return
	}
	st := diagram.ParseStyle(style)
	if st.Stroke != nil {
		o.TodayColor = *st.Stroke
	}
	if st.StrokeWidth != nil {
		o.TodayWidth = *st.StrokeWidth
	}
	o.TodaySolid = len(st.Dash) == 0
}
