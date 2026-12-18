package mermaid

import (
	"sort"
	"strconv"
	"strings"

	"github.com/ricochet2200/glimmer/diagram"
)

func init() {
	registerWriter(diagram.KindState, kindWriter{
		facets:    stateFacets,
		plan:      newStatePlan,
		header:    stateHeader,
		skeleton:  stateSkeleton,
		signature: stateSignature,
	})
}

// stDirWord is the word a `direction` statement takes: TD is not one of them.
func stDirWord(d diagram.Direction) string {
	if d == diagram.DirTB {
		return "TB"
	}
	return dirWord(d)
}

func stDirWordOrNone(d diagram.Direction) string {
	if d == diagram.DirUnset {
		return ""
	}
	return stDirWord(d)
}

func stateHeader(d *diagram.Doc) string {
	if kw, ok := d.Extras.Get("mermaid", "keyword"); ok && strings.HasPrefix(kw, "stateDiagram") {
		return kw + "\n"
	}
	return "stateDiagram-v2\n"
}

func stateSkeleton(d *diagram.Doc) *diagram.Doc {
	s := &diagram.Doc{Kind: d.Kind, Graph: &diagram.GraphData{}}
	if kw, ok := d.Extras.Get("mermaid", "keyword"); ok {
		s.Extras = s.Extras.Set("mermaid", "keyword", kw)
	}
	return s
}

// --- facets -------------------------------------------------------------------

func isNoteEdge(e *diagram.Edge) bool { _, ok := e.Extras.Get("mermaid", "note"); return ok }

// descrParts lists the descriptions after the first, one per line of the extra.
func descrParts(e diagram.Extras) []string {
	if s := extra(e, "descr"); s != "" {
		return strings.Split(s, "\n")
	}
	return nil
}

func stNodeParts(n *diagram.Node, sig bool) map[string]string {
	cls := strings.Join(n.Classes, ",")
	if sig {
		cls = joinSorted(n.Classes)
	}
	pos := ""
	if n.Pos != nil {
		pos = strconv.Itoa(n.Pos.X) + "," + strconv.Itoa(n.Pos.Y)
	}
	m := map[string]string{
		"decl":    "1",
		"label":   n.Label.Raw,
		"shape":   string(n.Shape) + "\x1f" + extra(n.Extras, "fork-kind"),
		"classes": cls,
		"style":   declsKey(n.Style.Decls),
		"group":   n.Group,
		"pos":     pos,
	}
	if n.Shape == diagram.ShapeNote {
		m["decl"] = extra(n.Extras, "note-of") + "\x1f" + extra(n.Extras, "note-pos")
	}
	for k, s := range descrParts(n.Extras) {
		m["descr:"+strconv.Itoa(k+1)] = s
	}
	return m
}

func stGroupParts(g *diagram.Group, sig bool) map[string]string {
	cls := strings.Join(g.Classes, ",")
	if sig {
		cls = joinSorted(g.Classes)
	}
	return map[string]string{
		"decl":      g.ID + "\x1f" + g.Parent + "\x1f" + strconv.Itoa(int(g.Role)),
		"label":     g.Label.Raw,
		"direction": stDirWordOrNone(g.Direction),
		"classes":   cls,
		"style":     declsKey(g.Style.Decls),
		"end":       "1",
	}
}

func stDocParts(d *diagram.Doc) map[string]string {
	return map[string]string{
		"direction": stDirWordOrNone(d.Direction),
		"accTitle":  d.AccTitle,
		"accDescr":  d.AccDescr,
	}
}

func stateFacets(d *diagram.Doc) map[diagram.Ref]string {
	f := map[diagram.Ref]string{}
	for part, v := range stDocParts(d) {
		f[diagram.Ref{Elem: "doc", Part: part}] = v
	}
	for _, name := range d.ClassOrder {
		if c := d.Classes[name]; c != nil {
			f[diagram.Ref{Elem: "class:" + name, Part: "style"}] = declsKey(c.Style.Decls)
		}
	}
	if d.Graph == nil {
		return f
	}
	for _, n := range d.Graph.Nodes {
		for part, v := range stNodeParts(n, false) {
			f[diagram.Ref{Elem: "node:" + n.ID, Part: part}] = v
		}
	}
	for _, g := range d.Graph.Groups {
		for part, v := range stGroupParts(g, false) {
			f[diagram.Ref{Elem: "group:" + g.ID, Part: part}] = v
		}
	}
	for _, e := range d.Graph.Edges {
		if e.Key == "" || isNoteEdge(e) {
			continue
		}
		f[diagram.Ref{Elem: "edge:" + e.Key, Part: "decl"}] = e.From + "\x1f" + e.To
		f[diagram.Ref{Elem: "edge:" + e.Key, Part: "label"}] = e.Label.Raw
	}
	return f
}

