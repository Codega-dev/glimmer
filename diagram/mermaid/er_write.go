package mermaid

import (
	"sort"
	"strconv"
	"strings"

	"github.com/ricochet2200/glimmer/diagram"
)

func init() {
	registerWriter(diagram.KindER, kindWriter{
		facets:    erFacets,
		plan:      newERPlan,
		header:    func(*diagram.Doc) string { return "erDiagram\n" },
		skeleton:  func(d *diagram.Doc) *diagram.Doc { return &diagram.Doc{Kind: d.Kind, Graph: &diagram.GraphData{}} },
		signature: erSignature,
	})
}

// --- facets -------------------------------------------------------------------

func erAttrKey(a diagram.EntityAttribute) string {
	return a.Type + "\x1f" + a.Name + "\x1f" + strings.Join(a.Keys, ",") + "\x1f" + a.Comment
}

func erAttrs(n *diagram.Node) []diagram.EntityAttribute {
	if n == nil || n.Entity == nil {
		return nil
	}
	return n.Entity.Attributes
}

func erAttrsKey(n *diagram.Node) string {
	var parts []string
	for _, a := range erAttrs(n) {
		parts = append(parts, erAttrKey(a))
	}
	return strings.Join(parts, "\x1e")
}

// erNodeParts values a node's facets. The order of its classes is kept in a
// signature too: a later class wins over an earlier one when both set a property.
func erNodeParts(n *diagram.Node) map[string]string {
	cls := strings.Join(n.Classes, ",")
	pos := ""
	if n.Pos != nil {
		pos = strconv.Itoa(n.Pos.X) + "," + strconv.Itoa(n.Pos.Y)
	}
	return map[string]string{
		"decl": "1", "label": n.Label.Raw, "classes": cls, "style": declsKey(n.Style.Decls),
		"group": n.Group, "pos": pos, "attrs": erAttrsKey(n),
	}
}

func erGroupParts(g *diagram.Group) map[string]string {
	cls := strings.Join(g.Classes, ",")
	return map[string]string{
		"decl": g.ID + "\x1f" + g.Parent, "label": g.Label.Raw, "direction": stDirWordOrNone(g.Direction),
		"classes": cls, "style": declsKey(g.Style.Decls), "end": "1",
	}
}

func erEdgeDecl(e *diagram.Edge) string {
	return e.From + "\x1f" + e.To + "\x1f" + strconv.Itoa(int(e.FromMarker)) + "\x1f" + strconv.Itoa(int(e.ToMarker)) + "\x1f" + strconv.Itoa(int(e.Line))
}

func erFacets(d *diagram.Doc) map[diagram.Ref]string {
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
		for part, v := range erNodeParts(n) {
			f[diagram.Ref{Elem: "node:" + n.ID, Part: part}] = v
		}
	}
	for _, g := range d.Graph.Groups {
		for part, v := range erGroupParts(g) {
			f[diagram.Ref{Elem: "group:" + g.ID, Part: part}] = v
		}
	}
	// An edge with no key has no statement to refer to; the ones in the model are a
	// facet of the document, so adding one counts as a change and the text written
	// for it is read back and checked.
	var added []string
	for _, e := range d.Graph.Edges {
		if e.Key == "" {
			added = append(added, erEdgeDecl(e)+"\x1f"+e.Label.Raw)
			continue
		}
		f[diagram.Ref{Elem: "edge:" + e.Key, Part: "decl"}] = erEdgeDecl(e)
		f[diagram.Ref{Elem: "edge:" + e.Key, Part: "label"}] = e.Label.Raw
	}
	f[diagram.Ref{Elem: "doc", Part: "new-edges"}] = strings.Join(added, "\x1e")
	return f
}

// erSignature is what a reparse must give back: the model without the keys the
// parser assigns, as a sorted list.
func erSignature(d *diagram.Doc) []string {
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
	// A statement the text said and no longer says is a statement turned raw: the
	// count of raw ones is part of what a reparse must give back.
	out = append(out, "raw\x1e"+strconv.Itoa(len(d.Raw)))
	for _, name := range d.ClassOrder {
		if c := d.Classes[name]; c != nil {
			out = append(out, "class\x1e"+name+"\x1e"+declsKey(c.Style.Decls))
		}
	}
	if d.Graph == nil {
		return out
	}
	for _, n := range d.Graph.Nodes {
		add("node\x1e"+n.ID, erNodeParts(n))
	}
	for _, g := range d.Graph.Groups {
		add("group\x1e"+g.ID, erGroupParts(g))
	}
	for _, e := range d.Graph.Edges {
		add("edge", map[string]string{"decl": erEdgeDecl(e), "label": e.Label.Raw})
	}
	sort.Strings(out)
	return out
}

// --- spelling ---------------------------------------------------------------

// erTokens lexes text as the body of a diagram.
func erTokens(body string) []token {
	f := newFrame("erDiagram\n" + body)
	return newScanner(string(f.text.b), erRules).tokens()
}

