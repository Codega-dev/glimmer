package mermaid

import (
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/diagram"
)

var ganttCorpusDirs = []string{"mermaid-12.4.1/gantt", "gantt-schedule"}

// Every gantt corpus file reads into a document whose source map has no gap,
// whose Write is its text, and which validates, in its own form and with every
// line ending turned to CRLF, to a lone CR, with the final newline cut and with
// a blank line in front.
func TestGanttCorpus_SpansCover(t *testing.T) {
	n := 0
	for _, dir := range ganttCorpusDirs {
		for _, f := range corpusFiles(t, dir) {
			src := readFile(t, f)
			for name, text := range map[string]string{
				"as is":         src,
				"CRLF":          strings.ReplaceAll(src, "\n", "\r\n"),
				"no final EOL":  strings.TrimRight(src, "\r\n"),
				"lone CR":       strings.ReplaceAll(src, "\n", "\r"),
				"leading blank": "\n  \n" + src,
			} {
				d := Parse(text)
				if err := d.Source.Check(); err != nil {
					t.Errorf("%s (%s): %v", f, name, err)
				}
				if got := (codec{}).Write(d); got != text {
					t.Errorf("%s (%s): Write differs from the input", f, name)
				}
				if err := d.Validate(); err != nil {
					t.Errorf("%s (%s): %v", f, name, err)
				}
				if name == "CRLF" {
					// Same reading as the LF text, line ending aside.
					lf := Parse(src)
					if len(d.Raw) != len(lf.Raw) || d.Kind != lf.Kind {
						t.Errorf("%s: CRLF reads differently: raw %d vs %d, kind %s vs %s", f, len(d.Raw), len(lf.Raw), d.Kind, lf.Kind)
					}
				}
			}
			n++
		}
	}
	if n != 201 {
		t.Errorf("%d gantt corpus files, want 201", n)
	}
}

// A gantt document with a hole punched anywhere still reads: the reader never
// panics and its source map never loses a byte, whatever the damage.
func TestGanttParse_TotalOnMutations(t *testing.T) {
	var files []string
	for _, dir := range ganttCorpusDirs {
		files = append(files, corpusFiles(t, dir)...)
	}
	r := rand.New(rand.NewSource(1))
	const alphabet = "[]{}()|\"'-=>.%;:,#& \t`xo<\n\r0123456789"
	for _, f := range files {
		base := readFile(t, f)
		for k := 0; k < 16; k++ {
			s := []byte(base)
			for m := 0; m < 1+r.Intn(3) && len(s) > 0; m++ {
				i := r.Intn(len(s))
				switch r.Intn(4) {
				case 0:
					s = append(s[:i], s[min(len(s), i+1+r.Intn(8)):]...)
				case 1:
					j := min(len(s), i+r.Intn(20))
					s = append(append(append([]byte{}, s[:j]...), s[i:j]...), s[j:]...)
				case 2:
					s[i] = alphabet[r.Intn(len(alphabet))]
				default:
					s = s[:i]
				}
			}
			func() {
				defer func() {
					if e := recover(); e != nil {
						t.Fatalf("%s: panic %v on %q", f, e, s)
					}
				}()
				mustParse(t, string(s))
			}()
		}
	}
}

// Which corpus files hold raw statements, and why: Mermaid accepts the
// statement and ignores it (a `click` for an id that is not there), rejects it
// (`topAxis`, text after a task's data) or cannot schedule the task (a task
// with more than three fields, or only tags).
var ganttRawFiles = map[string]string{
	"mermaid-12.4.1/gantt/044.mmd": "click for the id __proto__, which Mermaid cannot find",
	"gantt-schedule/032.mmd":       "topAxis, an error in 12.4.1",
	"gantt-schedule/042.mmd":       "a comma in the date makes four fields",
	"gantt-schedule/055.mmd":       "a comma in the date makes four fields",
	"gantt-schedule/056.mmd":       "a comma in the date makes four fields",
	"gantt-schedule/105.mmd":       "a comma in the date makes four fields",
	"gantt-schedule/113.mmd":       "a task of tags only",
	"gantt-schedule/114.mmd":       "four fields",
	"gantt-schedule/116.mmd":       "text after the data",
}

func TestGanttCorpus_Raw(t *testing.T) {
	got := map[string]bool{}
	for _, dir := range ganttCorpusDirs {
		for _, f := range corpusFiles(t, dir) {
			if d := Parse(readFile(t, f)); len(d.Raw) > 0 {
				got[dir+"/"+filepath.Base(f)] = true
			}
		}
	}
	for name := range got {
		if _, ok := ganttRawFiles[name]; !ok {
			t.Errorf("%s holds raw statements and is not listed", name)
		}
	}
	for name, why := range ganttRawFiles {
		if !got[name] {
			t.Errorf("%s (%s) holds no raw statement", name, why)
		}
	}
}

// --- the reading ---------------------------------------------------------------

func ganttTasks(d *diagram.Doc) []*diagram.GanttTask { return d.Gantt.Tasks() }

