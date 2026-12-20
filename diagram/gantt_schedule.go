package diagram

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// GanttSlot is where one task falls on the calendar.
//
// Every time is wall-clock time in UTC (see [Gantt.Schedule]).
type GanttSlot struct {
	// ID is the id the task answers to: its own, or `task1`, `task2`, ...
	ID string
	// Resolved says Start and End are set. A task that is not resolved has a
	// date the format cannot read, an exclusion that leaves no day to work on,
	// no task before it to follow, or waits on a task like that (or on itself,
	// through a cycle); Reason says which.
	Resolved bool
	Reason   string
	// Start and End are the task's span. End is where the work ends once the
	// excluded days in it are added.
	Start, End time.Time
	// RenderEnd is where the bar is drawn to when excluded days stretched the
	// task: the end before the last of them. It is set only when HasRenderEnd
	// is, which is the case for a task whose span covers whole days and has
	// an `excludes` to apply.
	RenderEnd    time.Time
	HasRenderEnd bool
	// ManualEnd says the end was written as a `YYYY-MM-DD` date: such an end
	// is exact and excluded days do not move it.
	ManualEnd bool
	// UsedToday says a date came from the date given to Schedule, because the
	// text left it open: an `after` or `until` of an unknown id, or a date
	// format with no year (`HH:mm`).
	UsedToday bool
	// Warnings say what Mermaid logs and carries on from: an id that names no
	// task, an end that is neither a date nor a duration (the task then lasts
	// no time).
	Warnings []string
}

// GanttSchedule is the dates of every task of a chart.
type GanttSchedule struct {
	// Slots are in the order of [Gantt.Tasks].
	Slots []GanttSlot
	// UsedToday says some task took the date given to Schedule; see
	// [GanttSlot.UsedToday].
	UsedToday bool
	// Passes is how many times the tasks were worked through. A task that
	// follows one further down needs a second pass; Mermaid stops after 11.
	Passes int
}

// Slot returns the slot of the task that answers to id (the last one, when
// several do), as `after` and `until` find it.
func (s *GanttSchedule) Slot(id string) (GanttSlot, bool) {
	for i := len(s.Slots) - 1; i >= 0; i-- {
		if s.Slots[i].ID == id {
			return s.Slots[i], true
		}
	}
	return GanttSlot{}, false
}

// ganttMaxPasses is the number of times Mermaid's getTasks works through the
// tasks: once, and up to ten more while some are not placed.
const ganttMaxPasses = 11

// Schedule works out every task's start and end exactly as Mermaid 12.4.1's
// database does (ganttDb.ts getTasks): the tasks are placed in order, a task
// that follows one further down is placed on a later pass, and so on.
//
//   - A start is a date in DateFormat, `after` some ids (the latest end of
//     them), or, for a task with no start, the end of the task before it.
//   - An end is a date, `until` some ids (the earliest start), or a duration
//     added to the start: `d` and `w` count calendar days (a fraction is
//     rounded), `M` and `y` calendar months and years (a fraction is cut off),
//     `h`, `m`, `s` and `ms` are time. A text that is none of these gives a
//     task of no length. With InclusiveEndDates, an end written as a date
//     takes in that day.
//   - Excludes then stretches a task over the days it names (`weekends`, a
//     weekday, a date) unless Includes puts them back; an end written as a
//     `YYYY-MM-DD` date is not stretched.
//
// Nothing here reads a clock. Where Mermaid falls back to today (an unknown
// id, a date format with no year), the calendar date of today is used and the
// slot says so in UsedToday. The time of day of today is not used.
//
// Time zones: all times are wall-clock times in UTC. A date `2014-01-01` is
// midnight of that day, a day is always 24 hours, and the result is the same
// on every machine in every season. Mermaid works in the browser's zone, so a
// chart with a daylight saving change gives days of 23 or 25 hours there and
// only there.
//
// A task Mermaid cannot place is not an error here: it comes back unplaced
// with its Reason, and so does every task that waits on it, while the rest of
// the chart is placed.
//
// Schedule never changes g.
func (g *Gantt) Schedule(today time.Time) *GanttSchedule {
	c := newGanttCompiler(g, today)
	passes := 0
	for passes < ganttMaxPasses {
		passes++
		if c.compileAll() {
			break
		}
	}
	return c.result(passes)
}

type ganttRaw struct {
	task *GanttTask
	id   string
	// prevID is the id of the task before this one; hasPrev is false for the
	// first task.
	prevID  string
	hasPrev bool

	startFromPrev bool
	startData     string
	endData       string

	start, end *time.Time
	renderEnd  *time.Time
	processed  bool
	manualEnd  bool

	err       string
	usedToday bool
	warnings  []string
}