// erNameSrc spells an entity name, an alias or a subgraph word: bare when the
// lexer reads it back as one name, else quoted, else (a name with a character a
// quoted name cannot hold) quoted anyway, which reads back differently.
func erNameSrc(s string) string {
	// `1` is a name only when white space and a word do not follow it, which a
	// statement written after it decides: it is always quoted.
	if s != "" && s != "1" {
		toks := erTokens(s)
		if len(toks) == 5 && toks[3].kind == ekNewline && toks[3].text == "\n" && toks[2].text == s {
			switch toks[2].kind {
			case ekUnicode, ekNum, ekDecimal, ekEntityOne:
				return s
			}
		}
	}
	return `"` + s + `"`
}

// erRoleSrc spells a relationship's role: bare when it is one UNICODE_TEXT,
// else quoted.
func erRoleSrc(s string) string {
	if s != "" {
		toks := erTokens("A ||--|| B : " + s)
		if len(toks) >= 2 && toks[len(toks)-2].kind == ekNewline && toks[len(toks)-3].kind == ekUnicode && toks[len(toks)-3].text == s {
			return s
		}
	}
	return `"` + s + `"`
}

// erClassable reports whether a `class` statement can name id: the lexer must
// read it as an identifier and not as a number, a quoted name or a cardinality.
func erClassable(id string) bool {
	toks := erTokens("class " + id + " c")
	return len(toks) == 7 && toks[3].kind == ekUnicode && toks[3].text == id
}

// erTitleSrc spells a subgraph's title inside its brackets.
func erTitleSrc(s string) string {
	if !strings.ContainsAny(s, " \t") {
		return erNameSrc(s)
	}
	return `"` + s + `"`
}

// erWordSrc is the candidates for spelling an attribute type or name.
func erWordCandidates(s string) []string {
	out := []string{s}
	if !strings.Contains(s, "`") {
		out = append(out, "`"+s+"`")
	}
	return out
}

// erAttrSrc spells an attribute on one line, choosing a quoting of the type and
// the name that reads back as the attribute.
func erAttrSrc(a diagram.EntityAttribute) string {
	build := func(typ, name string) string {
		line := typ + " " + name
		if len(a.Keys) > 0 {
			line += " " + strings.Join(a.Keys, ", ")
		}
		if a.Comment != "" {
			line += ` "` + a.Comment + `"`
		}
		return line
	}
	base, opt := a.Type, ""
	if strings.HasSuffix(a.Type, "?") {
		base, opt = strings.TrimSuffix(a.Type, "?"), "?"
	}
	first := ""
	for _, t := range erWordCandidates(base) {
		for _, n := range erWordCandidates(a.Name) {
			line := build(t+opt, n)
			if first == "" {
				first = line
			}
			if got, ok := erParseAttr(line); ok && erAttrKey(got) == erAttrKey(a) {
				return line
			}
		}
	}
	return first
}

// erParseAttr reads one attribute line back.
func erParseAttr(line string) (diagram.EntityAttribute, bool) {
	n, a, _ := erRestructure("attribute", line)
	if n == nil || a == nil {
		return diagram.EntityAttribute{}, false
	}
	return diagram.EntityAttribute{Type: a.typ, Name: a.name, Keys: a.keys, Comment: a.comment}, true
}

// erRestructure reads one statement again, to learn how it was spelled and
// where its parts are. The spans of the result are offsets in body (base is
// the length of what was put before it).
func erRestructure(kind, body string) (*eNode, *eAttr, int) {
	head := "erDiagram\n"
	var pre, post string
	switch kind {
	case "attribute":
		pre, post = "X {\n", "\n}"
	case "entity":
		post = "\n}"
	case "subgraph":
		post = "\nend"
	}
	text := head + pre + body + post + "\n"
	f := newFrame(text)
	p := newERParser(f)
	p.toks = newScanner(string(f.text.b), erRules).tokens()
	if p.toks[0].kind != ekERDiagram {
		return nil, nil, 0
	}
	p.next()
	nodes := p.document(false)
	for _, c := range p.cores {
		if c.kind == kindRaw {
			return nil, nil, 0
		}
	}
	if len(nodes) != 1 {
		return nil, nil, 0
	}
	n := nodes[0]
	base := len(head) + len(pre)
	if kind == "attribute" {
		if n.kind != "entity" || len(n.attrs) != 1 {
			return nil, nil, 0
		}
		return n, n.attrs[0], base
	}
	return n, nil, base
}

// erCardSrc spells a cardinality marker on the left or right of the line.
func erCardSrc(m diagram.Marker, left bool) string {
	switch m {
	case diagram.MarkerZeroOrOne:
		if left {
			return "|o"
		}
		return "o|"
	case diagram.MarkerZeroOrMore:
		if left {
			return "}o"
		}
		return "o{"
	case diagram.MarkerOneOrMore:
		if left {
			return "}|"
		}
		return "|{"
	case diagram.MarkerMDParent:
		return "u"
	}
	return "||"
}

// erRelSrc spells the two cardinalities and the line between them.
func erRelSrc(e *diagram.Edge) string {
	line := "--"
	if e.Line != diagram.LineSolid {
		line = ".."
	}
	return erCardSrc(e.FromMarker, true) + line + erCardSrc(e.ToMarker, false)
}

// erEdgeLine spells a whole relationship.
func erEdgeLine(e *diagram.Edge) string {
	return erNameSrc(e.From) + " " + erRelSrc(e) + " " + erNameSrc(e.To) + " : " + erRoleSrc(e.Label.Raw)
}

