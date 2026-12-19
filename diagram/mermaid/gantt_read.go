package mermaid

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/ricochet2200/glimmer/diagram"
)

func init() { registerReader(diagram.KindGantt, readGantt) }

// readGantt reads a `gantt` document per gantt.jison and ganttDb.ts at
// Mermaid 12.4.1.
//
// The model follows the database, not the statements:
//   - `dateFormat`, `axisFormat`, `tickInterval` and `todayMarker` are the text
//     after the keyword and its one separator, nothing trimmed, because the
//     renderer compares them as they are; the last statement of each is the
//     value, and an earlier one is a statement with no facet;
//   - `excludes` and `includes` merge their tokens (lower-cased, split at white
//     space and commas, no repeats) over every statement; `weekday` and
//     `weekend` are the last statement's day; `inclusiveEndDates` is a flag any
//     statement sets;
//   - a `section` starts a section, and the tasks before the first one have a
//     section of their own with no name (Implicit);
//   - a task is the text before the colon (its name) and the comma-separated
//     fields after it: leading tags, then an end, a start and an end, or an id,
//     a start and an end. An id that is no more than empty is EmptyID;
//   - a start or end is kept as written: a start `after` some ids, an end
//     `until` some ids, an end that is a duration, or text for the schedule to
//     read as a date in the date format;
//   - a `click` sets the link of each task it names that already exists (an id
//     met before its task, or never, does nothing);
//   - `title`, `accTitle` and `accDescr` (a line, or a braced block) are the
//     document's; when one is given twice the last wins.
//
// Mermaid accepts these and does nothing with them, so each is a raw
// statement: a `click` that names no existing task, and an empty
// `accDescr { }`. A `topAxis` statement is an error in 12.4.1 (its grammar calls
// a method its database does not have), so it is raw too; the option `topAxis:
// true` in the front matter is what turns the second axis on. A statement the grammar does not accept, or a task whose data
// holds nothing but tags or more than three fields (Mermaid fails to schedule
// it), is a raw statement spanning its line; the rest still reads, where
// Mermaid would reject the whole text.
//
// A task whose dates cannot be read is not raw: it is a task, and the
// schedule says that it cannot be placed. That keeps it in the model, drawn
// elsewhere than its dates and editable, and keeps the tasks that follow it by
// id pointing at something.
func readGantt(f *frame, d *diagram.Doc) []core {
	g := &diagram.Gantt{}
	d.Gantt = g
	p := newGanttParser(f)
	if _, ok := p.header(); !ok {
		if body := f.bodyCore(); body != nil {
			return []core{*body}
		}
		return nil
	}
	nodes := p.document()
	b := &ganttBuild{d: d, g: g, refs: map[int][]diagram.Ref{}, byID: map[string]*diagram.GanttTask{}, last: map[string]int{}}
	b.run(nodes)
	for i := range p.cores {
		if rs := b.refs[i]; len(rs) > 0 && p.cores[i].kind != kindRaw {
			p.cores[i].refs = rs
		}
	}
	for _, c := range b.rawed {
		p.cores[c].kind = kindRaw
		p.cores[c].refs = nil
	}
	b.settings(f)
	return p.cores
}

type ganttBuild struct {
	d     *diagram.Doc
	g     *diagram.Gantt
	refs  map[int][]diagram.Ref
	rawed []int
	// byID is the database's task table as it stands, for `click`.
	byID    map[string]*diagram.GanttTask
	unnamed int
	tasks   int
	// last maps a slot that holds one value to the statement that set it last.
	last map[string]int
}

func (b *ganttBuild) ref(core int, elem, part string) {
	b.refs[core] = append(b.refs[core], diagram.Ref{Elem: elem, Part: part})
}

var (
	ganttAfterRe    = regexp.MustCompile(`^after[` + jsSpace + `]+([0-9A-Za-z_\- ]+)`)
	ganttUntilRe    = regexp.MustCompile(`^until[` + jsSpace + `]+([0-9A-Za-z_\- ]+)`)
	ganttDurationRe = regexp.MustCompile(`^\d+(?:\.\d+)?(?:[Mdhmswy]|ms)$`)
	ganttTokenSplit = regexp.MustCompile(`[` + jsSpace + `,]+`)
	ganttACCSpace   = regexp.MustCompile(`\n[` + jsSpace + `]+`)
)