type ganttCompiler struct {
	g        *Gantt
	today    time.Time // midnight of today
	format   string    // the date format, trimmed
	rawFmt   string
	tasks    []*ganttRaw
	byID     map[string]*ganttRaw
	excludes map[string]bool
	includes map[string]bool
	// fixed remembers the stretch of a span over excluded days: every pass
	// works the tasks out again, and a long span is a long loop.
	fixed map[[2]int64]ganttFix
	// dateTokens says some excludes or includes token is not a weekday or
	// `weekends`, so a day has to be written in the date format to be compared;
	// formatErr says the date format cannot be written at all (dayjs throws).
	dateTokens bool
	formatErr  bool
}

// ganttFix is the result of fixTaskDates.
type ganttFix struct {
	end    time.Time
	render *time.Time
	err    string
}

// ganttMaxStretch bounds the days looked at when a task is stretched over
// excluded days, about 5 500 years. Mermaid has no bound (it gives up only when
// more than 10 000 days were added), so a span longer than this, which no
// calendar needs, takes minutes there and is unplaced here.
const ganttMaxStretch = 2_000_000

func newGanttCompiler(g *Gantt, today time.Time) *ganttCompiler {
	y, m, d := today.Date()
	c := &ganttCompiler{
		g:        g,
		today:    time.Date(y, m, d, 0, 0, 0, 0, time.UTC),
		rawFmt:   g.DateFormat,
		format:   strings.TrimFunc(g.DateFormat, isJSSpaceRune),
		byID:     map[string]*ganttRaw{},
		excludes: map[string]bool{},
		includes: map[string]bool{},
		fixed:    map[[2]int64]ganttFix{},
	}
	for _, e := range g.Excludes {
		c.excludes[e] = true
	}
	for _, e := range g.Includes {
		c.includes[e] = true
	}
	for _, list := range [][]string{g.Excludes, g.Includes} {
		for _, tok := range list {
			switch tok {
			case "weekends", "monday", "tuesday", "wednesday", "thursday", "friday", "saturday", "sunday":
			default:
				c.dateTokens = true
			}
		}
	}
	if _, ok := dayjsFormat(c.today, c.formatOrDefault()); !ok {
		c.formatErr = true
	}
	ids := g.TaskIDs()
	var prev *ganttRaw
	for i, t := range g.Tasks() {
		r := &ganttRaw{task: t, id: ids[i]}
		if prev != nil {
			r.prevID, r.hasPrev = prev.id, true
		}
		switch t.Start.Kind {
		case GanttTimeNone:
			r.startFromPrev = true
		case GanttTimeAfter:
			r.startData = "after " + strings.Join(t.Start.IDs, " ")
		default:
			r.startData = t.Start.Text
		}
		switch t.End.Kind {
		case GanttTimeUntil:
			r.endData = "until " + strings.Join(t.End.IDs, " ")
		case GanttTimeNone:
		default:
			r.endData = t.End.Text
		}
		c.tasks = append(c.tasks, r)
		c.byID[r.id] = r
		prev = r
	}
	return c
}

// formatOrDefault is the date format as `date.format(dateFormat.trim())` has
// it: dayjs writes its default format for an empty one.
func (c *ganttCompiler) formatOrDefault() string {
	if c.format == "" {
		return "YYYY-MM-DDTHH:mm:ssZ"
	}
	return c.format
}

func (c *ganttCompiler) find(id string) *ganttRaw {
	if id == "__proto__" {
		return nil
	}
	return c.byID[id]
}

func (c *ganttCompiler) result(passes int) *GanttSchedule {
	s := &GanttSchedule{Passes: passes}
	for _, r := range c.tasks {
		slot := GanttSlot{ID: r.id, ManualEnd: r.manualEnd, UsedToday: r.usedToday, Warnings: r.warnings}
		switch {
		case r.processed && r.start != nil && r.end != nil:
			slot.Resolved = true
			slot.Start, slot.End = *r.start, *r.end
			if r.renderEnd != nil {
				slot.RenderEnd, slot.HasRenderEnd = *r.renderEnd, true
			}
		case r.err != "":
			slot.Reason = r.err
		default:
			slot.Reason = "it waits on a task that has no dates, or on itself"
		}
		s.UsedToday = s.UsedToday || r.usedToday
		s.Slots = append(s.Slots, slot)
	}
	return s
}

