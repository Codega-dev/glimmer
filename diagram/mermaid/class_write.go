package mermaid

import (
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"

	"github.com/ricochet2200/glimmer/diagram"
)

func init() {
	registerWriter(diagram.KindClass, kindWriter{
		facets:    classFacets,
		plan:      newClassPlan,
		header:    classHeader,
		skeleton:  classSkeleton,
		signature: classSignature,
	})
}

func classHeader(d *diagram.Doc) string {
	if kw, ok := d.Extras.Get("mermaid", "keyword"); ok && strings.HasPrefix(kw, "classDiagram") {
		return kw + "\n"
	}
	return "classDiagram\n"
}

func classSkeleton(d *diagram.Doc) *diagram.Doc {
	s := &diagram.Doc{Kind: d.Kind, Graph: &diagram.GraphData{}}
	if kw, ok := d.Extras.Get("mermaid", "keyword"); ok {
		s.Extras = s.Extras.Set("mermaid", "keyword", kw)
	}
	return s
}

// --- facets -------------------------------------------------------------------

func clIsNote(n *diagram.Node) bool  { return n.Shape == diagram.ShapeNote }
func clIsIface(n *diagram.Node) bool { return n.Shape == diagram.ShapeInterface }
func clIsClass(n *diagram.Node) bool { return n.Class != nil && !clIsNote(n) && !clIsIface(n) }

func clIsNoteLink(e *diagram.Edge) bool { _, ok := e.Extras.Get("mermaid", "note"); return ok }

// memberKey values every part of a member, so an edit of any of them is a
// change.
func clMemberValue(m diagram.ClassMember) string {
	method := "0"
	if m.Method {
		method = "1"
	}
	return strings.Join([]string{m.Text, method, m.Visibility, m.Name, m.Params, m.ReturnType, m.Classifier}, "\x1f")
}

// clAnnotationParts is the content-addressed parts of an annotation list: the
// same text twice is told apart by its number.
func clAnnotationParts(anns []string) map[string]string {
	out := map[string]string{}
	count := map[string]int{}
	for _, a := range anns {
		out["ann:"+a+"#"+strconv.Itoa(count[a])] = "1"
		count[a]++
	}
	return out
}

func clLinkParts(n *diagram.Node) (link, callback string) {
	if n.Link != nil {
		return n.Link.Href + "\x1f" + n.Link.Target, n.Link.Callback
	}
	return "", ""
}

func clNodeParts(n *diagram.Node, sig bool) map[string]string {
	cls := strings.Join(n.Classes, ",")
	if sig {
		cls = joinSorted(n.Classes)
	}
	pos := ""
	if n.Pos != nil {
		pos = strconv.Itoa(n.Pos.X) + "," + strconv.Itoa(n.Pos.Y)
	}
	link, cb := clLinkParts(n)
	cd := n.Class
	m := map[string]string{
		"decl":     "1",
		"label":    n.Label.Raw,
		"generic":  cd.Generic,
		"classes":  cls,
		"style":    declsKey(n.Style.Decls),
		"group":    n.Group,
		"pos":      pos,
		"link":     link,
		"callback": cb,
		"tooltip":  n.Tooltip,
	}
	if sig {
		var ms []string
		for _, mem := range cd.Members {
			ms = append(ms, clMemberSrc(mem))
		}
		m["members"] = strings.Join(ms, "\x1e")
		m["annotations"] = strings.Join(cd.Annotations, "\x1e")
		return m
	}
	for k, v := range clAnnotationParts(cd.Annotations) {
		m[k] = v
	}
	for _, mem := range cd.Members {
		if mem.Key != "" {
			m["member:"+mem.Key] = clMemberValue(mem)
		}
	}
	return m
}

func clNoteParts(n *diagram.Node) map[string]string {
	return map[string]string{"decl": extra(n.Extras, "note-of") + "\x1f" + n.Group, "label": n.Label.Raw}
}

func clGroupParts(g *diagram.Group) map[string]string {
	return map[string]string{"decl": g.ID + "\x1f" + g.Parent, "label": g.Label.Raw, "end": "1"}
}

func clDocParts(d *diagram.Doc) map[string]string {
	return map[string]string{
		"direction": stDirWordOrNone(d.Direction),
		"accTitle":  d.AccTitle,
		"accDescr":  d.AccDescr,
	}
}

// ends are the two ends of a relation as the statement says them: a
// lollipop's interface is its label.
func clEdgeEnds(g *diagram.GraphData, e *diagram.Edge) (string, string) {
	end := func(id string) string {
		for _, n := range g.Nodes {
			if n.ID == id && clIsIface(n) {
				return "iface\x1f" + n.Label.Raw
			}
		}
		return id
	}
	return end(e.From), end(e.To)
}

func clEdgeParts(g *diagram.GraphData, e *diagram.Edge) map[string]string {
	a, b := clEdgeEnds(g, e)
	return map[string]string{
		"decl": strings.Join([]string{a, b, strconv.Itoa(int(e.Line)), strconv.Itoa(int(e.FromMarker)), strconv.Itoa(int(e.ToMarker)),
			e.FromLabel.Raw, e.ToLabel.Raw}, "\x1f"),
		"label": e.Label.Raw,
	}
}

