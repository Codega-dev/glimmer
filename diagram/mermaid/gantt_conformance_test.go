package mermaid

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/diagram"
)

// Parser and schedule conformance of the gantt reader against Mermaid 12.4.1,
// in the way of TestConformance_Flowchart: the fixtures under
// testdata/conformance/gantt hold what Mermaid's own database holds after
// parsing (the settings, the sections, the tasks) and what getTasks() makes of
// the tasks (start, end and the end the bar is drawn to), with the clock fixed
// at ganttFixtureToday and the time zone at UTC, written by
// testdata/conformance/gen/gen.mjs.

// ganttFixtureToday is the instant gen.mjs gives Mermaid's `new Date()`.
var ganttFixtureToday = time.Date(2030, 6, 15, 9, 30, 0, 0, time.UTC)

type ganttFixture struct {
	OK                bool     `json:"ok"`
	Error             string   `json:"error"`
	Title             string   `json:"title"`
	AccTitle          string   `json:"accTitle"`
	AccDescr          string   `json:"accDescr"`
	DateFormat        string   `json:"dateFormat"`
	AxisFormat        string   `json:"axisFormat"`
	TickInterval      *string  `json:"tickInterval"`
	TodayMarker       string   `json:"todayMarker"`
	Excludes          []string `json:"excludes"`
	Includes          []string `json:"includes"`
	Weekday           string   `json:"weekday"`
	InclusiveEndDates bool     `json:"inclusiveEndDates"`
	TopAxis           bool     `json:"topAxis"`
	DisplayMode       string   `json:"displayMode"`
	Sections          []string `json:"sections"`
	Links             []struct {
		ID   string `json:"id"`
		Href string `json:"href"`
	} `json:"links"`
	Tasks []struct {
		ID        string   `json:"id"`
		Name      string   `json:"name"`
		Section   string   `json:"section"`
		Active    bool     `json:"active"`
		Done      bool     `json:"done"`
		Crit      bool     `json:"crit"`
		Milestone bool     `json:"milestone"`
		Vert      bool     `json:"vert"`
		Classes   []string `json:"classes"`
		Start     *string  `json:"start"`
		End       *string  `json:"end"`
		RenderEnd *string  `json:"renderEnd"`
		ManualEnd bool     `json:"manualEnd"`
	} `json:"tasks"`
	ScheduleError string `json:"scheduleError"`
	Config        struct {
		DisplayMode         *string  `json:"displayMode"`
		TopAxis             *bool    `json:"topAxis"`
		NumberSectionStyles *float64 `json:"numberSectionStyles"`
		AxisFormat          *string  `json:"axisFormat"`
		TickInterval        *string  `json:"tickInterval"`
	} `json:"config"`
}

func ganttTime(t *testing.T, p *string) (time.Time, bool) {
	if p == nil {
		return time.Time{}, false
	}
	text := *p
	// JavaScript writes a year outside 0 to 9999 as a sign and six digits.
	years := 0
	if len(text) > 7 && (text[0] == '+' || text[0] == '-') {
		y, err := strconv.Atoi(text[1:7])
		if err != nil {
			t.Fatalf("fixture time %q: %v", text, err)
		}
		if text[0] == '-' {
			y = -y
		}
		years = y - 2000
		text = "2000" + text[7:]
	}
	v, err := time.Parse(time.RFC3339Nano, text)
	if err != nil {
		t.Fatalf("fixture time %q: %v", *p, err)
	}
	return v.UTC().AddDate(years, 0, 0), true
}

