package mermaid

import (
	"sort"
	"strconv"
	"strings"

	"github.com/ricochet2200/glimmer/diagram"
)

func init() {
	registerWriter(diagram.KindGantt, kindWriter{
		facets:    ganttFacets,
		plan:      newGanttPlan,
		header:    func(*diagram.Doc) string { return "gantt\n" },
		skeleton:  ganttSkeleton,
		signature: ganttSignature,
	})
}

// --- facets -------------------------------------------------------------------

// ganttSkeleton is d with every section removed and the settings cleared. Its
// title is d's when d has no text of its own to write one into: a document
// written from nothing puts the title in front matter.
func ganttSkeleton(d *diagram.Doc) *diagram.Doc {
	s := &diagram.Doc{Kind: d.Kind, Gantt: &diagram.Gantt{}}
	if d.Source == nil || d.Source.Codec != "mermaid" {
		s.Title = d.Title
	}
	return s
}

// ganttDocParts are the facets of the document's own statements.
func ganttDocParts(d *diagram.Doc) map[string]string {
	flag := func(b bool) string {
		if b {
			return "1"
		}
		return "0"
	}
	m := map[string]string{"title": d.Title, "accTitle": d.AccTitle, "accDescr": d.AccDescr}
	if g := d.Gantt; g != nil {
		m["dateFormat"], m["axisFormat"], m["tickInterval"], m["todayMarker"] = g.DateFormat, g.AxisFormat, g.TickInterval, g.TodayMarker
		m["weekday"], m["weekend"] = g.Weekday, g.Weekend
		m["inclusiveEndDates"] = flag(g.InclusiveEndDates)
		m["excludes"], m["includes"] = strings.Join(g.Excludes, "\x1f"), strings.Join(g.Includes, "\x1f")
	}
	return m
}

func ganttTagsKey(t diagram.GanttTags) string {
	var b strings.Builder
	for _, x := range []struct {
		on bool
		c  string
	}{{t.Active, "a"}, {t.Done, "d"}, {t.Crit, "c"}, {t.Milestone, "m"}, {t.Vert, "v"}} {
		if x.on {
			b.WriteString(x.c)
		}
	}
	return b.String()
}

func ganttTimeKey(t diagram.GanttTime) string { return strconv.Itoa(int(t.Kind)) + ":" + t.String() }

func ganttIDKey(t *diagram.GanttTask) string {
	if t.EmptyID {
		return "\x1d"
	}
	return t.ID
}

func ganttLinkParts(t *diagram.GanttTask) (href, call string) {
	if t.Link == nil {
		return "", ""
	}
	if t.Link.Callback != "" {
		call = t.Link.Callback + "\x1f" + t.Link.Args
	}
	return t.Link.Href, call
}

func ganttFacets(d *diagram.Doc) map[diagram.Ref]string {
	f := map[diagram.Ref]string{}
	for part, v := range ganttDocParts(d) {
		f[diagram.Ref{Elem: "doc", Part: part}] = v
	}
	g := d.Gantt
	if g == nil {
		return f
	}
	// What no statement says yet is a facet of the document: a section or task
	// with no key, and the shape of the whole (which section holds which task
	// in what order), which no splice can change.
	var layout, added []string
	for si, s := range g.Sections {
		if s.Key != "" {
			f[diagram.Ref{Elem: "section:" + s.Key, Part: "name"}] = s.Name.Raw
			layout = append(layout, "s:"+s.Key)
		} else {
			layout = append(layout, "s:+")
			added = append(added, "section\x1f"+strconv.Itoa(si)+"\x1f"+s.Name.Raw)
		}
		for _, t := range s.Tasks {
			if t.Key == "" {
				layout = append(layout, "t:+")
				added = append(added, "task\x1f"+strconv.Itoa(si)+"\x1f"+t.Name.Raw+"\x1f"+ganttIDKey(t)+"\x1f"+ganttTagsKey(t.Tags)+"\x1f"+ganttTimeKey(t.Start)+"\x1f"+ganttTimeKey(t.End))
				href, call := ganttLinkParts(t)
				added = append(added, href+"\x1f"+call)
				continue
			}
			layout = append(layout, "t:"+t.Key)
			el := "task:" + t.Key
			f[diagram.Ref{Elem: el, Part: "name"}] = t.Name.Raw
			f[diagram.Ref{Elem: el, Part: "id"}] = ganttIDKey(t)
			f[diagram.Ref{Elem: el, Part: "tags"}] = ganttTagsKey(t.Tags)
			f[diagram.Ref{Elem: el, Part: "start"}] = ganttTimeKey(t.Start)
			f[diagram.Ref{Elem: el, Part: "end"}] = ganttTimeKey(t.End)
			href, call := ganttLinkParts(t)
			f[diagram.Ref{Elem: el, Part: "href"}] = href
			f[diagram.Ref{Elem: el, Part: "call"}] = call
		}
	}
	f[diagram.Ref{Elem: "doc", Part: "layout"}] = strings.Join(layout, "\x1e")
	f[diagram.Ref{Elem: "doc", Part: "added"}] = strings.Join(added, "\x1e")
	return f
}