// stateSignature is what a reparse must give back. Ids the parser invents
// (regions, notes, `[*]` states, which are named after the scope they sit in)
// are replaced by what identifies them.
func stateSignature(d *diagram.Doc) []string {
	var out []string
	add := func(prefix string, parts map[string]string) {
		var b strings.Builder
		b.WriteString(prefix)
		for _, k := range sortedKeys(parts) {
			b.WriteString("\x1e" + k + "=" + parts[k])
		}
		out = append(out, b.String())
	}
	add("doc", stDocParts(d))
	for _, name := range d.ClassOrder {
		if c := d.Classes[name]; c != nil {
			out = append(out, "class\x1e"+name+"\x1e"+declsKey(c.Style.Decls))
		}
	}
	if d.Graph == nil {
		return out
	}
	g := d.Graph
	groups := map[string]*diagram.Group{}
	for _, gr := range g.Groups {
		groups[gr.ID] = gr
	}
	nodes := map[string]*diagram.Node{}
	for _, n := range g.Nodes {
		nodes[n.ID] = n
	}
	regionIdx := map[string]int{}
	count := map[string]int{}
	for _, gr := range g.Groups {
		if gr.Role == diagram.GroupStateRegion {
			regionIdx[gr.ID] = count[gr.Parent]
			count[gr.Parent]++
		}
	}
	var norm func(id string) string
	norm = func(id string) string {
		if gr := groups[id]; gr != nil {
			if gr.Role == diagram.GroupStateRegion {
				return "region:" + norm(gr.Parent) + ":" + strconv.Itoa(regionIdx[id])
			}
			return id
		}
		if n := nodes[id]; n != nil {
			switch n.Shape {
			case diagram.ShapeStateStart:
				return "start:" + normScope(n.Group, norm)
			case diagram.ShapeStateEnd:
				return "end:" + normScope(n.Group, norm)
			case diagram.ShapeNote:
				return "note:" + extra(n.Extras, "note-of") + ":" + extra(n.Extras, "note-pos") + ":" + noteNorm(n.Label.Raw)
			}
		}
		return id
	}
	used := map[string]bool{}
	for _, e := range g.Edges {
		used[e.From], used[e.To] = true, true
	}
	for _, n := range g.Nodes {
		if (n.Shape == diagram.ShapeStateStart || n.Shape == diagram.ShapeStateEnd) && !used[n.ID] {
			// Only a transition makes a `[*]`.
			continue
		}
		parts := stNodeParts(n, true)
		if n.Shape == diagram.ShapeNote {
			parts["label"] = noteNorm(n.Label.Raw)
		}
		parts["group"] = normScope(n.Group, norm)
		if n.Shape == diagram.ShapeStateStart || n.Shape == diagram.ShapeStateEnd {
			delete(parts, "label")
		}
		if n.Shape == diagram.ShapeNote {
			parts["decl"] = norm(extra(n.Extras, "note-of")) + "\x1f" + extra(n.Extras, "note-pos")
		}
		add("node\x1e"+norm(n.ID), parts)
	}
	for _, gr := range g.Groups {
		parts := stGroupParts(gr, true)
		parts["decl"] = norm(gr.ID) + "\x1f" + normScope(gr.Parent, norm) + "\x1f" + strconv.Itoa(int(gr.Role))
		add("group\x1e"+norm(gr.ID), parts)
	}
	for _, e := range g.Edges {
		if isNoteEdge(e) {
			// Derived from the note node.
			continue
		}
		add("edge", map[string]string{
			"ends":  norm(e.From) + "\x1f" + norm(e.To),
			"label": e.Label.Raw,
			"note":  extra(e.Extras, "note"),
		})
	}
	sort.Strings(out)
	return out
}