func ganttIDs(m []string) []string {
	var ids []string
	for _, id := range strings.Split(m[1], " ") {
		if id != "" {
			ids = append(ids, id)
		}
	}
	return ids
}

// ganttStart reads a start field as the database does: `after` and its ids, or
// a date.
func ganttStart(text string) diagram.GanttTime {
	if m := ganttAfterRe.FindStringSubmatch(text); m != nil {
		if ids := ganttIDs(m); len(ids) > 0 {
			return diagram.GanttTime{Kind: diagram.GanttTimeAfter, IDs: ids}
		}
	}
	return diagram.GanttTime{Kind: diagram.GanttTimeDate, Text: text}
}

// ganttEnd reads an end field: `until` and its ids, a duration, a date (or
// whatever else), or nothing.
func ganttEnd(text string) diagram.GanttTime {
	if m := ganttUntilRe.FindStringSubmatch(text); m != nil {
		if ids := ganttIDs(m); len(ids) > 0 {
			return diagram.GanttTime{Kind: diagram.GanttTimeUntil, IDs: ids}
		}
	}
	switch {
	case text == "":
		return diagram.GanttTime{}
	case ganttDurationRe.MatchString(text):
		return diagram.GanttTime{Kind: diagram.GanttTimeDuration, Text: text}
	}
	return diagram.GanttTime{Kind: diagram.GanttTimeDate, Text: text}
}

// ganttMergeTokens is the database's mergeTokens.
func ganttMergeTokens(existing []string, txt string) []string {
	seen := map[string]bool{}
	for _, t := range existing {
		seen[t] = true
	}
	for _, t := range ganttTokenSplit.Split(strings.ToLower(txt), -1) {
		if t != "" && !seen[t] {
			seen[t] = true
			existing = append(existing, t)
		}
	}
	return existing
}

func (b *ganttBuild) section() *diagram.GanttSection {
	g := b.g
	if len(g.Sections) == 0 {
		g.Sections = append(g.Sections, &diagram.GanttSection{Key: "s0", Implicit: true})
	}
	return g.Sections[len(g.Sections)-1]
}

func (b *ganttBuild) run(nodes []*gNode) {
	g, d := b.g, b.d
	// slot marks a statement that sets a slot of one value: the last one owns the refs.
	slot := func(n *gNode, name string) { b.last[name] = n.core }
	for _, n := range nodes {
		switch n.kind {
		case "dateFormat":
			g.DateFormat = n.val
			slot(n, "dateFormat")
		case "axisFormat":
			g.AxisFormat = n.val
			slot(n, "axisFormat")
		case "tickInterval":
			g.TickInterval = n.val
			slot(n, "tickInterval")
		case "todayMarker":
			g.TodayMarker = n.val
			slot(n, "todayMarker")
		case "weekday":
			g.Weekday = n.val
			slot(n, "weekday")
		case "weekend":
			g.Weekend = n.val
			slot(n, "weekend")
		case "title":
			d.Title = strings.TrimFunc(n.val, isJSSpace)
			slot(n, "title")
		case "accTitle":
			d.AccTitle = n.val
			slot(n, "accTitle")
		case "accDescr":
			d.AccDescr = ganttACCSpace.ReplaceAllString(n.val, "\n")
			slot(n, "accDescr")
		case "inclusiveEndDates":
			g.InclusiveEndDates = true
			b.ref(n.core, "doc", "inclusiveEndDates")
		case "excludes":
			g.Excludes = ganttMergeTokens(g.Excludes, n.val)
			b.ref(n.core, "doc", "excludes")
		case "includes":
			g.Includes = ganttMergeTokens(g.Includes, n.val)
			b.ref(n.core, "doc", "includes")
		case "section":
			s := &diagram.GanttSection{Key: "s" + strconv.Itoa(len(g.Sections)), Name: diagram.Text{Raw: strings.TrimFunc(n.val, isJSSpace)}}
			g.Sections = append(g.Sections, s)
			b.ref(n.core, "section:"+s.Key, "name")
		case "task":
			b.task(n)
		case "click":
			b.click(n)
		}
	}
	for name, c := range b.last {
		switch name {
		case "dateFormat", "axisFormat", "tickInterval", "todayMarker", "weekday", "weekend", "title", "accTitle", "accDescr":
			b.ref(c, "doc", name)
		default:
			if elem, part, ok := strings.Cut(name, "|"); ok {
				b.ref(c, elem, part)
			}
		}
	}
}