// ganttSignature is what a reparse must give back: the document's parts, the
// number of statements left raw, and the sections and tasks in order.
func ganttSignature(d *diagram.Doc) []string {
	parts := ganttDocParts(d)
	var out []string
	for _, k := range sortedKeys(parts) {
		out = append(out, "doc\x1e"+k+"="+parts[k])
	}
	out = append(out, "raw\x1e"+strconv.Itoa(len(d.Raw)))
	if d.Gantt != nil {
		for _, s := range d.Gantt.Sections {
			if s.Implicit && len(s.Tasks) == 0 {
				continue // a nameless section with no task is nothing in the text
			}
			out = append(out, "section\x1e"+s.Name.Raw+"\x1e"+strconv.FormatBool(s.Implicit))
			for _, t := range s.Tasks {
				href, call := ganttLinkParts(t)
				out = append(out, "task\x1e"+t.Name.Raw+"\x1e"+ganttIDKey(t)+"\x1e"+ganttTagsKey(t.Tags)+"\x1e"+ganttTimeKey(t.Start)+"\x1e"+ganttTimeKey(t.End)+"\x1e"+href+"\x1e"+call)
			}
		}
	}
	return out
}

// --- spelling -----------------------------------------------------------------

// ganttName is a name or section name as it can be written: one line, and no
// colon in a task's, because the first colon ends the name.
func ganttName(s string, task bool) string {
	s = chartOneLine(s)
	if task {
		s = strings.ReplaceAll(s, ":", "#58;")
	}
	if s == "" {
		s = "-"
	}
	return s
}

var ganttTagOrder = []struct {
	name string
	get  func(t diagram.GanttTags) bool
}{
	{"active", func(t diagram.GanttTags) bool { return t.Active }},
	{"done", func(t diagram.GanttTags) bool { return t.Done }},
	{"crit", func(t diagram.GanttTags) bool { return t.Crit }},
	{"milestone", func(t diagram.GanttTags) bool { return t.Milestone }},
	{"vert", func(t diagram.GanttTags) bool { return t.Vert }},
}

func ganttHasIDField(t *diagram.GanttTask) bool { return t.ID != "" || t.EmptyID }

// ganttFieldTexts is the fields of a task's data, after its tags, as they are
// written: end; start and end; or id, start and end.
func ganttFieldTexts(t *diagram.GanttTask) []string {
	switch {
	case ganttHasIDField(t):
		return []string{t.ID, t.Start.String(), t.End.String()}
	case t.Start.Kind != diagram.GanttTimeNone:
		return []string{t.Start.String(), t.End.String()}
	}
	return []string{t.End.String()}
}

// ganttTaskSrc spells a whole task statement, without indentation or terminator.
func ganttTaskSrc(t *diagram.GanttTask) string {
	var fields []string
	for _, tg := range ganttTagOrder {
		if tg.get(t.Tags) {
			fields = append(fields, tg.name)
		}
	}
	fields = append(fields, ganttFieldTexts(t)...)
	data := strings.Join(fields, ", ")
	if strings.TrimSpace(data) == "" {
		data = " "
	}
	return ganttName(t.Name.Raw, true) + " :" + data
}

// ganttClickSrc spells a click statement for one id and the parts of the link
// the caller wants.
func ganttClickSrc(id string, l *diagram.GanttLink, href, call bool) string {
	s := "click " + id
	if call && l.Callback != "" {
		s += " call " + l.Callback + "(" + chartOneLine(l.Args) + ")"
	}
	if href && l.Href != "" {
		s += ` href "` + strings.ReplaceAll(chartOneLine(l.Href), `"`, "#quot;") + `"`
	}
	return s
}