// --- the plan ---------------------------------------------------------------

type erPlan struct {
	w      *writer
	d, o   *diagram.Doc
	stmts  []diagram.Stmt
	cn, on map[string]*diagram.Node
	cg, og map[string]*diagram.Group
	ce, oe map[string]*diagram.Edge

	covered map[diagram.Ref]bool
	placed  map[string]bool
	// live marks the statements that are in the output, kept or rewritten, and
	// dropped says that one was left out: what it said alone has to be said again.
	live    map[int]bool
	dropped bool
	// appendOnly names the elements whose classes only grew.
	appendOnly map[string]bool
	headerAt   int
	recs       map[int]*erRec
	aligns     map[string]*attrAlign
	// styleOwner and defOwner name the statement that rewrites an element's
	// style and a class's definition: the first that says it.
	styleOwner map[string]int
	defOwner   map[string]int
	// blocks lists the statements of each entity's blocks: headers, attributes
	// and closers, in source order.
	blocks map[string]*erBlocks
}

type erRec struct {
	n    *eNode
	a    *eAttr
	base int
}

type erBlocks struct {
	headers, closers []int
	attrs            map[int]int // original attribute index -> statement
}

func newERPlan(w *writer) kindPlan {
	p := &erPlan{
		w: w, d: w.d, o: w.orig, stmts: w.src.Stmts,
		cn: map[string]*diagram.Node{}, on: map[string]*diagram.Node{},
		cg: map[string]*diagram.Group{}, og: map[string]*diagram.Group{},
		ce: map[string]*diagram.Edge{}, oe: map[string]*diagram.Edge{},
		covered: map[diagram.Ref]bool{}, placed: map[string]bool{}, appendOnly: map[string]bool{}, live: map[int]bool{},
		recs: map[int]*erRec{}, aligns: map[string]*attrAlign{}, headerAt: -1,
		styleOwner: map[string]int{}, defOwner: map[string]int{}, blocks: map[string]*erBlocks{},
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
		if st.Kind == "header" && p.headerAt < 0 {
			p.headerAt = i
		}
		for _, r := range st.Refs {
			switch {
			case st.Kind == "style" && r.Part == "style":
				if _, ok := p.styleOwner[r.Elem]; !ok {
					p.styleOwner[r.Elem] = i
				}
			case st.Kind == "classDef" && r.Part == "style":
				if _, ok := p.defOwner[r.Elem]; !ok {
					p.defOwner[r.Elem] = i
				}
			}
		}
		if id, ok := p.entityOf(st); ok {
			b := p.blocks[id]
			if b == nil {
				b = &erBlocks{attrs: map[int]int{}}
				p.blocks[id] = b
			}
			switch st.Kind {
			case "entity":
				b.headers = append(b.headers, i)
			case "subgraph-end":
				b.closers = append(b.closers, i)
			case "attribute":
				for _, r := range st.Refs {
					if k, ok := strings.CutPrefix(r.Part, "attr:"); ok {
						n, _ := strconv.Atoi(k)
						b.attrs[n] = i
					}
				}
			}
		}
	}
	return p
}

// entityOf is the entity a block statement belongs to.
func (p *erPlan) entityOf(st diagram.Stmt) (string, bool) {
	switch {
	case st.Kind == "entity", st.Kind == "attribute", st.Kind == "subgraph-end" && strings.HasPrefix(st.Group, "\x00"):
		for _, r := range st.Refs {
			if id, ok := strings.CutPrefix(r.Elem, "node:"); ok && r.Part == "decl" {
				return id, true
			}
		}
		for _, r := range st.Refs {
			if id, ok := strings.CutPrefix(r.Elem, "group:"); ok && r.Part == "decl" {
				return id, true
			}
		}
	}
	return "", false
}

// closerMidLine reports whether statement i starts after text on its line.
func (p *erPlan) closerMidLine(i int) bool {
	at := p.stmts[i].Start
	return at > 0 && p.w.src.Text[at-1] != '\n'
}

func (p *erPlan) text(i int) string { return p.w.src.Text[p.stmts[i].Start:p.stmts[i].End] }

func (p *erPlan) rec(i int) *erRec {
	if r, ok := p.recs[i]; ok {
		return r
	}
	_, body, _ := stSplit(p.text(i))
	n, a, base := erRestructure(p.stmts[i].Kind, body)
	var r *erRec
	if n != nil {
		r = &erRec{n: n, a: a, base: base}
	}
	p.recs[i] = r
	return r
}

// elemOf names the node or group an id is in the current model.
func (p *erPlan) elemOf(id string) string {
	if p.cg[id] != nil {
		return "group:" + id
	}
	if p.cn[id] != nil {
		return "node:" + id
	}
	return ""
}

func (p *erPlan) styleOf(elem string) []diagram.Decl {
	if id, ok := strings.CutPrefix(elem, "group:"); ok && p.cg[id] != nil {
		return p.cg[id].Style.Decls
	}
	if n := p.cn[strings.TrimPrefix(elem, "node:")]; n != nil {
		return n.Style.Decls
	}
	return nil
}

func (p *erPlan) changedPart(elem, part string) bool {
	return p.w.changed[diagram.Ref{Elem: elem, Part: part}]
}