// compileAll is one compileTasks: every task is worked out again from the
// text and from the others as they stand. It reports whether all are placed.
func (c *ganttCompiler) compileAll() bool {
	all := true
	for _, r := range c.tasks {
		c.compile(r)
		all = all && r.processed
	}
	return all
}

func (c *ganttCompiler) compile(r *ganttRaw) {
	r.warnings, r.usedToday, r.err = nil, false, ""
	if r.startFromPrev {
		var prev *ganttRaw
		if r.hasPrev {
			prev = c.find(r.prevID)
		}
		if prev == nil {
			r.err = "it has no start and no task before it"
			return
		}
		r.start = cloneTime(prev.end)
	} else {
		st, err := c.getStartDate(r)
		if err != "" {
			r.err = err
			return
		}
		if st != nil {
			r.start = st
		}
	}
	if r.start == nil {
		return
	}
	end, err := c.getEndDate(r, *r.start)
	if err != "" {
		r.err = err
		return
	}
	r.end = end
	if end == nil {
		return
	}
	r.processed = true
	_, r.manualEnd, _ = c.strictDate(r.endData, "YYYY-MM-DD")
	if err := c.checkTaskDates(r); err != "" {
		r.err = err
		r.processed = false
	}
}

func cloneTime(t *time.Time) *time.Time {
	if t == nil {
		return nil
	}
	v := *t
	return &v
}

// strictDate is dayjs(text, format, true) that also says whether the clock
// was needed.
func (c *ganttCompiler) strictDate(text, format string) (time.Time, bool, bool) {
	t, ok, used := dayjsParse(text, format, c.today)
	return t, ok, used
}

var (
	afterRe = regexp.MustCompile(`^after[` + jsSpaceClass + `]+([0-9A-Za-z_\- ]+)`)
	untilRe = regexp.MustCompile(`^until[` + jsSpaceClass + `]+([0-9A-Za-z_\- ]+)`)
	digitRe = regexp.MustCompile(`^[0-9]+$`)
)

func trimJS(s string) string { return strings.TrimFunc(s, isJSSpaceRune) }

// getStartDate is Mermaid's getStartDate; a nil result is an undefined one.
func (c *ganttCompiler) getStartDate(r *ganttRaw) (*time.Time, string) {
	str := trimJS(r.startData)
	if (c.format == "x" || c.format == "X") && digitRe.MatchString(str) {
		v, _ := strconv.ParseFloat(str, 64)
		t, ok := jsTimeFromMs(v)
		if !ok {
			return nil, "the date " + strconv.Quote(str) + " is out of range"
		}
		return &t, ""
	}
	if m := afterRe.FindStringSubmatch(str); m != nil {
		var latest *ganttRaw
		var unknown []string
		for _, id := range strings.Split(m[1], " ") {
			if id == "" {
				continue
			}
			t := c.find(id)
			if t == nil {
				unknown = append(unknown, id)
				continue
			}
			if latest == nil || (t.end != nil && latest.end != nil && t.end.After(*latest.end)) {
				latest = t
			}
		}
		if len(unknown) > 0 {
			r.warnings = append(r.warnings, `"after" names no task with the id `+strings.Join(unknown, ", "))
		}
		if latest != nil {
			return cloneTime(latest.end), ""
		}
		r.usedToday = true
		t := c.today
		return &t, ""
	}
	if t, ok, used := c.strictDate(str, c.format); ok {
		r.usedToday = r.usedToday || used
		return &t, ""
	}
	t, ok := jsDateParse(str)
	if !ok || t.Year() < -10000 || t.Year() > 10000 {
		return nil, "the date " + strconv.Quote(str) + " is not a date in the format " + strconv.Quote(c.format)
	}
	return &t, ""
}

// getEndDate is Mermaid's getEndDate; a nil result is an undefined one.
func (c *ganttCompiler) getEndDate(r *ganttRaw, prev time.Time) (*time.Time, string) {
	str := trimJS(r.endData)
	if m := untilRe.FindStringSubmatch(str); m != nil {
		var earliest *ganttRaw
		var unknown []string
		for _, id := range strings.Split(m[1], " ") {
			if id == "" {
				continue
			}
			t := c.find(id)
			if t == nil {
				unknown = append(unknown, id)
				continue
			}
			if earliest == nil || (t.start != nil && earliest.start != nil && t.start.Before(*earliest.start)) {
				earliest = t
			}
		}
		if len(unknown) > 0 {
			r.warnings = append(r.warnings, `"until" names no task with the id `+strings.Join(unknown, ", "))
		}
		if earliest != nil {
			return cloneTime(earliest.start), ""
		}
		r.usedToday = true
		t := c.today
		return &t, ""
	}
	if t, ok, used := c.strictDate(str, c.format); ok {
		r.usedToday = r.usedToday || used
		if c.g.InclusiveEndDates {
			t = addDays(t, 1)
		}
		return &t, ""
	}
	end := prev
	v, unit, ok := ganttParseDuration(str)
	if !ok {
		r.warnings = append(r.warnings, strconv.Quote(str)+" is neither a date in the format "+strconv.Quote(c.format)+" nor a duration, so the task lasts no time")
	} else if t, ok := dayjsAdd(end, v, unit); ok {
		end = t
	}
	return &end, ""
}