func classFacets(d *diagram.Doc) map[diagram.Ref]string {
	f := map[diagram.Ref]string{}
	for part, v := range clDocParts(d) {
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
		var parts map[string]string
		switch {
		case clIsNote(n):
			parts = clNoteParts(n)
		case clIsIface(n):
			parts = map[string]string{"decl": "1", "label": n.Label.Raw}
		case clIsClass(n):
			parts = clNodeParts(n, false)
		default:
			continue
		}
		for part, v := range parts {
			f[diagram.Ref{Elem: "node:" + n.ID, Part: part}] = v
		}
	}
	for _, g := range d.Graph.Groups {
		for part, v := range clGroupParts(g) {
			f[diagram.Ref{Elem: "group:" + g.ID, Part: part}] = v
		}
	}
	for _, e := range d.Graph.Edges {
		if e.Key == "" || clIsNoteLink(e) {
			continue
		}
		for part, v := range clEdgeParts(d.Graph, e) {
			f[diagram.Ref{Elem: "edge:" + e.Key, Part: part}] = v
		}
	}
	return f
}

// classSignature is what a reparse must give back. Ids the parser invents (a
// note's, an interface's, an edge's key, a member's key) are replaced by what
// identifies the element.
func classSignature(d *diagram.Doc) []string {
	var out []string
	add := func(prefix string, parts map[string]string) {
		var b strings.Builder
		b.WriteString(prefix)
		for _, k := range sortedKeys(parts) {
			b.WriteString("\x1e" + k + "=" + parts[k])
		}
		out = append(out, b.String())
	}
	add("doc", clDocParts(d))
	for _, name := range d.ClassOrder {
		if c := d.Classes[name]; c != nil {
			out = append(out, "classDef\x1e"+name+"\x1e"+declsKey(c.Style.Decls))
		}
	}
	if d.Graph == nil {
		return out
	}
	g := d.Graph
	// A namespace is known by the name its statement gives, not by an id that
	// moved off a class's.
	names := map[string]string{"": ""}
	for _, gr := range g.Groups {
		names[gr.ID] = clNsName(gr)
	}
	for _, n := range g.Nodes {
		switch {
		case clIsNote(n):
			parts := clNoteParts(n)
			parts["decl"] = extra(n.Extras, "note-of") + "\x1f" + names[n.Group]
			add("note", parts)
		case clIsIface(n):
			// Stated by the relation that has it.
		case clIsClass(n):
			parts := clNodeParts(n, true)
			parts["group"] = names[n.Group]
			add("class\x1e"+n.ID, parts)
		}
	}
	for _, gr := range g.Groups {
		if _, implicit := gr.Extras.Get("mermaid", "implicit"); implicit {
			continue
		}
		add("group\x1e"+clNsName(gr), map[string]string{"parent": names[gr.Parent], "label": gr.Label.Raw})
	}
	for _, e := range g.Edges {
		if clIsNoteLink(e) {
			continue
		}
		add("edge", clEdgeParts(g, e))
	}
	sort.Strings(out)
	return out
}

// --- spelling -------------------------------------------------------------------

var clPlainName = regexp.MustCompile(`^[\p{L}\p{N}_\-]+(\.[\p{L}\p{N}_\-]+)*$`)

// clReserved are words the lexer takes for something else wherever they
// stand.
var clReserved = map[string]bool{
	"class": true, "classDef": true, "classDiagram": true, "classDiagram-v2": true, "style": true, "link": true,
	"click": true, "callback": true, "cssClass": true, "note": true, "namespace": true, "href": true, "call": true,
	"_self": true, "_blank": true, "_parent": true, "_top": true, "o": true,
}

// clNameSrc is a class or namespace name as the grammar reads it back: bare when
// it can be, between backticks otherwise.
func clNameSrc(id string) string {
	if clPlainName.MatchString(id) && !clReserved[id] && !strings.HasSuffix(id, "-") && !strings.HasPrefix(id, "-") {
		for _, r := range id {
			if r > unicode.MaxASCII && !unicode.IsLetter(r) && !unicode.IsDigit(r) {
				return "`" + id + "`"
			}
		}
		return id
	}
	return "`" + id + "`"
}

func clGenericSrc(g string) string {
	if g == "" {
		return ""
	}
	return "~" + g + "~"
}

// leftEnd and rightEnd are a relation end's token on each side of the line.
func clRelationEnd(m diagram.Marker, left bool) string {
	switch m {
	case diagram.MarkerTriangleOpen, diagram.MarkerTriangleFilled:
		if left {
			return "<|"
		}
		return "|>"
	case diagram.MarkerDiamondFilled:
		return "*"
	case diagram.MarkerDiamondOpen:
		return "o"
	case diagram.MarkerArrow, diagram.MarkerOpenArrow:
		if left {
			return "<"
		}
		return ">"
	case diagram.MarkerLollipop:
		return "()"
	}
	return ""
}

// clRelationSrc is the relation token: `<|--`, `*..`, `--o`.
func clRelationSrc(e *diagram.Edge) string {
	line := "--"
	if e.Line == diagram.LineDotted {
		line = ".."
	}
	return clRelationEnd(e.FromMarker, true) + line + clRelationEnd(e.ToMarker, false)
}

// clMemberSrc is a member's text: Text when it has one, else rebuilt from the
// parts. An editor that changes a member sets Text; the parts are what
// ParseClassMember reads from it.
func clMemberSrc(m diagram.ClassMember) string {
	if m.Text != "" {
		return m.Text
	}
	s := m.Visibility + m.Name
	if m.Method {
		s += "(" + m.Params + ")"
		if m.ReturnType != "" {
			s += " " + m.ReturnType
		}
	}
	return s + m.Classifier
}

// clLabelFits reports whether text can follow `A :`, the label of a member
// statement or a relation.
func clLabelFits(s string) bool {
	return s != "" && s == strings.TrimSpace(s) && !strings.ContainsAny(s, ":;\n") && !strings.HasPrefix(s, "<<")
}

// clBlockFits reports whether text can be a line in a class body.
func clBlockFits(s string) bool { return s != "" && !strings.ContainsAny(s, "{}\n") }