func (b *ganttBuild) task(n *gNode) {
	sec := b.section()
	t := &diagram.GanttTask{Key: "t" + strconv.Itoa(b.tasks), Name: diagram.Text{Raw: n.name}}
	b.tasks++
	for _, tg := range n.tags {
		switch tg.name {
		case "active":
			t.Tags.Active = true
		case "done":
			t.Tags.Done = true
		case "crit":
			t.Tags.Crit = true
		case "milestone":
			t.Tags.Milestone = true
		case "vert":
			t.Tags.Vert = true
		}
	}
	rest := n.rest
	switch len(rest) {
	case 1:
		t.End = ganttEnd(rest[0].text)
	case 2:
		t.Start, t.End = ganttStart(rest[0].text), ganttEnd(rest[1].text)
	case 3:
		t.ID = rest[0].text
		t.EmptyID = t.ID == ""
		t.Start, t.End = ganttStart(rest[1].text), ganttEnd(rest[2].text)
	}
	sec.Tasks = append(sec.Tasks, t)
	// The database's task table: an unnamed task is `taskN` in order.
	id := t.ID
	if t.ID == "" && !t.EmptyID {
		b.unnamed++
		id = "task" + strconv.Itoa(b.unnamed)
	}
	if id != "__proto__" {
		b.byID[id] = t
	}
	el := "task:" + t.Key
	for _, part := range []string{"name", "id", "tags", "start", "end"} {
		b.ref(n.core, el, part)
	}
}

func (b *ganttBuild) click(n *gNode) {
	found := false
	for _, id := range strings.Split(n.ids, ",") {
		t := b.byID[id]
		if t == nil {
			continue
		}
		found = true
		if t.Link == nil {
			t.Link = &diagram.GanttLink{}
		}
		el := "task:" + t.Key
		// The statement names the task by its id.
		b.ref(n.core, el, "id")
		if n.hasHref {
			t.Link.Href = n.href
			b.last[el+"|href"] = n.core
		}
		if n.hasCall {
			t.Link.Callback, t.Link.Args = n.call, strings.TrimFunc(n.args, isJSSpace)
			b.last[el+"|call"] = n.core
		}
	}
	if !found {
		// Mermaid accepts it and nothing happens.
		b.rawed = append(b.rawed, n.core)
	}
}

// settings copies the options of the `gantt` section of the document's
// configuration, and the `displayMode` that front matter may give at its top
// level (Mermaid moves it into that section). Left out: the sizes
// (`barHeight`, `barGap`, the paddings, `useWidth`, `useMaxWidth`) and
// `fontSize`, which the page and the theme decide, and `weekday`, which a
// document's own default always shadows.
func (b *ganttBuild) settings(f *frame) {
	cfg := cfgMap(frameConfig(f, "gantt"), "gantt")
	st := diagram.GanttSettings{
		DisplayMode:  cfgStr(cfg, "displayMode"),
		TopAxis:      cfgBool(cfg, "topAxis"),
		AxisFormat:   cfgStr(cfg, "axisFormat"),
		TickInterval: cfgStr(cfg, "tickInterval"),
	}
	if n := cfgNum(cfg, "numberSectionStyles"); n != nil && *n >= 1 && *n == float64(int(*n)) && *n < 1e6 {
		v := int(*n)
		st.NumberSectionStyles = &v
	}
	if f.hasFrontmatter {
		if v, ok := cfgYAML(f.frontmatter)["displayMode"].(string); ok && v != "" {
			st.DisplayMode = v
		}
	}
	b.g.Settings = st
}