// ganttSplit splits a statement's bytes into the indentation before it, its
// content, and the white space and line break after it. A `;` is no terminator
// in this grammar: it is part of a title or a section's name.
func ganttSplit(text string) (indent, body, term string) {
	i := 0
	for i < len(text) && (text[i] == ' ' || text[i] == '\t') {
		i++
	}
	indent, rest := text[:i], text[i:]
	j := len(rest)
	if j > 0 && rest[j-1] == '\n' {
		j--
	}
	if j > 0 && rest[j-1] == '\r' {
		j--
	}
	for j > 0 && (rest[j-1] == ' ' || rest[j-1] == '\t') {
		j--
	}
	return indent, rest[:j], rest[j:]
}

// gEdit replaces text[a:b] with repl; a == b inserts.
type gEdit struct {
	a, b int
	repl string
}

// gApply applies non-overlapping edits, inserts before replacements at one place.
func gApply(text string, edits []gEdit) string {
	if len(edits) == 0 {
		return text
	}
	sort.SliceStable(edits, func(i, j int) bool {
		if edits[i].a != edits[j].a {
			return edits[i].a < edits[j].a
		}
		return edits[i].b < edits[j].b
	})
	var b strings.Builder
	pos := 0
	for _, e := range edits {
		if e.a < pos {
			continue
		}
		b.WriteString(text[pos:e.a])
		b.WriteString(e.repl)
		pos = e.b
	}
	b.WriteString(text[pos:])
	return b.String()
}

// ganttParseStmt reads the text of one statement again, for the spans of its
// parts. The spans are offsets in text.
func ganttParseStmt(text string) (*gNode, bool) {
	f := newFrame(text)
	p := newGanttParser(f)
	var n *gNode
	if ok := p.try(func() { n = p.statement() }); !ok || n == nil {
		return nil, false
	}
	return n, true
}

// --- the plan -----------------------------------------------------------------

type ganttPlan struct {
	w     *writer
	d, o  *diagram.Doc
	stmts []diagram.Stmt
	// the model's elements by key, and the original's
	tasks, otasks map[string]*diagram.GanttTask
	sections      map[string]*diagram.GanttSection
	// covered: a document part some kept statement says; seenTask and
	// seenSection: elements with a statement; clicks: `key|part` a click says.
	covered     map[string]bool
	seenTask    map[string]int
	seenSection map[string]int
	clicks      map[string]bool
	// excludes and includes: the tokens the model has that the original did
	// not, to add to the last statement of the kind (or a new one).
	newTokens map[string][]string
	lastTok   map[string]int
	tokDone   map[string]bool
}

func newGanttPlan(w *writer) kindPlan {
	p := &ganttPlan{w: w, d: w.d, o: w.orig, stmts: w.src.Stmts, tasks: map[string]*diagram.GanttTask{}, otasks: map[string]*diagram.GanttTask{},
		sections: map[string]*diagram.GanttSection{}, covered: map[string]bool{}, seenTask: map[string]int{}, seenSection: map[string]int{},
		clicks: map[string]bool{}, newTokens: map[string][]string{}, lastTok: map[string]int{}, tokDone: map[string]bool{}}
	if g := w.d.Gantt; g != nil {
		for _, s := range g.Sections {
			if s.Key != "" {
				p.sections[s.Key] = s
			}
			for _, t := range s.Tasks {
				if t.Key != "" {
					p.tasks[t.Key] = t
				}
			}
		}
	}
	if g := w.orig.Gantt; g != nil {
		for _, t := range g.Tasks() {
			if t.Key != "" {
				p.otasks[t.Key] = t
			}
		}
	}
	for _, kind := range []string{"excludes", "includes"} {
		var now, was []string
		if g := w.d.Gantt; g != nil {
			now = ganttList(g, kind)
		}
		if g := w.orig.Gantt; g != nil {
			was = ganttList(g, kind)
		}
		have := map[string]bool{}
		for _, t := range was {
			have[t] = true
		}
		for _, t := range now {
			if !have[t] {
				p.newTokens[kind] = append(p.newTokens[kind], t)
			}
		}
		p.lastTok[kind] = -1
	}
	for i, st := range p.stmts {
		if st.Kind == "excludes" || st.Kind == "includes" {
			p.lastTok[st.Kind] = i
		}
	}
	return p
}

func ganttList(g *diagram.Gantt, kind string) []string {
	if kind == "excludes" {
		return g.Excludes
	}
	return g.Includes
}

func (p *ganttPlan) text(i int) string { return p.w.src.Text[p.stmts[i].Start:p.stmts[i].End] }