// --- re-reading one statement ---------------------------------------------------

// clSplitStmt splits a statement's bytes into its indentation, its content and
// the spaces and line break after it.
func clSplitStmt(text string) (indent, body, term string) { return stSplit(text) }

// clReparse reads one statement again, to learn how it was spelled.
func clReparse(kind, body string) *cNode {
	text := "classDiagram\n" + body + "\n"
	if kind == "subgraph" {
		if strings.HasPrefix(body, "namespace") {
			text += "class Z\n"
		}
		text += "}\n"
	}
	f := newFrame(text)
	p := &clParser{f: f, src: f.src, text: f.text}
	sc := newScanner(string(f.text.b), classRules)
	sc.eofErr = classEOFErr
	p.toks = sc.tokens()
	if p.toks[0].kind != ckClassDiagram {
		return nil
	}
	p.next()
	nodes := p.document()
	if len(nodes) != 1 {
		return nil
	}
	return nodes[0]
}

// --- the plan -------------------------------------------------------------------

type classPlan struct {
	w      *writer
	d, o   *diagram.Doc
	stmts  []diagram.Stmt
	cn, on map[string]*diagram.Node
	cg, og map[string]*diagram.Group
	ce, oe map[string]*diagram.Edge

	covered map[diagram.Ref]bool
	placed  map[string]bool
	// emitted names the facets of an clAccumulating kind (style, classDef) a
	// statement already wrote in full this write.
	emitted map[string]bool
	// appendOnly names the elements whose classes, style or classDef only grew.
	appendOnly map[string]bool
	// kept counts the (class, name) pairs the statements that stay still give.
	kept     map[string]int
	headerAt int
	recs     map[int]*cNode
	// newly is what the statement being restated covered first.
	newly []diagram.Ref
	// stmtOf is the statement that holds a member or annotation.
	stmtOf map[diagram.Ref]int
}

func newClassPlan(w *writer) kindPlan {
	p := &classPlan{
		w: w, d: w.d, o: w.orig, stmts: w.src.Stmts,
		cn: map[string]*diagram.Node{}, on: map[string]*diagram.Node{},
		cg: map[string]*diagram.Group{}, og: map[string]*diagram.Group{},
		ce: map[string]*diagram.Edge{}, oe: map[string]*diagram.Edge{},
		covered: map[diagram.Ref]bool{}, placed: map[string]bool{}, emitted: map[string]bool{},
		appendOnly: map[string]bool{}, kept: map[string]int{}, recs: map[int]*cNode{}, headerAt: -1,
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
		o := p.on[id]
		if o == nil || !clIsClass(n) || !clIsClass(o) {
			continue
		}
		if prefixOf(o.Classes, n.Classes) {
			p.appendOnly["classes:"+id] = true
		}
		if clDeclsPrefix(o.Style.Decls, n.Style.Decls) {
			p.appendOnly["style:"+id] = true
		}
	}
	for name, c := range p.d.Classes {
		if o := p.o.Classes[name]; o != nil && c != nil && clDeclsPrefix(o.Style.Decls, c.Style.Decls) {
			p.appendOnly["classDef:"+name] = true
		}
	}
	p.stmtOf = map[diagram.Ref]int{}
	for i, st := range p.stmts {
		if st.Kind == "header" && p.headerAt < 0 {
			p.headerAt = i
		}
		for _, r := range st.Refs {
			if strings.HasPrefix(r.Part, "member:") || strings.HasPrefix(r.Part, "ann:") {
				p.stmtOf[r] = i
			}
		}
	}
	return p
}