func TestGanttRead_Model(t *testing.T) {
	src := "gantt\n    title  The  plan \n    dateFormat  YYYY-MM-DD \n    axisFormat %d/%m\n    tickInterval 1week\n" +
		"    excludes Weekends, 2014-01-10\n    excludes monday 2014-01-10\n    includes 2014-01-11\n    weekday monday\n    weekend friday\n" +
		"    todayMarker off\n    inclusiveEndDates\n    accTitle: Acc\n    accDescr: Desc\n" +
		"    Lead :a0, 2014-01-01, 1d\n" +
		"    section  One \n" +
		"    A  :crit, active, a1, 2014-01-01, until a2\n" +
		"    B : after a1 a0 , 1.5w\n" +
		"    C :, 2014-01-01, \n" +
		"    D : 3h\n" +
		"    section Two\n" +
		"    E :a2, 2014-02-01, 2014-02-04\n" +
		"    click a1 href \"https://example.invalid/a\"\n" +
		"    click a2 call go(1, \"x\") href \"https://example.invalid/b\"\n" +
		"    click task2 call later\n"
	d := mustParse(t, src)
	if len(d.Raw) != 0 {
		t.Fatalf("raw %q", rawTexts(d))
	}
	g := d.Gantt
	if d.Title != "The  plan" || d.AccTitle != "Acc" || d.AccDescr != "Desc" {
		t.Errorf("title %q %q %q", d.Title, d.AccTitle, d.AccDescr)
	}
	if g.DateFormat != " YYYY-MM-DD " || g.AxisFormat != "%d/%m" || g.TickInterval != "1week" || g.TodayMarker != "off" {
		t.Errorf("settings %q %q %q %q", g.DateFormat, g.AxisFormat, g.TickInterval, g.TodayMarker)
	}
	if fmt.Sprint(g.Excludes) != "[weekends 2014-01-10 monday]" || fmt.Sprint(g.Includes) != "[2014-01-11]" {
		t.Errorf("excludes %v includes %v", g.Excludes, g.Includes)
	}
	if g.Weekday != "monday" || g.Weekend != "friday" || !g.InclusiveEndDates {
		t.Errorf("weekday %q weekend %q inclusive %v", g.Weekday, g.Weekend, g.InclusiveEndDates)
	}
	if len(g.Sections) != 3 || !g.Sections[0].Implicit || g.Sections[1].Name.Raw != "One" || g.Sections[2].Name.Raw != "Two" {
		t.Fatalf("sections %+v", g.Sections)
	}
	ts := ganttTasks(d)
	if len(ts) != 6 {
		t.Fatalf("%d tasks", len(ts))
	}
	a := ts[1]
	if a.ID != "a1" || a.Name.Raw != "A" || !a.Tags.Crit || !a.Tags.Active || a.Tags.Done ||
		a.Start.Kind != diagram.GanttTimeDate || a.Start.Text != "2014-01-01" ||
		a.End.Kind != diagram.GanttTimeUntil || fmt.Sprint(a.End.IDs) != "[a2]" {
		t.Errorf("A: %+v", a)
	}
	if a.Link == nil || a.Link.Href != "https://example.invalid/a" || a.Link.Callback != "" {
		t.Errorf("A's link %+v", a.Link)
	}
	b := ts[2]
	if b.ID != "" || b.Start.Kind != diagram.GanttTimeAfter || fmt.Sprint(b.Start.IDs) != "[a1 a0]" || b.End.Kind != diagram.GanttTimeDuration || b.End.Text != "1.5w" {
		t.Errorf("B: %+v", b)
	}
	if b.Link != nil {
		t.Errorf("B's link %+v", b.Link)
	}
	c := ts[3]
	if !c.EmptyID || c.ID != "" || c.End.Kind != diagram.GanttTimeNone {
		t.Errorf("C: %+v", c)
	}
	if dd := ts[4]; dd.Start.Kind != diagram.GanttTimeNone || dd.End.Text != "3h" || dd.End.Kind != diagram.GanttTimeDuration ||
		dd.Link == nil || dd.Link.Callback != "later" || dd.Link.Href != "" {
		t.Errorf("D: %+v %+v", dd, dd.Link)
	}
	if e := ts[5]; e.Link == nil || e.Link.Callback != "go" || e.Link.Args != `1, "x"` || e.Link.Href != "https://example.invalid/b" {
		t.Errorf("E's link %+v", e.Link)
	}
	if ids := g.TaskIDs(); fmt.Sprintf("%q", ids) != `["a0" "a1" "task1" "" "task2" "a2"]` {
		t.Errorf("ids %q", ids)
	}
}

