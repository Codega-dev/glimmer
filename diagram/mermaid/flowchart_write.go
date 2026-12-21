package mermaid

import (
	"sort"
	"strconv"
	"strings"
	"unicode"

	"github.com/ricochet2200/glimmer/diagram"
)

func init() {
	registerWriter(diagram.KindFlowchart, kindWriter{
		facets:    flowFacets,
		plan:      newFlowPlan,
		header:    flowHeader,
		skeleton:  flowSkeleton,
		signature: flowSignature,
	})
}

// rvtx is one vertex of a statement as it was spelled: its id, whether it
// carried a bracketed shape or a `@{ }` block, and its `:::class`.
type rvtx struct {
	id            string
	bracket, data bool
	class         string
}

// rstmt is the shape of one statement, read again from its text: the writer
// needs to know which ids, links and decorations a statement spelled to
// re-emit it with the current values.
type rstmt struct {
	kind  string
	sets  [][]rvtx
	links []linkInfo
	// ids, cls, styles, pos and interp are the arguments of style, classDef,
	// class, click and linkStyle.
	ids       []string
	cls       string
	styles    []string
	pos       []string
	interp    string
	hasInterp bool
}

// restructure reads the shape of one statement; nil when it does not read as
// exactly one statement on its own.
func restructure(body string) *rstmt {
	f := newFrame("flowchart TD\n" + body + "\n")
	text := f.text.apply(braceEdits(string(f.text.b)))
	p := &parser{src: f.src, text: text, toks: newScanner(string(text.b), flowRules).tokens(), b: newBuilder(), loose: true}
	p.run()
	if len(p.recs) != 1 {
		return nil
	}
	return &p.recs[0]
}

func flowHeader(d *diagram.Doc) string { return flowKeyword(d) + " " + dirWord(d.Direction) + "\n" }

func flowKeyword(d *diagram.Doc) string {
	if kw, ok := d.Extras.Get("mermaid", "keyword"); ok && (kw == "graph" || kw == "flowchart") {
		return kw
	}
	return "flowchart"
}

func flowSkeleton(d *diagram.Doc) *diagram.Doc {
	s := &diagram.Doc{Kind: d.Kind, Direction: d.Direction, Graph: &diagram.GraphData{}}
	s.Extras = s.Extras.Set("mermaid", "keyword", flowKeyword(d))
	return s
}

// --- facets -----------------------------------------------------------------

func extra(e diagram.Extras, key string) string {
	v, _ := e.Get("mermaid", key)
	return v
}

func joinSorted(s []string) string {
	c := append([]string(nil), s...)
	sort.Strings(c)
	return strings.Join(c, ",")
}

func propsOf(e diagram.Extras) string {
	var out []string
	for k, v := range e["mermaid"] {
		if strings.HasPrefix(k, "prop.") {
			out = append(out, k+"="+v)
		}
	}
	sort.Strings(out)
	return strings.Join(out, ";")
}

// dataKey is a node's `@{ }` block without the keys the model has fields for
// (shape, label and its type): an edit of the field is not a change of the
// block, and the writer keeps the block and the field in step.
func dataKey(data string) string {
	doc, err := parseShapeData(data)
	if err != nil {
		return data
	}
	var parts []string
	for _, e := range doc {
		switch e.key {
		case "shape", "label", "labelType":
			continue
		}
		parts = append(parts, e.key+"="+dataValue(e.val))
	}
	return strings.Join(parts, ";")
}

func declsKey(d []diagram.Decl) string { return styleSrc(d) }

func declsEqual(a, b []diagram.Decl) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// nodeParts values the facets of a node. In a signature the class list is
// sorted (its order says nothing a diagram shows).
func nodeParts(n *diagram.Node, sig bool) map[string]string {
	cls := strings.Join(n.Classes, ",")
	if sig {
		cls = joinSorted(n.Classes)
	}
	link := ""
	if n.Link != nil {
		args := ""
		if n.Link.Callback != "" {
			args = extra(n.Extras, "callback-args")
		}
		link = strings.Join([]string{n.Link.Href, n.Link.Target, n.Link.Callback, args}, "\x1f")
	}
	pos := ""
	if n.Pos != nil {
		pos = strconv.Itoa(n.Pos.X) + "," + strconv.Itoa(n.Pos.Y)
	}
	shape := string(n.Shape)
	if shape == "" {
		shape = string(diagram.ShapeRect)
	}
	return map[string]string{
		"decl":    "1",
		"label":   n.Label.Raw + "\x1f" + strconv.FormatBool(n.Label.Markdown),
		"shape":   shape + "\x1f" + extra(n.Extras, "shape"),
		"data":    dataKey(extra(n.Extras, "data")) + "\x1f" + propsOf(n.Extras),
		"classes": cls,
		"style":   declsKey(n.Style.Decls),
		"link":    link,
		"tooltip": n.Tooltip,
		"group":   n.Group,
		"pos":     pos,
	}
}