func clDeclsPrefix(a, b []diagram.Decl) bool {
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

func (p *classPlan) text(i int) string { return p.w.src.Text[p.stmts[i].Start:p.stmts[i].End] }

func (p *classPlan) rec(i int) *cNode {
	if r, ok := p.recs[i]; ok {
		return r
	}
	_, body, _ := clSplitStmt(p.text(i))
	r := clReparse(p.stmts[i].Kind, body)
	p.recs[i] = r
	return r
}

func clIsBodyGroup(g string) bool { return strings.HasPrefix(g, "class\x1f") }

// clAccumulating says whether a facet is built from every statement that names
// it, so a change is re-emitted in the first and dropped from the others.
func clAccumulating(r diagram.Ref) bool {
	return r.Part == "style" || r.Part == "classes" || strings.HasPrefix(r.Part, "ann:")
}

func (p *classPlan) dirty(i int, byRefs bool) bool {
	if !byRefs {
		return false
	}
	for _, r := range p.stmts[i].Refs {
		if !p.w.changed[r] {
			continue
		}
		if r.Part == "classes" && p.appendOnly["classes:"+strings.TrimPrefix(r.Elem, "node:")] {
			continue
		}
		if r.Part == "style" {
			if id, ok := strings.CutPrefix(r.Elem, "node:"); ok && p.appendOnly["style:"+id] {
				continue
			}
			if name, ok := strings.CutPrefix(r.Elem, "class:"); ok && p.appendOnly["classDef:"+name] {
				continue
			}
		}
		return true
	}
	return false
}

func (p *classPlan) keep(i int) {
	st := p.stmts[i]
	for _, r := range st.Refs {
		p.covered[r] = true
		if r.Part == "decl" || r.Part == "end" {
			p.placed[r.Elem] = true
		}
	}
	// What a statement that stays gives to a class's css classes.
	for _, r := range st.Refs {
		if r.Part == "classes" && (st.Kind == "class" || st.Kind == "subgraph" || st.Kind == "cssClass") {
			p.countKept(i)
			break
		}
	}
}

func (p *classPlan) countKept(i int) {
	r := p.rec(i)
	if r == nil {
		return
	}
	switch r.kind {
	case "class":
		if r.hasSep {
			name, _ := clSplitName(r.cname)
			p.kept[name+"\x00"+decodeEntities(r.sep)]++
		}
	case "cssClass":
		for _, id := range r.ids {
			if cn, _ := clSplitName(id); p.on[cn] != nil || p.cn[cn] != nil {
				p.kept[cn+"\x00"+decodeEntities(r.value)]++
			}
		}
	}
}

func (p *classPlan) cover(refs ...diagram.Ref) {
	for _, r := range refs {
		if !p.covered[r] {
			p.newly = append(p.newly, r)
		}
		p.covered[r] = true
	}
}

// wrap puts a statement's lines between the original indentation and
// terminator.
func (p *classPlan) wrap(indent, term string, lines ...string) string {
	var b strings.Builder
	for k, l := range lines {
		if k > 0 {
			b.WriteString(p.w.nl)
		}
		b.WriteString(indent + strings.ReplaceAll(l, "\n", p.w.nl))
	}
	return b.String() + term
}

func (p *classPlan) restate(i int) string {
	p.newly = p.newly[:0]
	t := p.restate1(i)
	if t == "" {
		// A statement that goes says nothing: what it would have covered stays
		// for an addition to say.
		for _, r := range p.newly {
			delete(p.covered, r)
		}
	}
	if t != "" {
		for _, r := range p.stmts[i].Refs {
			if r.Part == "decl" || r.Part == "end" {
				p.placed[r.Elem] = true
			}
		}
	}
	return t
}

// nodeGeneric is the generic a statement that made the class says.
func (p *classPlan) creates(st diagram.Stmt, id string) bool {
	for _, r := range st.Refs {
		if r.Elem == "node:"+id && r.Part == "generic" {
			return true
		}
	}
	return false
}

// endpoint spells a class in a statement: its name, and its generic when the
// statement is the one that made it.
func (p *classPlan) endpoint(st diagram.Stmt, id string) string {
	n := p.cn[id]
	if n == nil {
		return clNameSrc(id)
	}
	if clIsIface(n) {
		return n.Label.Raw
	}
	s := clNameSrc(id)
	if p.creates(st, id) && n.Class != nil {
		p.cover(diagram.Ref{Elem: "node:" + id, Part: "generic"})
		s += clGenericSrc(n.Class.Generic)
	}
	return s
}

func (p *classPlan) restate1(i int) string {
	st := p.stmts[i]
	text := p.text(i)
	indent, _, term := clSplitStmt(text)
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
		p.cover(diagram.Ref{Elem: "doc", Part: "direction"})
		if p.d.Direction == diagram.DirUnset {
			return ""
		}
		return one("direction " + stDirWord(p.d.Direction))
	case "accTitle":
		p.cover(diagram.Ref{Elem: "doc", Part: "accTitle"})
		if p.d.AccTitle == "" {
			return ""
		}
		return one("accTitle: " + p.d.AccTitle)
	case "accDescr":
		p.cover(diagram.Ref{Elem: "doc", Part: "accDescr"})
		if p.d.AccDescr == "" {
			return ""
		}
		return p.wrap(indent, term, strings.Split(accDescrSrcState(p.d.AccDescr), "\n")...)
	case "classDef":
		return p.restateClassDef(i, indent, term, text)
	case "style":
		r := p.rec(i)
		if r == nil || r.kind != "style" {
			return text
		}
		id := r.ids[0]
		ref := diagram.Ref{Elem: "node:" + id, Part: "style"}
		p.cover(ref)
		n := p.cn[id]
		if n == nil || p.emitted["style:"+id] || len(n.Style.Decls) == 0 {
			return ""
		}
		p.emitted["style:"+id] = true
		return one("style " + id + " " + styleSrc(n.Style.Decls))
	case "cssClass":
		return p.restateCssClass(i, indent, term, text)
	case "annotation":
		r := p.rec(i)
		if r == nil {
			return text
		}
		name, _ := clSplitName(r.cname)
		n := p.cn[name]
		if n == nil || n.Class == nil {
			return ""
		}
		a := decodeEntities(r.annot)
		for _, ref := range st.Refs {
			p.cover(ref)
		}
		for _, x := range n.Class.Annotations {
			if x == a {
				return text
			}
		}
		return ""
	case "note":
		var n *diagram.Node
		for _, ref := range st.Refs {
			if id, ok := strings.CutPrefix(ref.Elem, "node:"); ok && p.cn[id] != nil && clIsNote(p.cn[id]) {
				n = p.cn[id]
			}
		}
		if n == nil {
			return ""
		}
		p.cover(diagram.Ref{Elem: "node:" + n.ID, Part: "decl"}, diagram.Ref{Elem: "node:" + n.ID, Part: "label"})
		return one(clNoteLine(n))
	case "click":
		return p.restateClick(i, indent, term, text)
	case "edge":
		return p.restateEdge(i, indent, term, text)
	case "class", "subgraph":
		if clIsBodyGroup(st.Group) {
			return text
		}
		if _, ok := hasRef("group:", "decl"); ok && !strings.Contains(st.Refs[0].Elem, "class\x1f") && p.isNamespaceHeader(st) {
			return p.restateNamespace(i, indent, term, text)
		}
		return p.restateClass(i, indent, term, text)
	case "member":
		return p.restateMember(i, indent, term, text)
	case "subgraph-end":
		if clIsBodyGroup(st.Group) {
			if n := p.cn[strings.TrimPrefix(st.Group, "class\x1f")]; n == nil || n.Class == nil {
				return ""
			}
			return text
		}
		if id, ok := hasRef("group:", "end"); ok {
			if p.cg[id] == nil {
				return ""
			}
		}
		return text
	}
	return text
}