// Mermaid's habits that the reader keeps.
func TestGanttRead_Quirks(t *testing.T) {
	// A comment after a task is its data; a `%%` line is a comment; `#` and `;`
	// end the data.
	d := mustParse(t, "gantt\n    dateFormat YYYY-MM-DD\n    A :a1, 2014-01-01, 2d %% x\n    %% a comment\n    B :b1, 2014-01-01, 1d\n")
	if ts := ganttTasks(d); len(ts) != 2 || ts[0].End.Text != "2d %% x" || ts[0].End.Kind != diagram.GanttTimeDate {
		t.Errorf("trailing comment: %+v", ts[0])
	}
	// A superseded setting is a statement with no facet.
	d = mustParse(t, "gantt\n    dateFormat A\n    dateFormat B\n")
	st := d.Source.Stmts
	var refs []int
	for _, s := range st {
		if s.Kind == "dateFormat" {
			refs = append(refs, len(s.Refs))
		}
	}
	if d.Gantt.DateFormat != "B" || fmt.Sprint(refs) != "[0 1]" {
		t.Errorf("last dateFormat wins: %q %v", d.Gantt.DateFormat, refs)
	}
	// Keywords do not care for case; the space after one is any one space,
	// a line break included.
	d = mustParse(t, "gantt\nDATEFORMAT YYYY\nTitle\nLine two\nSECTION S\n")
	if d.Gantt.DateFormat != "YYYY" || d.Title != "Line two" || len(d.Gantt.Sections) != 1 {
		t.Errorf("case and \\s: %q %q %d", d.Gantt.DateFormat, d.Title, len(d.Gantt.Sections))
	}
	// The next-but-one rule: a comment line takes the line break before it.
	d = mustParse(t, "gantt\n    A :a1, 2014-01-01, 2d\n%% c\n    B :b1, 2014-01-01, 1d\n")
	if len(ganttTasks(d)) != 2 || len(d.Raw) != 0 {
		t.Errorf("comment line: %d tasks, raw %q", len(ganttTasks(d)), rawTexts(d))
	}
	// A click that names no task does nothing and is raw; one that names a task
	// defined later does nothing either.
	d = mustParse(t, "gantt\n    click a1 href \"x\"\n    A :a1, 2014-01-01, 2d\n    click a1 href \"y\"\n")
	if len(d.Raw) != 1 || ganttTasks(d)[0].Link.Href != "y" {
		t.Errorf("click order: raw %q link %+v", rawTexts(d), ganttTasks(d)[0].Link)
	}
	// Tasks of tags only, more than three fields and a `topAxis` are raw.
	d = mustParse(t, "gantt\n    A :done\n    B :a, 2014-01-01, 1d, 2d\n    topAxis\n    C :c1, 2014-01-01, 1d\n")
	if len(d.Raw) != 3 || len(ganttTasks(d)) != 1 {
		t.Errorf("raw %q tasks %d", rawTexts(d), len(ganttTasks(d)))
	}
	// A task that cannot be scheduled is still a task.
	d = mustParse(t, "gantt\n    dateFormat YYYY-MM-DD\n    A :a1, banana, 2d\n    B :b1, after a1, 1d\n")
	if len(d.Raw) != 0 || len(ganttTasks(d)) != 2 {
		t.Errorf("unreadable date: raw %q", rawTexts(d))
	}
	// Block descriptions, and an empty one, which Mermaid accepts and ignores.
	d = mustParse(t, "gantt\n    accDescr {\n      one\n        two\n    }\n    accDescr {}\n")
	if d.AccDescr != "one\ntwo" || len(d.Raw) != 1 {
		t.Errorf("block description %q raw %q", d.AccDescr, rawTexts(d))
	}
	// An unterminated block, and text with no tokens, still parse.
	for _, s := range []string{"gantt\n    accDescr {\n   x", "gantt", "gantt\n    click", "gantt\n    click a href \"x", "gantt\n    click a call f(", "gantt\n    A :", "gantt\n    : a"} {
		mustParse(t, s)
	}
}

func TestGanttRead_Settings(t *testing.T) {
	d := Parse("---\ndisplayMode: compact\nconfig:\n  gantt:\n    topAxis: true\n    numberSectionStyles: 6\n    axisFormat: '%H:%M'\n    tickInterval: 1day\n---\ngantt\n    A :a1, 2014-01-01, 1d\n")
	g := d.Gantt
	if !g.Compact() || !g.ShowTopAxis() || g.SectionStyles() != 6 || g.AxisFormatResolved() != "%H:%M" {
		t.Errorf("front matter: %+v", g.Settings)
	}
	if n, u, ok := g.TickIntervalResolved(); !ok || n != 1 || u != "day" {
		t.Errorf("tick interval %d %s %v", n, u, ok)
	}
	d = Parse("%%{init: {\"gantt\": {\"displayMode\": \"compact\", \"numberSectionStyles\": 2.5}}}%%\ngantt\n")
	if !d.Gantt.Compact() || d.Gantt.SectionStyles() != 4 {
		t.Errorf("directive: %+v", d.Gantt.Settings)
	}
	d = Parse("gantt\n    dateFormat D\n    tickInterval 2week \n    todayMarker stroke-width:5px,stroke:#00f\n")
	g = d.Gantt
	if _, _, ok := g.TickIntervalResolved(); ok {
		t.Errorf("a tick interval with a trailing space is no tick interval")
	}
	if g.AxisFormatResolved() != "%d" || !g.TodayMarkerShown() || g.TodayMarkerStyle() != "stroke-width:5px;stroke:#00f" {
		t.Errorf("axis %q, today %v %q", g.AxisFormatResolved(), g.TodayMarkerShown(), g.TodayMarkerStyle())
	}
	if d := Parse("gantt\n    todayMarker off\n"); d.Gantt.TodayMarkerShown() {
		t.Errorf("todayMarker off is shown")
	}
	if d := Parse("gantt\n    todayMarker off \n"); !d.Gantt.TodayMarkerShown() {
		t.Errorf("`off ` is not off, as the renderer has it")
	}
	if g := Parse("gantt\n").Gantt; g.AxisFormatResolved() != "%Y-%m-%d" || g.SectionStyles() != 4 || g.WeekStart() != "sunday" || g.Compact() || g.ShowTopAxis() {
		t.Errorf("defaults: %q %d %q", g.AxisFormatResolved(), g.SectionStyles(), g.WeekStart())
	}
}

// What the settings read never changes what is written.
func TestGanttSettings_WriterLeavesThemAlone(t *testing.T) {
	src := "---\ntitle: T\ndisplayMode: compact\nconfig:\n  gantt:\n    topAxis: true\n---\n%%{init: {\"gantt\": {\"numberSectionStyles\": 3}}}%%\ngantt\n    dateFormat YYYY-MM-DD\n    A :a1, 2014-01-01, 1d\n"
	d := Parse(src)
	ganttTasks(d)[0].End.Text = "2d"
	d.Gantt.Settings.DisplayMode = ""
	out := writeAndCheck(t, d)
	if want := strings.Replace(src, "1d", "2d", 1); out != want {
		t.Errorf("got\n%s\nwant\n%s", out, want)
	}
}

// --- edits --------------------------------------------------------------------