// refKeys lists what a statement's refs name: the key of the task or section,
// for the statement kinds that have one.
func ganttRefKey(st diagram.Stmt, prefix string) string {
	for _, r := range st.Refs {
		if k, ok := strings.CutPrefix(r.Elem, prefix); ok {
			return k
		}
	}
	return ""
}

func (p *ganttPlan) editable(st diagram.Stmt) bool {
	switch st.Kind {
	case "header", kindRaw, kindBlank, kindComment, kindGlimmer, kindFrontmatter, kindDirective:
		return false
	}
	return true
}

func (p *ganttPlan) dirty(i int, byRefs bool) bool { return byRefs && p.editable(p.stmts[i]) }

func (p *ganttPlan) keep(i int) {
	st := p.stmts[i]
	switch st.Kind {
	case "task":
		p.seenTask[ganttRefKey(st, "task:")] = i
	case "section":
		p.seenSection[ganttRefKey(st, "section:")] = i
	case "click":
		for _, r := range st.Refs {
			p.clicks[r.Elem+"|"+r.Part] = true
		}
	default:
		for _, r := range st.Refs {
			if r.Elem == "doc" {
				p.covered[r.Part] = true
			}
		}
	}
}

// dropped is what a removed statement leaves: nothing, or its line break when
// another statement came before it on its line.
func (p *ganttPlan) dropped(st diagram.Stmt) string {
	text := p.w.src.Text[st.Start:st.End]
	if st.Start > 0 && p.w.src.Text[st.Start-1] != '\n' {
		switch {
		case strings.HasSuffix(text, "\r\n"):
			return "\r\n"
		case strings.HasSuffix(text, "\n"):
			return "\n"
		}
	}
	return ""
}

func (p *ganttPlan) restate(i int) string {
	st := p.stmts[i]
	text := p.text(i)
	indent, _, term := ganttSplit(text)
	switch st.Kind {
	case "dateFormat", "axisFormat", "tickInterval", "todayMarker":
		p.keep(i)
		v := ganttDocParts(p.d)[st.Kind]
		if v == "" {
			return p.dropped(st)
		}
		if n, ok := ganttParseStmt(text); ok && n.valSp.ok() {
			return gApply(text, []gEdit{{n.valSp.a, n.valSp.b, ganttSettingValue(st.Kind, v)}})
		}
		return indent + st.Kind + " " + ganttSettingValue(st.Kind, v) + term
	case "weekday", "weekend":
		p.keep(i)
		v := ganttDocParts(p.d)[st.Kind]
		if v == "" {
			return p.dropped(st)
		}
		return indent + st.Kind + " " + v + term
	case "inclusiveEndDates":
		p.keep(i)
		if ganttDocParts(p.d)[st.Kind] != "1" {
			return p.dropped(st)
		}
		return text
	case "excludes", "includes":
		return p.restateTokens(i, st.Kind)
	case "title", "accTitle", "accDescr":
		p.keep(i)
		v := ganttDocParts(p.d)[st.Kind]
		if v == "" {
			return p.dropped(st)
		}
		return indent + p.docLine(st.Kind, v, indent) + term
	case "section":
		key := ganttRefKey(st, "section:")
		s := p.sections[key]
		if s == nil {
			return p.dropped(st)
		}
		p.seenSection[key] = i
		if n, ok := ganttParseStmt(text); ok && n.valSp.ok() {
			return gApply(text, []gEdit{{n.valSp.a, n.valSp.b, ganttName(s.Name.Raw, false)}})
		}
		return indent + "section " + ganttName(s.Name.Raw, false) + term
	case "task":
		return p.restateTask(i)
	case "click":
		return p.restateClick(i)
	}
	return text
}

// docLine is the statement for a title or description: a block for a
// description with a line break.
func (p *ganttPlan) docLine(kind, v, indent string) string {
	switch kind {
	case "title":
		return "title " + chartOneLine(v)
	case "accTitle":
		return "accTitle: " + chartOneLine(v)
	}
	if strings.Contains(v, "\n") {
		lines := strings.Split(v, "\n")
		for k := range lines {
			lines[k] = indent + "    " + strings.TrimSpace(lines[k])
		}
		return "accDescr {" + p.w.nl + strings.Join(lines, p.w.nl) + p.w.nl + indent + "}"
	}
	return "accDescr: " + chartOneLine(v)
}

