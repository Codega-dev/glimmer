package mermaid

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/diagram"
)

func ganttDocFrom(t *testing.T, src string) *diagram.Doc {
	t.Helper()
	d := Parse(src)
	if d.Kind != diagram.KindGantt {
		t.Fatalf("kind %s", d.Kind)
	}
	if err := d.Validate(); err != nil {
		t.Fatal(err)
	}
	return d
}

var ganttToday = time.Date(2030, 6, 15, 9, 30, 0, 0, time.UTC)

func gDay(y int, m time.Month, d int) time.Time { return time.Date(y, m, d, 0, 0, 0, 0, time.UTC) }

func TestGanttSchedule_Basics(t *testing.T) {
	d := ganttDocFrom(t, `gantt
    dateFormat YYYY-MM-DD
    section A
    One   :a, 2014-01-01, 3d
    Two   :b, after a, 2d
    Three : 12h
    Four  :d, 2014-01-01, until b
    Five  :e, after b d, 1w
`)
	s := d.Gantt.Schedule(ganttToday)
	want := []struct {
		id         string
		start, end time.Time
	}{
		{"a", gDay(2014, 1, 1), gDay(2014, 1, 4)},
		{"b", gDay(2014, 1, 4), gDay(2014, 1, 6)},
		{"task1", gDay(2014, 1, 6), gDay(2014, 1, 6).Add(12 * time.Hour)},
		{"d", gDay(2014, 1, 1), gDay(2014, 1, 4)},
		{"e", gDay(2014, 1, 6), gDay(2014, 1, 13)},
	}
	if len(s.Slots) != len(want) || s.UsedToday {
		t.Fatalf("slots %v, used ganttToday %v", s.Slots, s.UsedToday)
	}
	for i, w := range want {
		g := s.Slots[i]
		if !g.Resolved || g.ID != w.id || !g.Start.Equal(w.start) || !g.End.Equal(w.end) {
			t.Errorf("slot %d: %v, want %s %s to %s", i, g, w.id, w.start, w.end)
		}
	}
	if sl, ok := s.Slot("b"); !ok || sl.ID != "b" {
		t.Errorf("Slot(b) = %v %v", sl, ok)
	}
	if s.Passes != 1 {
		t.Errorf("%d passes", s.Passes)
	}
}

// Where Mermaid reads the clock, the date given is used, and the result says so.
func TestGanttSchedule_TodayIsAParameter(t *testing.T) {
	d := ganttDocFrom(t, "gantt\n    dateFormat YYYY-MM-DD\n    A :a, 2014-01-01, 1d\n    B :b, after nobody, 2d\n    C :c, 2014-01-01, until nobody\n")
	s := d.Gantt.Schedule(ganttToday)
	if !s.UsedToday || s.Slots[0].UsedToday || !s.Slots[1].UsedToday || !s.Slots[2].UsedToday {
		t.Errorf("used ganttToday: %v %+v", s.UsedToday, s.Slots)
	}
	if !s.Slots[1].Start.Equal(gDay(2030, 6, 15)) || !s.Slots[1].End.Equal(gDay(2030, 6, 17)) || !s.Slots[2].End.Equal(gDay(2030, 6, 15)) {
		t.Errorf("slots %v", s.Slots)
	}
	if len(s.Slots[1].Warnings) != 1 || !strings.Contains(s.Slots[1].Warnings[0], "nobody") {
		t.Errorf("warnings %q", s.Slots[1].Warnings)
	}
	// Another date, given in another zone: the calendar date it carries.
	zone := time.FixedZone("UTC+14", 14*3600)
	other := time.Date(2031, 1, 2, 23, 59, 0, 0, zone)
	s2 := d.Gantt.Schedule(other)
	if !s2.Slots[1].Start.Equal(gDay(2031, 1, 2)) {
		t.Errorf("other ganttToday: %v", s2.Slots[1])
	}
	// A format with no year takes the year, month and day of ganttToday.
	d = ganttDocFrom(t, "gantt\n    dateFormat HH:mm\n    A :a, 10:30, 2h\n")
	s = d.Gantt.Schedule(ganttToday)
	if !s.Slots[0].Start.Equal(time.Date(2030, 6, 15, 10, 30, 0, 0, time.UTC)) || !s.Slots[0].UsedToday {
		t.Errorf("a time of day: %v", s.Slots[0])
	}
	// The same text, the same date: the same schedule, however often and wherever.
	if again := d.Gantt.Schedule(ganttToday); !reflect.DeepEqual(again, s) {
		t.Errorf("not repeatable")
	}
}