// checkTaskDates is Mermaid's checkTaskDates: stretch the end over excluded days.
func (c *ganttCompiler) checkTaskDates(r *ganttRaw) string {
	if len(c.g.Excludes) == 0 || r.manualEnd {
		return ""
	}
	start := addDays(*r.start, 1)
	end, render, err := c.fixTaskDates(start, *r.end)
	if err != "" {
		return err
	}
	r.end = &end
	r.renderEnd = render
	return ""
}

func (c *ganttCompiler) fixTaskDates(start, end time.Time) (time.Time, *time.Time, string) {
	key := [2]int64{start.UnixMilli(), end.UnixMilli()}
	if f, ok := c.fixed[key]; ok {
		return f.end, f.render, f.err
	}
	e, r, err := c.stretch(start, end)
	c.fixed[key] = ganttFix{e, r, err}
	return e, r, err
}

func (c *ganttCompiler) stretch(start, end time.Time) (time.Time, *time.Time, string) {
	invalid := false
	var render *time.Time
	maxEnd := addDays(end, 10000)
	for n := 0; !start.After(end); n++ {
		if n > ganttMaxStretch {
			return end, render, "the task is too long to count its excluded days"
		}
		if !invalid {
			v := end
			render = &v
		}
		var err string
		invalid, err = c.isInvalidDate(start)
		if err != "" {
			return end, render, err
		}
		if invalid {
			end = addDays(end, 1)
			if end.After(maxEnd) {
				return end, render, "no day is left that `excludes` does not exclude"
			}
		}
		start = addDays(start, 1)
	}
	return end, render, ""
}

// isInvalidDate is Mermaid's isInvalidDate: whether the day is excluded.
func (c *ganttCompiler) isInvalidDate(d time.Time) (bool, string) {
	if c.formatErr {
		return false, "the date format " + strconv.Quote(c.format) + " has a token that cannot be written out"
	}
	dateOnly := d.Format("2006-01-02")
	formatted := dateOnly
	if c.dateTokens && c.format != "YYYY-MM-DD" {
		formatted, _ = dayjsFormat(d, c.formatOrDefault())
	}
	if c.includes[formatted] || c.includes[dateOnly] {
		return false, ""
	}
	iso := int(d.Weekday())
	if iso == 0 {
		iso = 7
	}
	start := 6
	if c.g.Weekend == "friday" {
		start = 5
	}
	if c.excludes["weekends"] && (iso == start || iso == start+1) {
		return true, ""
	}
	if c.excludes[strings.ToLower(d.Weekday().String())] {
		return true, ""
	}
	return c.excludes[formatted] || c.excludes[dateOnly], ""
}

// String is a one-line reading of a slot, for tests and logs.
func (s GanttSlot) String() string {
	if !s.Resolved {
		return fmt.Sprintf("%s: unplaced (%s)", s.ID, s.Reason)
	}
	return fmt.Sprintf("%s: %s to %s", s.ID, s.Start.Format("2006-01-02T15:04:05.000"), s.End.Format("2006-01-02T15:04:05.000"))
}

// DayExcluder returns the function that says whether a calendar day is one the
// chart skips: the same answer the schedule uses when it stretches a task over
// `excludes` and gives days back with `includes`, including a date written in
// the chart's date format. It is nil for a chart that has no `excludes`, which
// skips nothing whatever `includes` says. Only the date of its argument counts.
//
// The function reads no clock; it is safe to call from any goroutine, once the
// chart is no longer being changed.
func (g *Gantt) DayExcluder() func(day time.Time) bool {
	if len(g.Excludes) == 0 {
		return nil
	}
	c := newGanttCompiler(g, time.Time{})
	return func(day time.Time) bool {
		y, m, d := day.Date()
		skip, _ := c.isInvalidDate(time.Date(y, m, d, 0, 0, 0, 0, time.UTC))
		return skip
	}
}