// ganttSettingValue is a setting's value as its statement can hold it: one
// line, and nothing the token would end at.
func ganttSettingValue(kind, v string) string {
	v = strings.NewReplacer("\r\n", " ", "\n", " ", "\r", " ").Replace(v)
	v = strings.ReplaceAll(v, ";", " ")
	if kind != "todayMarker" {
		v = strings.ReplaceAll(v, "#", " ")
	}
	return v
}

// restateTokens removes the tokens of an `excludes` or `includes` statement
// the model no longer has, and adds the new ones to the last statement of its
// kind.
func (p *ganttPlan) restateTokens(i int, kind string) string {
	st := p.stmts[i]
	text := p.text(i)
	p.keep(i)
	want := map[string]bool{}
	if g := p.d.Gantt; g != nil {
		for _, t := range ganttList(g, kind) {
			want[t] = true
		}
	}
	n, ok := ganttParseStmt(text)
	if !ok || !n.valSp.ok() {
		return text
	}
	type tok struct{ a, b int }
	var toks []tok
	for at := n.valSp.a; at < n.valSp.b; {
		for at < n.valSp.b && ganttTokenSep(text[at]) {
			at++
		}
		s := at
		for at < n.valSp.b && !ganttTokenSep(text[at]) {
			at++
		}
		if at > s {
			toks = append(toks, tok{s, at})
		}
	}
	// Mark what goes: a token and the separator after it, or before it when it
	// is the last.
	gone := make([]bool, len(text))
	mark := func(a, b int) {
		for k := a; k < b; k++ {
			gone[k] = true
		}
	}
	kept, lastKept := 0, -1
	for k, t := range toks {
		if want[strings.ToLower(text[t.a:t.b])] {
			kept++
			lastKept = k
			continue
		}
		switch {
		case k+1 < len(toks):
			mark(t.a, toks[k+1].a)
		case k > 0:
			mark(toks[k-1].b, t.b)
		default:
			mark(t.a, t.b)
		}
	}
	add := ""
	if i == p.lastTok[kind] && len(p.newTokens[kind]) > 0 {
		add = strings.Join(p.newTokens[kind], " ")
		p.tokDone[kind] = true
	}
	if kept == 0 {
		if add == "" {
			return p.dropped(st)
		}
		return text[:n.valSp.a] + add + text[n.valSp.b:]
	}
	var b strings.Builder
	insAt := toks[lastKept].b
	for k := 0; k <= len(text); k++ {
		if k == insAt && add != "" {
			b.WriteString(" " + add)
		}
		if k < len(text) && !gone[k] {
			b.WriteByte(text[k])
		}
	}
	return b.String()
}

func ganttTokenSep(c byte) bool {
	return c == ' ' || c == '\t' || c == ',' || c == '\n' || c == '\r'
}

// restateTask patches the parts of a task statement that changed.
func (p *ganttPlan) restateTask(i int) string {
	st := p.stmts[i]
	text := p.text(i)
	key := ganttRefKey(st, "task:")
	t := p.tasks[key]
	if t == nil {
		return p.dropped(st)
	}
	p.seenTask[key] = i
	indent, _, term := ganttSplit(text)
	n, ok := ganttParseStmt(text)
	canonical := indent + ganttTaskSrc(t) + term
	if !ok || n.kind != "task" {
		return canonical
	}
	ch := func(part string) bool { return p.w.changed[diagram.Ref{Elem: "task:" + key, Part: part}] }
	var edits []gEdit
	if ch("name") {
		edits = append(edits, gEdit{n.nameSp.a, n.nameSp.b, ganttName(t.Name.Raw, true)})
	}
	rest := n.rest
	if ch("tags") {
		have := map[string]bool{}
		for _, tg := range n.tags {
			have[tg.name] = true
		}
		var add string
		for _, tg := range ganttTagOrder {
			switch want := tg.get(t.Tags); {
			case want && !have[tg.name]:
				add += tg.name + ", "
			case !want && have[tg.name]:
				for k, ot := range n.tags {
					if ot.name != tg.name {
						continue
					}
					next := rest[0]
					if k+1 < len(n.tags) {
						next = n.tags[k+1].field
					}
					edits = append(edits, fieldCut(k == 0, ot.field, next))
				}
			}
		}
		if add != "" {
			edits = append(edits, gEdit{rest[0].sp.a, rest[0].sp.a, add})
		}
	}
	if ch("id") || ch("start") || ch("end") {
		want := ganttFieldTexts(t)
		role := func(f []gField, k int) (gField, bool) { // k: 0 id, 1 start, 2 end, over a list of 1..3 fields
			idx := k - (3 - len(f))
			if idx < 0 {
				return gField{}, false
			}
			return f[idx], true
		}
		wantRole := func(k int) (string, bool) {
			idx := k - (3 - len(want))
			if idx < 0 {
				return "", false
			}
			return want[idx], true
		}
		for k := 0; k < 3; k++ {
			f, had := role(rest, k)
			w, wants := wantRole(k)
			if !ch([]string{"id", "start", "end"}[k]) {
				continue
			}
			switch {
			case had && wants:
				if f.text != w {
					edits = append(edits, gEdit{f.sp.a, f.sp.b, w})
				}
			case had && !wants:
				// Take the field and the comma after it; the end always follows.
				nf, _ := role(rest, k+1)
				edits = append(edits, fieldCut(len(n.tags) == 0 && k == 3-len(rest), f, nf))
			case !had && wants:
				// Put it in front of the next field that is there, with its comma.
				var nf gField
				for j := k + 1; j < 3; j++ {
					if g, ok := role(rest, j); ok {
						nf = g
						break
					}
				}
				edits = append(edits, gEdit{nf.sp.a, nf.sp.a, w + ", "})
			}
		}
	}
	return gApply(text, edits)
}