// A schedule is wall-clock arithmetic: a day is 24 hours, with no summer time,
// whatever the machine's zone.
func TestGanttSchedule_NoDaylightSaving(t *testing.T) {
	d := ganttDocFrom(t, "gantt\n    dateFormat YYYY-MM-DD\n    A :a, 2020-11-01, 1d\n    B :b, 2020-03-08, 1d\n    C :c, 2020-03-07, 24h\n    D :d, 2020-03-07, 1M\n")
	for _, tz := range []string{"UTC", "America/Los_Angeles", "Australia/Lord_Howe", "Asia/Kolkata"} {
		loc, err := time.LoadLocation(tz)
		if err != nil {
			t.Skip("no zone data")
		}
		prev := time.Local
		time.Local = loc
		s := d.Gantt.Schedule(ganttToday.In(loc))
		time.Local = prev
		for i, sl := range s.Slots {
			if i < 3 && sl.End.Sub(sl.Start) != 24*time.Hour {
				t.Errorf("%s: slot %d lasts %s", tz, i, sl.End.Sub(sl.Start))
			}
			if sl.Start.Location() != time.UTC || sl.End.Location() != time.UTC {
				t.Errorf("%s: slot %d is in %s", tz, i, sl.Start.Location())
			}
		}
	}
}

func TestGanttSchedule_Excludes(t *testing.T) {
	d := ganttDocFrom(t, `gantt
    dateFormat YYYY-MM-DD
    excludes weekends, 2014-01-08
    includes 2014-01-04
    section A
    One :a, 2014-01-02, 3d
    Two :b, after a, 2d
    Three :c, 2014-01-02, 2014-01-07
`)
	s := d.Gantt.Schedule(ganttToday)
	// One: Thursday to Saturday-and-Sunday-aware: the 3rd is a Friday (kept), the 4th a
	// Saturday that includes puts back, the 5th a Sunday.
	if sl := s.Slots[0]; !sl.End.Equal(gDay(2014, 1, 6)) || !sl.HasRenderEnd {
		t.Errorf("One: %v render end %v %s", sl, sl.HasRenderEnd, sl.RenderEnd)
	}
	if sl := s.Slots[1]; !sl.Start.Equal(gDay(2014, 1, 6)) || !sl.End.Equal(gDay(2014, 1, 9)) {
		t.Errorf("Two: %v", sl)
	}
	if sl := s.Slots[2]; !sl.ManualEnd || !sl.End.Equal(gDay(2014, 1, 7)) || sl.HasRenderEnd {
		t.Errorf("Three: %v", sl)
	}
	// Nothing left to work on.
	d = ganttDocFrom(t, "gantt\n    dateFormat YYYY-MM-DD\n    excludes weekends, monday, tuesday, wednesday, thursday, friday\n    A :a, 2019-02-01, 7d\n    B :b, 2019-02-01, 1d\n")
	s = d.Gantt.Schedule(ganttToday)
	if s.Slots[0].Resolved || !strings.Contains(s.Slots[0].Reason, "excludes") {
		t.Errorf("excluded everything: %v", s.Slots[0])
	}
}