// noteNorm drops the indentation inside a note's text: where the lines of a
// note start is layout, and the writer indents them as the statement is.
func noteNorm(s string) string {
	lines := strings.Split(s, "\n")
	for i := range lines {
		lines[i] = strings.TrimSpace(lines[i])
	}
	return strings.Join(lines, "\n")
}

func normScope(id string, norm func(string) string) string {
	if id == "" {
		return "root"
	}
	return norm(id)
}

// --- re-reading one statement ---------------------------------------------------

// stSplit splits a statement's bytes into its indentation, its content and the
// spaces and line break after it. A `;` belongs to the content: it is an id
// character here.
func stSplit(text string) (indent, body, term string) {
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

// stRestructure reads one statement again, to learn how it was spelled.
func stRestructure(kind, body string) *sNode {
	text := "stateDiagram-v2\n" + body + "\n"
	if kind == "subgraph" {
		text += "}\n"
	}
	f := newFrame(text)
	p := &stParser{f: f, src: f.src, text: f.text}
	p.toks = newScanner(string(f.text.b), stateRules).tokens()
	if p.toks[0].kind != skSD {
		return nil
	}
	p.next()
	nodes := p.document(false)
	if len(nodes) != 1 || len(p.cores) != 1 && kind != "subgraph" {
		return nil
	}
	return nodes[0]
}

// --- the plan -------------------------------------------------------------------

type statePlan struct {
	w      *writer
	d, o   *diagram.Doc
	stmts  []diagram.Stmt
	cn, on map[string]*diagram.Node
	cg, og map[string]*diagram.Group
	ce, oe map[string]*diagram.Edge

	covered map[diagram.Ref]bool
	placed  map[string]bool
	// appendOnly names the elements whose classes only grew.
	appendOnly map[string]bool
	headerAt   int
	recs       map[int]*sNode
}

func newStatePlan(w *writer) kindPlan {
	p := &statePlan{
		w: w, d: w.d, o: w.orig, stmts: w.src.Stmts,
		cn: map[string]*diagram.Node{}, on: map[string]*diagram.Node{},
		cg: map[string]*diagram.Group{}, og: map[string]*diagram.Group{},
		ce: map[string]*diagram.Edge{}, oe: map[string]*diagram.Edge{},
		covered: map[diagram.Ref]bool{}, placed: map[string]bool{}, appendOnly: map[string]bool{},
		recs: map[int]*sNode{}, headerAt: -1,
	}
	index := func(d *diagram.Doc, nodes map[string]*diagram.Node, groups map[string]*diagram.Group, edges map[string]*diagram.Edge) {
		if d.Graph == nil {
			return
		}
		for _, n := range d.Graph.Nodes {
			nodes[n.ID] = n
		}
		for _, g := range d.Graph.Groups {
			groups[g.ID] = g
		}
		for _, e := range d.Graph.Edges {
			if e.Key != "" {
				edges[e.Key] = e
			}
		}
	}
	index(p.d, p.cn, p.cg, p.ce)
	index(p.o, p.on, p.og, p.oe)
	for id, n := range p.cn {
		if o := p.on[id]; o != nil && prefixOf(o.Classes, n.Classes) {
			p.appendOnly["node:"+id] = true
		}
	}
	for id, g := range p.cg {
		if o := p.og[id]; o != nil && prefixOf(o.Classes, g.Classes) {
			p.appendOnly["group:"+id] = true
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

func prefixOf(a, b []string) bool {
	if len(a) > len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func (p *statePlan) text(i int) string { return p.w.src.Text[p.stmts[i].Start:p.stmts[i].End] }

func (p *statePlan) rec(i int) *sNode {
	if r, ok := p.recs[i]; ok {
		return r
	}
	_, body, _ := stSplit(p.text(i))
	r := stRestructure(p.stmts[i].Kind, body)
	p.recs[i] = r
	return r
}

func (p *statePlan) dirty(i int, byRefs bool) bool {
	if !byRefs {
		return false
	}
	for _, r := range p.stmts[i].Refs {
		if !p.w.changed[r] {
			continue
		}
		if r.Part == "classes" && p.appendOnly[r.Elem] {
			continue
		}
		return true
	}
	return false
}

func (p *statePlan) keep(i int) {
	for _, r := range p.stmts[i].Refs {
		p.covered[r] = true
		if r.Part == "decl" || r.Part == "end" {
			p.placed[r.Elem] = true
		}
	}
}

// wrap puts a statement's lines between the original indentation and
// terminator.
func (p *statePlan) wrap(indent, term string, lines ...string) string {
	var b strings.Builder
	for k, l := range lines {
		if k > 0 {
			b.WriteString(p.w.nl)
		}
		b.WriteString(indent + strings.ReplaceAll(l, "\n", p.w.nl))
	}
	return b.String() + term
}

func (p *statePlan) restate(i int) string {
	t := p.restate1(i)
	if t != "" {
		for _, r := range p.stmts[i].Refs {
			if r.Part == "decl" || r.Part == "end" {
				p.placed[r.Elem] = true
			}
		}
	}
	return t
}

func (p *statePlan) cover(refs ...diagram.Ref) {
	for _, r := range refs {
		p.covered[r] = true
	}
}

// scopeStart is the id `[*]` has as a start in a scope.
func scopeStart(scope string) string {
	if scope == "" {
		return "root_start"
	}
	return scope + "_start"
}

func scopeEnd(scope string) string {
	if scope == "" {
		return "root_end"
	}
	return scope + "_end"
}

// existsID reports whether the model has a node or a group of that id, and
// gives its facet element.
func (p *statePlan) elemOf(id string) string {
	if p.cg[id] != nil {
		return "group:" + id
	}
	if p.cn[id] != nil {
		return "node:" + id
	}
	return ""
}

// descrOf is the k-th description of a node or group, and whether it has one.
func (p *statePlan) descrOf(id string, k int) (string, bool) {
	if g := p.cg[id]; g != nil {
		return g.Label.Raw, k == 0
	}
	n := p.cn[id]
	if n == nil {
		return "", false
	}
	if k == 0 {
		return n.Label.Raw, true
	}
	parts := descrParts(n.Extras)
	if k-1 < len(parts) {
		return parts[k-1], true
	}
	return "", false
}

// descrSafe reports whether text can follow `ID :`.
func descrSafe(s string) bool {
	return s != "" && s == strings.TrimSpace(s) && !strings.ContainsAny(s, ";\n") && !strings.Contains(s, "::") && !strings.HasPrefix(s, ":")
}

func asText(s string) string { return `"` + strings.ReplaceAll(s, `"`, "#quot;") + `"` }

// descrLine spells one description of a state.
func descrLine(id, text string, asForm bool) string {
	if !asForm && descrSafe(text) {
		return id + " : " + text
	}
	return "state " + asText(text) + " as " + id
}

func partOfDescr(k int) string {
	if k == 0 {
		return "label"
	}
	return "descr:" + strconv.Itoa(k)
}

func (p *statePlan) endpointText(id, scope string, first bool, orig *sNode) string {
	switch {
	case first && id == scopeStart(scope), !first && id == scopeEnd(scope):
		return "[*]"
	}
	t := id
	if orig != nil && orig.id == id && len(orig.classes) > 0 {
		if el := p.elemOf(id); el != "" && !p.w.changed[diagram.Ref{Elem: el, Part: "classes"}] {
			t += ":::" + strings.Join(orig.classes, "")
		}
	}
	return t
}

func (p *statePlan) restate1(i int) string {
	st := p.stmts[i]
	text := p.text(i)
	indent, _, term := stSplit(text)
	one := func(body string) string {
		if body == "" {
			return ""
		}
		return p.wrap(indent, term, body)
	}
	hasRef := func(prefix, part string) (string, bool) {
		for _, r := range st.Refs {
			if strings.HasPrefix(r.Elem, prefix) && (part == "" || r.Part == part) {
				return strings.TrimPrefix(r.Elem, prefix), true
			}
		}
		return "", false
	}
	switch st.Kind {
	case "header":
		return text
	case "direction":
		if _, ok := hasRef("doc", "direction"); ok {
			p.cover(diagram.Ref{Elem: "doc", Part: "direction"})
			if p.d.Direction == diagram.DirUnset {
				return ""
			}
			return one("direction " + stDirWord(p.d.Direction))
		}
		if id, ok := hasRef("group:", "direction"); ok {
			p.cover(diagram.Ref{Elem: "group:" + id, Part: "direction"})
			if g := p.cg[id]; g != nil && g.Direction != diagram.DirUnset {
				return one("direction " + stDirWord(g.Direction))
			}
			return ""
		}
	case "accTitle":
		p.cover(diagram.Ref{Elem: "doc", Part: "accTitle"})
		if p.d.AccTitle == "" {
			return ""
		}
		return one("accTitle: " + p.d.AccTitle)
	case "accDescr":
		p.cover(diagram.Ref{Elem: "doc", Part: "accDescr"})
		return p.wrap(indent, term, strings.Split(accDescrSrcState(p.d.AccDescr), "\n")...)
	case "classDef":
		name, _ := hasRef("class:", "style")
		p.cover(diagram.Ref{Elem: "class:" + name, Part: "style"})
		c := p.d.Classes[name]
		if c == nil || len(c.Style.Decls) == 0 {
			return ""
		}
		return one("classDef " + name + " " + styleSrc(c.Style.Decls))
	case "style":
		r := p.rec(i)
		if r == nil {
			return text
		}
		var lines []string
		for _, id := range r.ids {
			el := p.elemOf(id)
			owned := false
			for _, ref := range st.Refs {
				if ref.Elem == "node:"+id && ref.Part == "style" || ref.Elem == "group:"+id && ref.Part == "style" {
					owned = true
				}
			}
			if !owned || el == "" {
				continue
			}
			p.cover(diagram.Ref{Elem: el, Part: "style"})
			var decls []diagram.Decl
			if g := p.cg[id]; g != nil {
				decls = g.Style.Decls
			} else {
				decls = p.cn[id].Style.Decls
			}
			if len(decls) > 0 {
				lines = append(lines, "style "+id+" "+styleSrc(decls))
			}
		}
		if len(lines) == 0 {
			return ""
		}
		return p.wrap(indent, term, lines...)
	case "class":
		r := p.rec(i)
		if r == nil {
			return text
		}
		var keep []string
		for _, id := range r.ids {
			el := p.elemOf(id)
			if el == "" && p.on[id] == nil && p.og[id] == nil {
				keep = append(keep, id)
				continue
			}
			if el != "" && !p.w.changed[diagram.Ref{Elem: el, Part: "classes"}] {
				keep = append(keep, id)
			}
		}
		if len(keep) == 0 {
			return ""
		}
		return one("class " + strings.Join(keep, ",") + " " + r.styles)
	case "node":
		r := p.rec(i)
		if r == nil {
			return text
		}
		el := p.elemOf(r.id)
		if el == "" {
			return ""
		}
		switch r.form {
		case "descr", "as":
			k := 0
			for _, ref := range st.Refs {
				if ref.Elem == el {
					switch {
					case ref.Part == "label":
						k = 0
					case strings.HasPrefix(ref.Part, "descr:"):
						k, _ = strconv.Atoi(strings.TrimPrefix(ref.Part, "descr:"))
					}
				}
			}
			t, ok := p.descrOf(r.id, k)
			if !ok {
				return ""
			}
			p.cover(diagram.Ref{Elem: el, Part: partOfDescr(k)})
			return one(descrLine(r.id, t, r.form == "as"))
		case "type":
			n := p.cn[r.id]
			if n == nil {
				return ""
			}
			word := map[diagram.Shape]string{diagram.ShapeFork: "fork", diagram.ShapeChoice: "choice"}[n.Shape]
			if word == "" {
				return ""
			}
			if word == "fork" && extra(n.Extras, "fork-kind") == "join" {
				word = "join"
			}
			p.cover(diagram.Ref{Elem: el, Part: "shape"})
			return one("state " + r.id + " <<" + word + ">>")
		}
		return text
	case "edge":
		r := p.rec(i)
		if r == nil || r.a == nil {
			return text
		}
		key, ok := hasRef("edge:", "decl")
		e := p.ce[key]
		if !ok || e == nil {
			return ""
		}
		p.cover(diagram.Ref{Elem: "edge:" + key, Part: "decl"}, diagram.Ref{Elem: "edge:" + key, Part: "label"})
		line := p.endpointText(e.From, st.Group, true, r.a) + " --> " + p.endpointText(e.To, st.Group, false, r.b)
		if e.Label.Raw != "" {
			line += " : " + e.Label.Raw
		}
		return one(line)
	case "note":
		var n *diagram.Node
		for _, ref := range st.Refs {
			if id, ok := strings.CutPrefix(ref.Elem, "node:"); ok && p.cn[id] != nil && p.cn[id].Shape == diagram.ShapeNote {
				n = p.cn[id]
			}
		}
		if n == nil || p.elemOf(extra(n.Extras, "note-of")) == "" {
			return ""
		}
		p.cover(diagram.Ref{Elem: "node:" + n.ID, Part: "decl"}, diagram.Ref{Elem: "node:" + n.ID, Part: "label"})
		return p.wrap(indent, term, noteLines(n)...)
	case "subgraph":
		r := p.rec(i)
		id, _ := hasRef("group:", "decl")
		g := p.cg[id]
		if g == nil || r == nil {
			return ""
		}
		p.cover(diagram.Ref{Elem: "group:" + id, Part: "decl"}, diagram.Ref{Elem: "group:" + id, Part: "label"})
		return one(groupHeaderLine(g, r.hasDesc))
	case "subgraph-end":
		id, _ := hasRef("group:", "end")
		if p.cg[id] == nil {
			return ""
		}
		return text
	}
	return text
}

func groupHeaderLine(g *diagram.Group, asForm bool) string {
	if asForm || g.Label.Raw != g.ID {
		return "state " + asText(g.Label.Raw) + " as " + g.ID + " {"
	}
	return "state " + g.ID + " {"
}

func accDescrSrcState(v string) string {
	if strings.Contains(v, "\n") {
		return "accDescr {\n" + v + "\n}"
	}
	return "accDescr: " + v
}

// noteLines spells a note: on one line when its text allows, else as a block.
func noteLines(n *diagram.Node) []string {
	head := "note " + extra(n.Extras, "note-pos") + " " + extra(n.Extras, "note-of")
	t := n.Label.Raw
	if t != "" && !strings.ContainsAny(t, ":;\n") && t == strings.TrimSpace(t) {
		return []string{head + " : " + t}
	}
	// The first line is indented to read well; the others are written as the
	// text has them, because the grammar keeps the space inside a note.
	parts := strings.Split(t, "\n")
	lines := []string{head, "    " + parts[0]}
	lines = append(lines, parts[1:]...)
	return append(lines, "end note")
}

// --- additions ------------------------------------------------------------------

// scopeOfEdge is where an edge's statement goes: the scope of its `[*]`, else
// the group its ends share, else the top.
func (p *statePlan) scopeOfEdge(e *diagram.Edge) string {
	groupOf := func(id string) string {
		if n := p.cn[id]; n != nil {
			return n.Group
		}
		if g := p.cg[id]; g != nil {
			return g.Parent
		}
		return ""
	}
	if n := p.cn[e.From]; n != nil && n.Shape == diagram.ShapeStateStart {
		return n.Group
	}
	if n := p.cn[e.To]; n != nil && n.Shape == diagram.ShapeStateEnd {
		return n.Group
	}
	if a, b := groupOf(e.From), groupOf(e.To); a == b {
		return a
	}
	return ""
}

// addGroup is the group an addition goes in: the last region of a composite
// has no end of its own, so its additions go before the composite's `}`.
func (p *statePlan) addGroup(g string) string {
	if gr := p.cg[g]; gr != nil && gr.Role == diagram.GroupStateRegion && strings.HasPrefix(g, "divider-tail:") {
		return gr.Parent
	}
	return g
}

func (p *statePlan) nodeLines(n *diagram.Node, needDecl bool) []string {
	if n.Shape == diagram.ShapeStateStart || n.Shape == diagram.ShapeStateEnd {
		return nil
	}
	if n.Shape == diagram.ShapeNote {
		return noteLines(n)
	}
	var lines []string
	switch n.Shape {
	case diagram.ShapeFork, diagram.ShapeChoice:
		word := "fork"
		if n.Shape == diagram.ShapeChoice {
			word = "choice"
		} else if extra(n.Extras, "fork-kind") == "join" {
			word = "join"
		}
		lines = append(lines, "state "+n.ID+" <<"+word+">>")
		needDecl = false
	}
	if n.Label.Raw != n.ID {
		lines = append(lines, descrLine(n.ID, n.Label.Raw, false))
		needDecl = false
	}
	for _, d := range descrParts(n.Extras) {
		lines = append(lines, descrLine(n.ID, d, false))
		needDecl = false
	}
	if needDecl {
		lines = append(lines, n.ID)
	}
	return lines
}

func (p *statePlan) adds() []addition {
	var out []addition
	d := p.d
	if d.Graph == nil {
		return nil
	}
	top := func(lines ...string) { out = append(out, addition{text: strings.Join(lines, "\x00")}) }
	in := func(group string, lines ...string) {
		if len(lines) > 0 {
			out = append(out, addition{group: p.addGroup(group), text: strings.Join(lines, "\x00")})
		}
	}

	at := p.headerAt + 1
	for _, part := range []string{"direction", "accTitle", "accDescr"} {
		r := diagram.Ref{Elem: "doc", Part: part}
		if !p.w.changed[r] || p.covered[r] {
			continue
		}
		var text string
		switch {
		case part == "direction" && d.Direction != diagram.DirUnset:
			text = "direction " + stDirWord(d.Direction)
		case part == "accTitle" && d.AccTitle != "":
			text = "accTitle: " + d.AccTitle
		case part == "accDescr" && d.AccDescr != "":
			text = strings.ReplaceAll(accDescrSrcState(d.AccDescr), "\n", "\x00")
		}
		if text != "" && at > 0 {
			out = append(out, addition{text: text, before: at})
		} else if text != "" {
			top(text)
		}
	}

	for _, name := range d.ClassOrder {
		c := d.Classes[name]
		r := diagram.Ref{Elem: "class:" + name, Part: "style"}
		if c != nil && p.w.changed[r] && !p.covered[r] && len(c.Style.Decls) > 0 {
			top("classDef " + name + " " + styleSrc(c.Style.Decls))
		}
	}

	// New composites, outermost first, each in its parent's body.
	isNew := map[string]bool{}
	for _, g := range d.Graph.Groups {
		if g.Role == diagram.GroupStateComposite && !p.placedGroup(g.ID) {
			isNew[g.ID] = true
		}
	}
	for _, g := range d.Graph.Groups {
		if g.Role == diagram.GroupStateRegion && isNew[g.Parent] {
			isNew[g.ID] = true
		}
	}
	for _, g := range d.Graph.Groups {
		if isNew[g.ID] && !isNew[g.Parent] && g.Role == diagram.GroupStateComposite {
			in(g.Parent, p.groupBlock(g, isNew)...)
		}
	}

	// Nodes and notes nothing places, in their groups.
	byGroup := map[string][]string{}
	var order []string
	put := func(g string, lines ...string) {
		if len(lines) == 0 {
			return
		}
		if _, ok := byGroup[g]; !ok {
			order = append(order, g)
		}
		byGroup[g] = append(byGroup[g], lines...)
	}
	for _, n := range d.Graph.Nodes {
		if isNew[n.Group] || p.inNewRegion(n.Group, isNew) {
			continue
		}
		put(n.Group, p.unplacedNodeLines(n)...)
	}
	for _, e := range d.Graph.Edges {
		if isNoteEdge(e) || (e.Key != "" && p.placed["edge:"+e.Key]) {
			continue
		}
		sc := p.scopeOfEdge(e)
		if isNew[sc] || p.inNewRegion(sc, isNew) {
			continue
		}
		put(sc, p.edgeLine(e, sc))
	}
	for _, g := range order {
		if g == "" {
			top(byGroup[g]...)
		} else {
			in(g, byGroup[g]...)
		}
	}

	// Classes, styles and the document's own lines.
	for _, n := range d.Graph.Nodes {
		p.addDecor("node:"+n.ID, n.ID, n.Classes, n.Style, top)
	}
	for _, g := range d.Graph.Groups {
		if g.Role == diagram.GroupStateRegion {
			continue
		}
		p.addDecor("group:"+g.ID, g.ID, g.Classes, g.Style, top)
		r := diagram.Ref{Elem: "group:" + g.ID, Part: "direction"}
		if p.w.changed[r] && !p.covered[r] && g.Direction != diagram.DirUnset && !isNew[g.ID] {
			in(g.ID, "direction "+stDirWord(g.Direction))
		}
	}
	return out
}

func (p *statePlan) placedGroup(id string) bool {
	return p.placed["group:"+id]
}

func (p *statePlan) inNewRegion(g string, isNew map[string]bool) bool {
	for cur := g; cur != ""; {
		if isNew[cur] {
			return true
		}
		gr := p.cg[cur]
		if gr == nil {
			return false
		}
		cur = gr.Parent
	}
	return false
}

// unplacedNodeLines is what a node needs that no statement gives: a
// declaration when nothing mentions it, a description nothing spells.
func (p *statePlan) unplacedNodeLines(n *diagram.Node) []string {
	elem := "node:" + n.ID
	if n.Shape == diagram.ShapeNote {
		if p.elemOf(extra(n.Extras, "note-of")) == "" {
			return nil
		}
		if p.covered[diagram.Ref{Elem: elem, Part: "decl"}] || p.placed[elem] {
			return nil
		}
		return noteLines(n)
	}
	if n.Shape == diagram.ShapeStateStart || n.Shape == diagram.ShapeStateEnd {
		return nil
	}
	placed := p.placed[elem]
	var lines []string
	mark := func(part string) bool {
		r := diagram.Ref{Elem: elem, Part: part}
		return !placed || (p.w.changed[r] && !p.covered[r])
	}
	if n.Shape == diagram.ShapeFork || n.Shape == diagram.ShapeChoice {
		if mark("shape") {
			return p.nodeLines(n, false)
		}
	}
	if n.Label.Raw != n.ID && mark("label") {
		lines = append(lines, descrLine(n.ID, n.Label.Raw, false))
	}
	for k, dsc := range descrParts(n.Extras) {
		if mark("descr:" + strconv.Itoa(k+1)) {
			lines = append(lines, descrLine(n.ID, dsc, false))
		}
	}
	if !placed && len(lines) == 0 {
		lines = append(lines, n.ID)
	}
	return lines
}

func (p *statePlan) edgeLine(e *diagram.Edge, scope string) string {
	line := p.endpointText(e.From, scope, true, nil) + " --> " + p.endpointText(e.To, scope, false, nil)
	if e.Label.Raw != "" {
		line += " : " + e.Label.Raw
	}
	return line
}

// addDecor adds the class and style statements a changed element needs.
func (p *statePlan) addDecor(elem, id string, classes []string, style diagram.Style, top func(...string)) {
	rc := diagram.Ref{Elem: elem, Part: "classes"}
	if p.w.changed[rc] && len(classes) > 0 {
		list := classes
		if p.appendOnly[elem] {
			if o := p.on[strings.TrimPrefix(elem, "node:")]; o != nil && strings.HasPrefix(elem, "node:") {
				list = classes[len(o.Classes):]
			} else if o := p.og[strings.TrimPrefix(elem, "group:")]; o != nil {
				list = classes[len(o.Classes):]
			}
		}
		if len(list) > 0 {
			top("class " + id + " " + strings.Join(list, " "))
		}
	}
	rs := diagram.Ref{Elem: elem, Part: "style"}
	if p.w.changed[rs] && !p.covered[rs] && len(style.Decls) > 0 {
		top("style " + id + " " + styleSrc(style.Decls))
	}
}

// groupBlock is a new composite as lines: header, direction, regions or body,
// closing brace.
func (p *statePlan) groupBlock(g *diagram.Group, isNew map[string]bool) []string {
	lines := []string{groupHeaderLine(g, false)}
	var regions []*diagram.Group
	for _, x := range p.d.Graph.Groups {
		if x.Parent == g.ID && x.Role == diagram.GroupStateRegion {
			regions = append(regions, x)
		}
	}
	body := func(scope string, dir diagram.Direction) []string {
		var out []string
		if dir != diagram.DirUnset {
			out = append(out, "direction "+stDirWord(dir))
		}
		for _, n := range p.d.Graph.Nodes {
			if n.Group == scope {
				out = append(out, p.nodeLines(n, true)...)
			}
		}
		for _, x := range p.d.Graph.Groups {
			if x.Parent == scope && x.Role == diagram.GroupStateComposite {
				out = append(out, p.groupBlock(x, isNew)...)
			}
		}
		for _, e := range p.d.Graph.Edges {
			if !isNoteEdge(e) && p.scopeOfEdge(e) == scope {
				out = append(out, p.edgeLine(e, scope))
			}
		}
		return out
	}
	ind := func(ls []string) []string {
		out := make([]string, len(ls))
		for i, l := range ls {
			out[i] = "    " + l
		}
		return out
	}
	if len(regions) == 0 {
		lines = append(lines, ind(body(g.ID, g.Direction))...)
	}
	for k, r := range regions {
		if k > 0 {
			lines = append(lines, "    --")
		}
		lines = append(lines, ind(body(r.ID, r.Direction))...)
	}
	return append(lines, "}")
}
