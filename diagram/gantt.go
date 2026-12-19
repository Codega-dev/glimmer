package diagram

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// The gantt payload holds what the text wrote, never what a drawing derives
// from it. A task's start and end are kept as written (a date in the chart's
// date format, `after` some ids, `until` some ids, a duration, or nothing);
// the dates they come to are worked out by [Gantt.Schedule], which is pure and
// takes the date to use where the text leaves one open. A setting that only a
// document's front matter or an init directive carries (display mode, the top
// axis, how many section colours there are) is read into [GanttSettings] for a
// view and is never written back.

// GanttTimeKind says what a task's start or end was written as.
type GanttTimeKind int

// What a start or end holds. The zero value is nothing: a one-field task has
// no start (it begins when the task before it ends), and a trailing empty
// field is an end of nothing, which is no time at all.
const (
	GanttTimeNone GanttTimeKind = iota
	// GanttTimeDate is a date or time in the chart's date format. A start or
	// end that is none of the other kinds is this one, even when it is not a
	// date at all: the schedule is what finds that out.
	GanttTimeDate
	// GanttTimeAfter is a start `after a b`: when the latest of those tasks ends.
	GanttTimeAfter
	// GanttTimeUntil is an end `until a b`: when the earliest of those tasks
	// starts.
	GanttTimeUntil
	// GanttTimeDuration is an end like `3d`, `1.5w` or `250ms`.
	GanttTimeDuration
)

// GanttTime is a start or an end as the text wrote it.
//
// **invariant:** Text is set for GanttTimeDate and GanttTimeDuration and is
// trimmed; IDs is set, non-empty, for GanttTimeAfter and GanttTimeUntil and
// holds ids with no space in them; nothing is set for GanttTimeNone.
type GanttTime struct {
	Kind GanttTimeKind
	// Text is the date, or the duration with its unit.
	Text string
	// IDs are the tasks an `after` or `until` names, in the order written.
	IDs []string
}

// String spells the time the way the text does.
func (t GanttTime) String() string {
	switch t.Kind {
	case GanttTimeAfter:
		return "after " + strings.Join(t.IDs, " ")
	case GanttTimeUntil:
		return "until " + strings.Join(t.IDs, " ")
	case GanttTimeDate, GanttTimeDuration:
		return t.Text
	}
	return ""
}

// GanttTags are the flags a task can carry in front of its dates.
type GanttTags struct {
	Active, Done, Crit, Milestone, Vert bool
}

// GanttLink is what a `click` statement attaches to a task: an address, a
// callback, or both. A callback is kept and never run.
type GanttLink struct {
	// Href is the address as written, "" when the statement has none.
	Href string
	// Callback is the function name after `call`, "" when the statement has none.
	Callback string
	// Args is what stood in the parentheses after the callback, as written.
	Args string
}

// GanttTask is one task line.
type GanttTask struct {
	// Key is the identity the parser gave the task ("t0", "t1", ...), empty for
	// a task made in code.
	Key string
	// ID is the id the text gave, "" when it gave none; the schedule names such
	// a task `task1`, `task2`, ... in the order of the tasks without an id, and
	// `after task1` reaches it by that name.
	ID string
	// EmptyID says the text had an id field and left it empty (`:, 2014-01-01, 3d`).
	// The task then has no id and is not counted among the unnamed.
	EmptyID bool
	// Name is the text before the colon, trimmed.
	Name Text
	Tags GanttTags
	// Start is GanttTimeNone for a task that begins when the one before it ends.
	Start, End GanttTime
	// Link is what a `click` attached to the task, nil for none.
	Link *GanttLink
}

// GanttSection is a `section` and the tasks under it. Mermaid lists tasks
// under a section's name, so two sections with one name draw as one; the model
// keeps them apart, as the text has them.
type GanttSection struct {
	// Key is the identity the parser gave the section ("s0", "s1", ...), empty
	// for one made in code.
	Key  string
	Name Text
	// Implicit marks the tasks that come before the first `section` line: they
	// have a section with no name and no statement.
	Implicit bool
	Tasks    []*GanttTask
}

// GanttSettings are the options a document's front matter or init directive
// may give a gantt chart, and `displayMode`, which front matter may give at its
// top level. A nil or empty field is unset: the renderer's default.
type GanttSettings struct {
	// DisplayMode is "compact" to pack tasks that do not overlap onto one row.
	DisplayMode string
	// TopAxis draws the time axis above the tasks as well.
	TopAxis *bool
	// NumberSectionStyles is how many section colours repeat (default 4).
	NumberSectionStyles *int
	// AxisFormat and TickInterval are the defaults for a chart that has no
	// statement of its own.
	AxisFormat, TickInterval string
}