func TestGanttSchedule_UnplacedTasks(t *testing.T) {
	d := ganttDocFrom(t, `gantt
    dateFormat YYYY-MM-DD
    A :a, banana, 1d
    B :b, after a, 1d
    C :c, after d, 1d
    D :d, after c, 1d
    E :e, 2014-01-01, 1d
    F :f, after e, 1d
`)
	s := d.Gantt.Schedule(ganttToday)
	got := ""
	for _, sl := range s.Slots {
		if sl.Resolved {
			got += "+"
		} else {
			got += "-"
		}
	}
	if got != "----++" || !strings.Contains(s.Slots[0].Reason, "banana") || s.Passes != 11 {
		t.Errorf("%s, passes %d: %v", got, s.Passes, s.Slots)
	}
	// A task with no start and nothing before it.
	d = ganttDocFrom(t, "gantt\n    dateFormat YYYY-MM-DD\n    A : 2d\n    B :b, 2014-01-01, 1d\n")
	if sl := d.Gantt.Schedule(ganttToday).Slots[0]; sl.Resolved || !strings.Contains(sl.Reason, "no task before") {
		t.Errorf("first task: %v", sl)
	}
}

func TestGanttModel_CloneIsDeep(t *testing.T) {
	d := ganttDocFrom(t, "gantt\n    dateFormat YYYY-MM-DD\n    excludes weekends\n    includes 2014-01-04\n    section A\n    One :crit, a, 2014-01-01, until b c\n    Two :b, after a, 2d\n    click a href \"x\"\n    %%{init: {}}%%\n")
	d.Gantt.Settings.TopAxis = new(bool)
	n := 5
	d.Gantt.Settings.NumberSectionStyles = &n
	c := d.Clone()
	if !reflect.DeepEqual(c.Gantt, d.Gantt) {
		t.Fatalf("clone differs:\n%+v\n%+v", c.Gantt, d.Gantt)
	}
	c.Gantt.Sections[0].Tasks[0].End.IDs[0] = "zz"
	c.Gantt.Sections[0].Tasks[0].Link.Href = "y"
	c.Gantt.Sections[0].Tasks[1].Name.Raw = "Other"
	c.Gantt.Excludes[0] = "monday"
	c.Gantt.Includes = append(c.Gantt.Includes, "x")
	*c.Gantt.Settings.TopAxis = true
	*c.Gantt.Settings.NumberSectionStyles = 9
	c.Gantt.Sections = append(c.Gantt.Sections, &diagram.GanttSection{})
	o := d.Gantt
	if o.Sections[0].Tasks[0].End.IDs[0] != "b" || o.Sections[0].Tasks[0].Link.Href != "x" || o.Sections[0].Tasks[1].Name.Raw != "Two" ||
		o.Excludes[0] != "weekends" || len(o.Includes) != 1 || *o.Settings.TopAxis || *o.Settings.NumberSectionStyles != 5 || len(o.Sections) != 1 {
		t.Errorf("clone shares memory with the original: %+v", o)
	}
	if err := d.Validate(); err != nil {
		t.Errorf("original: %v", err)
	}
}

