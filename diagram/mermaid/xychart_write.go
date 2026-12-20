package mermaid

import (
	"strconv"
	"strings"

	"github.com/ricochet2200/glimmer/diagram"
)

func init() {
	registerWriter(diagram.KindXYChart, kindWriter{
		facets:    xyFacets,
		plan:      newXYPlan,
		header:    xyHeader,
		skeleton:  xySkeleton,
		signature: xySignature,
	})
}

func xyKeyword(d *diagram.Doc) string {
	if kw, ok := d.Extras.Get("mermaid", "keyword"); ok && kw == "xychart-beta" {
		return kw
	}
	return "xychart"
}

func xyOrientation(d *diagram.Doc) diagram.XYOrientation {
	if d.XY == nil {
		return diagram.XYOrientationUnset
	}
	return d.XY.Orientation
}

func xyHeader(d *diagram.Doc) string {
	if o := xyOrientation(d); o != diagram.XYOrientationUnset {
		return xyKeyword(d) + " " + string(o) + "\n"
	}
	return xyKeyword(d) + "\n"
}

// xySkeleton is d with every axis and series removed. Its title is d's when d
// has no text of its own to write one into: a document written from nothing
// puts the title in front matter.
func xySkeleton(d *diagram.Doc) *diagram.Doc {
	s := &diagram.Doc{Kind: d.Kind, XY: &diagram.XYChart{Orientation: xyOrientation(d)}}
	s.Extras = s.Extras.Set("mermaid", "keyword", xyKeyword(d))
	if d.Source == nil || d.Source.Codec != "mermaid" {
		s.Title = d.Title
	}
	return s
}

// --- facets -------------------------------------------------------------------

func xyNumSrc(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }

func xyDocParts(d *diagram.Doc) map[string]string {
	return map[string]string{"orientation": string(xyOrientation(d)), "title": d.Title, "accTitle": d.AccTitle, "accDescr": d.AccDescr}
}

// xyAxisData values what an axis' statement gave it.
func xyAxisData(a diagram.XYAxis) string {
	switch a.Kind {
	case diagram.XYAxisBand:
		var parts []string
		for _, c := range a.Categories {
			parts = append(parts, c.Raw)
		}
		return "band\x1f" + strings.Join(parts, "\x1e")
	case diagram.XYAxisRange:
		return "range\x1f" + xyNumSrc(a.Min) + "\x1f" + xyNumSrc(a.Max)
	}
	return ""
}

func xyPointsKey(s *diagram.XYSeries) string {
	var parts []string
	for _, p := range s.Points {
		l := ""
		if p.HasLabel {
			l = "\x1f1" + p.Label
		}
		parts = append(parts, xyNumSrc(p.Value)+l)
	}
	return strings.Join(parts, "\x1e")
}

func xySeriesParts(s *diagram.XYSeries) map[string]string {
	return map[string]string{"kind": strconv.Itoa(int(s.Kind)), "name": s.Name.Raw, "points": xyPointsKey(s)}
}

func xyFacets(d *diagram.Doc) map[diagram.Ref]string {
	f := map[diagram.Ref]string{}
	for part, v := range xyDocParts(d) {
		f[diagram.Ref{Elem: "doc", Part: part}] = v
	}
	if d.XY == nil {
		return f
	}
	for slot, a := range map[string]diagram.XYAxis{"x": d.XY.XAxis, "y": d.XY.YAxis} {
		f[diagram.Ref{Elem: "axis:" + slot, Part: "title"}] = a.Title.Raw
		f[diagram.Ref{Elem: "axis:" + slot, Part: "data"}] = xyAxisData(a)
	}
	var added []string
	for _, s := range d.XY.Series {
		if s.Key == "" {
			var b strings.Builder
			for k, v := range xySeriesParts(s) {
				b.WriteString(k + "=" + v + "\x1f")
			}
			added = append(added, b.String())
			continue
		}
		for part, v := range xySeriesParts(s) {
			f[diagram.Ref{Elem: "series:" + s.Key, Part: part}] = v
		}
	}
	f[diagram.Ref{Elem: "doc", Part: "new-series"}] = strings.Join(added, "\x1e")
	// No statement owns the order of the series; a change of it is a change
	// the splice cannot make, so the text written is checked against the model.
	var order []string
	for _, s := range d.XY.Series {
		order = append(order, s.Key)
	}
	f[diagram.Ref{Elem: "doc", Part: "order"}] = strings.Join(order, "\x1e")
	return f
}