// Gantt is the gantt payload.
//
// **invariant:** DateFormat, AxisFormat, TickInterval and TodayMarker are
// held as Mermaid's database holds them, the text after the keyword and its
// one separating space with nothing trimmed, because the renderer compares
// them as they are (`off ` is not `off`); Excludes and Includes are the
// lower-cased tokens of every such statement, merged in order without
// repeats; the last statement of a kind that holds one value is the value.
type Gantt struct {
	// Sections are in the order of the text. Only the first can be Implicit.
	Sections []*GanttSection
	// DateFormat is the dayjs format of the dates ("" when the text has no
	// `dateFormat`).
	DateFormat string
	// AxisFormat is a d3 time format for the axis, TickInterval is `1day`,
	// `2week` and the like; both "" when the text has none.
	AxisFormat, TickInterval string
	// Excludes and Includes are days (`weekends`, a weekday name, a date)
	// that tasks skip, and days that stay in spite of that.
	Excludes, Includes []string
	// Weekday is the day a week starts on for tick marks (`monday`...); ""
	// means Sunday. Weekend is `friday` or `saturday`, the first of the two days
	// `weekends` means; "" means saturday.
	Weekday, Weekend string
	// TodayMarker is "off", a CSS style list, or "" for the default marker.
	TodayMarker string
	// InclusiveEndDates makes a task that ends on a date include that day.
	InclusiveEndDates bool
	Settings          GanttSettings
}

// Tasks lists every task in the order of the text, sections flattened.
func (g *Gantt) Tasks() []*GanttTask {
	var out []*GanttTask
	for _, s := range g.Sections {
		out = append(out, s.Tasks...)
	}
	return out
}

// TaskIDs gives the id each of [Gantt.Tasks] answers to: its own, or `taskN`
// where N counts the tasks that gave none, from 1.
func (g *Gantt) TaskIDs() []string {
	var out []string
	n := 0
	for _, t := range g.Tasks() {
		switch {
		case t.ID != "" || t.EmptyID:
			out = append(out, t.ID)
		default:
			n++
			out = append(out, "task"+strconv.Itoa(n))
		}
	}
	return out
}

// Compact reports whether tasks that do not overlap share a row: the option's
// value, which is the only place the setting can come from.
func (g *Gantt) Compact() bool { return g.Settings.DisplayMode == "compact" }

// ShowTopAxis reports whether the axis is also drawn above the tasks: the
// option, since the `topAxis` statement is an error in Mermaid 12.4.1 (its
// grammar calls a method its database does not have) and is not read.
func (g *Gantt) ShowTopAxis() bool {
	return g.Settings.TopAxis != nil && *g.Settings.TopAxis
}

// SectionStyles is how many section colours repeat before the first comes
// back.
func (g *Gantt) SectionStyles() int {
	if n := g.Settings.NumberSectionStyles; n != nil && *n > 0 {
		return *n
	}
	return 4
}

// TodayMarkerShown reports whether a line is drawn at today's date: not when
// the marker is exactly `off`.
func (g *Gantt) TodayMarkerShown() bool { return g.TodayMarker != "off" }

// TodayMarkerStyle is the marker's CSS, its commas made semicolons as the
// renderer makes them; "" for the default look.
func (g *Gantt) TodayMarkerStyle() string {
	if g.TodayMarker == "" || g.TodayMarker == "off" {
		return ""
	}
	return strings.ReplaceAll(g.TodayMarker, ",", ";")
}

// AxisFormatResolved is the d3 time format the axis uses: the statement's, else
// `%d` for the date format `D`, else the option, else `%Y-%m-%d`.
func (g *Gantt) AxisFormatResolved() string {
	switch {
	case g.AxisFormat != "":
		return g.AxisFormat
	case g.DateFormat == "D":
		return "%d"
	case g.Settings.AxisFormat != "":
		return g.Settings.AxisFormat
	}
	return "%Y-%m-%d"
}

var tickIntervalRe = regexp.MustCompile(`^([1-9][0-9]*)(millisecond|second|minute|hour|day|week|month)$`)

// TickIntervalResolved reads the tick interval the way the renderer does, from
// the statement or else the option: a count and a unit. ok is false when there
// is none or it does not match (`1day ` with a trailing space does not).
func (g *Gantt) TickIntervalResolved() (every int, unit string, ok bool) {
	s := g.TickInterval
	if s == "" {
		s = g.Settings.TickInterval
	}
	m := tickIntervalRe.FindStringSubmatch(s)
	if m == nil {
		return 0, "", false
	}
	n, err := strconv.Atoi(m[1])
	if err != nil || n <= 0 {
		return 0, "", false
	}
	return n, m[2], true
}

// WeekStart is the weekday a week of ticks starts on, lower case: the
// statement's or `sunday`.
func (g *Gantt) WeekStart() string {
	if g.Weekday == "" {
		return "sunday"
	}
	return g.Weekday
}

// --- clone and validate ---------------------------------------------------------

func (t GanttTime) clone() GanttTime {
	t.IDs = cloneStrings(t.IDs)
	return t
}