func (p *classPlan) isNamespaceHeader(st diagram.Stmt) bool {
	for _, r := range st.Refs {
		if g, ok := strings.CutPrefix(r.Elem, "group:"); ok && !clIsBodyGroup(g) && r.Part == "decl" {
			return true
		}
	}
	return false
}

func clNoteLine(n *diagram.Node) string {
	if of := extra(n.Extras, "note-of"); of != "" {
		return "note for " + clNameSrc(of) + " " + quoted(n.Label.Raw)
	}
	return "note " + quoted(n.Label.Raw)
}

func (p *classPlan) restateClassDef(i int, indent, term, text string) string {
	st := p.stmts[i]
	r := p.rec(i)
	if r == nil || r.kind != "classDef" {
		return text
	}
	var lines []string
	for _, name := range r.ids {
		ref := diagram.Ref{Elem: "class:" + name, Part: "style"}
		p.cover(ref)
		if !p.w.changed[ref] {
			// Unchanged: this statement's own part stays as it was.
			lines = append(lines, "classDef "+name+" "+strings.Join(r.styles, ","))
			continue
		}
		c := p.d.Classes[name]
		if c == nil || p.emitted["classDef:"+name] || len(c.Style.Decls) == 0 {
			continue
		}
		p.emitted["classDef:"+name] = true
		lines = append(lines, "classDef "+name+" "+styleSrc(c.Style.Decls))
	}
	_ = st
	if len(lines) == 0 {
		return ""
	}
	return p.wrap(indent, term, lines...)
}

func (p *classPlan) restateCssClass(i int, indent, term, text string) string {
	r := p.rec(i)
	if r == nil || r.kind != "cssClass" {
		return text
	}
	name := decodeEntities(r.value)
	var keep []string
	for _, id := range r.ids {
		cn, _ := clSplitName(id)
		n := p.cn[cn]
		on := p.on[cn]
		switch {
		case on == nil:
			// Not a class of the document: the statement never reached it.
			keep = append(keep, id)
		case n == nil || n.Class == nil:
		default:
			has := false
			for _, c := range n.Classes {
				if c == name {
					has = true
				}
			}
			if has {
				keep = append(keep, id)
				p.kept[cn+"\x00"+name]++
			}
		}
	}
	for _, ref := range p.stmts[i].Refs {
		p.cover(ref)
	}
	if len(keep) == 0 {
		return ""
	}
	return p.wrap(indent, term, "cssClass "+quoted(strings.Join(keep, ","))+" "+r.value)
}

func (p *classPlan) restateEdge(i int, indent, term, text string) string {
	st := p.stmts[i]
	key := ""
	for _, ref := range st.Refs {
		if k, ok := strings.CutPrefix(ref.Elem, "edge:"); ok && ref.Part == "decl" {
			key = k
		}
	}
	e := p.ce[key]
	if key == "" || e == nil {
		return ""
	}
	p.cover(diagram.Ref{Elem: "edge:" + key, Part: "decl"}, diagram.Ref{Elem: "edge:" + key, Part: "label"})
	for _, ref := range st.Refs {
		if strings.HasPrefix(ref.Elem, "node:") && (ref.Part == "decl" || ref.Part == "label") {
			p.cover(ref)
		}
	}
	line, ok := p.edgeLine(st, e)
	if !ok {
		return text
	}
	return p.wrap(indent, term, line)
}

// edgeLine spells a relation. A lollipop whose interface is a node keeps its
// label as the interface's name.
func (p *classPlan) edgeLine(st diagram.Stmt, e *diagram.Edge) (string, bool) {
	left, right := p.endpoint(st, e.From), p.endpoint(st, e.To)
	var b strings.Builder
	b.WriteString(left)
	if e.FromLabel.Raw != "" {
		b.WriteString(" " + quoted(e.FromLabel.Raw))
	}
	b.WriteString(" " + clRelationSrc(e))
	if e.ToLabel.Raw != "" {
		b.WriteString(" " + quoted(e.ToLabel.Raw))
	}
	b.WriteString(" " + right)
	if e.Label.Raw != "" {
		if !clLabelFits(e.Label.Raw) {
			return "", false
		}
		b.WriteString(" : " + e.Label.Raw)
	}
	return b.String(), true
}

func (p *classPlan) restateMember(i int, indent, term, text string) string {
	st := p.stmts[i]
	var id, part string
	for _, ref := range st.Refs {
		if strings.HasPrefix(ref.Part, "member:") || strings.HasPrefix(ref.Part, "ann:") {
			id, part = strings.TrimPrefix(ref.Elem, "node:"), ref.Part
		}
	}
	n := p.cn[id]
	if part == "" {
		// A line with nothing in it, or a class that only this statement made.
		if clIsBodyGroup(st.Group) {
			return text
		}
		return p.restateMemberHead(st, indent, term, text)
	}
	if n == nil || n.Class == nil {
		return ""
	}
	p.cover(diagram.Ref{Elem: "node:" + id, Part: part})
	var line string
	if key, ok := strings.CutPrefix(part, "member:"); ok {
		found := false
		for _, m := range n.Class.Members {
			if m.Key == key {
				line, found = clMemberSrc(m), true
			}
		}
		if !found {
			return ""
		}
	} else {
		a := strings.TrimPrefix(part, "ann:")
		a = a[:strings.LastIndex(a, "#")]
		if _, ok := n.Class.Members, true; !ok {
			return ""
		}
		present := false
		for _, x := range n.Class.Annotations {
			if x == a {
				present = true
			}
		}
		if !present {
			return ""
		}
		line = "<<" + a + ">>"
	}
	if clIsBodyGroup(st.Group) {
		if !clBlockFits(line) {
			return text
		}
		return p.wrap(indent, term, line)
	}
	if !clLabelFits(line) {
		return text
	}
	return p.wrap(indent, term, p.endpoint(st, id)+" : "+line)
}