func edgeParts(e *diagram.Edge, sig bool, defInterp string) map[string]string {
	cls := strings.Join(e.Classes, ",")
	if sig {
		cls = joinSorted(e.Classes)
	}
	interp := interpOf(e)
	if sig && interp == defInterp {
		// An edge written after `linkStyle default interpolate x` picks x up.
		interp = ""
	}
	return map[string]string{
		"decl": strings.Join([]string{e.From, e.To, strconv.Itoa(int(e.Line)), strconv.Itoa(int(e.FromMarker)),
			strconv.Itoa(int(e.ToMarker)), strconv.Itoa(min(max(e.MinLen, 1), 10)), e.ID}, "\x1f"),
		"label":       e.Label.Raw + "\x1f" + strconv.FormatBool(e.Label.Markdown),
		"style":       declsKey(e.Style.Decls),
		"interpolate": interp,
		"classes":     cls,
		"data":        extra(e.Extras, "data"),
	}
}

func groupParts(g *diagram.Group, sig bool) map[string]string {
	cls := strings.Join(g.Classes, ",")
	if sig {
		cls = joinSorted(g.Classes)
	}
	return map[string]string{
		"decl":      g.ID + "\x1f" + g.Parent,
		"label":     g.Label.Raw + "\x1f" + strconv.FormatBool(g.Label.Markdown),
		"direction": dirWordOrNone(g.Direction),
		"classes":   cls,
		"style":     declsKey(g.Style.Decls),
		"data":      extra(g.Extras, "data"),
		"end":       "1",
	}
}

func dirWordOrNone(d diagram.Direction) string {
	if d == diagram.DirUnset {
		return ""
	}
	return dirWord(d)
}

// docParts values the facets of the document itself.
func docParts(d *diagram.Doc) map[string]string {
	return map[string]string{
		"direction":         dirWord(d.Direction) + "\x1f" + extra(d.Extras, "direction"),
		"linkstyle-default": extra(d.Extras, "linkstyle-default") + "\x1f" + extra(d.Extras, "linkstyle-default-interpolate"),
		"accTitle":          d.AccTitle,
		"accDescr":          d.AccDescr,
	}
}

func flowFacets(d *diagram.Doc) map[diagram.Ref]string {
	f := map[diagram.Ref]string{}
	for part, v := range docParts(d) {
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
		for part, v := range nodeParts(n, false) {
			f[diagram.Ref{Elem: "node:" + n.ID, Part: part}] = v
		}
	}
	for _, g := range d.Graph.Groups {
		for part, v := range groupParts(g, false) {
			f[diagram.Ref{Elem: "group:" + g.ID, Part: part}] = v
		}
	}
	for _, e := range d.Graph.Edges {
		if e.Key == "" {
			continue
		}
		for part, v := range edgeParts(e, false, "") {
			f[diagram.Ref{Elem: "edge:" + e.Key, Part: part}] = v
		}
	}
	return f
}

// flowSignature is what a reparse must give back, without the identities the
// parser invents: nodes and groups by id, edges by content, in sorted order.
func flowSignature(d *diagram.Doc) []string {
	var out []string
	add := func(prefix string, parts map[string]string) {
		keys := sortedKeys(parts)
		var b strings.Builder
		b.WriteString(prefix)
		for _, k := range keys {
			b.WriteString("\x1e" + k + "=" + parts[k])
		}
		out = append(out, b.String())
	}
	add("doc", docParts(d))
	for _, name := range d.ClassOrder {
		if c := d.Classes[name]; c != nil {
			out = append(out, "class\x1e"+name+"\x1e"+declsKey(c.Style.Decls))
		}
	}
	if d.Graph != nil {
		for _, n := range d.Graph.Nodes {
			add("node\x1e"+n.ID, nodeParts(n, true))
		}
		for _, g := range d.Graph.Groups {
			add("group\x1e"+g.ID, groupParts(g, true))
		}
		for _, e := range d.Graph.Edges {
			add("edge", edgeParts(e, true, extra(d.Extras, "linkstyle-default-interpolate")))
		}
	}
	sort.Strings(out)
	return out
}

// --- the plan -----------------------------------------------------------------

type styleCursor struct {
	pos      int
	mismatch bool
}