// xySignature is what a reparse must give back: the document's parts, the
// number of statements left raw, the axes and the series in order.
func xySignature(d *diagram.Doc) []string {
	parts := xyDocParts(d)
	out := []string{}
	for _, k := range sortedKeys(parts) {
		out = append(out, "doc\x1e"+k+"="+parts[k])
	}
	out = append(out, "raw\x1e"+strconv.Itoa(len(d.Raw)))
	if d.XY == nil {
		return out
	}
	out = append(out, "x\x1e"+d.XY.XAxis.Title.Raw+"\x1e"+xyAxisData(d.XY.XAxis), "y\x1e"+d.XY.YAxis.Title.Raw+"\x1e"+xyAxisData(d.XY.YAxis))
	for _, s := range d.XY.Series {
		p := xySeriesParts(s)
		out = append(out, "series\x1e"+p["kind"]+"\x1e"+p["name"]+"\x1e"+p["points"])
	}
	return out
}

// --- spelling -----------------------------------------------------------------

var xyKeywords = map[string]bool{
	"title": true, "bar": true, "line": true, "xychart": true, "xychart-beta": true, "vertical": true, "horizontal": true,
	"acctitle": true, "accdescr": true, "x-axis": true, "y-axis": true,
}

// xyTextSrc spells a title, a name or a category: bare when it is one word of
// letters and underscores that is not a keyword, else quoted. A value with a
// quote in it has no spelling (a string has no escape) and is quoted all the same.
func xyTextSrc(s string) string {
	bare := s != ""
	for i := 0; bare && i < len(s); i++ {
		c := s[i]
		bare = c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c == '_' && i > 0
	}
	if bare && !xyKeywords[strings.ToLower(s)] {
		return s
	}
	if strings.TrimSpace(s) == "" {
		return `" "`
	}
	return `"` + s + `"`
}

func xyBandSrc(cats []diagram.Text) string {
	parts := make([]string, len(cats))
	for i, c := range cats {
		parts[i] = xyTextSrc(c.Raw)
	}
	return "[" + strings.Join(parts, ", ") + "]"
}

func xyPointSrc(p diagram.XYPoint) string {
	s := xyNumSrc(p.Value)
	if p.HasLabel && p.Label != "" {
		s += ` "` + p.Label + `"`
	}
	return s
}

func xyPlotSrc(pts []diagram.XYPoint) string {
	parts := make([]string, len(pts))
	for i, p := range pts {
		parts[i] = xyPointSrc(p)
	}
	return "[" + strings.Join(parts, ", ") + "]"
}

func xyDataSrc(a diagram.XYAxis) string {
	switch a.Kind {
	case diagram.XYAxisBand:
		return xyBandSrc(a.Categories)
	case diagram.XYAxisRange:
		return xyNumSrc(a.Min) + " --> " + xyNumSrc(a.Max)
	}
	return ""
}

func xyAxisSrc(word string, a diagram.XYAxis) string {
	s := word
	if a.Title.Raw != "" {
		s += " " + xyTextSrc(a.Title.Raw)
	}
	if d := xyDataSrc(a); d != "" {
		s += " " + d
	}
	return s
}

func xySeriesSrc(s *diagram.XYSeries) string {
	word := "bar"
	if s.Kind == diagram.XYLine {
		word = "line"
	}
	out := word
	if s.Name.Raw != "" {
		out += " " + xyTextSrc(s.Name.Raw)
	}
	return out + " " + xyPlotSrc(s.Points)
}

// xyRestructure reads one statement's text again, to learn how it was spelled
// and where its parts are. The spans of the result are offsets in text.
func xyRestructure(text string) *xyNode {
	const head = "xychart\n"
	f := newFrame(head + text)
	p := newXYParser(f)
	if _, ok := p.header(); !ok {
		return nil
	}
	nodes := p.document()
	for _, c := range p.cores {
		if c.kind == kindRaw {
			return nil
		}
	}
	if len(nodes) != 1 {
		return nil
	}
	nodes[0].shift(-len(head))
	return nodes[0]
}

// xyRestructureHeader reads the header's text again, for the spans of the
// keyword and the orientation word.
func xyRestructureHeader(text string) *xyNode {
	f := newFrame(text)
	p := newXYParser(f)
	n, ok := p.header()
	if !ok {
		return nil
	}
	return n
}

// --- the plan -----------------------------------------------------------------

type xyPlan struct {
	w        *writer
	d, o     *diagram.Doc
	stmts    []diagram.Stmt
	series   map[string]*diagram.XYSeries
	orig     map[string]*diagram.XYSeries
	seen     map[string]bool
	covered  map[diagram.Ref]bool
	headerAt int
}

