package mermaid

import (
	"sort"
	"strconv"
	"strings"

	"github.com/ricochet2200/glimmer/diagram"
)

func init() {
	registerWriter(diagram.KindPie, kindWriter{
		facets:    pieFacets,
		plan:      newPiePlan,
		header:    pieHeader,
		skeleton:  pieSkeleton,
		signature: pieSignature,
	})
}

// --- facets -------------------------------------------------------------------

func pieHeader(d *diagram.Doc) string {
	if d.Pie != nil && d.Pie.ShowData {
		return "pie showData\n"
	}
	return "pie\n"
}

// pieSkeleton is d with every slice removed. Its title is d's when d has no
// text of its own to write one into: a document written from nothing puts the
// title in front matter.
func pieSkeleton(d *diagram.Doc) *diagram.Doc {
	s := &diagram.Doc{Kind: d.Kind, Pie: &diagram.Pie{ShowData: d.Pie != nil && d.Pie.ShowData}}
	if d.Source == nil || d.Source.Codec != "mermaid" {
		s.Title = d.Title
	}
	return s
}

func pieNum(v float64) string { return strconv.FormatFloat(v, 'g', -1, 64) }

func pieDocParts(d *diagram.Doc) map[string]string {
	show := "0"
	if d.Pie != nil && d.Pie.ShowData {
		show = "1"
	}
	return map[string]string{"showData": show, "title": d.Title, "accTitle": d.AccTitle, "accDescr": d.AccDescr}
}

func pieFacets(d *diagram.Doc) map[diagram.Ref]string {
	f := map[diagram.Ref]string{}
	for part, v := range pieDocParts(d) {
		f[diagram.Ref{Elem: "doc", Part: part}] = v
	}
	if d.Pie == nil {
		return f
	}
	// A slice with no key has no statement to refer to; the ones in the model
	// are a facet of the document, so adding one counts as a change.
	var added []string
	for _, s := range d.Pie.Slices {
		if s.Key == "" {
			added = append(added, s.Label+"\x1f"+pieNum(s.Value))
			continue
		}
		f[diagram.Ref{Elem: "slice:" + s.Key, Part: "label"}] = s.Label
		f[diagram.Ref{Elem: "slice:" + s.Key, Part: "value"}] = pieNum(s.Value)
	}
	f[diagram.Ref{Elem: "doc", Part: "new-slices"}] = strings.Join(added, "\x1e")
	// No statement owns the order of the slices; a change of it is a change
	// the splice cannot make, so the text written is checked against the model.
	var order []string
	for _, s := range d.Pie.Slices {
		order = append(order, s.Key+"\x1f"+s.Label)
	}
	f[diagram.Ref{Elem: "doc", Part: "order"}] = strings.Join(order, "\x1e")
	return f
}

// pieSignature is what a reparse must give back: the document's parts, the
// number of statements left raw, and the slices in order.
func pieSignature(d *diagram.Doc) []string {
	parts := pieDocParts(d)
	out := []string{}
	for _, k := range sortedKeys(parts) {
		out = append(out, "doc\x1e"+k+"="+parts[k])
	}
	out = append(out, "raw\x1e"+strconv.Itoa(len(d.Raw)))
	if d.Pie != nil {
		for _, s := range d.Pie.Slices {
			out = append(out, "slice\x1e"+s.Label+"\x1e"+pieNum(s.Value))
		}
	}
	return out
}

// --- spelling -----------------------------------------------------------------