// restateMemberHead is a `Class : text` statement with no member to say,
// which only made its class.
func (p *classPlan) restateMemberHead(st diagram.Stmt, indent, term, text string) string {
	for _, ref := range st.Refs {
		if id, ok := strings.CutPrefix(ref.Elem, "node:"); ok && ref.Part == "decl" {
			if p.cn[id] == nil {
				return ""
			}
		}
	}
	return text
}

func (p *classPlan) restateNamespace(i int, indent, term, text string) string {
	st := p.stmts[i]
	id := ""
	for _, r := range st.Refs {
		if g, ok := strings.CutPrefix(r.Elem, "group:"); ok && r.Part == "decl" && !clIsBodyGroup(g) {
			id = g
		}
	}
	g := p.cg[id]
	if g == nil {
		return ""
	}
	p.cover(diagram.Ref{Elem: "group:" + id, Part: "decl"}, diagram.Ref{Elem: "group:" + id, Part: "label"})
	return p.wrap(indent, term, clNsHeader(g))
}

// clNsName is the name a namespace statement gives: the id, or the name that
// the id was moved off to avoid a class of the same name.
func clNsName(g *diagram.Group) string {
	if q, ok := g.Extras.Get("mermaid", "ns"); ok {
		return q
	}
	return g.ID
}

func clNsHeader(g *diagram.Group) string {
	name := clNsName(g)
	last := name
	if i := strings.LastIndexByte(name, '.'); i >= 0 {
		last = name[i+1:]
	}
	s := "namespace " + clNameSrc(name)
	if g.Label.Raw != last {
		s += "[" + quoted(g.Label.Raw) + "]"
	}
	return s + " {"
}

// restateClass re-emits a class declaration (and the header of its body).
func (p *classPlan) restateClass(i int, indent, term, text string) string {
	st := p.stmts[i]
	r := p.rec(i)
	if r == nil || r.kind != "class" {
		return text
	}
	name, _ := clSplitName(r.cname)
	n := p.cn[name]
	if n == nil || n.Class == nil {
		return ""
	}
	elem := "node:" + name
	for _, ref := range st.Refs {
		p.cover(ref)
	}
	var b strings.Builder
	b.WriteString("class " + p.endpoint(st, name))
	holdsLabel := false
	for _, ref := range st.Refs {
		if ref.Elem == elem && ref.Part == "label" {
			holdsLabel = true
		}
	}
	switch {
	case holdsLabel && n.Label.Raw != name:
		b.WriteString("[" + quoted(n.Label.Raw) + "]")
	case !holdsLabel && r.hasLabel:
		b.WriteString("[" + quoted(decodeEntities(r.label)) + "]")
	}
	if r.hasSep {
		sep := decodeEntities(r.sep)
		for _, c := range n.Classes {
			if c == sep {
				b.WriteString(":::" + r.sep)
				p.kept[name+"\x00"+sep]++
				break
			}
		}
	}
	if r.hasAnnot {
		a := decodeEntities(r.annot)
		for _, x := range n.Class.Annotations {
			if x == a {
				b.WriteString(" <<" + r.annot + ">>")
				break
			}
		}
	}
	if r.hasBlock {
		b.WriteString(" {")
	}
	return p.wrap(indent, term, b.String())
}

// --- additions ------------------------------------------------------------------