func newXYPlan(w *writer) kindPlan {
	p := &xyPlan{w: w, d: w.d, o: w.orig, stmts: w.src.Stmts, series: map[string]*diagram.XYSeries{}, orig: map[string]*diagram.XYSeries{},
		seen: map[string]bool{}, covered: map[diagram.Ref]bool{}, headerAt: -1}
	idx := func(d *diagram.Doc, m map[string]*diagram.XYSeries) {
		if d.XY == nil {
			return
		}
		for _, s := range d.XY.Series {
			if s.Key != "" {
				m[s.Key] = s
			}
		}
	}
	idx(p.d, p.series)
	idx(p.o, p.orig)
	for i, st := range p.stmts {
		if st.Kind == "header" {
			p.headerAt = i
			break
		}
	}
	return p
}

func seriesKey(st diagram.Stmt) string {
	for _, r := range st.Refs {
		if k, ok := strings.CutPrefix(r.Elem, "series:"); ok {
			return k
		}
	}
	return ""
}

func (p *xyPlan) editable(st diagram.Stmt) bool {
	switch st.Kind {
	case "header", "title", "accTitle", "accDescr", "xaxis", "yaxis", "series":
		return true
	}
	return false
}

func (p *xyPlan) dirty(i int, byRefs bool) bool { return byRefs && p.editable(p.stmts[i]) }

func (p *xyPlan) keep(i int) {
	st := p.stmts[i]
	if st.Kind == "series" {
		p.seen[seriesKey(st)] = true
		return
	}
	for _, r := range st.Refs {
		p.covered[r] = true
	}
}