// classesDropped reports whether the statements that carry an element's classes
// must let go of it: the classes changed in a way that is not an addition.
func (p *erPlan) classesDropped(elem string) bool {
	return p.changedPart(elem, "classes") && !p.appendOnly[elem]
}

func (p *erPlan) dirty(i int, byRefs bool) bool {
	st := p.stmts[i]
	if st.Kind == "attribute" {
		return p.attrDirty(i)
	}
	if id, ok := p.entityOf(st); ok && st.Kind == "subgraph-end" && p.cn[id] != nil && p.closerMidLine(i) {
		if b := p.blocks[id]; b != nil && len(b.headers) > 0 && len(p.align(id).fresh) > 0 && b.closers[len(b.closers)-1] == i {
			return true
		}
	}
	if !byRefs {
		return false
	}
	for _, r := range st.Refs {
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

func (p *erPlan) keep(i int) {
	p.live[i] = true
	for _, r := range p.stmts[i].Refs {
		p.covered[r] = true
		if r.Part == "decl" || r.Part == "end" {
			p.placed[r.Elem] = true
		}
	}
}

func (p *erPlan) restate(i int) string {
	t := p.restate1(i)
	if t == "" {
		p.dropped = true
	}
	if t != "" {
		p.live[i] = true
		for _, r := range p.stmts[i].Refs {
			if r.Part == "decl" || r.Part == "end" {
				p.placed[r.Elem] = true
			}
		}
	}
	return t
}

func (p *erPlan) cover(refs ...diagram.Ref) {
	for _, r := range refs {
		p.covered[r] = true
	}
}

// wrap puts a statement's lines between the original indentation and
// terminator.
func (p *erPlan) wrap(indent, term string, lines ...string) string {
	var b strings.Builder
	for k, l := range lines {
		if k > 0 {
			b.WriteString(p.w.nl)
		}
		b.WriteString(indent + strings.ReplaceAll(l, "\n", p.w.nl))
	}
	return b.String() + term
}

// patch replaces a span of a statement's body.
type patch struct {
	s, e int
	text string
}

func applyPatches(body string, base int, ps []patch) string {
	sort.Slice(ps, func(i, j int) bool { return ps[i].s > ps[j].s })
	for _, x := range ps {
		a, b := x.s-base, x.e-base
		if a < 0 || b > len(body) || a > b {
			continue
		}
		body = body[:a] + x.text + body[b:]
	}
	return body
}

func (p *erPlan) hasRef(st diagram.Stmt, prefix, part string) (string, bool) {
	for _, r := range st.Refs {
		if strings.HasPrefix(r.Elem, prefix) && (part == "" || r.Part == part) {
			return strings.TrimPrefix(r.Elem, prefix), true
		}
	}
	return "", false
}

func (p *erPlan) restate1(i int) string {
	st := p.stmts[i]
	text := p.text(i)
	indent, body, term := stSplit(text)
	one := func(line string) string {
		if line == "" {
			return ""
		}
		return p.wrap(indent, term, line)
	}
	switch st.Kind {
	case "header":
		return text
	case "direction":
		if _, ok := p.hasRef(st, "doc", "direction"); ok {
			p.cover(diagram.Ref{Elem: "doc", Part: "direction"})
			if p.d.Direction == diagram.DirUnset {
				return ""
			}
			return one("direction " + stDirWord(p.d.Direction))
		}
		if id, ok := p.hasRef(st, "group:", "direction"); ok {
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
		if p.d.AccDescr == "" {
			return ""
		}
		return p.wrap(indent, term, strings.Split(accDescrSrcState(p.d.AccDescr), "\n")...)
	case "classDef":
		return p.restateClassDef(i, indent, term)
	case "style":
		return p.restateStyle(i, indent, term)
	case "class":
		r := p.rec(i)
		if r == nil {
			return text
		}
		var keep []string
		for _, id := range r.n.ids {
			el := p.elemOf(id)
			if el == "" {
				// What the statement said of a name that is gone says nothing now.
				if p.on[id] == nil && p.og[id] == nil {
					keep = append(keep, id)
				}
				continue
			}
			if !p.classesDropped(el) {
				keep = append(keep, id)
			}
		}
		if len(keep) == 0 {
			return ""
		}
		if len(keep) == len(r.n.ids) {
			return text
		}
		return one("class " + strings.Join(keep, ",") + " " + strings.Join(r.n.names, ","))
	case "attribute":
		return p.restateAttr(i)
	case "node", "entity":
		return p.restateEntity(i, indent, body, term)
	case "edge":
		return p.restateEdge(i, indent, body, term)
	case "subgraph":
		return p.restateSubgraph(i, indent, body, term)
	case "subgraph-end":
		if id, ok := p.entityOf(st); ok {
			if p.elemOf(id) == "" {
				return ""
			}
			// A brace on the line of its header, with attributes put before it:
			// it moves to a line of its own.
			if b := p.blocks[id]; b != nil && len(b.headers) > 0 && p.closerMidLine(i) {
				hi, _, _ := stSplit(p.text(b.headers[len(b.headers)-1]))
				return hi + "}" + term
			}
			return text
		}
		id, _ := p.hasRef(st, "group:", "end")
		if p.cg[id] == nil {
			return ""
		}
		return text
	}
	return text
}

// restateEntity rewrites an entity statement (a name with an alias, classes and
// a block opening) with what the model says now, or drops it.
func (p *erPlan) restateEntity(i int, indent, body, term string) string {
	st := p.stmts[i]
	id, _ := p.entityOf(st)
	if id == "" {
		id, _ = p.hasRef(st, "node:", "decl")
	}
	if id == "" {
		id, _ = p.hasRef(st, "group:", "decl")
	}
	el := p.elemOf(id)
	r := p.rec(i)
	if el == "" {
		return ""
	}
	if r == nil {
		return indent + body + term
	}
	var ps []patch
	n := r.n
	if _, ok := p.hasRef(st, "node:", "label"); ok && strings.HasPrefix(el, "node:") {
		p.cover(diagram.Ref{Elem: el, Part: "label"})
		label := p.cn[id].Label.Raw
		switch {
		case label == id && n.hasAlias:
			ps = append(ps, patch{n.aliasSp.s, n.aliasSp.e, ""})
		case label != id && n.hasAlias:
			ps = append(ps, patch{n.aliasSp.s, n.aliasSp.e, "[" + erNameSrc(label) + "]"})
		case label != id:
			ps = append(ps, patch{n.end.nameSp.e, n.end.nameSp.e, "[" + erNameSrc(label) + "]"})
		}
	}
	if len(n.end.classes) > 0 && p.classesDropped(el) {
		ps = append(ps, patch{n.end.clsSp.s, n.end.clsSp.e, ""})
	}
	if len(ps) == 0 {
		return indent + body + term
	}
	return indent + applyPatches(body, r.base, ps) + term
}

// restateEdge rewrites a relationship statement, patching only the parts that
// changed so the spelling of the rest (a word form of a cardinality, a bare or
// quoted role) stays.
func (p *erPlan) restateEdge(i int, indent, body, term string) string {
	st := p.stmts[i]
	key, ok := p.hasRef(st, "edge:", "decl")
	e := p.ce[key]
	if !ok || e == nil {
		return ""
	}
	p.cover(diagram.Ref{Elem: "edge:" + key, Part: "decl"}, diagram.Ref{Elem: "edge:" + key, Part: "label"})
	r := p.rec(i)
	if r == nil || r.n.kind != "relation" {
		return indent + body + term
	}
	n := r.n
	var ps []patch
	if e.From != n.a.name {
		ps = append(ps, patch{n.a.nameSp.s, n.a.nameSp.e, erNameSrc(e.From)})
	}
	if e.To != n.b.name {
		ps = append(ps, patch{n.b.nameSp.s, n.b.nameSp.e, erNameSrc(e.To)})
	}
	if e.Label.Raw != n.role {
		ps = append(ps, patch{n.roleSp.s, n.roleSp.e, erRoleSrc(e.Label.Raw)})
	}
	if cardMarker(n.cardL) != e.FromMarker || cardMarker(n.cardR) != e.ToMarker || n.identifying != (e.Line == diagram.LineSolid) {
		ps = append(ps, patch{n.relSp.s, n.relSp.e, erRelSrc(e)})
	}
	for _, end := range []*eEnd{n.a, n.b} {
		if len(end.classes) > 0 {
			if el := p.elemOf(end.name); el != "" && p.classesDropped(el) {
				ps = append(ps, patch{end.clsSp.s, end.clsSp.e, ""})
			}
		}
	}
	if len(ps) == 0 {
		return indent + body + term
	}
	return indent + applyPatches(body, r.base, ps) + term
}

func (p *erPlan) restateSubgraph(i int, indent, body, term string) string {
	st := p.stmts[i]
	id, ok := p.hasRef(st, "group:", "decl")
	g := p.cg[id]
	if !ok || g == nil {
		return ""
	}
	p.cover(diagram.Ref{Elem: "group:" + id, Part: "decl"}, diagram.Ref{Elem: "group:" + id, Part: "label"})
	r := p.rec(i)
	if r == nil {
		return indent + body + term
	}
	n := r.n
	label := g.Label.Raw
	var ps []patch
	switch {
	case label == id && n.hasTitle:
		ps = append(ps, patch{n.titleSp.s, n.titleSp.e, ""})
	case label != id && n.hasTitle:
		ps = append(ps, patch{n.titleSp.s, n.titleSp.e, "[" + erTitleSrc(label) + "]"})
	case label != id:
		ps = append(ps, patch{n.idSp.e, n.idSp.e, " [" + erTitleSrc(label) + "]"})
	}
	if len(ps) == 0 {
		return indent + body + term
	}
	return indent + applyPatches(body, r.base, ps) + term
}

// restateStyle rewrites a `style` statement: the ids whose style did not
// change stay in it, the ones this statement owns get a line of their own with
// the whole style, and the others let go.
func (p *erPlan) restateStyle(i int, indent, term string) string {
	r := p.rec(i)
	st := p.stmts[i]
	if r == nil {
		return p.text(i)
	}
	var keep []string
	var lines []string
	for _, id := range r.n.ids {
		el := p.elemOf(id)
		if el == "" {
			if p.on[id] == nil && p.og[id] == nil {
				keep = append(keep, id)
			}
			continue
		}
		if !p.changedPart(el, "style") {
			keep = append(keep, id)
			continue
		}
		if owner, ok := p.styleOwner[el]; ok && owner == i {
			p.cover(diagram.Ref{Elem: el, Part: "style"})
			if decls := p.styleOf(el); len(decls) > 0 {
				lines = append(lines, "style "+id+" "+styleSrc(decls))
			}
		}
	}
	_ = st
	if len(keep) > 0 {
		lines = append([]string{"style " + strings.Join(keep, ",") + " " + strings.Join(r.n.styles, ",")}, lines...)
	}
	if len(lines) == 0 {
		return ""
	}
	return p.wrap(indent, term, lines...)
}

// restateClassDef is restateStyle for the class table.
func (p *erPlan) restateClassDef(i int, indent, term string) string {
	r := p.rec(i)
	if r == nil {
		return p.text(i)
	}
	var keep []string
	var lines []string
	for _, name := range r.n.ids {
		el := "class:" + name
		c := p.d.Classes[name]
		if !p.changedPart(el, "style") {
			keep = append(keep, name)
			continue
		}
		if p.defOwner[el] == i {
			p.cover(diagram.Ref{Elem: el, Part: "style"})
			if c != nil && len(c.Style.Decls) > 0 {
				lines = append(lines, "classDef "+name+" "+styleSrc(c.Style.Decls))
			}
		}
	}
	if len(keep) > 0 {
		lines = append([]string{"classDef " + strings.Join(keep, ",") + " " + strings.Join(r.n.styles, ",")}, lines...)
	}
	if len(lines) == 0 {
		return ""
	}
	return p.wrap(indent, term, lines...)
}

// decorated reports whether a `class` or `style` statement in the output names
// the element, which then has to come after the element is declared.
func (p *erPlan) decorated(elem string) bool {
	for i, st := range p.stmts {
		if !p.live[i] || (st.Kind != "class" && st.Kind != "style") {
			continue
		}
		for _, r := range st.Refs {
			if r.Elem == elem {
				return true
			}
		}
	}
	return false
}

// said lists, for each element, the class names the statements in the output
// still give it, and mentioned the scopes each entity is named in: what a
// dropped statement took with it has to be said again.
func (p *erPlan) said() (said map[string]map[string]bool, mentioned map[string]map[string]bool) {
	said, mentioned = map[string]map[string]bool{}, map[string]map[string]bool{}
	addSaid := func(elem string, names []string) {
		if said[elem] == nil {
			said[elem] = map[string]bool{}
		}
		for _, c := range names {
			said[elem][c] = true
		}
	}
	mention := func(id, scope string) {
		if mentioned[id] == nil {
			mentioned[id] = map[string]bool{}
		}
		mentioned[id][scope] = true
	}
	for i := range p.stmts {
		if !p.live[i] {
			continue
		}
		st := p.stmts[i]
		switch st.Kind {
		case "node", "entity", "edge", "class":
		default:
			continue
		}
		r := p.rec(i)
		if r == nil {
			continue
		}
		n := r.n
		switch n.kind {
		case "entity":
			mention(n.end.name, st.Group)
			if len(n.end.classes) > 0 && !p.classesDropped(p.elemOf(n.end.name)) {
				addSaid(p.elemOf(n.end.name), n.end.classes)
			}
		case "relation":
			// A rewritten relationship names the ends it has now.
			from, to := n.a.name, n.b.name
			if key, ok := p.hasRef(st, "edge:", "decl"); ok && p.ce[key] != nil {
				from, to = p.ce[key].From, p.ce[key].To
			}
			mention(from, st.Group)
			mention(to, st.Group)
			for _, end := range []*eEnd{n.a, n.b} {
				if el := p.elemOf(end.name); len(end.classes) > 0 && el != "" && !p.classesDropped(el) {
					addSaid(el, end.classes)
				}
			}
		case "class":
			for _, id := range n.ids {
				if el := p.elemOf(id); el != "" && !p.classesDropped(el) {
					addSaid(el, n.names)
				}
			}
		}
	}
	return
}

// --- attributes ---------------------------------------------------------------

// attrAlign says how the attributes of an entity now relate to the ones its
// source lists: matched ones are kept as written, paired ones are rewritten in
// place, the rest of the old ones go, and the rest of the new ones are added.
type attrAlign struct {
	// pair[k] is the new index of old attribute k, or -1.
	pair []int
	// same[k] reports that pair[k] says what the source says.
	same []bool
	// fresh lists the new indexes no old attribute pairs with.
	fresh []int
}

func (p *erPlan) align(id string) *attrAlign {
	if a, ok := p.aligns[id]; ok {
		return a
	}
	old := erAttrs(p.on[id])
	cur := erAttrs(p.cn[id])
	a := &attrAlign{pair: make([]int, len(old)), same: make([]bool, len(old))}
	for k := range a.pair {
		a.pair[k] = -1
	}
	// Longest common subsequence of equal attributes.
	n, m := len(old), len(cur)
	lcs := make([][]int, n+1)
	for k := range lcs {
		lcs[k] = make([]int, m+1)
	}
	for k := n - 1; k >= 0; k-- {
		for j := m - 1; j >= 0; j-- {
			if erAttrKey(old[k]) == erAttrKey(cur[j]) {
				lcs[k][j] = lcs[k+1][j+1] + 1
			} else {
				lcs[k][j] = max(lcs[k+1][j], lcs[k][j+1])
			}
		}
	}
	taken := make([]bool, m)
	var anchors [][2]int
	for k, j := 0, 0; k < n && j < m; {
		switch {
		case erAttrKey(old[k]) == erAttrKey(cur[j]):
			a.pair[k], a.same[k], taken[j] = j, true, true
			anchors = append(anchors, [2]int{k, j})
			k++
			j++
		case lcs[k+1][j] >= lcs[k][j+1]:
			k++
		default:
			j++
		}
	}
	// Between two anchors, the old attributes that are left are rewritten as
	// the new ones that are left, in order.
	anchors = append(anchors, [2]int{n, m})
	pk, pj := 0, 0
	for _, an := range anchors {
		var os, cs []int
		for k := pk; k < an[0]; k++ {
			os = append(os, k)
		}
		for j := pj; j < an[1]; j++ {
			if !taken[j] {
				cs = append(cs, j)
			}
		}
		for t := 0; t < len(os) && t < len(cs); t++ {
			a.pair[os[t]] = cs[t]
			taken[cs[t]] = true
		}
		pk, pj = an[0]+1, an[1]+1
	}
	for j := 0; j < m; j++ {
		if !taken[j] {
			a.fresh = append(a.fresh, j)
		}
	}
	p.aligns[id] = a
	return a
}

// attrOf is the entity and old index an attribute statement stands for.
func (p *erPlan) attrOf(i int) (string, int, bool) {
	st := p.stmts[i]
	id, ok := p.entityOf(st)
	if !ok {
		return "", 0, false
	}
	for _, r := range st.Refs {
		if k, ok := strings.CutPrefix(r.Part, "attr:"); ok {
			n, err := strconv.Atoi(k)
			return id, n, err == nil
		}
	}
	return "", 0, false
}

func (p *erPlan) attrDirty(i int) bool {
	id, k, ok := p.attrOf(i)
	if !ok {
		return false
	}
	if p.cn[id] == nil {
		return true
	}
	if !p.changedPart("node:"+id, "attrs") {
		return false
	}
	a := p.align(id)
	return k < len(a.same) && !a.same[k]
}

func (p *erPlan) restateAttr(i int) string {
	text := p.text(i)
	indent, _, term := stSplit(text)
	id, k, ok := p.attrOf(i)
	if !ok || p.cn[id] == nil {
		return ""
	}
	a := p.align(id)
	if k >= len(a.pair) || a.pair[k] < 0 {
		return ""
	}
	return indent + erAttrSrc(erAttrs(p.cn[id])[a.pair[k]]) + term
}

// --- additions ----------------------------------------------------------------

func (p *erPlan) adds() []addition {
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

	// New groups, outermost first, each in its parent's body.
	isNew := map[string]bool{}
	for _, g := range d.Graph.Groups {
		if !p.placed["group:"+g.ID] {
			isNew[g.ID] = true
		}
	}
	for _, g := range d.Graph.Groups {
		if isNew[g.ID] && !isNew[g.Parent] {
			in(g.Parent, p.groupBlock(g, isNew)...)
		}
	}
	inNew := func(group string) bool {
		for cur, steps := group, 0; cur != "" && steps < 1000; steps++ {
			if isNew[cur] {
				return true
			}
			g := p.cg[cur]
			if g == nil {
				return false
			}
			cur = g.Parent
		}
		return false
	}

	said, mentioned := p.said()
	// Entities nothing places, in their groups, and what they need that no
	// statement says.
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
	var early []string
	for _, n := range d.Graph.Nodes {
		if inNew(n.Group) {
			continue
		}
		lines := p.nodeLines(n)
		if p.dropped && n.Group != "" && !mentioned[n.ID][n.Group] && p.on[n.ID] != nil && len(lines) == 0 {
			// A statement that put it in its group is gone: name it there again.
			lines = []string{erNameSrc(n.ID)}
		}
		if n.Group == "" && p.on[n.ID] != nil && !p.placed["node:"+n.ID] && len(lines) > 0 && p.headerAt >= 0 && p.decorated("node:"+n.ID) {
			// Declared before anything that names it, as it was when it was first
			// said: a `class` or `style` of it comes after.
			early = append(early, lines...)
			continue
		}
		put(n.Group, lines...)
	}
	if len(early) > 0 {
		out = append(out, addition{text: strings.Join(early, "\x00"), before: p.headerAt + 1})
	}
	for _, g := range order {
		if g == "" {
			top(byGroup[g]...)
		} else {
			in(g, byGroup[g]...)
		}
	}
	// Attributes added to an entity that has a block go into it.
	for _, n := range d.Graph.Nodes {
		if inNew(n.Group) {
			continue
		}
		out = append(out, p.attrInserts(n)...)
	}

	var edges []string
	for _, e := range d.Graph.Edges {
		if e.Key != "" && p.placed["edge:"+e.Key] {
			continue
		}
		edges = append(edges, erEdgeLine(e))
	}
	top(edges...)

	// Classes, styles and the document's own lines.
	for _, n := range d.Graph.Nodes {
		p.addDecor("node:"+n.ID, n.ID, n.Classes, n.Style, said["node:"+n.ID], top)
	}
	for _, g := range d.Graph.Groups {
		p.addDecor("group:"+g.ID, g.ID, g.Classes, g.Style, said["group:"+g.ID], top)
		r := diagram.Ref{Elem: "group:" + g.ID, Part: "direction"}
		if p.w.changed[r] && !p.covered[r] && g.Direction != diagram.DirUnset && !isNew[g.ID] {
			in(g.ID, "direction "+stDirWord(g.Direction))
		}
	}
	return out
}

// nodeLines is what an entity needs that no statement gives: its declaration
// (with its block when it has attributes and no block says them), an alias
// nothing owns.
func (p *erPlan) nodeLines(n *diagram.Node) []string {
	elem := "node:" + n.ID
	placed := p.placed[elem]
	var lines []string
	aliasPart := diagram.Ref{Elem: elem, Part: "label"}
	needAlias := n.Label.Raw != n.ID && (!placed || (p.w.changed[aliasPart] && !p.covered[aliasPart]))
	head := erNameSrc(n.ID)
	if needAlias {
		head += "[" + erNameSrc(n.Label.Raw) + "]"
	}
	attrs := erAttrs(n)
	hasBlock := p.blocks[n.ID] != nil && len(p.blocks[n.ID].headers) > 0
	switch {
	case len(attrs) > 0 && !hasBlock:
		lines = append(lines, head+" {")
		for _, a := range attrs {
			lines = append(lines, "    "+erAttrSrc(a))
		}
		lines = append(lines, "}")
	case !placed || needAlias:
		lines = append(lines, head)
	}
	return lines
}

// attrInserts adds the attributes of an entity that has a block and gained some.
func (p *erPlan) attrInserts(n *diagram.Node) []addition {
	b := p.blocks[n.ID]
	if b == nil || len(b.headers) == 0 || p.on[n.ID] == nil {
		return nil
	}
	al := p.align(n.ID)
	if len(al.fresh) == 0 {
		return nil
	}
	cur := erAttrs(n)
	// anchor[j] is the statement a new attribute j follows: that of the nearest
	// earlier attribute that is kept, else the block's header.
	stmtOf := map[int]int{}
	for k, j := range al.pair {
		if j >= 0 {
			if si, ok := b.attrs[k]; ok {
				stmtOf[j] = si
			}
		}
	}
	indent := ""
	if si, ok := b.attrs[0]; ok {
		indent, _, _ = stSplit(p.text(si))
	} else {
		hi, _, _ := stSplit(p.text(b.headers[0]))
		indent = hi + "    "
	}
	var out []addition
	for _, j := range al.fresh {
		after := b.headers[0]
		for q := j - 1; q >= 0; q-- {
			if si, ok := stmtOf[q]; ok {
				after = si
				break
			}
		}
		out = append(out, addition{before: after + 1, verbatim: true, text: indent + erAttrSrc(cur[j]) + p.w.nl})
		// A later new attribute follows this one.
		stmtOf[j] = after
	}
	return out
}

// addDecor adds the class and style statements an element needs: the classes
// no statement in the output gives it, and its style when no statement owns it.
func (p *erPlan) addDecor(elem, id string, classes []string, style diagram.Style, said map[string]bool, top func(...string)) {
	if p.elemOf(id) == "" {
		return
	}
	var missing []string
	for _, c := range classes {
		if !said[c] {
			missing = append(missing, c)
		}
	}
	if len(missing) > 0 && (p.dropped || p.changedPart(elem, "classes")) {
		if erClassable(id) {
			top("class " + id + " " + strings.Join(missing, ","))
		} else {
			// A name `class` cannot take (a number, a quoted name) is given its
			// classes where it is written.
			top(erNameSrc(id) + ":::" + strings.Join(missing, ","))
		}
	}
	rs := diagram.Ref{Elem: elem, Part: "style"}
	if p.w.changed[rs] && !p.covered[rs] && len(style.Decls) > 0 {
		top("style " + id + " " + styleSrc(style.Decls))
	}
}

// groupBlock is a new group as lines: header, its direction, the entities in
// it, nested groups, `end`.
func (p *erPlan) groupBlock(g *diagram.Group, isNew map[string]bool) []string {
	head := "subgraph " + erNameSrc(g.ID)
	if g.Label.Raw != g.ID {
		head += " [" + erTitleSrc(g.Label.Raw) + "]"
	}
	lines := []string{head}
	ind := func(ls []string) []string {
		out := make([]string, len(ls))
		for i, l := range ls {
			out[i] = "    " + l
		}
		return out
	}
	var body []string
	if g.Direction != diagram.DirUnset {
		body = append(body, "direction "+stDirWord(g.Direction))
	}
	for _, n := range p.d.Graph.Nodes {
		if n.Group != g.ID {
			continue
		}
		// An entity that is already declared is named again, which puts it in
		// the group; one that is not is declared.
		if ls := p.nodeLines(n); len(ls) > 0 {
			body = append(body, ls...)
		} else {
			body = append(body, erNameSrc(n.ID))
		}
	}
	for _, x := range p.d.Graph.Groups {
		if x.Parent == g.ID {
			body = append(body, p.groupBlock(x, isNew)...)
		}
	}
	lines = append(lines, ind(body)...)
	return append(lines, "end")
}