// compareGantt compares the reading and the schedule with the fixture.
func compareGantt(t *testing.T, fx *ganttFixture, d *diagram.Doc, src string) []string {
	var diffs []string
	eq := func(name string, want, got any) {
		if fmt.Sprint(want) != fmt.Sprint(got) {
			diffs = append(diffs, fmt.Sprintf("%s: got %v, want %v", name, got, want))
		}
	}
	g := d.Gantt
	if !strings.HasPrefix(strings.TrimLeft(src, " \t\r\n"), "---") {
		eq("title", sameText(strings.TrimSpace(mermaidText(fx.Title))), sameText(d.Title))
	}
	eq("accTitle", fx.AccTitle, d.AccTitle)
	eq("accDescr", fx.AccDescr, d.AccDescr)
	eq("dateFormat", fx.DateFormat, g.DateFormat)
	eq("axisFormat", fx.AxisFormat, g.AxisFormat)
	tick := ""
	if fx.TickInterval != nil {
		tick = *fx.TickInterval
	}
	eq("tickInterval", tick, g.TickInterval)
	eq("todayMarker", fx.TodayMarker, g.TodayMarker)
	eq("excludes", fx.Excludes, g.Excludes)
	eq("includes", fx.Includes, g.Includes)
	wd := g.Weekday
	if wd == "" {
		wd = "sunday"
	}
	eq("weekday", fx.Weekday, wd)
	eq("inclusiveEndDates", fx.InclusiveEndDates, g.InclusiveEndDates)

	// Sections: the names the database lists, trimmed (the model trims).
	var wantSec, gotSec []string
	for _, s := range fx.Sections {
		wantSec = append(wantSec, sameText(mermaidText(strings.TrimSpace(s))))
	}
	for _, s := range g.Sections {
		if !s.Implicit {
			gotSec = append(gotSec, sameText(s.Name.Raw))
		}
	}
	eq("sections", wantSec, gotSec)

	// Tasks.
	tasks := g.Tasks()
	ids := g.TaskIDs()
	secOf := map[*diagram.GanttTask]string{}
	for _, s := range g.Sections {
		for _, tk := range s.Tasks {
			secOf[tk] = s.Name.Raw
		}
	}
	// A `click` for an id Mermaid does not find has no effect there and is raw
	// here; whether it was ignored is the clickable check below.
	// A task with no field or more than three fails to schedule in Mermaid (its
	// database reads the start of a field that is not there); it is raw here.
	cannotSchedule := strings.Contains(fx.ScheduleError, "reading 'type'")
	for _, r := range d.Raw {
		t := strings.TrimSpace(r.Text)
		if !strings.HasPrefix(t, "click") && !(cannotSchedule && strings.Contains(t, ":")) {
			diffs = append(diffs, fmt.Sprintf("raw statement %q", r.Text))
		}
	}
	if len(fx.Tasks) != len(tasks) {
		if fx.ScheduleError == "" {
			diffs = append(diffs, fmt.Sprintf("%d tasks, want %d", len(tasks), len(fx.Tasks)))
		}
	}
	linkOf := map[string]string{}
	for _, l := range fx.Links {
		linkOf[l.ID] = l.Href
	}
	for i, ft := range fx.Tasks {
		if i >= len(tasks) {
			break
		}
		tk := tasks[i]
		who := fmt.Sprintf("task %d (%s)", i, ft.ID)
		eq(who+" id", ft.ID, ids[i])
		eq(who+" name", sameText(mermaidText(strings.TrimSpace(ft.Name))), sameText(tk.Name.Raw))
		eq(who+" section", sameText(mermaidText(strings.TrimSpace(ft.Section))), sameText(secOf[tk]))
		eq(who+" tags", fmt.Sprint(ft.Active, ft.Done, ft.Crit, ft.Milestone, ft.Vert),
			fmt.Sprint(tk.Tags.Active, tk.Tags.Done, tk.Tags.Crit, tk.Tags.Milestone, tk.Tags.Vert))
		_, had := withoutClickable(ft.Classes)
		eq(who+" clickable", had, tk.Link != nil)
		if href, ok := linkOf[ft.ID]; ok && tk.Link != nil && tk.Link.Href != "" && !sameURL(href, tk.Link.Href) && !strings.HasPrefix(href, "about:") {
			diffs = append(diffs, fmt.Sprintf("%s href: got %q, want %q", who, tk.Link.Href, href))
		}
	}

	// The schedule.
	sch := g.Schedule(ganttFixtureToday)
	if fx.ScheduleError != "" {
		unplaced := 0
		for _, s := range sch.Slots {
			if !s.Resolved {
				unplaced++
			}
		}
		if unplaced == 0 && len(d.Raw) == 0 {
			diffs = append(diffs, "Mermaid cannot schedule it ("+fx.ScheduleError+") and every task is placed here")
		}
	} else {
		for i, ft := range fx.Tasks {
			if i >= len(sch.Slots) {
				break
			}
			s := sch.Slots[i]
			who := fmt.Sprintf("task %d (%s)", i, ft.ID)
			if ft.End == nil {
				// Mermaid leaves a task that waits on one that never gets dates, or
				// is in a cycle, without them after its eleven passes.
				if s.Resolved {
					diffs = append(diffs, who+" is placed here and has no dates in Mermaid")
				}
				continue
			}
			if !s.Resolved {
				diffs = append(diffs, fmt.Sprintf("%s is not placed: %s", who, s.Reason))
				continue
			}
			ws, _ := ganttTime(t, ft.Start)
			we, _ := ganttTime(t, ft.End)
			if !s.Start.Equal(ws) {
				diffs = append(diffs, fmt.Sprintf("%s start: got %s, want %s", who, s.Start.Format(time.RFC3339Nano), ws.Format(time.RFC3339Nano)))
			}
			if !s.End.Equal(we) {
				diffs = append(diffs, fmt.Sprintf("%s end: got %s, want %s", who, s.End.Format(time.RFC3339Nano), we.Format(time.RFC3339Nano)))
			}
			wr, hasR := ganttTime(t, ft.RenderEnd)
			if s.HasRenderEnd != hasR || hasR && !s.RenderEnd.Equal(wr) {
				diffs = append(diffs, fmt.Sprintf("%s render end: got %v %s, want %v %s", who, s.HasRenderEnd, s.RenderEnd.Format(time.RFC3339Nano), hasR, wr.Format(time.RFC3339Nano)))
			}
			eq(who+" manual end", ft.ManualEnd, s.ManualEnd)
		}
	}

	// Settings, a default counting as a match for an option the text did not set.
	st := g.Settings
	if fx.Config.DisplayMode != nil {
		eq("displayMode", *fx.Config.DisplayMode, st.DisplayMode)
	}
	if fx.Config.TopAxis != nil {
		eq("config topAxis", *fx.Config.TopAxis, st.TopAxis != nil && *st.TopAxis)
	}
	if fx.Config.NumberSectionStyles != nil {
		eq("numberSectionStyles", int(*fx.Config.NumberSectionStyles), g.SectionStyles())
	}
	if fx.Config.AxisFormat != nil {
		want := *fx.Config.AxisFormat
		got := st.AxisFormat
		if got == "" {
			got = "%Y-%m-%d"
		}
		eq("config axisFormat", want, got)
	}
	if fx.Config.TickInterval != nil {
		eq("config tickInterval", *fx.Config.TickInterval, st.TickInterval)
	}
	return diffs
}