func tgTask(d *diagram.Doc, name string) *diagram.GanttTask {
	for _, t := range d.Gantt.Tasks() {
		if t.Name.Raw == name {
			return t
		}
	}
	panic("no task " + name)
}

func tgSection(d *diagram.Doc, name string) *diagram.GanttSection {
	for _, s := range d.Gantt.Sections {
		if s.Name.Raw == name {
			return s
		}
	}
	panic("no section " + name)
}

func tgDate(s string) diagram.GanttTime {
	return diagram.GanttTime{Kind: diagram.GanttTimeDate, Text: s}
}
func tgDur(s string) diagram.GanttTime {
	return diagram.GanttTime{Kind: diagram.GanttTimeDuration, Text: s}
}
func tgAfter(ids ...string) diagram.GanttTime {
	return diagram.GanttTime{Kind: diagram.GanttTimeAfter, IDs: ids}
}

func tgNew(name string, start, end diagram.GanttTime) *diagram.GanttTask {
	return &diagram.GanttTask{Name: diagram.Text{Raw: name}, Start: start, End: end}
}

func tgRemoveTask(d *diagram.Doc, name string) {
	for _, s := range d.Gantt.Sections {
		for i, t := range s.Tasks {
			if t.Name.Raw == name {
				s.Tasks = append(s.Tasks[:i], s.Tasks[i+1:]...)
				return
			}
		}
	}
}