func (p *xyPlan) dropped(st diagram.Stmt) string {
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

func (p *xyPlan) changed(elem, part string) bool {
	return p.w.changed[diagram.Ref{Elem: elem, Part: part}]
}

// owns reports whether a statement carries the facet.
func owns(st diagram.Stmt, elem, part string) bool {
	for _, r := range st.Refs {
		if r.Elem == elem && r.Part == part {
			return true
		}
	}
	return false
}

func (p *xyPlan) restate(i int) string {
	st := p.stmts[i]
	text := p.w.src.Text[st.Start:st.End]
	indent, _, term := splitStmt(text)
	var n *xyNode
	if st.Kind == "header" {
		n = xyRestructureHeader(text)
	} else {
		n = xyRestructure(text)
	}
	nl := p.w.nl
	switch st.Kind {
	case "header":
		return p.restateHeader(text, n)
	case "title", "accTitle", "accDescr":
		p.keep(i)
		var v string
		switch st.Kind {
		case "title":
			v = p.d.Title
		case "accTitle":
			v = p.d.AccTitle
		default:
			v = p.d.AccDescr
		}
		if v == "" {
			return p.dropped(st)
		}
		if n == nil {
			if st.Kind == "title" {
				return indent + "title " + xyTextSrc(chartOneLine(v)) + term
			}
			return indent + st.Kind + ": " + chartOneLine(v) + term
		}
		switch {
		case st.Kind == "title":
			if !n.hasText {
				return indent + "title " + xyTextSrc(chartOneLine(v)) + term
			}
			return applyChartEdits(text, []chartEdit{{n.text.sp.a, n.text.sp.b, xyTextSrc(chartOneLine(v))}})
		case n.block || strings.Contains(v, "\n") && st.Kind == "accDescr":
			// The braced form holds line breaks; a one-line value in it stays braced.
			lines := strings.Split(v, "\n")
			for k := range lines {
				lines[k] = indent + "    " + strings.TrimSpace(lines[k])
			}
			block := "accDescr {" + nl + strings.Join(lines, nl) + nl + indent + "}"
			return indent + block + term
		case n.valSp.ok():
			return applyChartEdits(text, []chartEdit{{n.valSp.a, n.valSp.b, chartOneLine(v)}})
		default:
			return applyChartEdits(text, []chartEdit{{n.kwSp.b, n.kwSp.b, chartOneLine(v)}})
		}
	case "xaxis", "yaxis":
		return p.restateAxis(st, text, indent, term, n)
	case "series":
		return p.restateSeries(st, text, indent, term, n)
	}
	return text
}

// restateHeader sets the orientation word after the keyword.
func (p *xyPlan) restateHeader(text string, n *xyNode) string {
	if n == nil {
		return text
	}
	want := xyOrientation(p.d)
	switch {
	case want == diagram.XYOrientationUnset && n.orientSp.ok():
		a := n.orientSp.a
		for a > 0 && (text[a-1] == ' ' || text[a-1] == '\t') {
			a--
		}
		return applyChartEdits(text, []chartEdit{{a, n.orientSp.b, ""}})
	case want != diagram.XYOrientationUnset && n.orientSp.ok():
		return applyChartEdits(text, []chartEdit{{n.orientSp.a, n.orientSp.b, string(want)}})
	case want != diagram.XYOrientationUnset:
		return applyChartEdits(text, []chartEdit{{n.keywordSp.b, n.keywordSp.b, " " + string(want)}})
	}
	return text
}

func (p *xyPlan) axisOf(d *diagram.Doc, kind string) diagram.XYAxis {
	if d.XY == nil {
		return diagram.XYAxis{}
	}
	if kind == "xaxis" {
		return d.XY.XAxis
	}
	return d.XY.YAxis
}

func (p *xyPlan) restateAxis(st diagram.Stmt, text, indent, term string, n *xyNode) string {
	slot := "x"
	word := "x-axis"
	if st.Kind == "yaxis" {
		slot, word = "y", "y-axis"
	}
	for _, r := range st.Refs {
		p.covered[r] = true
	}
	ax := p.axisOf(p.d, st.Kind)
	elem := "axis:" + slot
	titleOwn, dataOwn := owns(st, elem, "title"), owns(st, elem, "data")
	if n == nil {
		// Written again from the model: one statement carries both facets.
		return indent + xyAxisSrc(word, ax) + term
	}
	var edits []chartEdit
	hasText, hasData := n.hasText, n.hasBand || n.hasRange
	if titleOwn && p.changed(elem, "title") {
		switch {
		case ax.Title.Raw == "" && n.hasText:
			a := n.text.sp.a
			for a > 0 && (text[a-1] == ' ' || text[a-1] == '\t') {
				a--
			}
			edits = append(edits, chartEdit{a, n.text.sp.b, ""})
			hasText = false
		case ax.Title.Raw != "" && n.hasText:
			edits = append(edits, chartEdit{n.text.sp.a, n.text.sp.b, xyTextSrc(ax.Title.Raw)})
		case ax.Title.Raw != "":
			edits = append(edits, chartEdit{n.kwSp.b, n.kwSp.b, " " + xyTextSrc(ax.Title.Raw)})
			hasText = true
		}
	}
	if dataOwn && p.changed(elem, "data") {
		sp := n.bandSp
		if n.hasRange {
			sp = n.rangeSp
		}
		src := xyDataSrc(ax)
		switch {
		case src == "" && hasData:
			a := sp.a
			for a > 0 && (text[a-1] == ' ' || text[a-1] == '\t') {
				a--
			}
			edits = append(edits, chartEdit{a, sp.b, ""})
			hasData = false
		case src != "" && hasData:
			edits = append(edits, chartEdit{sp.a, sp.b, src})
		case src != "":
			at := n.kwSp.b
			if n.hasText {
				at = n.text.sp.b
			}
			edits = append(edits, chartEdit{at, at, " " + src})
			hasData = true
		}
	}
	if !hasText && !hasData {
		return p.dropped(st)
	}
	return applyChartEdits(text, edits)
}

func (p *xyPlan) restateSeries(st diagram.Stmt, text, indent, term string, n *xyNode) string {
	key := seriesKey(st)
	s := p.series[key]
	if s == nil {
		return p.dropped(st)
	}
	p.seen[key] = true
	if n == nil {
		return indent + xySeriesSrc(s) + term
	}
	elem := "series:" + key
	var edits []chartEdit
	if p.changed(elem, "kind") {
		word := "bar"
		if s.Kind == diagram.XYLine {
			word = "line"
		}
		edits = append(edits, chartEdit{n.kwSp.a, n.kwSp.b, word})
	}
	if p.changed(elem, "name") {
		switch {
		case s.Name.Raw == "" && n.hasText:
			a := n.text.sp.a
			for a > 0 && (text[a-1] == ' ' || text[a-1] == '\t') {
				a--
			}
			edits = append(edits, chartEdit{a, n.text.sp.b, ""})
		case s.Name.Raw != "" && n.hasText:
			edits = append(edits, chartEdit{n.text.sp.a, n.text.sp.b, xyTextSrc(s.Name.Raw)})
		case s.Name.Raw != "":
			edits = append(edits, chartEdit{n.kwSp.b, n.kwSp.b, " " + xyTextSrc(s.Name.Raw)})
		}
	}
	if p.changed(elem, "points") {
		edits = append(edits, p.pointEdits(s, n)...)
	}
	return applyChartEdits(text, edits)
}

// pointEdits changes the numbers and labels of a series in place when the
// count of values is the same, and writes the whole bracket again otherwise.
func (p *xyPlan) pointEdits(s *diagram.XYSeries, n *xyNode) []chartEdit {
	whole := []chartEdit{{n.ptsSp.a, n.ptsSp.b, xyPlotSrc(s.Points)}}
	if len(n.pts) != len(s.Points) {
		return whole
	}
	var edits []chartEdit
	for i, pt := range s.Points {
		w := n.pts[i]
		if w.num.v != pt.Value {
			edits = append(edits, chartEdit{w.num.sp.a, w.num.sp.b, xyNumSrc(pt.Value)})
		}
		want := pt.HasLabel && pt.Label != ""
		switch {
		case want && w.hasLabel && pt.Label != w.label:
			edits = append(edits, chartEdit{w.labelSp.a, w.labelSp.b, `"` + pt.Label + `"`})
		case want && !w.hasLabel:
			edits = append(edits, chartEdit{w.num.sp.b, w.num.sp.b, ` "` + pt.Label + `"`})
		case !want && w.hasLabel:
			edits = append(edits, chartEdit{w.num.sp.b, w.labelSp.b, ""})
		}
	}
	return edits
}

func (p *xyPlan) adds() []addition {
	var out []addition
	d := p.d
	if d.XY == nil {
		return nil
	}
	at := p.afterHeader()
	place := func(text string) {
		if p.headerAt >= 0 && at < len(p.stmts) {
			out = append(out, addition{text: text, before: at})
		} else {
			out = append(out, addition{text: text})
		}
	}
	for _, part := range []string{"title", "accTitle", "accDescr"} {
		r := diagram.Ref{Elem: "doc", Part: part}
		if !p.w.changed[r] || p.covered[r] {
			continue
		}
		switch {
		case part == "title" && d.Title != "":
			place("title " + xyTextSrc(chartOneLine(d.Title)))
		case part == "accTitle" && d.AccTitle != "":
			place("accTitle: " + chartOneLine(d.AccTitle))
		case part == "accDescr" && d.AccDescr != "":
			if strings.Contains(d.AccDescr, "\n") {
				lines := strings.Split(d.AccDescr, "\n")
				for k := range lines {
					lines[k] = "    " + strings.TrimSpace(lines[k])
				}
				place("accDescr {\x00" + strings.Join(lines, "\x00") + "\x00}")
			} else {
				place("accDescr: " + chartOneLine(d.AccDescr))
			}
		}
	}
	for _, slot := range []string{"x", "y"} {
		ax := d.XY.XAxis
		word := "x-axis"
		if slot == "y" {
			ax, word = d.XY.YAxis, "y-axis"
		}
		elem := "axis:" + slot
		if p.covered[diagram.Ref{Elem: elem, Part: "title"}] && p.covered[diagram.Ref{Elem: elem, Part: "data"}] {
			continue
		}
		// What no statement says: the title, or the categories or range.
		needTitle := ax.Title.Raw != "" && !p.covered[diagram.Ref{Elem: elem, Part: "title"}] && p.changed(elem, "title")
		needData := ax.Kind != diagram.XYAxisAuto && !p.covered[diagram.Ref{Elem: elem, Part: "data"}] && p.changed(elem, "data")
		if !needTitle && !needData {
			continue
		}
		a := diagram.XYAxis{}
		if needTitle {
			a.Title = ax.Title
		}
		if needData {
			a.XYAxisData = ax.XYAxisData
		}
		place(xyAxisSrc(word, a))
	}
	for _, s := range d.XY.Series {
		if s.Key != "" && p.seen[s.Key] {
			continue
		}
		out = append(out, addition{text: xySeriesSrc(s)})
	}
	return out
}

// afterHeader is the index of the first statement that starts a line after
// the header, where a statement added to the document's top goes: not into the
// header's own line, which `title` and the first slice may share.
func (p *xyPlan) afterHeader() int {
	if p.headerAt < 0 {
		return 0
	}
	for i := p.headerAt + 1; i < len(p.stmts); i++ {
		if st := p.stmts[i]; st.Start == 0 || p.w.src.Text[st.Start-1] == '\n' {
			return i
		}
	}
	return len(p.stmts)
}