// ganttConformanceKnown lists the corpus files where the reading or the
// schedule differs from Mermaid's, with the reason; none today.
var ganttConformanceKnown = map[string]string{}

func TestConformance_Gantt(t *testing.T) {
	n, rejected, scheduleErrors, tasks := 0, 0, 0, 0
	for _, dir := range []string{"mermaid-12.4.1/gantt", "gantt-schedule"} {
		files, _ := filepath.Glob(filepath.Join("testdata", "conformance", "gantt", dir, "*.json"))
		if len(files) == 0 {
			t.Fatalf("no fixtures in %s", dir)
		}
		for _, f := range files {
			base := strings.TrimSuffix(filepath.Base(f), ".json")
			name := dir + "/" + base
			var fx ganttFixture
			b, err := os.ReadFile(f)
			if err == nil {
				err = json.Unmarshal(b, &fx)
			}
			if err != nil {
				t.Fatalf("%s: %v", f, err)
			}
			src := readFile(t, filepath.Join("testdata", "corpus", dir, base+".mmd"))
			d := mustParse(t, src)
			n++
			if !fx.OK {
				rejected++
				if len(d.Raw) == 0 {
					t.Errorf("%s: Mermaid rejects it (%s) but ours reads it whole", name, fx.Error)
				}
				continue
			}
			if d.Kind != diagram.KindGantt {
				t.Errorf("%s: kind %s", name, d.Kind)
				continue
			}
			if fx.ScheduleError != "" {
				scheduleErrors++
			}
			tasks += len(fx.Tasks)
			diffs := compareGantt(t, &fx, d, src)
			if reason, known := ganttConformanceKnown[name]; known {
				if len(diffs) == 0 {
					t.Errorf("%s is listed as a known difference (%s) and has none", name, reason)
				}
				continue
			}
			for _, x := range diffs {
				t.Errorf("%s: %s", name, x)
			}
		}
	}
	if n != 201 {
		t.Errorf("%d fixtures, want 201", n)
	}
	t.Logf("%d fixtures, %d rejected by Mermaid, %d it cannot schedule, %d tasks compared", n, rejected, scheduleErrors, tasks)
}