// fieldCut is the edit that removes field f and the comma after it, next being
// the field that follows. The first field of the data keeps the white space
// before it, so `: done, a` loses `done, ` and not the space.
func fieldCut(first bool, f, next gField) gEdit {
	if first {
		return gEdit{f.sp.a, next.sp.a, ""}
	}
	return gEdit{f.raw.a, next.raw.a, ""}
}

// restateClick patches the parts of a click statement that changed.
func (p *ganttPlan) restateClick(i int) string {
	st := p.stmts[i]
	text := p.text(i)
	var keys []string
	seen := map[string]bool{}
	for _, r := range st.Refs {
		if k, ok := strings.CutPrefix(r.Elem, "task:"); ok && !seen[k] {
			seen[k] = true
			keys = append(keys, k)
		}
		p.clicks[r.Elem+"|"+r.Part] = true
	}
	n, ok := ganttParseStmt(text)
	if !ok || n.kind != "click" || len(keys) == 0 {
		return text
	}
	tasks := make([]*diagram.GanttTask, 0, len(keys))
	for _, k := range keys {
		if t := p.tasks[k]; t != nil {
			tasks = append(tasks, t)
		}
	}
	if len(tasks) == 0 {
		return p.dropped(st)
	}
	// The statement speaks for several ids only when they agree. When they no
	// longer do, there is no splice and the text is checked against the model.
	ids := strings.Split(n.ids, ",")
	first := tasks[0]
	for _, t := range tasks[1:] {
		if t.Link == nil != (first.Link == nil) || t.Link != nil && *t.Link != *first.Link {
			return text
		}
	}
	var edits []gEdit
	if o := p.otasks[keys[0]]; o != nil && len(ids) == 1 {
		// The id the task answers to may have changed, or been lost (a task
		// with no id is `taskN`).
		if was, now := ganttClickID(p.o.Gantt, o), ganttClickID(p.d.Gantt, first); was != now && now != "" && ids[0] == was {
			edits = append(edits, gEdit{n.idsSp.a, n.idsSp.b, now})
		}
	}
	l := first.Link
	hasHref := l != nil && l.Href != ""
	hasCall := l != nil && l.Callback != ""
	// A statement speaks only for the parts its refs name: a later statement
	// may have set the other.
	ownsHref, ownsCall := false, false
	for _, r := range st.Refs {
		ownsHref = ownsHref || r.Part == "href"
		ownsCall = ownsCall || r.Part == "call"
	}
	dropHref := n.hasHref && ownsHref && !hasHref
	dropCall := n.hasCall && ownsCall && !hasCall
	if (!n.hasHref || dropHref) && (!n.hasCall || dropCall) {
		return p.dropped(st)
	}
	if dropHref {
		edits = append(edits, gEdit{ganttBefore(text, n.hrefSp.a, "href"), n.hrefSp.b + 1, ""})
	} else if n.hasHref && ownsHref && n.href != l.Href {
		edits = append(edits, gEdit{n.hrefSp.a, n.hrefSp.b, strings.ReplaceAll(chartOneLine(l.Href), `"`, "#quot;")})
	}
	if dropCall {
		end := max(n.parenEnd, n.callSp.b)
		edits = append(edits, gEdit{ganttBefore(text, n.callSp.a, "call"), end, ""})
	} else if n.hasCall && ownsCall {
		if n.call != l.Callback {
			edits = append(edits, gEdit{n.callSp.a, n.callSp.b, l.Callback})
		}
		if strings.TrimFunc(n.args, isJSSpace) != l.Args {
			switch {
			case n.openForm:
				edits = append(edits, gEdit{n.argsSp.a, n.argsSp.b, chartOneLine(l.Args)})
			case n.parenOpen >= 0:
				edits = append(edits, gEdit{n.parenOpen, n.parenEnd, "(" + chartOneLine(l.Args) + ")"})
			default:
				edits = append(edits, gEdit{n.callSp.b, n.callSp.b, "(" + chartOneLine(l.Args) + ")"})
			}
		}
	}
	return gApply(text, edits)
}