// flowPlan is one write of a flowchart.
type flowPlan struct {
	w      *writer
	d, o   *diagram.Doc
	stmts  []diagram.Stmt
	cn, on map[string]*diagram.Node
	cg, og map[string]*diagram.Group
	ce, oe map[string]*diagram.Edge

	recs map[int]*rstmt
	// lastOwner maps "edge:K/part" to the last statement that sets it.
	lastOwner map[diagram.Ref]int
	// origEdgeByID maps the id a `class` statement can use for an edge (its own
	// id, or the one Mermaid derives) to its key.
	origEdgeByID map[string]string

	edgeOrder []*diagram.Edge
	edgePos   map[*diagram.Edge]int
	mention   map[string]map[string]bool // elem -> group of the statement
	// declared holds the elements some statement brings into being, a style
	// line included, though that is not a mention a group's membership counts.
	declared map[string]bool
	covered  map[diagram.Ref]bool
	styled   map[*diagram.Edge]bool
	decorOK  map[string]bool
	want     map[string]map[string]int
	cursor   map[string]*styleCursor
	moved    map[string]bool
	// host maps a node whose label, shape or data changed with no statement
	// to own them to the first statement that mentions it, which spells them.
	host map[string]int
	cur  int
	// freed holds edge ids an edge used and no edge uses now: a later link
	// that spells the same id was a duplicate Mermaid ignored, and is not now.
	freed map[string]bool
	// groupsShift is set when a group came or went: an anonymous subgraph is
	// named by how many subgraphs closed before it, so it is written with its
	// id then, to keep it.
	groupsShift bool
}