var ganttEditCases = []editCase{
	{"task-renamed", "basic", func(d *diagram.Doc) { tgTask(d, "Build parser").Name.Raw = "Build the parser" },
		[]string{"Build parser     :active, des2, 2014-01-09, 3d"}, []string{"Build the parser     :active, des2, 2014-01-09, 3d"}},
	{"start-moved-to-a-date", "basic", func(d *diagram.Doc) { tgTask(d, "Test it").Start = tgDate("2014-02-03") },
		[]string{"Test it          :crit, des3, after des2, 5d"}, []string{"Test it          :crit, des3, 2014-02-03, 5d"}},
	{"start-after-two-ids", "basic", func(d *diagram.Doc) { tgTask(d, "Test it").Start = tgAfter("des2", "des1") },
		[]string{"Test it          :crit, des3, after des2, 5d"}, []string{"Test it          :crit, des3, after des2 des1, 5d"}},
	{"end-duration-changed", "basic", func(d *diagram.Doc) { tgTask(d, "Test it").End = tgDur("7d") },
		[]string{"Test it          :crit, des3, after des2, 5d"}, []string{"Test it          :crit, des3, after des2, 7d"}},
	{"end-changed-to-until", "basic", func(d *diagram.Doc) {
		tgTask(d, "Build parser").End = diagram.GanttTime{Kind: diagram.GanttTimeUntil, IDs: []string{"des3"}}
	}, []string{"Build parser     :active, des2, 2014-01-09, 3d"}, []string{"Build parser     :active, des2, 2014-01-09, until des3"}},
	{"end-changed-to-a-date", "basic", func(d *diagram.Doc) { tgTask(d, "Design").End = tgDate("2014-01-09") },
		[]string{"Design           :done, des1, 2014-01-06, 2014-01-08"}, []string{"Design           :done, des1, 2014-01-06, 2014-01-09"}},
	{"tag-added", "basic", func(d *diagram.Doc) { tgTask(d, "Build parser").Tags.Done = true },
		[]string{"Build parser     :active, des2, 2014-01-09, 3d"}, []string{"Build parser     :active, done, des2, 2014-01-09, 3d"}},
	{"tag-added-to-untagged", "basic", func(d *diagram.Doc) { tgTask(d, "Docs").Tags.Crit = true },
		[]string{"Docs             :doc1, after des3, 48h"}, []string{"Docs             :crit, doc1, after des3, 48h"}},
	{"tag-removed", "basic", func(d *diagram.Doc) { tgTask(d, "Design").Tags.Done = false },
		[]string{"Design           :done, des1, 2014-01-06, 2014-01-08"}, []string{"Design           :des1, 2014-01-06, 2014-01-08"}},
	{"only-tag-removed-and-added", "basic", func(d *diagram.Doc) {
		tgTask(d, "Test it").Tags.Crit = false
		tgTask(d, "Test it").Tags.Vert = true
	}, []string{"Test it          :crit, des3, after des2, 5d"}, []string{"Test it          :vert, des3, after des2, 5d"}},
	{"id-renamed-follows-the-click", "basic", func(d *diagram.Doc) { tgTask(d, "Build parser").ID = "build" },
		[]string{"Build parser     :active, des2, 2014-01-09, 3d", `click des2 call openIt(1, 2)`}, []string{"Build parser     :active, build, 2014-01-09, 3d", `click build call openIt(1, 2)`}},
	{"id-added", "basic", func(d *diagram.Doc) { tgTask(d, "Cleanup").ID = "clean" },
		[]string{"Cleanup          : 2014-03-01, 2d"}, []string{"Cleanup          : clean, 2014-03-01, 2d"}},
	{"id-removed", "basic", func(d *diagram.Doc) { tgTask(d, "Docs").ID = "" },
		[]string{"Docs             :doc1, after des3, 48h"}, []string{"Docs             :after des3, 48h"}},
	{"start-added", "basic", func(d *diagram.Doc) { tgTask(d, "Review").Start = tgAfter("doc1") },
		[]string{"Review           : 2d"}, []string{"Review           : after doc1, 2d"}},
	{"start-and-id-added", "basic", func(d *diagram.Doc) {
		tgTask(d, "Review").Start = tgAfter("doc1")
		tgTask(d, "Review").ID = "rev"
	}, []string{"Review           : 2d"}, []string{"Review           : rev, after doc1, 2d"}},
	{"start-removed", "basic", func(d *diagram.Doc) { tgTask(d, "Cleanup").Start = diagram.GanttTime{} },
		[]string{"Cleanup          : 2014-03-01, 2d"}, []string{"Cleanup          : 2d"}},
	{"task-added-to-a-section", "basic", func(d *diagram.Doc) {
		s := tgSection(d, "Planning")
		s.Tasks = append(s.Tasks, tgNew("Retro", tgAfter("des3"), tgDur("1d")))
	}, nil, []string{"Retro :after des3, 1d"}},
	{"task-added-in-the-middle", "basic", func(d *diagram.Doc) {
		s := tgSection(d, "Planning")
		s.Tasks = append(s.Tasks[:1], append([]*diagram.GanttTask{tgNew("Extra", tgDate("2014-01-08"), tgDur("1d"))}, s.Tasks[1:]...)...)
	}, nil, []string{"Extra :2014-01-08, 1d"}},
	{"task-added-with-everything", "basic", func(d *diagram.Doc) {
		t := tgNew("Party", tgDate("2014-03-05"), tgDur("1d"))
		t.ID, t.Tags.Milestone, t.Tags.Active = "party", true, true
		t.Link = &diagram.GanttLink{Href: "https://example.invalid/party"}
		s := tgSection(d, "Delivery")
		s.Tasks = append(s.Tasks, t)
	}, nil, []string{"Party :active, milestone, party, 2014-03-05, 1d", `click party href "https://example.invalid/party"`}},
	{"task-added-to-an-empty-section", "implicit", func(d *diagram.Doc) {
		s := tgSection(d, "Empty")
		s.Tasks = append(s.Tasks, tgNew("Only", tgDate("2014-05-01"), tgDur("2d")))
	}, nil, []string{"Only :2014-05-01, 2d"}},
	{"task-added-to-the-implicit-section", "implicit", func(d *diagram.Doc) {
		s := d.Gantt.Sections[0]
		s.Tasks = append(s.Tasks, tgNew("Zeroth", tgDate("2014-05-01"), tgDur("2d")))
	}, nil, []string{"Zeroth :2014-05-01, 2d"}},
	{"task-removed", "basic", func(d *diagram.Doc) { tgRemoveTask(d, "Build parser") },
		[]string{"Build parser     :active, des2, 2014-01-09, 3d", "click des2 call openIt(1, 2)"}, nil},
	{"task-removed-with-its-link", "basic", func(d *diagram.Doc) { tgRemoveTask(d, "Design") },
		[]string{"Design           :done, des1, 2014-01-06, 2014-01-08", `click des1 href "https://example.invalid/design"`}, nil},
	{"section-renamed", "basic", func(d *diagram.Doc) { tgSection(d, "Delivery").Name.Raw = "Shipping" },
		[]string{"section Delivery"}, []string{"section Shipping"}},
	{"section-added", "basic", func(d *diagram.Doc) {
		d.Gantt.Sections = append(d.Gantt.Sections, &diagram.GanttSection{Name: diagram.Text{Raw: "After"}, Tasks: []*diagram.GanttTask{tgNew("Late", tgDate("2014-06-01"), tgDur("1w"))}})
	}, nil, []string{"section After", "Late :2014-06-01, 1w"}},
	{"section-removed", "basic", func(d *diagram.Doc) {
		s := d.Gantt.Sections
		d.Gantt.Sections = s[:1]
	}, []string{"section Delivery", "Docs             :doc1, after des3, 48h", "Ship             :milestone, m1, after doc1, 0d", "Review           : 2d", "Cleanup          : 2014-03-01, 2d"}, nil},
	{"title-changed", "basic", func(d *diagram.Doc) { d.Title = "Another title" },
		[]string{"title A Gantt Diagram"}, []string{"title Another title"}},
	{"title-removed", "basic", func(d *diagram.Doc) { d.Title = "" }, []string{"title A Gantt Diagram"}, nil},
	{"title-added", "implicit", func(d *diagram.Doc) { d.Title = "Fresh" }, nil, []string{"title Fresh"}},
	{"acc-descr-added", "implicit", func(d *diagram.Doc) { d.AccDescr = "one\ntwo" }, nil, []string{"accDescr {", "one", "two", "}"}},
	{"date-format-changed", "basic", func(d *diagram.Doc) { d.Gantt.DateFormat = "DD/MM/YYYY" },
		[]string{"dateFormat YYYY-MM-DD"}, []string{"dateFormat DD/MM/YYYY"}},
	{"date-format-removed", "basic", func(d *diagram.Doc) { d.Gantt.DateFormat = "" }, []string{"dateFormat YYYY-MM-DD"}, nil},
	{"axis-format-changed", "basic", func(d *diagram.Doc) { d.Gantt.AxisFormat = "%b %d" },
		[]string{"axisFormat %d/%m"}, []string{"axisFormat %b %d"}},
	{"settings-added", "implicit", func(d *diagram.Doc) {
		d.Gantt.AxisFormat, d.Gantt.TickInterval, d.Gantt.TodayMarker = "%d", "2day", "off"
		d.Gantt.Weekday, d.Gantt.Weekend, d.Gantt.InclusiveEndDates = "monday", "friday", true
	}, nil, []string{"axisFormat %d", "tickInterval 2day", "todayMarker off", "weekday monday", "weekend friday", "inclusiveEndDates"}},
	{"excludes-token-removed", "multi", func(d *diagram.Doc) { d.Gantt.Excludes = []string{"weekends", "monday"} },
		[]string{"excludes 2014-01-10, monday"}, []string{"excludes monday"}},
	{"excludes-token-added", "multi", func(d *diagram.Doc) { d.Gantt.Excludes = append(d.Gantt.Excludes, "friday") },
		[]string{"excludes 2014-01-10, monday"}, []string{"excludes 2014-01-10, monday friday"}},
	{"excludes-statement-emptied", "multi", func(d *diagram.Doc) { d.Gantt.Excludes = []string{"weekends"} },
		[]string{"excludes 2014-01-10, monday"}, nil},
	{"excludes-all-removed", "multi", func(d *diagram.Doc) { d.Gantt.Excludes = nil },
		[]string{"excludes weekends", "excludes 2014-01-10, monday"}, nil},
	{"includes-changed", "multi", func(d *diagram.Doc) { d.Gantt.Includes = []string{"2014-01-11", "2014-01-12"} },
		[]string{"includes 2014-01-11"}, []string{"includes 2014-01-11 2014-01-12"}},
	{"excludes-added-to-none", "implicit", func(d *diagram.Doc) { d.Gantt.Excludes = []string{"weekends", "sunday"} },
		nil, []string{"excludes weekends sunday"}},
	{"link-href-changed", "basic", func(d *diagram.Doc) { tgTask(d, "Design").Link.Href = "https://example.invalid/new" },
		[]string{`click des1 href "https://example.invalid/design"`}, []string{`click des1 href "https://example.invalid/new"`}},
	{"link-removed", "basic", func(d *diagram.Doc) { tgTask(d, "Design").Link = nil },
		[]string{`click des1 href "https://example.invalid/design"`}, nil},
	{"callback-args-changed", "basic", func(d *diagram.Doc) { tgTask(d, "Build parser").Link.Args = "3" },
		[]string{`click des2 call openIt(1, 2)`}, []string{`click des2 call openIt(3)`}},
	{"callback-renamed", "basic", func(d *diagram.Doc) { tgTask(d, "Build parser").Link.Callback = "closeIt" },
		[]string{`click des2 call openIt(1, 2)`}, []string{`click des2 call closeIt(1, 2)`}},
	{"link-added", "basic", func(d *diagram.Doc) {
		tgTask(d, "Docs").Link = &diagram.GanttLink{Href: "https://example.invalid/docs"}
	},
		nil, []string{`click doc1 href "https://example.invalid/docs"`}},
	{"callback-added-beside-href", "basic", func(d *diagram.Doc) { tgTask(d, "Design").Link.Callback = "go" },
		nil, []string{`click des1 call go()`}},
	{"link-shared-statement-changed", "multi", func(d *diagram.Doc) {
		tgTask(d, "A").Link.Href = "https://example.invalid/y"
		tgTask(d, "B").Link.Href = "https://example.invalid/y"
	}, []string{`click a1,a2 href "https://example.invalid/x"`}, []string{`click a1,a2 href "https://example.invalid/y"`}},
	{"same-value-writes-nothing", "basic", func(d *diagram.Doc) { tgTask(d, "Test it").Start = tgAfter("des2") }, nil, nil},
}