// ganttBefore is the start of the keyword that opens a click part, a space
// before it included: the nearest `kw` before pos.
func ganttBefore(text string, pos int, kw string) int {
	i := strings.LastIndex(strings.ToLower(text[:pos]), kw)
	if i < 0 {
		return pos
	}
	for i > 0 && (text[i-1] == ' ' || text[i-1] == '\t') {
		i--
	}
	return i
}

// --- additions ----------------------------------------------------------------

// lineStart reports whether statement i starts a line.
func (p *ganttPlan) lineStart(i int) bool {
	st := p.stmts[i]
	return st.Start == 0 || p.w.src.Text[st.Start-1] == '\n'
}

// settingsEnd is the index of the statement a new setting goes in front of:
// the first statement that starts a line after the last setting that comes
// before any section or task, or after the header.
func (p *ganttPlan) settingsEnd() int {
	at := 0
	for i, st := range p.stmts {
		switch st.Kind {
		case "section", "task", "click":
			return p.nextLine(max(at, 0))
		case "header":
			at = i + 1
		case "dateFormat", "axisFormat", "tickInterval", "todayMarker", "weekday", "weekend", "inclusiveEndDates", "excludes", "includes", "title", "accTitle", "accDescr":
			at = i + 1
		}
	}
	return p.nextLine(at)
}

// nextLine is the index of the first statement at or after i that starts a line.
func (p *ganttPlan) nextLine(i int) int {
	for ; i < len(p.stmts); i++ {
		if p.lineStart(i) {
			return i
		}
	}
	return len(p.stmts)
}

// indentOf is the indentation of the nearest content statement at or before i,
// and "    " when there is none.
func (p *ganttPlan) indentOf(kinds ...string) string {
	for i := len(p.stmts) - 1; i >= 0; i-- {
		for _, k := range kinds {
			if p.stmts[i].Kind == k {
				ind, _, _ := ganttSplit(p.text(i))
				return ind
			}
		}
	}
	return "    "
}

func (p *ganttPlan) adds() []addition {
	var out []addition
	d := p.d
	nl := p.w.nl
	// The document's own statements.
	at := p.settingsEnd()
	ind := p.indentOf("dateFormat", "axisFormat", "title", "excludes", "section", "task")
	parts := ganttDocParts(d)
	orig := ganttDocParts(p.o)
	add := func(line string) {
		out = append(out, addition{text: ind + line + nl, verbatim: true, before: at})
	}
	for _, kind := range []string{"title", "accTitle", "accDescr", "dateFormat", "inclusiveEndDates", "axisFormat", "tickInterval", "excludes", "includes", "todayMarker", "weekday", "weekend"} {
		v := parts[kind]
		if p.covered[kind] || p.tokDone[kind] || v == orig[kind] {
			continue
		}
		switch kind {
		case "inclusiveEndDates":
			if v == "1" {
				add(kind)
			}
		case "excludes", "includes":
			if toks := p.newTokens[kind]; len(toks) > 0 {
				add(kind + " " + strings.Join(toks, " "))
			}
		case "weekday", "weekend":
			if v != "" {
				add(kind + " " + v)
			}
		case "dateFormat", "axisFormat", "tickInterval", "todayMarker":
			if v != "" {
				add(kind + " " + ganttSettingValue(kind, v))
			}
		default:
			if v != "" {
				add(p.docLineBlock(kind, v, ind))
			}
		}
	}
	// New sections and tasks, each after what comes before it in the model.
	g := d.Gantt
	if g == nil {
		return out
	}
	prevEnd := -1 // the index of the last statement of the previous section in the text
	for _, s := range g.Sections {
		var anchor int // insert before this statement
		switch {
		case s.Implicit:
			// No statement of its own: its tasks come before the first section.
			anchor = p.firstBodyStmt()
			prevEnd = p.firstSection() - 1
		case p.hasSection(s):
			// A task that comes before the section's first goes right after its header.
			anchor = p.seenSection[s.Key] + 1
			prevEnd = p.sectionEnd(p.seenSection[s.Key])
		default:
			if prevEnd < 0 {
				prevEnd = p.firstSection() - 1
			}
			anchor = prevEnd + 1
			sind := p.indentOf("section")
			out = append(out, addition{text: sind + "section " + ganttName(s.Name.Raw, false) + nl, verbatim: true, before: p.anchor(anchor)})
		}
		tind := p.indentOf("task")
		last := anchor // where the next new task goes
		for _, t := range s.Tasks {
			if ti, ok := p.seenTask[t.Key]; t.Key != "" && ok {
				last = ti + 1
				// A link the text has no click for.
				out = append(out, p.newClicks(t, ti+1)...)
				continue
			}
			lines := ind0(tind, ganttTaskSrc(t)) + nl
			if id := ganttClickID(g, t); id != "" && t.Link != nil {
				lines += ind0(tind, ganttClickSrc(id, t.Link, true, true)) + nl
			}
			out = append(out, addition{text: lines, verbatim: true, before: p.anchor(last)})
		}
	}
	return out
}