func (g *Gantt) clone() *Gantt {
	c := *g
	c.Excludes = cloneStrings(g.Excludes)
	c.Includes = cloneStrings(g.Includes)
	if g.Sections != nil {
		c.Sections = make([]*GanttSection, len(g.Sections))
		for i, s := range g.Sections {
			if s == nil {
				continue
			}
			v := *s
			if s.Tasks != nil {
				v.Tasks = make([]*GanttTask, len(s.Tasks))
				for j, t := range s.Tasks {
					if t == nil {
						continue
					}
					u := *t
					u.Start, u.End = t.Start.clone(), t.End.clone()
					if t.Link != nil {
						l := *t.Link
						u.Link = &l
					}
					v.Tasks[j] = &u
				}
			}
			c.Sections[i] = &v
		}
	}
	if g.Settings.TopAxis != nil {
		v := *g.Settings.TopAxis
		c.Settings.TopAxis = &v
	}
	if g.Settings.NumberSectionStyles != nil {
		v := *g.Settings.NumberSectionStyles
		c.Settings.NumberSectionStyles = &v
	}
	return &c
}

func (g *Gantt) validate() []error {
	var errs []error
	add := func(format string, a ...any) { errs = append(errs, fmt.Errorf("diagram: "+format, a...)) }
	keys := map[string]bool{}
	key := func(what, k string) {
		if k == "" {
			return
		}
		if keys[k] {
			add("duplicate %s key %q", what, k)
		}
		keys[k] = true
	}
	for i, s := range g.Sections {
		if s == nil {
			add("nil section at %d", i)
			continue
		}
		key("section", s.Key)
		if strings.ContainsAny(s.Name.Raw, "\n\r") {
			add("section %d has a line break in its name", i)
		}
		if s.Implicit && (i != 0 || s.Name.Raw != "") {
			add("section %d is implicit but is not the nameless first section", i)
		}
		for j, t := range s.Tasks {
			if t == nil {
				add("nil task at %d of section %d", j, i)
				continue
			}
			key("task", t.Key)
			errs = append(errs, t.validate()...)
		}
	}
	for _, list := range [][]string{g.Excludes, g.Includes} {
		seen := map[string]bool{}
		for _, tok := range list {
			switch {
			case tok == "" || strings.ContainsAny(tok, " \t\r\n,"):
				add("excludes or includes token %q is empty or has a separator in it", tok)
			case seen[tok]:
				add("excludes or includes repeats %q", tok)
			}
			seen[tok] = true
		}
	}
	switch g.Weekday {
	case "", "monday", "tuesday", "wednesday", "thursday", "friday", "saturday", "sunday":
	default:
		add("weekday %q is not a day", g.Weekday)
	}
	switch g.Weekend {
	case "", "friday", "saturday":
	default:
		add("weekend %q is neither friday nor saturday", g.Weekend)
	}
	return errs
}

func (t *GanttTask) validate() []error {
	var errs []error
	add := func(format string, a ...any) {
		errs = append(errs, fmt.Errorf("diagram: task %q: "+format, append([]any{t.Name.Raw}, a...)...))
	}
	checkTime := func(what string, v GanttTime, allowed ...GanttTimeKind) {
		ok := false
		for _, k := range allowed {
			ok = ok || v.Kind == k
		}
		if !ok {
			add("%s has a kind (%d) it cannot have", what, v.Kind)
			return
		}
		switch v.Kind {
		case GanttTimeAfter, GanttTimeUntil:
			if len(v.IDs) == 0 || v.Text != "" {
				add("%s names no task, or has text beside its ids", what)
			}
			for _, id := range v.IDs {
				if id == "" || strings.ContainsAny(id, " \t\r\n") {
					add("%s names the id %q", what, id)
				}
			}
		case GanttTimeDate, GanttTimeDuration:
			if len(v.IDs) != 0 {
				add("%s has ids beside its text", what)
			}
			if v.Text != strings.TrimFunc(v.Text, isJSSpaceRune) {
				add("%s text %q is not trimmed", what, v.Text)
			}
		default:
			if v.Text != "" || len(v.IDs) != 0 {
				add("%s is nothing and holds something", what)
			}
		}
	}
	if t.Name.Raw == "" || strings.ContainsAny(t.Name.Raw, ":\n\r") {
		add("name cannot be written: it is empty or has a colon or line break")
	}
	checkTime("start", t.Start, GanttTimeNone, GanttTimeDate, GanttTimeAfter)
	checkTime("end", t.End, GanttTimeNone, GanttTimeDate, GanttTimeUntil, GanttTimeDuration)
	if t.Start.Kind == GanttTimeNone && (t.ID != "" || t.EmptyID) {
		add("has an id field and no start: the text cannot say that")
	}
	if t.ID != "" && (strings.ContainsAny(t.ID, ",\n\r") || t.ID != strings.TrimFunc(t.ID, isJSSpaceRune)) {
		add("id %q cannot be written", t.ID)
	}
	if t.ID != "" && t.EmptyID {
		add("has an id and says its id field is empty")
	}
	if t.Link != nil && t.ID == "" && t.EmptyID {
		add("has a link and no id for a click to name it by")
	}
	if t.Link != nil && t.Link.Href == "" && t.Link.Callback == "" {
		add("has a link with no address and no callback")
	}
	if t.Link != nil && t.Link.Callback == "" && t.Link.Args != "" {
		add("has callback arguments and no callback")
	}
	return errs
}
