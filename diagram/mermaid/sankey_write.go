package mermaid

import (
	"strconv"
	"strings"

	"github.com/ricochet2200/glimmer/diagram"
)

func init() {
	registerWriter(diagram.KindSankey, kindWriter{
		facets:    sankeyFacets,
		plan:      newSankeyPlan,
		header:    sankeyHeader,
		skeleton:  sankeySkeleton,
		signature: sankeySignature,
	})
}

func sankeyKeyword(d *diagram.Doc) string {
	if kw, ok := d.Extras.Get("mermaid", "keyword"); ok && kw == "sankey-beta" {
		return kw
	}
	return "sankey"
}

func sankeyHeader(d *diagram.Doc) string { return sankeyKeyword(d) + "\n" }

func sankeySkeleton(d *diagram.Doc) *diagram.Doc {
	s := &diagram.Doc{Kind: d.Kind, Sankey: &diagram.Sankey{}}
	s.Extras = s.Extras.Set("mermaid", "keyword", sankeyKeyword(d))
	return s
}

func sankeyFacets(d *diagram.Doc) map[diagram.Ref]string {
	f := map[diagram.Ref]string{}
	if d.Sankey == nil {
		return f
	}
	var added []string
	for _, l := range d.Sankey.Links {
		if l.Key == "" {
			added = append(added, l.Source+"\x1f"+l.Target+"\x1f"+diagram.JSNumber(l.Value))
			continue
		}
		e := "link:" + l.Key
		f[diagram.Ref{Elem: e, Part: "source"}] = l.Source
		f[diagram.Ref{Elem: e, Part: "target"}] = l.Target
		f[diagram.Ref{Elem: e, Part: "value"}] = diagram.JSNumber(l.Value)
	}
	f[diagram.Ref{Elem: "doc", Part: "new-links"}] = strings.Join(added, "\x1e")
	// No statement owns the order of the rows; a change of it is a change the
	// splice cannot make, so the text written is checked against the model.
	var order []string
	for _, l := range d.Sankey.Links {
		order = append(order, l.Key)
	}
	f[diagram.Ref{Elem: "doc", Part: "order"}] = strings.Join(order, "\x1e")
	return f
}

// sankeySignature is what a reparse must give back: the number of statements
// left raw and the links in order.
func sankeySignature(d *diagram.Doc) []string {
	out := []string{"raw\x1e" + strconv.Itoa(len(d.Raw))}
	if d.Sankey != nil {
		for _, l := range d.Sankey.Links {
			out = append(out, "link\x1e"+l.Source+"\x1e"+l.Target+"\x1e"+diagram.JSNumber(l.Value))
		}
	}
	return out
}

// sankeyFieldSrc spells a node name as a field: bare when the lexer reads it
// back as the name, else quoted with its quotes doubled. A name with a
// character outside printable ASCII has no spelling in the grammar and is
// written quoted all the same.
func sankeyFieldSrc(name string) string {
	bare := name != "" && name == strings.TrimSpace(name)
	for i := 0; bare && i < len(name); i++ {
		bare = textdata(name[i])
	}
	if bare {
		return name
	}
	if name == "" {
		return `" "`
	}
	return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
}

func sankeyRowSrc(l *diagram.SankeyLink) string {
	return sankeyFieldSrc(l.Source) + "," + sankeyFieldSrc(l.Target) + "," + diagram.JSNumber(l.Value)
}

// sankeyRowSpans reads one row's text again for the spans of its three fields,
// quotes included.
func sankeyRowSpans(text string) (spans [3][2]int, ok bool) {
	p := &sankeyParser{t: text}
	i := 0
	for i < len(text) && (text[i] == ' ' || text[i] == '\t') {
		i++
	}
	for k := 0; k < 3; k++ {
		if k > 0 {
			if i >= len(text) || text[i] != ',' {
				return spans, false
			}
			i++
		}
		f, end, ok, _ := p.field(i)
		if !ok {
			return spans, false
		}
		spans[k] = [2]int{f.a, f.b}
		i = end
	}
	return spans, true
}

type sankeyPlan struct {
	w     *writer
	d     *diagram.Doc
	stmts []diagram.Stmt
	links map[string]*diagram.SankeyLink
	seen  map[string]bool
}

func newSankeyPlan(w *writer) kindPlan {
	p := &sankeyPlan{w: w, d: w.d, stmts: w.src.Stmts, links: map[string]*diagram.SankeyLink{}, seen: map[string]bool{}}
	if w.d.Sankey != nil {
		for _, l := range w.d.Sankey.Links {
			if l.Key != "" {
				p.links[l.Key] = l
			}
		}
	}
	return p
}

func linkKey(st diagram.Stmt) string {
	for _, r := range st.Refs {
		if k, ok := strings.CutPrefix(r.Elem, "link:"); ok {
			return k
		}
	}
	return ""
}

func (p *sankeyPlan) dirty(i int, byRefs bool) bool { return byRefs && p.stmts[i].Kind == "link" }

func (p *sankeyPlan) keep(i int) {
	if st := p.stmts[i]; st.Kind == "link" {
		p.seen[linkKey(st)] = true
	}
}

func (p *sankeyPlan) restate(i int) string {
	st := p.stmts[i]
	text := p.w.src.Text[st.Start:st.End]
	key := linkKey(st)
	l := p.links[key]
	if l == nil {
		return ""
	}
	p.seen[key] = true
	_, _, term := splitStmt(text)
	spans, ok := sankeyRowSpans(text)
	if !ok {
		return sankeyRowSrc(l) + term
	}
	var edits []chartEdit
	for k, part := range []string{"source", "target", "value"} {
		if !p.w.changed[diagram.Ref{Elem: "link:" + key, Part: part}] {
			continue
		}
		repl := ""
		switch k {
		case 0:
			repl = sankeyFieldSrc(l.Source)
		case 1:
			repl = sankeyFieldSrc(l.Target)
		default:
			repl = diagram.JSNumber(l.Value)
		}
		a, b := spans[k][0], spans[k][1]
		if k == 0 && strings.HasPrefix(repl, `"`) {
			// A quoted field cannot follow white space: the row loses its indent.
			a = 0
		}
		if k == 2 {
			// The value field can hold text after the number (`1 %% note`); only
			// the number is replaced.
			a, b = sankeyNumberSpan(text, a, b)
		}
		edits = append(edits, chartEdit{a, b, repl})
	}
	return applyChartEdits(text, edits)
}

// sankeyNumberSpan is the span of the number in the value field text[a:b]:
// what parseFloat reads, so text after it (`1 %% note`) is left alone.
func sankeyNumberSpan(text string, a, b int) (int, int) {
	from, to, ok := jsFloatPrefix(text[a:b])
	if !ok {
		return a, b
	}
	return a + from, a + to
}

func (p *sankeyPlan) adds() []addition {
	var out []addition
	if p.d.Sankey == nil {
		return nil
	}
	for _, l := range p.d.Sankey.Links {
		if l.Key != "" && p.seen[l.Key] {
			continue
		}
		// A row is written at the start of its line: a quoted first field cannot
		// follow white space, and a document of rows has no indentation to match.
		out = append(out, addition{text: sankeyRowSrc(l) + p.w.nl, verbatim: true})
	}
	return out
}