func TestEdit_Gantt(t *testing.T)              { runEditCases(t, "gantt", ganttEditCases) }
func TestEdit_GanttStableAndCRLF(t *testing.T) { runEditStable(t, "gantt", ganttEditCases) }

func TestEdit_GanttNoFinalNewline(t *testing.T) {
	src := readFile(t, filepath.Join("testdata", "edits", "gantt", "bare.mmd"))
	for name, edit := range map[string]func(d *diagram.Doc){
		"the last task": func(d *diagram.Doc) { tgTask(d, "B").End = tgDur("9d") },
		"a new task": func(d *diagram.Doc) {
			s := tgSection(d, "S")
			s.Tasks = append(s.Tasks, tgNew("C", tgAfter("a2"), tgDur("1d")))
		},
		"a new section": func(d *diagram.Doc) {
			d.Gantt.Sections = append(d.Gantt.Sections, &diagram.GanttSection{Name: diagram.Text{Raw: "T"}, Tasks: []*diagram.GanttTask{tgNew("D", tgDate("2014-02-01"), tgDur("1d"))}})
		},
		"a setting": func(d *diagram.Doc) { d.Gantt.AxisFormat = "%d" },
	} {
		d := Parse(src)
		edit(d)
		out := writeAndCheck(t, d)
		if strings.HasSuffix(out, "\n") {
			t.Errorf("%s: output ends with a line break: %q", name, out)
		}
		if !strings.HasPrefix(out, "gantt\n") {
			t.Errorf("%s: %q", name, out)
		}
	}
}

func TestEdit_GanttRawKept(t *testing.T) {
	src := "gantt\n    dateFormat YYYY-MM-DD\n    A :a1, 2014-01-01, 2d\n    B :done\n    C :a3, 2014-01-01, 2d, 3d\n    topAxis\n    click zz href \"x\"\n    D :a4, 2014-01-01, 2d\n"
	raws := rawTexts(Parse(src))
	if len(raws) != 4 {
		t.Fatalf("raw statements %q", raws)
	}
	d := Parse(src)
	tgTask(d, "D").End = tgDur("9d")
	tgTask(d, "A").Name.Raw = "AA"
	out, fell := write(d)
	if fell {
		t.Errorf("an edit away from the raw statements fell back:\n%s", out)
	}
	for _, r := range raws {
		if !strings.Contains(out, strings.TrimSpace(r)) {
			t.Errorf("raw statement %q is gone:\n%s", r, out)
		}
	}
	// Reordering has no splice: written canonically, raw lines kept.
	d = Parse(src)
	ts := d.Gantt.Sections[0].Tasks
	ts[0], ts[1] = ts[1], ts[0]
	out, fell = write(d)
	if !fell {
		t.Errorf("a reordering was spliced:\n%s", out)
	}
	for _, r := range raws {
		if !strings.Contains(out, strings.TrimSpace(r)) {
			t.Errorf("fall-back lost raw statement %q:\n%s", r, out)
		}
	}
}