func newFlowPlan(w *writer) kindPlan {
	p := &flowPlan{
		w: w, d: w.d, o: w.orig, stmts: w.src.Stmts,
		cn: map[string]*diagram.Node{}, on: map[string]*diagram.Node{},
		cg: map[string]*diagram.Group{}, og: map[string]*diagram.Group{},
		ce: map[string]*diagram.Edge{}, oe: map[string]*diagram.Edge{},
		recs: map[int]*rstmt{}, lastOwner: map[diagram.Ref]int{}, origEdgeByID: map[string]string{},
		edgePos: map[*diagram.Edge]int{}, mention: map[string]map[string]bool{}, declared: map[string]bool{},
		covered: map[diagram.Ref]bool{}, styled: map[*diagram.Edge]bool{}, decorOK: map[string]bool{},
		want: map[string]map[string]int{}, cursor: map[string]*styleCursor{}, moved: map[string]bool{}, host: map[string]int{}, freed: map[string]bool{},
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
	if p.o.Graph != nil {
		seen := map[string]int{}
		for _, e := range p.o.Graph.Edges {
			id := e.ID
			if id == "" {
				pair := e.From + "\x00" + e.To
				counter := 0
				if seen[pair] > 0 {
					counter = seen[pair] + 1
				}
				id = "L_" + e.From + "_" + e.To + "_" + strconv.Itoa(counter)
			}
			seen[e.From+"\x00"+e.To]++
			if _, dup := p.origEdgeByID[id]; !dup {
				p.origEdgeByID[id] = e.Key
			}
		}
	}
	for id, n := range p.cn {
		if o := p.on[id]; o != nil && o.Group != "" && p.effGroup(o.Group) != n.Group {
			p.moved[id] = true
		}
	}
	for r := range w.changed {
		if r.Part == "decl" && strings.HasPrefix(r.Elem, "group:") {
			p.groupsShift = true
		}
	}
	curIDs := map[string]bool{}
	if p.d.Graph != nil {
		for _, e := range p.d.Graph.Edges {
			curIDs[e.ID] = true
		}
	}
	for _, e := range p.oe {
		if e.ID != "" && !curIDs[e.ID] {
			p.freed[e.ID] = true
		}
	}
	owned := map[string]bool{}
	for i, st := range p.stmts {
		for _, r := range st.Refs {
			if strings.HasPrefix(r.Elem, "edge:") {
				p.lastOwner[r] = i
			}
			if r.Part == "label" || r.Part == "shape" || r.Part == "data" {
				owned[r.Elem] = true
			}
		}
	}
	for id := range p.cn {
		elem := "node:" + id
		if owned[elem] || p.moved[id] || p.on[id] == nil {
			continue
		}
		for _, part := range []string{"label", "shape", "data"} {
			if !p.w.changed[diagram.Ref{Elem: elem, Part: part}] {
				continue
			}
			for i, st := range p.stmts {
				if st.Kind != "node" && st.Kind != "edge-chain" {
					continue
				}
				if hostOK(st, elem) {
					p.host[id] = i
					break
				}
			}
			break
		}
	}
	return p
}

func hostOK(st diagram.Stmt, elem string) bool {
	for _, r := range st.Refs {
		if r.Elem == elem && r.Part == "decl" {
			return true
		}
	}
	return false
}

func (p *flowPlan) text(i int) string { return p.w.src.Text[p.stmts[i].Start:p.stmts[i].End] }

func (p *flowPlan) rec(i int) *rstmt {
	if r, ok := p.recs[i]; ok {
		return r
	}
	_, body, _ := splitStmt(p.text(i))
	r := restructure(body)
	p.recs[i] = r
	return r
}

func (p *flowPlan) elemOf(id string) string {
	if p.cg[id] != nil {
		return "group:" + id
	}
	if p.cn[id] != nil {
		return "node:" + id
	}
	return ""
}

// evicts reports whether a mention of id in a statement of group g must go:
// the node left the group the mention is in.
func (p *flowPlan) evicts(id, g string) bool {
	n := p.cn[id]
	g = p.effGroup(g)
	return p.moved[id] && n != nil && g != "" && g != n.Group
}

// effGroup is the group a statement of group g sits in once groups the model
// no longer has are gone: its body now belongs to the nearest group that is.
func (p *flowPlan) effGroup(g string) string {
	for g != "" && p.cg[g] == nil {
		o := p.og[g]
		if o == nil {
			return ""
		}
		g = o.Parent
	}
	return g
}

func (p *flowPlan) markMention(elem, group string) {
	group = p.effGroup(group)
	if p.mention[elem] == nil {
		p.mention[elem] = map[string]bool{}
	}
	p.mention[elem][group] = true
}

func (p *flowPlan) emitEdge(e *diagram.Edge) {
	if _, ok := p.edgePos[e]; ok {
		return
	}
	p.edgePos[e] = len(p.edgeOrder)
	p.edgeOrder = append(p.edgeOrder, e)
}

func edgeKeyOf(elem string) (string, bool) {
	k, ok := strings.CutPrefix(elem, "edge:")
	return k, ok
}

func (p *flowPlan) dirty(i int, byRefs bool) bool {
	if byRefs {
		return true
	}
	st := p.stmts[i]
	switch st.Kind {
	case "node", "edge-chain":
		for _, r := range st.Refs {
			id, ok := strings.CutPrefix(r.Elem, "node:")
			if !ok || r.Part != "decl" {
				continue
			}
			if p.evicts(id, st.Group) {
				return true
			}
			if h, ok := p.host[id]; ok && h == i {
				return true
			}
		}
		if len(p.freed) > 0 && st.Kind == "edge-chain" && strings.Contains(p.text(i), "@") {
			if rs := p.rec(i); rs != nil {
				for _, l := range rs.links {
					if l.id != "" && p.freed[strings.TrimSuffix(l.id, "@")] {
						return true
					}
				}
			}
		}
	case "subgraph":
		if p.groupsShift {
			for _, r := range st.Refs {
				id, ok := strings.CutPrefix(r.Elem, "group:")
				if !ok || r.Part != "decl" || p.cg[id] == nil {
					continue
				}
				_, body, _ := splitStmt(p.text(i))
				if rest := strings.TrimLeft(strings.TrimPrefix(strings.TrimSpace(body), "subgraph"), " \t"); !strings.HasPrefix(rest, id) {
					return true
				}
			}
		}
	case "linkStyle":
		rs := p.rec(i)
		if rs == nil || len(rs.pos) == 0 || rs.pos[0] == "default" {
			return false
		}
		for _, s := range rs.pos {
			e := p.ce["e"+s]
			if e == nil {
				continue
			}
			if pos, ok := p.edgePos[e]; !ok || strconv.Itoa(pos) != s {
				return true
			}
		}
	}
	return false
}

func (p *flowPlan) keep(i int) {
	st := p.stmts[i]
	for _, r := range st.Refs {
		if r.Part == "decl" {
			p.declared[r.Elem] = true
		}
	}
	switch st.Kind {
	case "node", "edge-chain", "subgraph":
		for _, r := range st.Refs {
			if r.Part != "decl" {
				continue
			}
			if k, ok := edgeKeyOf(r.Elem); ok {
				if e := p.ce[k]; e != nil {
					p.emitEdge(e)
				}
			} else {
				p.markMention(r.Elem, st.Group)
			}
		}
	case "linkStyle":
		for _, r := range st.Refs {
			if k, ok := edgeKeyOf(r.Elem); ok && (r.Part == "style" || r.Part == "interpolate") {
				if e := p.ce[k]; e != nil {
					p.styled[e] = true
				}
			}
		}
	}
}

// wrap puts the bodies of the statements that replace one back between the
// original's indentation and terminator.
func (p *flowPlan) wrap(indent, term string, bodies []string) string {
	var b strings.Builder
	prevBreak := true
	for k, body := range bodies {
		switch {
		case k == 0:
			b.WriteString(indent)
		case prevBreak:
			b.WriteString(indent)
		default:
			b.WriteString(" ")
		}
		b.WriteString(strings.ReplaceAll(body, "\n", p.w.nl))
		t := term
		if k < len(bodies)-1 && !strings.ContainsAny(term, "\r\n;") {
			t = p.w.nl
		}
		b.WriteString(t)
		prevBreak = strings.ContainsAny(t, "\r\n")
	}
	return b.String()
}

func (p *flowPlan) restate(i int) string {
	st := p.stmts[i]
	text := p.text(i)
	indent, _, term := splitStmt(text)
	one := func(body string) string {
		if body == "" {
			return ""
		}
		return p.wrap(indent, term, []string{body})
	}
	switch st.Kind {
	case "header":
		p.covered[diagram.Ref{Elem: "doc", Part: "direction"}] = true
		return one(flowKeyword(p.d) + " " + p.headerWord())
	case "node", "edge-chain":
		p.cur = i
		return p.restateChain(i, indent, term)
	case "subgraph":
		for _, r := range st.Refs {
			if id, ok := strings.CutPrefix(r.Elem, "group:"); ok && r.Part == "decl" {
				g := p.cg[id]
				if g == nil {
					return ""
				}
				p.markMention(r.Elem, st.Group)
				// A header with a bracketed title may not have spaces before its
				// line break; one that had them in its bare title does not now.
				return p.wrap(indent, strings.TrimLeft(term, " \t"), []string{groupHeader(g)})
			}
		}
	case "subgraph-end":
		for _, r := range st.Refs {
			if id, ok := strings.CutPrefix(r.Elem, "group:"); ok && p.cg[id] == nil {
				return ""
			}
		}
	case "direction":
		for _, r := range st.Refs {
			if id, ok := strings.CutPrefix(r.Elem, "group:"); ok && r.Part == "direction" {
				p.covered[r] = true
				if g := p.cg[id]; g != nil && g.Direction != diagram.DirUnset {
					return one("direction " + dirWord(g.Direction))
				}
				return ""
			}
		}
	case "accTitle":
		p.covered[diagram.Ref{Elem: "doc", Part: "accTitle"}] = true
		if p.d.AccTitle == "" {
			return ""
		}
		return one("accTitle: " + p.d.AccTitle)
	case "accDescr":
		p.covered[diagram.Ref{Elem: "doc", Part: "accDescr"}] = true
		return one(accDescrSrc(p.d.AccDescr))
	case "style":
		return p.restateStyle(i, indent, term)
	case "classDef":
		return p.restateClassDef(i, indent, term)
	case "class":
		return p.restateClass(i, indent, term)
	case "linkStyle":
		return p.restateLinkStyle(i, indent, term)
	case "click":
		return p.restateClick(i, indent, term)
	}
	return text
}

func (p *flowPlan) headerWord() string {
	if w := extra(p.d.Extras, "direction"); w != "" && p.d.Direction == diagram.DirUnset {
		return w
	}
	return dirWord(p.d.Direction)
}

func accDescrSrc(v string) string {
	if v == "" {
		return ""
	}
	if strings.Contains(v, "\n") {
		return "accDescr {\n" + v + "\n}"
	}
	return "accDescr: " + v
}

func groupHeader(g *diagram.Group) string {
	id, plain := g.ID, plainID(g.ID)
	if !plain {
		id = `"` + g.ID + `"`
	}
	if plain && g.Label.Raw == g.ID && !g.Label.Markdown {
		return "subgraph " + id
	}
	return "subgraph " + id + "[" + labelSrc(g.Label) + "]"
}

// plainID reports whether an id is a bare word the lexer reads as one id.
func plainID(id string) bool {
	if id == "" || reserved[id] {
		return false
	}
	for _, r := range id {
		if !(unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_') {
			return false
		}
	}
	return true
}

// --- nodes ---------------------------------------------------------------------

// nonDefault reports whether a node says more than its id.
func nonDefault(n *diagram.Node) bool {
	return n.Label.Raw != n.ID || n.Label.Markdown || (n.Shape != "" && n.Shape != diagram.ShapeRect) ||
		extra(n.Extras, "data") != "" || extra(n.Extras, "shape") != "" || propsOf(n.Extras) != ""
}

// nodeDecor spells a node with its label and shape. wantData asks for the
// `@{ }` form when the node has data; a shape the brackets cannot say always
// takes it.
func nodeDecor(n *diagram.Node, wantData bool) string {
	data, hasData := n.Extras.Get("mermaid", "data")
	_, unknown := n.Extras.Get("mermaid", "shape")
	shape := n.Shape
	if shape == "" {
		shape = diagram.ShapeRect
	}
	br, classic := classicBrackets[shape]
	if props := propsOf(n.Extras); props != "" && classic && !unknown {
		first, _, _ := strings.Cut(props, ";")
		k, v, _ := strings.Cut(strings.TrimPrefix(first, "prop."), "=")
		return n.ID + "[|" + k + ":" + v + "|" + labelSrc(n.Label) + "]"
	}
	if !(wantData && hasData) && !unknown && classic {
		return n.ID + br[0] + labelSrc(n.Label) + br[1]
	}
	doc, _ := parseShapeData(data)
	edited := !hasData
	set := func(key string, val any) {
		for i := range doc {
			if doc[i].key == key {
				doc[i].val = val
				return
			}
		}
		doc = append(doc, kv{key, val})
	}
	if name, ok := shapeNames[shape]; ok {
		cur, has := doc.get("shape")
		curName, _ := cur.(string)
		if has {
			if s, known := namedShapes[curName]; !known && unknown {
				// a named shape glimmer does not draw: keep its name
			} else if s != shape {
				set("shape", name)
				edited = true
			}
		} else if shape != diagram.ShapeRect {
			set("shape", name)
			edited = true
		}
	}
	if _, has := doc.get("label"); has {
		if doc.str("label") != n.Label.Raw {
			set("label", n.Label.Raw)
			edited = true
		}
	} else if n.Label.Raw != n.ID {
		set("label", n.Label.Raw)
		edited = true
	}
	// A label in a data block is markdown unless labelType says otherwise.
	if _, has := doc.get("label"); has {
		if md := nodeLabelType(doc.str("labelType")) == "markdown"; md != n.Label.Markdown {
			if n.Label.Markdown {
				set("labelType", "markdown")
			} else {
				set("labelType", "text")
			}
			edited = true
		}
	}
	if edited {
		data = dataSrc(doc)
	}
	return n.ID + "@{" + data + "}"
}

// itemSrc spells one vertex of a statement being re-emitted. The first spelling
// of a node in a statement carries what the original carried: its bracketed or
// `@{ }` decoration and its `:::class`.
func (p *flowPlan) hostSet(id string) bool { _, ok := p.host[id]; return ok }

func (p *flowPlan) itemSrc(it rvtx, group string, done map[string]bool) string {
	elem := p.elemOf(it.id)
	p.markMention(elem, group)
	if done[it.id] {
		return it.id
	}
	done[it.id] = true
	out := it.id
	if n := p.cn[it.id]; n != nil && (it.bracket || it.data || p.host[it.id] == p.cur && p.hostSet(it.id)) {
		out = nodeDecor(n, it.data)
		p.decorOK[it.id] = true
		for _, part := range []string{"label", "shape"} {
			p.covered[diagram.Ref{Elem: elem, Part: part}] = true
		}
		if strings.Contains(out, "@{") {
			p.covered[diagram.Ref{Elem: elem, Part: "data"}] = true
		}
	}
	if it.class != "" && p.keepClass(elem, it.class) {
		out += ":::" + it.class
	}
	return out
}

// --- classes ---------------------------------------------------------------------

func (p *flowPlan) classesOf(elem string) []string {
	switch {
	case strings.HasPrefix(elem, "node:"):
		if n := p.cn[elem[5:]]; n != nil {
			return n.Classes
		}
	case strings.HasPrefix(elem, "group:"):
		if g := p.cg[elem[6:]]; g != nil {
			return g.Classes
		}
	case strings.HasPrefix(elem, "edge:"):
		if e := p.ce[elem[5:]]; e != nil {
			return e.Classes
		}
	}
	return nil
}

func (p *flowPlan) classesChanged(elem string) bool {
	if p.w.changed[diagram.Ref{Elem: elem, Part: "classes"}] {
		return true
	}
	id, ok := strings.CutPrefix(elem, "node:")
	return ok && p.moved[id]
}

func (p *flowPlan) wantFor(elem string) map[string]int {
	if w, ok := p.want[elem]; ok {
		return w
	}
	w := map[string]int{}
	for _, c := range p.classesOf(elem) {
		w[c]++
	}
	p.want[elem] = w
	return w
}

// keepClass decides whether one written occurrence of a class stays: it does
// when the element still has that class and no other occurrence has used it
// up. Whatever is not used up is written afresh by adds.
func (p *flowPlan) keepClass(elem, cls string) bool {
	if !p.classesChanged(elem) {
		return true
	}
	w := p.wantFor(elem)
	if w[cls] > 0 {
		w[cls]--
		return true
	}
	return false
}

// elemsNamed is what a class statement's id can mean.
func (p *flowPlan) elemsNamed(id string) []string {
	var out []string
	if p.cn[id] != nil {
		out = append(out, "node:"+id)
	}
	if p.cg[id] != nil {
		out = append(out, "group:"+id)
	}
	if k, ok := p.origEdgeByID[id]; ok && p.ce[k] != nil {
		out = append(out, "edge:"+k)
	}
	return out
}

func (p *flowPlan) restateClass(i int, indent, term string) string {
	rs := p.rec(i)
	if rs == nil {
		return p.text(i)
	}
	var kept []string
	for _, id := range rs.ids {
		elems := p.elemsNamed(id)
		keep := len(elems) == 0
		for _, el := range elems {
			if p.keepClass(el, rs.cls) {
				keep = true
			}
		}
		if keep {
			kept = append(kept, id)
		}
	}
	if len(kept) == 0 {
		return ""
	}
	return p.wrap(indent, term, []string{"class " + strings.Join(kept, ",") + " " + rs.cls})
}

// --- styles ----------------------------------------------------------------------

// takeStyle is the share of a wanted declaration list that the statement
// holding own keeps or writes: it keeps its own while they match the list
// from where the previous statements left off, and the first that differs
// writes the rest, so a changed colour changes the statement that had it.
func (p *flowPlan) takeStyle(key string, own, want []diagram.Decl) []diagram.Decl {
	c := p.cursor[key]
	if c == nil {
		c = &styleCursor{}
		p.cursor[key] = c
	}
	if c.mismatch {
		return nil
	}
	if c.pos+len(own) <= len(want) && declsEqual(own, want[c.pos:c.pos+len(own)]) {
		c.pos += len(own)
		return own
	}
	c.mismatch = true
	rest := want[c.pos:]
	c.pos = len(want)
	return rest
}

// leftover is what no statement took of a wanted declaration list.
func (p *flowPlan) leftover(key string, want []diagram.Decl) []diagram.Decl {
	c := p.cursor[key]
	if c == nil {
		return want
	}
	if c.mismatch {
		return nil
	}
	return want[c.pos:]
}

func (p *flowPlan) styleOf(elem string) []diagram.Decl {
	switch {
	case strings.HasPrefix(elem, "node:"):
		if n := p.cn[elem[5:]]; n != nil {
			return n.Style.Decls
		}
	case strings.HasPrefix(elem, "group:"):
		if g := p.cg[elem[6:]]; g != nil {
			return g.Style.Decls
		}
	}
	return nil
}

func (p *flowPlan) restateStyle(i int, indent, term string) string {
	rs := p.rec(i)
	if rs == nil || len(rs.ids) != 1 {
		return p.text(i)
	}
	id := rs.ids[0]
	elem := p.elemOf(id)
	if elem == "" {
		return ""
	}
	if !p.w.changed[diagram.Ref{Elem: elem, Part: "style"}] {
		return p.text(i)
	}
	own := diagram.ParseStyle(strings.Join(rs.styles, ",")).Decls
	out := p.takeStyle(elem+"/style", own, p.styleOf(elem))
	if len(out) == 0 {
		return ""
	}
	p.declared[elem] = true
	return p.wrap(indent, term, []string{"style " + id + " " + styleSrc(out)})
}

// classDeclsOf reads a classDef's declaration tokens as the model does.
func classDeclsOf(styles []string) []diagram.Decl {
	joined := strings.Join(styles, ",")
	joined = strings.ReplaceAll(joined, `\,`, "§§§")
	joined = strings.ReplaceAll(joined, ",", ";")
	joined = strings.ReplaceAll(joined, "§§§", ",")
	return diagram.ParseStyle(joined).Decls
}

func classDeclSrc(decls []diagram.Decl) string {
	parts := make([]string, len(decls))
	for i, d := range decls {
		parts[i] = d.Prop + ":" + strings.ReplaceAll(d.Value, ",", `\,`)
	}
	return strings.Join(parts, ",")
}

func (p *flowPlan) restateClassDef(i int, indent, term string) string {
	rs := p.rec(i)
	if rs == nil {
		return p.text(i)
	}
	var kept, bodies []string
	for _, name := range rs.ids {
		c := p.d.Classes[name]
		if c == nil {
			continue
		}
		elem := "class:" + name
		if !p.w.changed[diagram.Ref{Elem: elem, Part: "style"}] {
			kept = append(kept, name)
			continue
		}
		p.covered[diagram.Ref{Elem: elem, Part: "style"}] = true
		if out := p.takeStyle(elem, classDeclsOf(rs.styles), c.Style.Decls); len(out) > 0 {
			bodies = append(bodies, "classDef "+name+" "+classDeclSrc(out))
		}
	}
	if len(kept) > 0 {
		bodies = append([]string{"classDef " + strings.Join(kept, ",") + " " + strings.Join(rs.styles, ",")}, bodies...)
	}
	if len(bodies) == 0 {
		return ""
	}
	return p.wrap(indent, term, bodies)
}

// --- links and clicks ---------------------------------------------------------------

func interpOf(e *diagram.Edge) string { return extra(e.Extras, "interpolate") }

func (p *flowPlan) restateLinkStyle(i int, indent, term string) string {
	rs := p.rec(i)
	if rs == nil || len(rs.pos) == 0 {
		return p.text(i)
	}
	if rs.pos[0] == "default" {
		ref := diagram.Ref{Elem: "doc", Part: "linkstyle-default"}
		p.covered[ref] = true
		bodies := linkStyleDefault(p.d)
		if len(bodies) == 0 {
			return ""
		}
		return p.wrap(indent, term, bodies)
	}
	type spec struct{ interp, style string }
	groups := map[spec][]int{}
	var order []spec
	for _, s := range rs.pos {
		key := "e" + s
		e, o := p.ce[key], p.oe[key]
		pos, emitted := p.edgePos[e]
		if e == nil || o == nil || !emitted {
			continue
		}
		var sp spec
		if len(rs.styles) > 0 {
			switch {
			case len(e.Style.Decls) == 0:
			case declsEqual(e.Style.Decls, o.Style.Decls), p.lastOwner[diagram.Ref{Elem: "edge:" + key, Part: "style"}] != i:
				sp.style = strings.Join(rs.styles, ",")
			default:
				sp.style = styleSrc(e.Style.Decls)
			}
		}
		if rs.hasInterp {
			switch cur := interpOf(e); {
			case cur == "":
			case cur == interpOf(o), p.lastOwner[diagram.Ref{Elem: "edge:" + key, Part: "interpolate"}] != i:
				sp.interp = rs.interp
			default:
				sp.interp = cur
			}
		}
		if sp == (spec{}) {
			continue
		}
		if _, seen := groups[sp]; !seen {
			order = append(order, sp)
		}
		groups[sp] = append(groups[sp], pos)
		p.styled[e] = true
	}
	var bodies []string
	for _, sp := range order {
		bodies = append(bodies, linkStyleSrc(groups[sp], sp.interp, sp.style))
	}
	if len(bodies) == 0 {
		return ""
	}
	return p.wrap(indent, term, bodies)
}

func linkStyleSrc(pos []int, interp, style string) string {
	sort.Ints(pos)
	nums := make([]string, len(pos))
	for i, n := range pos {
		nums[i] = strconv.Itoa(n)
	}
	out := "linkStyle " + strings.Join(nums, ",")
	if interp != "" {
		out += " interpolate " + interp
	}
	if style != "" {
		out += " " + style
	}
	return out
}

// linkStyleDefault spells the document's default linkStyle, or nothing.
func linkStyleDefault(d *diagram.Doc) []string {
	style, interp := extra(d.Extras, "linkstyle-default"), extra(d.Extras, "linkstyle-default-interpolate")
	if style == "" && interp == "" {
		return nil
	}
	out := "linkStyle default"
	if interp != "" {
		out += " interpolate " + interp
	}
	if style != "" {
		out += " " + style
	}
	return []string{out}
}

// clickRest is what follows the ids in a click statement for a link.
func clickRest(n *diagram.Node) string {
	l := n.Link
	if l == nil {
		return ""
	}
	if l.Callback != "" {
		out := l.Callback
		if args := extra(n.Extras, "callback-args"); args != "" {
			out = "call " + l.Callback + "(" + args + ")"
		}
		if n.Tooltip != "" {
			out += " " + quoted(n.Tooltip)
		}
		return out
	}
	out := "href " + quoted(l.Href)
	if n.Tooltip != "" {
		out += " " + quoted(n.Tooltip)
	}
	if l.Target != "" {
		out += " " + l.Target
	}
	return out
}

func (p *flowPlan) restateClick(i int, indent, term string) string {
	rs := p.rec(i)
	if rs == nil {
		return p.text(i)
	}
	byRest := map[string][]string{}
	var order []string
	for _, id := range rs.ids {
		n := p.cn[id]
		if n == nil {
			continue
		}
		rest := clickRest(n)
		if rest == "" {
			continue
		}
		p.covered[diagram.Ref{Elem: "node:" + id, Part: "link"}] = true
		p.covered[diagram.Ref{Elem: "node:" + id, Part: "tooltip"}] = true
		if _, seen := byRest[rest]; !seen {
			order = append(order, rest)
		}
		byRest[rest] = append(byRest[rest], id)
	}
	var bodies []string
	for _, rest := range order {
		bodies = append(bodies, "click "+strings.Join(byRest[rest], ",")+" "+rest)
	}
	if len(bodies) == 0 {
		return ""
	}
	return p.wrap(indent, term, bodies)
}