func (p *classPlan) adds() []addition {
	var out []addition
	d := p.d
	if d.Graph == nil {
		return nil
	}
	top := func(lines ...string) {
		if len(lines) > 0 {
			out = append(out, addition{text: strings.Join(lines, "\x00")})
		}
	}
	in := func(group string, lines ...string) {
		if len(lines) > 0 {
			out = append(out, addition{group: group, text: strings.Join(lines, "\x00")})
		}
	}
	put := func(group string, lines ...string) {
		if group == "" {
			top(lines...)
		} else {
			in(group, lines...)
		}
	}

	// The document's own lines go straight after the header.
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

	g := d.Graph
	// A group nothing says yet, or an implicit one that now holds a class,
	// gets a statement of its own, outermost first.
	hasStmt := func(id string) bool { return p.placed["group:"+id] }
	newGroup := map[string]bool{}
	for _, gr := range g.Groups {
		if _, implicit := gr.Extras.Get("mermaid", "implicit"); !hasStmt(gr.ID) && !implicit {
			newGroup[gr.ID] = true
		}
	}
	// An implicit group that gets a class no statement of its own would hold.
	for _, n := range g.Nodes {
		if n.Group == "" || !clIsClass(n) && !clIsNote(n) {
			continue
		}
		if gr := p.cg[n.Group]; gr != nil {
			if _, implicit := gr.Extras.Get("mermaid", "implicit"); implicit && !hasStmt(gr.ID) && p.unplacedNode(n) {
				newGroup[gr.ID] = true
			}
		}
	}

	var groupOrder []*diagram.Group
	for _, gr := range g.Groups {
		if newGroup[gr.ID] {
			groupOrder = append(groupOrder, gr)
		}
	}
	for _, gr := range groupOrder {
		var lines []string
		lines = append(lines, clNsHeader(gr))
		inner := 0
		for _, n := range g.Nodes {
			if n.Group != gr.ID {
				continue
			}
			if clIsNote(n) {
				if !p.placed["node:"+n.ID] {
					lines = append(lines, "    "+clNoteLine(n))
					inner++
				}
				continue
			}
			if clIsClass(n) && p.unplacedNode(n) {
				for _, l := range p.classLines(n) {
					lines = append(lines, "    "+l)
				}
				inner++
			}
		}
		if inner == 0 {
			// A namespace holds at least one class.
			continue
		}
		lines = append(lines, "}")
		top(lines...)
		p.placed["group:"+gr.ID] = true
	}

	// Classes in places that exist already.
	var cssTail []string
	for _, n := range g.Nodes {
		switch {
		case clIsNote(n):
			if p.placed["node:"+n.ID] || (n.Group != "" && newGroup[n.Group]) {
				continue
			}
			put(p.bodyOf(n.Group), clNoteLine(n))
		case clIsClass(n):
			if p.unplacedNode(n) && !(n.Group != "" && newGroup[n.Group]) {
				put(p.bodyOf(n.Group), p.classLines(n)...)
			}
		}
	}

	// Members and annotations of classes that are there already.
	for _, n := range g.Nodes {
		if !clIsClass(n) || p.unplacedNode(n) || (n.Group != "" && newGroup[n.Group]) {
			continue
		}
		elem := "node:" + n.ID
		count := map[string]int{}
		var annLines, memLines []string
		annNew := map[int]bool{}
		var annPos []int // statement index of each covered annotation, -1 for a new one
		for i, a := range n.Class.Annotations {
			ref := diagram.Ref{Elem: elem, Part: "ann:" + a + "#" + strconv.Itoa(count[a])}
			count[a]++
			if !p.covered[ref] {
				annLines = append(annLines, "<<"+a+">>")
				annNew[i] = true
				annPos = append(annPos, -1)
			} else {
				annPos = append(annPos, p.stmtOf[ref])
			}
		}
		var memPos []int
		for _, m := range n.Class.Members {
			if m.Key != "" && p.covered[diagram.Ref{Elem: elem, Part: "member:" + m.Key}] {
				memPos = append(memPos, p.stmtOf[diagram.Ref{Elem: elem, Part: "member:" + m.Key}])
				continue
			}
			memLines = append(memLines, clMemberSrc(m))
			memPos = append(memPos, -1)
		}
		if rl := (diagram.Ref{Elem: elem, Part: "label"}); p.w.changed[rl] && !p.covered[rl] && n.Label.Raw != n.ID {
			top("class " + clNameSrc(n.ID) + "[" + quoted(n.Label.Raw) + "]")
		}
		if len(annLines)+len(memLines) == 0 {
			continue
		}
		// New lines keep the order of the model: in the body when they follow
		// everything the body holds and precede everything after it, at the
		// end of the document when nothing follows them.
		end := p.bodyEnd(n.ID)
		fits := func(pos []int) (block, tail bool) {
			block, tail = end >= 0, true
			seenNew := false
			for _, at := range pos {
				if at < 0 {
					seenNew = true
					continue
				}
				if seenNew {
					// A line that is there follows a new one: nowhere keeps the order.
					return false, false
				}
				if end >= 0 && at > end {
					block = false
				}
			}
			return block, tail
		}
		if blockA, _ := fits(annPos); blockA {
			in(clBodyGroup(n.ID), annLines...)
		} else {
			var tops []string
			for _, l := range annLines {
				tops = append(tops, l+" "+clNameSrc(n.ID))
			}
			top(tops...)
		}
		if blockM, _ := fits(memPos); blockM {
			in(clBodyGroup(n.ID), memLines...)
		} else {
			var tops []string
			for _, l := range memLines {
				tops = append(tops, clNameSrc(n.ID)+" : "+l)
			}
			top(tops...)
		}
	}

	// Relations.
	for _, e := range g.Edges {
		if clIsNoteLink(e) || e.Key != "" && p.placed["edge:"+e.Key] {
			continue
		}
		st := diagram.Stmt{}
		line, ok := p.edgeLine(st, e)
		if !ok {
			continue
		}
		top(line)
	}

	// Classes, styles and links.
	for _, n := range g.Nodes {
		if !clIsClass(n) {
			continue
		}
		elem := "node:" + n.ID
		// css classes no statement that stays gives.
		counts := map[string]int{}
		for _, c := range n.Classes {
			if p.kept[n.ID+"\x00"+c]-counts[c] > 0 {
				counts[c]++
				continue
			}
			counts[c]++
			cssTail = append(cssTail, "cssClass "+quoted(n.ID)+" "+c)
		}
		decls := n.Style.Decls
		rs := diagram.Ref{Elem: elem, Part: "style"}
		if p.w.changed[rs] && len(decls) > 0 && !p.emitted["style:"+n.ID] {
			if p.appendOnly["style:"+n.ID] {
				if o := p.on[n.ID]; o != nil {
					decls = decls[len(o.Style.Decls):]
				}
			}
			if len(decls) > 0 {
				cssTail = append(cssTail, "style "+n.ID+" "+styleSrc(decls))
			}
		}
		cssTail = append(cssTail, p.linkLines(n)...)
	}
	top(cssTail...)

	// classDef goes last: Mermaid gives a class the styles of a classDef that
	// follows the class's use.
	var defs []string
	for _, name := range d.ClassOrder {
		c := d.Classes[name]
		r := diagram.Ref{Elem: "class:" + name, Part: "style"}
		if c == nil || !p.w.changed[r] || len(c.Style.Decls) == 0 || p.emitted["classDef:"+name] {
			continue
		}
		decls := c.Style.Decls
		if p.appendOnly["classDef:"+name] {
			if o := p.o.Classes[name]; o != nil {
				decls = decls[len(o.Style.Decls):]
			}
		}
		if len(decls) > 0 {
			defs = append(defs, "classDef "+name+" "+styleSrc(decls))
		}
	}
	top(defs...)
	return out
}