// hasSection reports whether the text has a statement for the section: a
// section made in code has none, and neither has one in a document written
// from nothing, whose keys came from the text it was read from.
func (p *ganttPlan) hasSection(s *diagram.GanttSection) bool {
	_, ok := p.seenSection[s.Key]
	return s.Key != "" && ok
}

// firstSection is the index of the first `section` statement, or the number of
// statements when there is none.
func (p *ganttPlan) firstSection() int {
	for i, st := range p.stmts {
		if st.Kind == "section" {
			return i
		}
	}
	return len(p.stmts)
}

func ind0(ind, s string) string { return ind + s }

// anchor makes an insertion point a valid, positive index. Index 0 is the
// start of the text, which no addition uses.
func (p *ganttPlan) anchor(i int) int {
	if i < 1 {
		i = 1
	}
	return min(i, len(p.stmts))
}

// firstBodyStmt is the index of the first section, task or click statement,
// or the number of statements when there is none.
func (p *ganttPlan) firstBodyStmt() int {
	for i, st := range p.stmts {
		switch st.Kind {
		case "section", "task", "click":
			return i
		}
	}
	return len(p.stmts)
}

// sectionEnd is the index of the last statement of the section whose header is
// statement hi: the last task or click before the next section.
func (p *ganttPlan) sectionEnd(hi int) int {
	end := hi
	for i := hi + 1; i < len(p.stmts); i++ {
		switch p.stmts[i].Kind {
		case "section":
			return end
		case "task", "click":
			end = i
		}
	}
	return end
}

// ganttClickID is the id a click can name the task by.
func ganttClickID(g *diagram.Gantt, t *diagram.GanttTask) string {
	for k, task := range g.Tasks() {
		if task == t {
			return g.TaskIDs()[k]
		}
	}
	return ""
}

// newClicks adds a click for the parts of a task's link that no click says.
func (p *ganttPlan) newClicks(t *diagram.GanttTask, at int) []addition {
	href, call := ganttLinkParts(t)
	oh, oc := ganttLinkParts(p.otasks[t.Key])
	el := "task:" + t.Key
	needHref := href != oh && href != "" && !p.clicks[el+"|href"]
	needCall := call != oc && call != "" && !p.clicks[el+"|call"]
	if !needHref && !needCall || t.Link == nil {
		return nil
	}
	id := ganttClickID(p.d.Gantt, t)
	if id == "" {
		return nil
	}
	ind := p.indentOf("click", "task")
	return []addition{{text: ind + ganttClickSrc(id, t.Link, needHref, needCall) + p.w.nl, verbatim: true, before: p.anchor(at)}}
}

// docLineBlock is the added statement for a title or description.
func (p *ganttPlan) docLineBlock(kind, v, ind string) string {
	if kind == "accDescr" && strings.Contains(v, "\n") {
		lines := strings.Split(v, "\n")
		for k := range lines {
			lines[k] = ind + "    " + strings.TrimSpace(lines[k])
		}
		return "accDescr {" + p.w.nl + strings.Join(lines, p.w.nl) + p.w.nl + ind + "}"
	}
	return p.docLine(kind, v, ind)
}