func TestWrite_GanttCanonicalFromCode(t *testing.T) {
	d := &diagram.Doc{Kind: diagram.KindGantt, Title: "Plan", Gantt: &diagram.Gantt{
		DateFormat: "YYYY-MM-DD", AxisFormat: "%d/%m", Excludes: []string{"weekends"}, Includes: []string{"2014-01-11"},
		Weekday: "monday", InclusiveEndDates: true, TodayMarker: "off",
		Sections: []*diagram.GanttSection{
			{Implicit: true, Tasks: []*diagram.GanttTask{tgNew("Pre", tgDate("2014-01-01"), tgDur("1d"))}},
			{Name: diagram.Text{Raw: "One"}, Tasks: []*diagram.GanttTask{
				{Name: diagram.Text{Raw: "Do it"}, ID: "x1", Tags: diagram.GanttTags{Crit: true, Done: true}, Start: tgAfter("a", "b"), End: diagram.GanttTime{Kind: diagram.GanttTimeUntil, IDs: []string{"z"}},
					Link: &diagram.GanttLink{Href: "https://example.invalid/", Callback: "go", Args: "1"}},
				tgNew("Two", diagram.GanttTime{}, tgDur("3h")),
				{Name: diagram.Text{Raw: "Three"}, EmptyID: true, Start: tgDate("2014-01-01")},
			}},
		}}}
	if err := d.Validate(); err != nil {
		t.Fatal(err)
	}
	out := (codec{}).Write(d)
	re := mustParse(t, out)
	if len(re.Raw) != 0 {
		t.Fatalf("raw %q in\n%s", rawTexts(re), out)
	}
	if !sameModel(kindWriters[diagram.KindGantt], d, out) {
		t.Errorf("does not read back:\n%s\n%s", out, sigDiff(ganttSignature(d), ganttSignature(re)))
	}
	if !strings.HasPrefix(out, "---\ntitle: Plan\n---\ngantt\n") {
		t.Errorf("text %q", out)
	}
	if got := (codec{}).Write(&diagram.Doc{Kind: diagram.KindGantt, Gantt: &diagram.Gantt{}}); got != "gantt\n" {
		t.Errorf("an empty chart is %q", got)
	}
}

// --- mutations ----------------------------------------------------------------

var tgMutNames = []string{"Plain", "Two  words", "with, comma", "x", "1", "semi;colon", "a-b", "100%", "a <br> b", "Plan #2", "café"}