// bodyOf is the group an addition goes in: a namespace's body, or the top.
func (p *classPlan) bodyOf(group string) string { return group }

// bodyEnd is the index of the statement that closes the class's body, or -1
// when the document gives it none.
func (p *classPlan) bodyEnd(id string) int {
	for i, st := range p.stmts {
		if st.Kind == "subgraph-end" && st.Group == clBodyGroup(id) && p.cn[id] != nil {
			return i
		}
	}
	return -1
}

func (p *classPlan) unplacedNode(n *diagram.Node) bool {
	if clIsNote(n) {
		return !p.placed["node:"+n.ID]
	}
	return !p.placed["node:"+n.ID]
}

// classLines is a class as new statements: its declaration with a body for its
// members and the annotations the head has no room for.
func (p *classPlan) classLines(n *diagram.Node) []string {
	cd := n.Class
	head := "class " + clNameSrc(n.ID) + clGenericSrc(cd.Generic)
	if n.Label.Raw != n.ID {
		head += "[" + quoted(n.Label.Raw) + "]"
	}
	css := n.Classes
	if len(css) > 0 {
		head += ":::" + css[0]
		p.kept[n.ID+"\x00"+css[0]]++
	}
	var body []string
	for _, a := range cd.Annotations {
		body = append(body, "    <<"+a+">>")
	}
	for _, m := range cd.Members {
		body = append(body, "    "+clMemberSrc(m))
	}
	if len(body) == 0 {
		return []string{head}
	}
	lines := append([]string{head + " {"}, body...)
	return append(lines, "}")
}

// linkLines are the statements of a class's link, callback and tooltip that
// no statement says.
func (p *classPlan) linkLines(n *diagram.Node) []string {
	elem := "node:" + n.ID
	var out []string
	rl := diagram.Ref{Elem: elem, Part: "link"}
	rc := diagram.Ref{Elem: elem, Part: "callback"}
	rt := diagram.Ref{Elem: elem, Part: "tooltip"}
	if n.Link == nil {
		return nil
	}
	tip := ""
	if n.Tooltip != "" {
		tip = " " + quoted(n.Tooltip)
	}
	// What no statement that stays says is said here, changed or not: the
	// statement that said it may be the one that went.
	tipDone := p.covered[rt] || n.Tooltip == ""
	if n.Link.Href != "" && !p.covered[rl] {
		line := "link " + clNameSrc(n.ID) + " " + quoted(n.Link.Href)
		if !tipDone {
			line += tip
			tipDone = true
		}
		if n.Link.Target != "" {
			line += " " + n.Link.Target
		}
		out = append(out, line)
	}
	if n.Link.Callback != "" && !p.covered[rc] {
		name, args, hasArgs := strings.Cut(n.Link.Callback, "(")
		args = strings.TrimSuffix(args, ")")
		if !hasArgs {
			args = ""
		}
		line := "click " + clNameSrc(n.ID) + " call " + name + "(" + args + ")"
		if !tipDone {
			line += tip
			tipDone = true
		}
		out = append(out, line)
	}
	if !tipDone && n.Tooltip != "" && len(out) == 0 {
		// A tooltip rides on a link or a callback; with neither, nothing says it.
		return out
	}
	return out
}

// restateClick re-emits a link or callback statement. The parts a statement
// does not hold (an older one that a later statement overrides) stay as they
// were.
func (p *classPlan) restateClick(i int, indent, term, text string) string {
	st := p.stmts[i]
	r := p.rec(i)
	if r == nil || r.kind != "click" {
		return text
	}
	name, _ := clSplitName(strings.Split(r.cname, ",")[0])
	n := p.cn[name]
	if n == nil || n.Class == nil {
		return ""
	}
	elem := "node:" + name
	holds := func(part string) bool {
		for _, ref := range st.Refs {
			if ref.Elem == elem && ref.Part == part {
				return true
			}
		}
		return false
	}
	for _, ref := range st.Refs {
		p.cover(ref)
	}
	tip, hasTip := decodeEntities(r.tooltip), r.hasTooltip
	if holds("tooltip") {
		tip, hasTip = n.Tooltip, n.Tooltip != ""
	}
	tipSrc := ""
	if hasTip {
		tipSrc = " " + quoted(tip)
	}
	switch r.form {
	case "callback", "call":
		fn := r.fn
		if r.form == "call" && r.hasArgs {
			fn += "(" + r.args + ")"
		}
		if holds("callback") {
			if n.Link == nil || n.Link.Callback == "" {
				return ""
			}
			fn = n.Link.Callback
		}
		if r.form == "callback" {
			return p.wrap(indent, term, "callback "+clNameSrc(name)+" "+quoted(fn)+tipSrc)
		}
		fname, args, hasArgs := strings.Cut(fn, "(")
		args = strings.TrimSuffix(args, ")")
		if !hasArgs {
			args = ""
		}
		return p.wrap(indent, term, "click "+clNameSrc(name)+" call "+fname+"("+args+")"+tipSrc)
	default:
		href, target := decodeEntities(r.href), r.target
		if holds("link") {
			if n.Link == nil || n.Link.Href == "" {
				return ""
			}
			href, target = n.Link.Href, n.Link.Target
		}
		tgt := ""
		if target != "" {
			tgt = " " + target
		}
		if r.form == "link" {
			return p.wrap(indent, term, "link "+clNameSrc(name)+" "+quoted(href)+tipSrc+tgt)
		}
		return p.wrap(indent, term, "click "+clNameSrc(name)+" href "+quoted(href)+tipSrc+tgt)
	}
}