func TestGanttModel_Validate(t *testing.T) {
	good := func() *diagram.Doc {
		return ganttDocFrom(t, "gantt\n    dateFormat YYYY-MM-DD\n    section A\n    One :a, 2014-01-01, 2d\n    Two :b, after a, 2d\n    click a href \"x\"\n")
	}
	if err := good().Validate(); err != nil {
		t.Fatal(err)
	}
	for name, mod := range map[string]func(g *diagram.Gantt){
		"a task with a bad kind":    func(g *diagram.Gantt) { g.Sections[0].Tasks[0].Start.Kind = 99 },
		"an after with no ids":      func(g *diagram.Gantt) { g.Sections[0].Tasks[1].Start.IDs = nil },
		"an after with a spaced id": func(g *diagram.Gantt) { g.Sections[0].Tasks[1].Start.IDs = []string{"a b"} },
		"text beside ids":           func(g *diagram.Gantt) { g.Sections[0].Tasks[1].Start.Text = "x" },
		"an end that is after": func(g *diagram.Gantt) {
			g.Sections[0].Tasks[0].End = diagram.GanttTime{Kind: diagram.GanttTimeAfter, IDs: []string{"b"}}
		},
		"an id and no start":           func(g *diagram.Gantt) { g.Sections[0].Tasks[0].Start = diagram.GanttTime{} },
		"an id with a comma":           func(g *diagram.Gantt) { g.Sections[0].Tasks[0].ID = "a,b" },
		"an empty name":                func(g *diagram.Gantt) { g.Sections[0].Tasks[0].Name.Raw = "" },
		"a colon in a name":            func(g *diagram.Gantt) { g.Sections[0].Tasks[0].Name.Raw = "a:b" },
		"a line break in a section":    func(g *diagram.Gantt) { g.Sections[0].Name.Raw = "a\nb" },
		"a duplicate key":              func(g *diagram.Gantt) { g.Sections[0].Tasks[1].Key = g.Sections[0].Tasks[0].Key },
		"a nil task":                   func(g *diagram.Gantt) { g.Sections[0].Tasks[1] = nil },
		"a nil section":                func(g *diagram.Gantt) { g.Sections = append(g.Sections, nil) },
		"an implicit section later":    func(g *diagram.Gantt) { g.Sections = append(g.Sections, &diagram.GanttSection{Implicit: true}) },
		"an empty link":                func(g *diagram.Gantt) { g.Sections[0].Tasks[0].Link = &diagram.GanttLink{} },
		"arguments with no callback":   func(g *diagram.Gantt) { g.Sections[0].Tasks[0].Link.Args = "1" },
		"a link and an empty id":       func(g *diagram.Gantt) { g.Sections[0].Tasks[0].ID, g.Sections[0].Tasks[0].EmptyID = "", true },
		"a repeated exclude":           func(g *diagram.Gantt) { g.Excludes = []string{"a", "a"} },
		"an include with a separator":  func(g *diagram.Gantt) { g.Includes = []string{"a b"} },
		"a weekday that is no day":     func(g *diagram.Gantt) { g.Weekday = "someday" },
		"a weekend that is no weekend": func(g *diagram.Gantt) { g.Weekend = "sunday" },
	} {
		d := good()
		mod(d.Gantt)
		if d.Validate() == nil {
			t.Errorf("%s: Validate accepts it", name)
		}
	}
	d := good()
	d.Gantt = nil
	if d.Validate() == nil {
		t.Errorf("a gantt with no payload validates")
	}
	d = good()
	d.Pie = &diagram.Pie{}
	if d.Validate() == nil {
		t.Errorf("a gantt with a pie payload validates")
	}
}

func TestGanttModel_Helpers(t *testing.T) {
	g := &diagram.Gantt{}
	if g.TaskIDs() != nil || g.Compact() || g.ShowTopAxis() || g.SectionStyles() != 4 || g.WeekStart() != "sunday" || g.AxisFormatResolved() != "%Y-%m-%d" || !g.TodayMarkerShown() {
		t.Errorf("empty chart helpers")
	}
	g.Sections = []*diagram.GanttSection{{Tasks: []*diagram.GanttTask{{ID: "x"}, {}, {EmptyID: true}, {}}}}
	if got := g.TaskIDs(); !reflect.DeepEqual(got, []string{"x", "task1", "", "task2"}) {
		t.Errorf("ids %q", got)
	}
	if (diagram.GanttTime{Kind: diagram.GanttTimeAfter, IDs: []string{"a", "b"}}).String() != "after a b" ||
		(diagram.GanttTime{Kind: diagram.GanttTimeUntil, IDs: []string{"a"}}).String() != "until a" ||
		(diagram.GanttTime{Kind: diagram.GanttTimeDuration, Text: "3d"}).String() != "3d" || (diagram.GanttTime{}).String() != "" {
		t.Errorf("GanttTime.String")
	}
}

// A span too long to count excluded days in is unplaced, not a stall.
func TestGanttSchedule_ALongSpanWithExcludesIsBounded(t *testing.T) {
	d := ganttDocFrom(t, "gantt\n    dateFormat YYYY-MM-DD\n    excludes 2014-01-02\n    A :a, 2014-01-01, 3000000d\n    B :b, 2014-01-01, 10000d\n")
	start := time.Now()
	s := d.Gantt.Schedule(ganttToday)
	if time.Since(start) > 20*time.Second {
		t.Errorf("took %s", time.Since(start))
	}
	if s.Slots[0].Resolved || !strings.Contains(s.Slots[0].Reason, "too long") || !s.Slots[1].Resolved {
		t.Errorf("%v", s.Slots)
	}
}