func ganttMutate(r *rand.Rand, d *diagram.Doc, next *int) string {
	g := d.Gantt
	pick := func() *diagram.GanttTask {
		ts := g.Tasks()
		if len(ts) == 0 {
			return nil
		}
		return ts[r.Intn(len(ts))]
	}
	pickSection := func() *diagram.GanttSection {
		if len(g.Sections) == 0 {
			return nil
		}
		return g.Sections[r.Intn(len(g.Sections))]
	}
	idOf := func() string {
		var ids []string
		for _, id := range g.TaskIDs() {
			if id != "" {
				ids = append(ids, id)
			}
		}
		if len(ids) == 0 {
			return "nothing"
		}
		return ids[r.Intn(len(ids))]
	}
	timeEnd := func() diagram.GanttTime {
		switch r.Intn(4) {
		case 0:
			return tgDate(fmt.Sprintf("2014-%02d-%02d", 1+r.Intn(12), 1+r.Intn(28)))
		case 1:
			return diagram.GanttTime{Kind: diagram.GanttTimeUntil, IDs: []string{idOf()}}
		case 2:
			return diagram.GanttTime{}
		}
		return tgDur(fmt.Sprintf("%d%s", 1+r.Intn(30), []string{"d", "w", "h", "ms"}[r.Intn(4)]))
	}
	switch k := r.Intn(20); k {
	case 0:
		if t := pick(); t != nil {
			t.Name.Raw = tgMutNames[r.Intn(len(tgMutNames))]
			return "rename task"
		}
	case 1:
		if t := pick(); t != nil {
			t.End = timeEnd()
			return "end"
		}
	case 2:
		if t := pick(); t != nil {
			if r.Intn(2) == 0 {
				t.Start = tgDate(fmt.Sprintf("2014-%02d-%02d", 1+r.Intn(12), 1+r.Intn(28)))
			} else {
				t.Start = tgAfter(idOf(), idOf())
			}
			return "start"
		}
	case 3:
		if t := pick(); t != nil {
			switch r.Intn(5) {
			case 0:
				t.Tags.Active = !t.Tags.Active
			case 1:
				t.Tags.Done = !t.Tags.Done
			case 2:
				t.Tags.Crit = !t.Tags.Crit
			case 3:
				t.Tags.Milestone = !t.Tags.Milestone
			default:
				t.Tags.Vert = !t.Tags.Vert
			}
			return "tag"
		}
	case 4:
		if t := pick(); t != nil {
			if r.Intn(3) == 0 {
				t.ID, t.EmptyID = "", false
			} else {
				if t.Start.Kind == diagram.GanttTimeNone {
					t.Start = tgDate("2014-05-05")
				}
				*next++
				t.ID, t.EmptyID = fmt.Sprintf("m%d", *next), false
			}
			return "id"
		}
	case 5, 6:
		if s := pickSection(); s != nil {
			*next++
			t := tgNew(fmt.Sprintf("New %d", *next), diagram.GanttTime{}, timeEnd())
			if r.Intn(2) == 0 {
				t.Start = tgDate("2014-07-07")
			}
			if t.Start.Kind != diagram.GanttTimeNone && r.Intn(2) == 0 {
				*next++
				t.ID = fmt.Sprintf("n%d", *next)
			}
			if r.Intn(4) == 0 {
				t.Tags.Crit = true
			}
			at := r.Intn(len(s.Tasks) + 1)
			s.Tasks = append(s.Tasks[:at], append([]*diagram.GanttTask{t}, s.Tasks[at:]...)...)
			return "add task"
		}
	case 7:
		if t := pick(); t != nil {
			tgRemoveTask(d, t.Name.Raw)
			return "remove task"
		}
	case 8:
		if s := pickSection(); s != nil && !s.Implicit {
			s.Name.Raw = tgMutNames[r.Intn(len(tgMutNames))]
			return "rename section"
		}
	case 9:
		*next++
		s := &diagram.GanttSection{Name: diagram.Text{Raw: fmt.Sprintf("Sec %d", *next)}}
		for i := r.Intn(3); i > 0; i-- {
			*next++
			s.Tasks = append(s.Tasks, tgNew(fmt.Sprintf("T %d", *next), tgDate("2014-08-08"), tgDur("2d")))
		}
		at := len(g.Sections)
		if r.Intn(2) == 0 {
			at = r.Intn(len(g.Sections) + 1)
		}
		if at == 0 && len(g.Sections) > 0 && g.Sections[0].Implicit {
			at = 1
		}
		g.Sections = append(g.Sections[:at], append([]*diagram.GanttSection{s}, g.Sections[at:]...)...)
		return "add section"
	case 10:
		if len(g.Sections) > 0 {
			i := r.Intn(len(g.Sections))
			g.Sections = append(g.Sections[:i], g.Sections[i+1:]...)
			return "remove section"
		}
	case 11:
		d.Title = []string{"", "A title", "Another: title"}[r.Intn(3)]
		return "title"
	case 12:
		g.DateFormat = []string{"", "YYYY-MM-DD", "DD/MM/YYYY", "YYYY-MM-DD HH:mm"}[r.Intn(4)]
		return "dateFormat"
	case 13:
		g.AxisFormat = []string{"", "%d", "%b %d", "%Y-%m-%d"}[r.Intn(4)]
		g.TickInterval = []string{"", "1day", "2week"}[r.Intn(3)]
		return "axis"
	case 14:
		g.Excludes = [][]string{nil, {"weekends"}, {"weekends", "2014-01-10"}, {"monday", "friday", "2014-02-02"}}[r.Intn(4)]
		return "excludes"
	case 15:
		g.Includes = [][]string{nil, {"2014-01-11"}, {"2014-01-11", "2014-02-11"}}[r.Intn(3)]
		return "includes"
	case 16:
		g.InclusiveEndDates = !g.InclusiveEndDates
		g.Weekday = []string{"", "monday", "sunday"}[r.Intn(3)]
		g.Weekend = []string{"", "friday"}[r.Intn(2)]
		return "flags"
	case 17:
		g.TodayMarker = []string{"", "off", "stroke:red"}[r.Intn(3)]
		return "todayMarker"
	case 18, 19:
		if t := pick(); t != nil && (t.ID != "" || !t.EmptyID) {
			switch r.Intn(4) {
			case 0:
				t.Link = nil
			case 1:
				t.Link = &diagram.GanttLink{Href: fmt.Sprintf("https://example.invalid/%d", r.Intn(100))}
			case 2:
				t.Link = &diagram.GanttLink{Callback: "go", Args: fmt.Sprint(r.Intn(9))}
			default:
				t.Link = &diagram.GanttLink{Href: "https://example.invalid/z", Callback: "fn", Args: "1, 2"}
			}
			return "link"
		}
	}
	return "nothing"
}

func TestMutation_GanttNeverBreaksSource(t *testing.T) {
	runMutation(t, "mermaid-12.4.1/gantt", diagram.KindGantt, ganttMutate)
	runMutation(t, "gantt-schedule", diagram.KindGantt, ganttMutate)
}

// FuzzGantt: whatever the text, Parse returns a document that validates, whose
// source map has no gap, which writes back as it came, and whose schedule is
// the same twice. The seeds are the corpus; `go test -fuzz FuzzGantt
// -parallel 2` explores beyond it.
func FuzzGantt(f *testing.F) {
	for _, dir := range ganttCorpusDirs {
		files, _ := filepath.Glob(filepath.Join("testdata", "corpus", dir, "*.mmd"))
		for _, name := range files {
			if b, err := os.ReadFile(name); err == nil {
				f.Add(string(b))
			}
		}
	}
	f.Fuzz(func(t *testing.T, src string) {
		d := Parse(src)
		if err := d.Source.Check(); err != nil {
			t.Fatalf("source map: %v", err)
		}
		if got := (codec{}).Write(d); got != src {
			t.Fatalf("Write(Parse(s)) differs: %q", got)
		}
		if err := d.Validate(); err != nil {
			t.Fatalf("Validate: %v", err)
		}
		if d.Gantt != nil {
			a := d.Gantt.Schedule(ganttFixtureToday)
			b := d.Clone().Gantt.Schedule(ganttFixtureToday)
			if !reflect.DeepEqual(a, b) {
				t.Fatalf("the schedule changes between runs")
			}
		}
	})
}