// pieLabelSrc spells a slice label as a double-quoted string, with the escapes
// the grammar reads back.
func pieLabelSrc(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '"':
			b.WriteString(`\"`)
		case '\\':
			b.WriteString(`\\`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\b':
			b.WriteString(`\b`)
		case '\f':
			b.WriteString(`\f`)
		case '\v':
			b.WriteString(`\v`)
		case 0:
			b.WriteString(`\0`)
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}

// pieNumberSrc spells a slice's value: plain decimal, never an exponent, the
// grammar has none.
func pieNumberSrc(v float64) string {
	if v <= 0 {
		return "0"
	}
	return strconv.FormatFloat(v, 'f', -1, 64)
}

func pieSliceSrc(s *diagram.PieSlice) string {
	return pieLabelSrc(s.Label) + " : " + pieNumberSrc(s.Value)
}

// chartOneLine puts a value on one line for a statement that cannot hold a line break.
func chartOneLine(s string) string {
	return strings.TrimSpace(strings.NewReplacer("\r\n", " ", "\n", " ", "\r", " ").Replace(s))
}

// pieSliceSpans reads one slice statement again, for the spans of its label
// (with the quotes) and of its number.
func pieSliceSpans(text string) (la, lb, na, nb int, ok bool) {
	p := &pieParser{t: text}
	p.hidden()
	la = p.pos
	_, end, ok := p.stringToken()
	if !ok {
		return
	}
	lb = end
	p.pos = end
	p.hidden()
	if p.pos >= len(text) || text[p.pos] != ':' {
		return 0, 0, 0, 0, false
	}
	p.pos++
	p.hidden()
	na = p.pos
	_, end, ok = p.numberToken()
	return la, lb, na, end, ok
}

// --- the plan -----------------------------------------------------------------

type piePlan struct {
	w        *writer
	d        *diagram.Doc
	stmts    []diagram.Stmt
	slices   map[string]*diagram.PieSlice
	seen     map[string]bool
	covered  map[string]bool
	headerAt int
}

func newPiePlan(w *writer) kindPlan {
	p := &piePlan{w: w, d: w.d, stmts: w.src.Stmts, slices: map[string]*diagram.PieSlice{},
		seen: map[string]bool{}, covered: map[string]bool{}, headerAt: -1}
	if w.d.Pie != nil {
		for _, s := range w.d.Pie.Slices {
			if s.Key != "" {
				p.slices[s.Key] = s
			}
		}
	}
	for i, st := range p.stmts {
		if st.Kind == "header" {
			p.headerAt = i
			break
		}
	}
	return p
}

// sliceKey is the key of the slice a statement declares.
func sliceKey(st diagram.Stmt) string {
	for _, r := range st.Refs {
		if k, ok := strings.CutPrefix(r.Elem, "slice:"); ok {
			return k
		}
	}
	return ""
}

func (p *piePlan) editable(st diagram.Stmt) bool {
	switch st.Kind {
	case "header", "title", "accTitle", "accDescr", "slice":
		return true
	}
	return false
}

func (p *piePlan) dirty(i int, byRefs bool) bool {
	return byRefs && p.editable(p.stmts[i])
}

func (p *piePlan) keep(i int) {
	st := p.stmts[i]
	switch st.Kind {
	case "slice":
		p.seen[sliceKey(st)] = true
	case "title", "accTitle", "accDescr":
		for _, r := range st.Refs {
			if r.Elem == "doc" {
				p.covered[r.Part] = true
			}
		}
	}
}

// dropped is what a removed statement leaves: nothing, or its line break when
// another statement came before it on its line.
func (p *piePlan) dropped(st diagram.Stmt) string {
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

func (p *piePlan) restate(i int) string {
	st := p.stmts[i]
	text := p.w.src.Text[st.Start:st.End]
	indent, _, term := splitStmt(text)
	nl := p.w.nl
	switch st.Kind {
	case "header":
		return p.restateHeader(text)
	case "title", "accTitle", "accDescr":
		p.keep(i)
		var v, line string
		switch st.Kind {
		case "title":
			v = p.d.Title
			line = "title " + chartOneLine(v)
		case "accTitle":
			v = p.d.AccTitle
			line = "accTitle: " + chartOneLine(v)
		default:
			v = p.d.AccDescr
			if strings.Contains(v, "\n") {
				lines := strings.Split(v, "\n")
				for k := range lines {
					lines[k] = indent + "    " + strings.TrimSpace(lines[k])
				}
				line = "accDescr {" + nl + strings.Join(lines, nl) + nl + indent + "}"
			} else {
				line = "accDescr: " + chartOneLine(v)
			}
		}
		if v == "" {
			return p.dropped(st)
		}
		return indent + line + term
	case "slice":
		key := sliceKey(st)
		s := p.slices[key]
		if s == nil {
			return p.dropped(st)
		}
		p.seen[key] = true
		la, lb, na, nb, ok := pieSliceSpans(text)
		if !ok {
			return indent + pieSliceSrc(s) + term
		}
		var edits []chartEdit
		if p.w.changed[diagram.Ref{Elem: "slice:" + key, Part: "label"}] {
			edits = append(edits, chartEdit{la, lb, pieLabelSrc(s.Label)})
		}
		if p.w.changed[diagram.Ref{Elem: "slice:" + key, Part: "value"}] {
			edits = append(edits, chartEdit{na, nb, pieNumberSrc(s.Value)})
		}
		return applyChartEdits(text, edits)
	}
	return text
}

// restateHeader adds or removes `showData` after the keyword.
func (p *piePlan) restateHeader(text string) string {
	i := strings.Index(text, "pie")
	if i < 0 {
		return text
	}
	i += 3
	j := i
	for j < len(text) && (text[j] == ' ' || text[j] == '\t') {
		j++
	}
	has := strings.HasPrefix(text[j:], "showData") && (j+8 >= len(text) || isJSSpace(rune(text[j+8])) || strings.HasPrefix(text[j+8:], "%%"))
	want := p.d.Pie != nil && p.d.Pie.ShowData
	switch {
	case want && !has:
		return text[:i] + " showData" + text[i:]
	case !want && has:
		return text[:i] + text[j+8:]
	}
	return text
}

func (p *piePlan) adds() []addition {
	var out []addition
	d := p.d
	at := p.afterHeader()
	for _, part := range []string{"title", "accTitle", "accDescr"} {
		r := diagram.Ref{Elem: "doc", Part: part}
		if !p.w.changed[r] || p.covered[part] {
			continue
		}
		var text string
		switch {
		case part == "title" && d.Title != "":
			text = "title " + chartOneLine(d.Title)
		case part == "accTitle" && d.AccTitle != "":
			text = "accTitle: " + chartOneLine(d.AccTitle)
		case part == "accDescr" && d.AccDescr != "":
			if strings.Contains(d.AccDescr, "\n") {
				lines := strings.Split(d.AccDescr, "\n")
				for k := range lines {
					lines[k] = "    " + strings.TrimSpace(lines[k])
				}
				text = "accDescr {\x00" + strings.Join(lines, "\x00") + "\x00}"
			} else {
				text = "accDescr: " + chartOneLine(d.AccDescr)
			}
		}
		switch {
		case text == "":
		case p.headerAt >= 0 && at < len(p.stmts):
			out = append(out, addition{text: text, before: at})
		default:
			out = append(out, addition{text: text})
		}
	}
	if d.Pie != nil {
		for _, s := range d.Pie.Slices {
			if s.Key != "" && p.seen[s.Key] {
				continue
			}
			out = append(out, addition{text: pieSliceSrc(s)})
		}
	}
	return out
}

// --- text patching --------------------------------------------------------------

// chartEdit replaces text[a:b] with repl.
type chartEdit struct {
	a, b int
	repl string
}

// applyChartEdits applies non-overlapping edits to text.
func applyChartEdits(text string, edits []chartEdit) string {
	if len(edits) == 0 {
		return text
	}
	sort.Slice(edits, func(i, j int) bool { return edits[i].a < edits[j].a })
	var b strings.Builder
	pos := 0
	for _, e := range edits {
		b.WriteString(text[pos:e.a])
		b.WriteString(e.repl)
		pos = e.b
	}
	b.WriteString(text[pos:])
	return b.String()
}

// afterHeader is the index of the first statement that starts a line after
// the header, where a statement added to the document's top goes: not into the
// header's own line, which `title` and the first slice may share.
func (p *piePlan) afterHeader() int {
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
