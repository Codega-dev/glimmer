package mermaid

import (
	"sort"
	"strconv"
	"strings"

	"github.com/ricochet2200/glimmer/diagram"
)

func init() {
	registerWriter(diagram.KindBlock, kindWriter{
		facets:    blockFacets,
		plan:      newBlockPlan,
		header:    blockHeader,
		skeleton:  blockSkeleton,
		signature: blockSignature,
	})
}

// The block writer. A statement is a node (or two nodes and the edge between
// them), a `space`, a `columns`, a nested block's header or its `end`, a
// `classDef`, a `class` or a `style`; and a block's place is the order of the
// statements that name it. So an edit changes only the statement that names
// the facet, and only the part of it that changed.
//
// Facets: node:ID/decl, label, shape, span, dirs, classes, style, pos;
// group:ID/decl, label, span, columns, classes, style, end; edge:KEY/decl (the
// two ends), label, line; class:NAME/style; doc/columns (the top level's);
// order:PARENT/ids, the order of the blocks in a block, which no statement owns.
//
// What an edit does:
//   - a changed label, shape, span, arrow direction or edge label patches the
//     statement, and only the part of it that changed (the text of the label, the
//     brackets, the `:N`, the link), keeping spacing, indentation, line break and
//     everything else the statement says, a second node of an edge included;
//   - a block added gets a statement of its own where its place among the blocks
//     of its block puts it: ahead of the next block that has a statement, or at the
//     end of the block it is in; a nested block is written whole, with its
//     columns and its blocks; new edges, classes, styles and classDefs go at the
//     end of the diagram, after the blocks they name;
//   - a block removed leaves every statement that named it: a node or a space
//     statement is dropped, an edge statement loses the node and the edge, and
//     what is left of it stays; a nested block's header and `end` go, and the
//     blocks it held stay where they are, which is the block around it;
//   - `columns` counts at the block it is in: a statement is changed in place, one
//     for a block that had none is added after its header, and one that is now
//     none goes;
//   - a class name goes from the `class` statements that gave it, ids and all; a
//     class name a block gained gets a statement; a style, or the styles of a
//     classDef, are written whole in the statement that set them last.
//
// What the format cannot say, the writer writes the nearest thing to, and the
// text is then not the edited model: the document is written whole, as new
// (the fall-back that write reports):
//   - the span of a node that only an edge has named (`A --> B` takes no span);
//   - the label or span of a nested block written `block` with no id;
//   - a block moved to another block, or to another place among its siblings;
//   - an edge's endpoint changed, and heads that are not the arrow `<` at the
//     start of an edge, or that differ from the three the end has;
//   - an id that is not an id (spaces, brackets), or a label that has a quote in it
//     the entity `#quot;` stands for.
//
// A label, an edge label and a class name are written as the model has them: with
// a quote in them as `#quot;`. A label that is empty is the id. A node with a
// label of its own and no shape is written as a square.

func blockHeader(d *diagram.Doc) string {
	if kw, ok := d.Extras.Get("mermaid", "keyword"); ok && (kw == "block" || kw == "block-beta") {
		return kw + "\n"
	}
	return "block-beta\n"
}

func blockSkeleton(d *diagram.Doc) *diagram.Doc {
	s := &diagram.Doc{Kind: d.Kind, Graph: &diagram.GraphData{}}
	if kw, ok := d.Extras.Get("mermaid", "keyword"); ok {
		s.Extras = s.Extras.Set("mermaid", "keyword", kw)
	}
	return s
}

// --- values -----------------------------------------------------------------------

// blockBrackets are the brackets a node is written with, by shape. Any shape that
// is not here is a square.
var blockBrackets = map[diagram.Shape][2]string{
	diagram.ShapeRect: {"[", "]"}, diagram.ShapeRound: {"(", ")"}, diagram.ShapeCircle: {"((", "))"},
	diagram.ShapeAsymmetric: {">", "]"}, diagram.ShapeDiamond: {"{", "}"}, diagram.ShapeHexagon: {"{{", "}}"},
	diagram.ShapeStadium: {"([", "])"}, diagram.ShapeSubroutine: {"[[", "]]"}, diagram.ShapeCylinder: {"[(", ")]"},
	diagram.ShapeDoubleCircle: {"(((", ")))"}, diagram.ShapeLeanRight: {"[/", "/]"}, diagram.ShapeLeanLeft: {`[\`, `\]`},
	diagram.ShapeTrapezoid: {"[/", `\]`}, diagram.ShapeTrapezoidAlt: {`[\`, "/]"},
	diagram.ShapeBlockArrow: {"<[", "]>"},
}

// blockShapeOf is the shape a node is written with: one the format has, "" for
// none, or a square for any other.
func blockShapeOf(s diagram.Shape) diagram.Shape {
	if s == "" {
		return ""
	}
	if _, ok := blockBrackets[s]; ok {
		return s
	}
	return diagram.ShapeRect
}

// blockLabelOf is the text a node shows: its label, or its id when it has none.
func blockLabelOf(n *diagram.Node) string {
	if n.Label.Raw == "" {
		return n.ID
	}
	return n.Label.Raw
}

// blockSpanOf is the span the writer says: 1 is what no span says.
func blockSpanOf(b *diagram.BlockData) int { return b.BlockSpan() }

func blockDirsOf(b *diagram.BlockData) []string {
	if b == nil || len(b.Dirs) == 0 {
		return []string{"right"}
	}
	return b.Dirs
}

// blockEffShape is the shape a node reads back with once written: a node with a
// label of its own and no shape is a square.
func blockEffShape(n *diagram.Node) diagram.Shape {
	s := blockShapeOf(n.Shape)
	if s == "" && blockLabelOf(n) != n.ID {
		return diagram.ShapeRect
	}
	return s
}

func nodeBlockParts(n *diagram.Node) map[string]string {
	pos := ""
	if n.Pos != nil {
		pos = strconv.Itoa(n.Pos.X) + "," + strconv.Itoa(n.Pos.Y)
	}
	p := map[string]string{
		"decl":    "1",
		"classes": strings.Join(n.Classes, "\x1f"),
		"style":   declsKey(n.Style.Decls),
		"pos":     pos,
	}
	if n.Block != nil && n.Block.Space {
		p["span"] = strconv.Itoa(n.Block.Span)
		return p
	}
	p["label"] = blockLabelOf(n)
	p["shape"] = string(blockShapeOf(n.Shape))
	p["span"] = strconv.Itoa(blockSpanOf(n.Block))
	p["dirs"] = ""
	if n.Shape == diagram.ShapeBlockArrow {
		p["dirs"] = strings.Join(blockDirsOf(n.Block), ",")
	}
	return p
}

func groupBlockParts(g *diagram.Group) map[string]string {
	cols := 0
	if g.Block != nil {
		cols = g.Block.Columns
	}
	return map[string]string{
		"decl":    g.Parent,
		"label":   g.Label.Raw,
		"span":    strconv.Itoa(blockSpanOf(g.Block)),
		"columns": strconv.Itoa(cols),
		"classes": strings.Join(g.Classes, "\x1f"),
		"style":   declsKey(g.Style.Decls),
		"end":     "1",
	}
}

func edgeBlockParts(e *diagram.Edge) map[string]string {
	return map[string]string{
		"decl":  e.From + ">" + e.To,
		"label": e.Label.Raw,
		"line":  blockLinkSrc(e) + "\x1f" + strconv.Itoa(int(e.Line)),
	}
}

// blockLinkSrc is the link of an edge as the format spells it: `<` at the start
// for an arrow there, at the end an arrow, a cross, a circle or nothing, and the
// stroke and length.
func blockLinkSrc(e *diagram.Edge) string {
	lead, body := blockLinkBody(e)
	return lead + body
}

// blockLinkBody is the link of an edge in two pieces: the arrow at its start,
// and the rest.
func blockLinkBody(e *diagram.Edge) (lead, body string) {
	n := min(max(e.MinLen, 1), 10)
	head := ""
	switch e.ToMarker {
	case diagram.MarkerArrow:
		head = ">"
	case diagram.MarkerCross:
		head = "x"
	case diagram.MarkerCircle:
		head = "o"
	}
	if e.FromMarker == diagram.MarkerArrow {
		lead = "<"
	}
	stroke := func(c string) string {
		if head == "" {
			return strings.Repeat(c, n+2)
		}
		return strings.Repeat(c, n+1) + head
	}
	switch e.Line {
	case diagram.LineDotted:
		return lead, "-" + strings.Repeat(".", n) + "-" + head
	case diagram.LineThick:
		return lead, stroke("=")
	}
	return lead, stroke("-")
}

// blockLinkParts is a link in two pieces, the way an edge with a label is
// written: `--` and `-->`, with the label between. The database reads the stroke
// and both heads from the piece after the label alone, so an arrow at the start
// goes there (`-- "x" <-->`); the first piece only opens the label.
func blockLinkParts(e *diagram.Edge) (start, end string) {
	lead, body := blockLinkBody(e)
	switch e.Line {
	case diagram.LineDotted:
		return "-.", lead + strings.TrimPrefix(body, "-")
	case diagram.LineThick:
		return "==", lead + body
	}
	return "--", lead + body
}

func blockFacets(d *diagram.Doc) map[diagram.Ref]string {
	f := map[diagram.Ref]string{}
	for _, name := range d.ClassOrder {
		if c := d.Classes[name]; c != nil {
			f[diagram.Ref{Elem: "class:" + name, Part: "style"}] = declsKey(c.Style.Decls)
		}
	}
	g := d.Graph
	if g == nil {
		return f
	}
	cols := 0
	if g.Block != nil {
		cols = g.Block.Columns
	}
	f[diagram.Ref{Elem: "doc", Part: "columns"}] = strconv.Itoa(cols)
	for _, n := range g.Nodes {
		for part, v := range nodeBlockParts(n) {
			f[diagram.Ref{Elem: "node:" + n.ID, Part: part}] = v
		}
	}
	for _, gr := range g.Groups {
		for part, v := range groupBlockParts(gr) {
			f[diagram.Ref{Elem: "group:" + gr.ID, Part: part}] = v
		}
	}
	for _, e := range g.Edges {
		if e.Key == "" {
			continue
		}
		for part, v := range edgeBlockParts(e) {
			f[diagram.Ref{Elem: "edge:" + e.Key, Part: part}] = v
		}
	}
	for parent, kids := range diagram.BlockTree(g) {
		ids := make([]string, len(kids))
		for i, k := range kids {
			ids[i] = k.ID()
		}
		f[diagram.Ref{Elem: "order:" + parent, Part: "ids"}] = strings.Join(ids, "\x1f")
	}
	return f
}

// blockSignature is what a reparse must give back: the blocks with what they
// say, in their order, the edges and the classes. Identities the parser invents
// (edge keys, Seq numbers, the ids of nameless blocks) are left out.
func blockSignature(d *diagram.Doc) []string {
	var out []string
	out = append(out, "raw\x1e"+strconv.Itoa(len(d.Raw)))
	for _, name := range d.ClassOrder {
		if c := d.Classes[name]; c != nil {
			out = append(out, "class\x1e"+name+"\x1e"+declsKey(c.Style.Decls))
		}
	}
	g := d.Graph
	if g == nil {
		return out
	}
	cols := 0
	if g.Block != nil {
		cols = g.Block.Columns
	}
	if cols == diagram.BlockColumnsAuto {
		cols = 0
	}
	out = append(out, "columns\x1e"+strconv.Itoa(cols))
	quote := func(s string) string { return strings.ReplaceAll(s, `"`, "#quot;") }
	name := func(id string) string {
		for _, gr := range g.Groups {
			if gr.ID == id && gr.Block != nil && gr.Block.Anon {
				return "<block>"
			}
		}
		if strings.HasPrefix(id, "space:") {
			return "<space>"
		}
		return id
	}
	for _, n := range g.Nodes {
		p := nodeBlockParts(n)
		shape := string(blockEffShape(n))
		if n.Block != nil && n.Block.Space {
			shape = "space"
		}
		out = append(out, "node\x1e"+name(n.ID)+"\x1e"+name(n.Group)+"\x1e"+quote(p["label"])+"\x1e"+shape+"\x1e"+p["span"]+"\x1e"+p["dirs"]+"\x1e"+joinSorted(n.Classes)+"\x1e"+p["style"])
	}
	for _, gr := range g.Groups {
		p := groupBlockParts(gr)
		label, span := quote(p["label"]), p["span"]
		// (`columns auto` and no `columns` draw the same.)
		cols := strings.TrimPrefix(p["columns"], "-1")
		if cols == "" {
			cols = "0"
		}
		out = append(out, "group\x1e"+name(gr.ID)+"\x1e"+name(gr.Parent)+"\x1e"+label+"\x1e"+span+"\x1e"+cols+"\x1e"+joinSorted(gr.Classes)+"\x1e"+p["style"])
	}
	for _, e := range g.Edges {
		ep := edgeBlockParts(e)
		out = append(out, "edge\x1e"+e.From+"\x1e"+e.To+"\x1e"+quote(ep["label"])+"\x1e"+ep["line"])
	}
	sort.Strings(out)
	var order []string
	for parent, kids := range diagram.BlockTree(g) {
		ids := make([]string, len(kids))
		for i, k := range kids {
			ids[i] = name(k.ID())
		}
		order = append(order, "order\x1e"+name(parent)+"\x1e"+strings.Join(ids, "\x1f"))
	}
	sort.Strings(order)
	return append(out, order...)
}

// --- spelling ---------------------------------------------------------------------

func blockQuote(s string) string { return `"` + strings.ReplaceAll(s, `"`, "#quot;") + `"` }

// blockShapeSrc is a node's shape with its label: `["x"]`, or `<["x"]>(right)`
// for a block arrow.
func blockShapeSrc(s diagram.Shape, label string, dirs []string) string {
	b := blockBrackets[s]
	out := b[0] + blockQuote(label) + b[1]
	if s == diagram.ShapeBlockArrow {
		out += "(" + strings.Join(dirs, ", ") + ")"
	}
	return out
}

// blockNodeSrc is a node written whole: its id, shape and label, and its span.
func blockNodeSrc(n *diagram.Node, withSpan bool) string {
	if n.Block != nil && n.Block.Space {
		if n.Block.Span > 1 {
			return "space:" + strconv.Itoa(n.Block.Span)
		}
		return "space"
	}
	out := n.ID
	if s := blockEffShape(n); s != "" {
		out += blockShapeSrc(s, blockLabelOf(n), blockDirsOf(n.Block))
	}
	if sp := blockSpanOf(n.Block); withSpan && sp > 1 {
		out += ":" + strconv.Itoa(sp)
	}
	return out
}

// blockGroupHeader is the header of a nested block.
func blockGroupHeader(g *diagram.Group) string {
	if g.Block != nil && g.Block.Anon {
		return "block"
	}
	out := "block:" + g.ID
	if g.Label.Raw != "" {
		out += "[" + blockQuote(g.Label.Raw) + "]"
	}
	if sp := blockSpanOf(g.Block); sp > 1 {
		out += ":" + strconv.Itoa(sp)
	}
	return out
}

func blockColumnsSrc(n int) string {
	if n == diagram.BlockColumnsAuto {
		return "columns auto"
	}
	return "columns " + strconv.Itoa(n)
}

func blockEdgeSrc(e *diagram.Edge) string {
	if e.Label.Raw == "" {
		return e.From + " " + blockLinkSrc(e) + " " + e.To
	}
	start, end := blockLinkParts(e)
	return e.From + " " + start + " " + blockQuote(e.Label.Raw) + " " + end + " " + e.To
}

// blockClassDefSrc is a `classDef`. The grammar reads the styles to the end of the
// line, and its name takes the white space after it with the line break, so a class
// with no style would take the next line for it: an empty one is written as `;`,
// which the database reads as a style with nothing in it.
func blockClassDefSrc(name, style string) string {
	if style == "" {
		style = ";"
	}
	return "classDef " + name + " " + style
}

// blockStyleSrc is a style list as `prop:value,prop:value`.
func blockStyleSrc(decls []diagram.Decl) string { return styleSrc(decls) }

// --- the plan ---------------------------------------------------------------------

// blockPlan is one write of a block diagram.
type blockPlan struct {
	w     *writer
	d, o  *diagram.Doc
	stmts []diagram.Stmt
	text  string
	nl    string

	cn, on map[string]*diagram.Node
	cg, og map[string]*diagram.Group
	ce     map[string]*diagram.Edge
	tree   map[string][]diagram.BlockChild
	// declAt is the first statement that declares an element (its decl ref).
	declAt map[string]int
	// owned holds the facets a statement of its own sets.
	owned map[diagram.Ref]bool
	// classKeep says, for each `class` statement, which of its ids stay: an id the
	// model no longer gives the class goes.
	classKeep map[int]map[string]bool
	classLeft []classLeft
	// cdFirst is the first classDef statement of each name.
	cdFirst map[string]int
	// headAt is the header statement of each nested block, and endAt its end.
	headAt, endAt map[string]int
	// gone memoises goes.
	gone map[int]bool
	// hdr is the statement of the header.
	hdr int
}

type classLeft struct{ elem, name string }

func newBlockPlan(w *writer) kindPlan {
	p := &blockPlan{w: w, d: w.d, o: w.orig, stmts: w.src.Stmts, text: w.src.Text, nl: w.nl,
		cn: map[string]*diagram.Node{}, on: map[string]*diagram.Node{}, cg: map[string]*diagram.Group{}, og: map[string]*diagram.Group{},
		ce: map[string]*diagram.Edge{}, declAt: map[string]int{}, owned: map[diagram.Ref]bool{},
		classKeep: map[int]map[string]bool{}, cdFirst: map[string]int{}, headAt: map[string]int{}, endAt: map[string]int{}, gone: map[int]bool{}}
	if g := p.d.Graph; g != nil {
		for _, n := range g.Nodes {
			p.cn[n.ID] = n
		}
		for _, gr := range g.Groups {
			p.cg[gr.ID] = gr
		}
		for _, e := range g.Edges {
			if e.Key != "" {
				p.ce[e.Key] = e
			}
		}
		p.tree = diagram.BlockTree(g)
	}
	if g := p.o.Graph; g != nil {
		for _, n := range g.Nodes {
			p.on[n.ID] = n
		}
		for _, gr := range g.Groups {
			p.og[gr.ID] = gr
		}
	}
	for i, st := range p.stmts {
		for _, r := range st.Refs {
			if r.Part == "decl" {
				if _, ok := p.declAt[r.Elem]; !ok {
					p.declAt[r.Elem] = i
				}
			}
			p.owned[r] = true
		}
		switch st.Kind {
		case "header":
			if p.hdr == 0 {
				p.hdr = i
			}
		case "classDef":
			for _, r := range st.Refs {
				if _, ok := p.cdFirst[r.Elem]; !ok {
					p.cdFirst[r.Elem] = i
				}
			}
		case "subgraph":
			for _, r := range st.Refs {
				if id, ok := strings.CutPrefix(r.Elem, "group:"); ok && r.Part == "decl" {
					p.headAt[id] = i
				}
			}
		case "subgraph-end":
			for _, r := range st.Refs {
				if id, ok := strings.CutPrefix(r.Elem, "group:"); ok {
					p.endAt[id] = i
				}
			}
		}
	}
	p.planClasses()
	return p
}

// elemOf is the element an id names in the model, "" for none.
func (p *blockPlan) elemOf(id string) string {
	if p.cg[id] != nil {
		return "group:" + id
	}
	if p.cn[id] != nil {
		return "node:" + id
	}
	return ""
}

func (p *blockPlan) classesOf(elem string) []string {
	if id, ok := strings.CutPrefix(elem, "node:"); ok && p.cn[id] != nil {
		return p.cn[id].Classes
	}
	if id, ok := strings.CutPrefix(elem, "group:"); ok && p.cg[id] != nil {
		return p.cg[id].Classes
	}
	return nil
}

// planClasses decides which ids of each `class` statement keep their class: the
// statements take the class names a block has, in order, one name for one
// mention; what is left over is written as new statements.
func (p *blockPlan) planClasses() {
	have := map[string]map[string]int{}
	count := func(elem string) map[string]int {
		if m, ok := have[elem]; ok {
			return m
		}
		m := map[string]int{}
		for _, c := range p.classesOf(elem) {
			m[c]++
		}
		have[elem] = m
		return m
	}
	if g := p.d.Graph; g != nil {
		for _, n := range g.Nodes {
			if len(n.Classes) > 0 {
				count("node:" + n.ID)
			}
		}
		for _, gr := range g.Groups {
			if len(gr.Classes) > 0 {
				count("group:" + gr.ID)
			}
		}
	}
	for i, st := range p.stmts {
		if st.Kind != "class" {
			continue
		}
		rs := p.reparse(i)
		if rs == nil || rs.st.kind != "class" {
			continue
		}
		name := strings.TrimSpace(decodeEntities(rs.st.b.text))
		applied := map[string]bool{}
		for _, r := range st.Refs {
			applied[r.Elem] = true
		}
		keep := map[string]bool{}
		for _, id := range strings.Split(decodeEntities(rs.st.a.text), ",") {
			elem := p.elemOf(id)
			if elem == "" || !applied[elem] {
				// The statement did not apply to it: the id stays as the text has it.
				keep[id] = !applied[elem] && elem != "" || p.elemOf(id) == "" && !p.wasElem(id)
				continue
			}
			if c := count(elem); c[name] > 0 {
				c[name]--
				keep[id] = true
			}
		}
		p.classKeep[i] = keep
	}
	// What is left over, per block in the order of the document, in the order of
	// the block's own classes.
	left := func(elem string) {
		m := have[elem]
		for _, name := range p.classesOf(elem) {
			if m[name] > 0 {
				m[name]--
				p.classLeft = append(p.classLeft, classLeft{elem, name})
			}
		}
	}
	if g := p.d.Graph; g != nil {
		for _, n := range g.Nodes {
			left("node:" + n.ID)
		}
		for _, gr := range g.Groups {
			left("group:" + gr.ID)
		}
	}
}

// wasElem reports whether id was an element of the document as it was read.
func (p *blockPlan) wasElem(id string) bool { return p.on[id] != nil || p.og[id] != nil }

func (p *blockPlan) stext(i int) string { return p.text[p.stmts[i].Start:p.stmts[i].End] }

// parts splits a statement's text into its indentation, its body and what ends it.
func blockSplit(text string) (indent, body, term string) {
	i := 0
	for i < len(text) && (text[i] == ' ' || text[i] == '\t') {
		i++
	}
	j := len(text)
	for j > i && strings.IndexByte(" \t\r\n", text[j-1]) >= 0 {
		j--
	}
	return text[:i], text[i:j], text[j:]
}

// reStmt is one statement read again from its own text.
type reStmt struct {
	st   *bStmt
	f    *frame
	body string
	skip int
	// rest is what follows a block header in the text that was read: the
	// body, then a block of one node and its end.
}

// reparse reads the statement i again from its text, to know where the parts of
// it are; nil when it does not read as one statement.
func (p *blockPlan) reparse(i int) *reStmt {
	_, body, _ := blockSplit(p.stext(i))
	return reparseBlockStmt(body, p.stmts[i].Kind == "subgraph")
}

func reparseBlockStmt(body string, header bool) *reStmt {
	const prefix = "block-beta\n"
	text := prefix + body + "\n"
	if header {
		text = prefix + body + "\nA\nend\n"
	}
	f := newFrame(text)
	ps := newBlockParser(string(f.text.b))
	if !ps.parseHeader() {
		return nil
	}
	kids := ps.parseDocument()
	if len(kids) == 0 || kids[0].kind == "raw" {
		return nil
	}
	return &reStmt{st: kids[0], f: f, body: body, skip: len(prefix)}
}

// at is the offset in the body of an offset in the lexed text.
func (r *reStmt) at(i int) int {
	if i >= len(r.f.text.o) {
		return len(r.body)
	}
	return min(max(r.f.text.o[i]-r.skip, 0), len(r.body))
}

// end is the offset in the body after the character before lexed offset i.
func (r *reStmt) end(i int) int {
	if i <= 0 {
		return 0
	}
	return min(max(r.f.text.o[min(i, len(r.f.text.o))-1]+1-r.skip, 0), len(r.body))
}

func (r *reStmt) tokSpan(t token) (int, int) { return r.at(t.start), r.end(t.end) }

// nodeEnd is where a node's text ends in the body: after its closer, its size, or its id.
func (r *reStmt) nodeEnd(n *bNode) int {
	e := n.id.end
	if n.close.kind != 0 {
		e = n.close.end
		if n.arrow && len(n.dirs) > 0 {
			// the closer token takes the white space after the `)`
			e = r.trimTokEnd(n.close)
		}
	}
	if n.size.kind != 0 {
		e = n.size.end
	}
	return r.end(e)
}

// trimTokEnd is the lexed end of a token less the white space the lexer took
// into it.
func (r *reStmt) trimTokEnd(t token) int {
	e := t.end
	text := string(r.f.text.b)
	for e > t.start && isJSSpace(rune(text[e-1])) {
		e--
	}
	return e
}

func (p *blockPlan) dirty(i int, byRefs bool) bool { return byRefs }

func (p *blockPlan) keep(i int) {}

// drop is the replacement of a statement that goes. A statement that ends its
// line keeps the line break when a statement before it on its line stays, so the
// next line does not run on; when every statement of the line goes, so does the line.
func (p *blockPlan) drop(i int) string {
	indent, _, term := blockSplit(p.stext(i))
	if !strings.ContainsAny(term, "\r\n") {
		// The first statement of a line with more on it hands its indentation on:
		// what follows already has the space between them.
		if i+1 < len(p.stmts) && indent != "" && (p.stmts[i].Start == 0 || p.text[p.stmts[i].Start-1] == '\n') && !p.goes(i+1) {
			next := p.stext(i + 1)
			lead := len(next) - len(strings.TrimLeft(next, " \t"))
			if lead > 0 && lead <= len(indent) && next[lead:] != "" && next[lead] != '\n' && next[lead] != '\r' {
				return indent[:len(indent)-lead]
			}
		}
		return ""
	}
	for j := i - 1; j >= 0; j-- {
		st := p.stmts[j]
		if st.Kind == kindBlank || st.Kind == kindComment || st.Kind == kindGlimmer {
			break
		}
		if _, _, t := blockSplit(p.stext(j)); strings.ContainsAny(t, "\r\n") {
			break // the line before
		}
		if !p.goes(j) {
			return p.nl
		}
	}
	return ""
}

// goes reports whether statement i is written as nothing.
func (p *blockPlan) goes(i int) bool {
	if v, ok := p.gone[i]; ok {
		return v
	}
	p.gone[i] = false // (a statement does not depend on itself)
	byRefs := false
	for _, r := range p.stmts[i].Refs {
		if p.w.changed[r] {
			byRefs = true
		}
	}
	v := byRefs && strings.TrimSpace(p.restate(i)) == ""
	p.gone[i] = v
	return v
}

// wrap puts a new body between the indentation and the terminator of a statement.
func (p *blockPlan) wrap(i int, body string) string {
	indent, _, term := blockSplit(p.stext(i))
	return indent + strings.ReplaceAll(body, "\n", p.nl) + term
}

func (p *blockPlan) restate(i int) string {
	st := p.stmts[i]
	switch st.Kind {
	case "node", "edge":
		return p.restateNodes(i)
	case "space":
		return p.restateSpace(i)
	case "columns":
		return p.restateColumns(i)
	case "classDef":
		return p.restateClassDef(i)
	case "class":
		return p.restateClass(i)
	case "style":
		return p.restateStyle(i)
	case "subgraph":
		return p.restateHeader(i)
	case "subgraph-end":
		for _, r := range st.Refs {
			if id, ok := strings.CutPrefix(r.Elem, "group:"); ok && p.cg[id] == nil {
				return p.drop(i)
			}
		}
	}
	return p.stext(i)
}

// patch applies edits to a body. The edits must not overlap.
func patchBody(body string, edits []edit) string {
	sort.SliceStable(edits, func(i, j int) bool {
		if edits[i].from != edits[j].from {
			return edits[i].from < edits[j].from
		}
		return edits[i].to < edits[j].to
	})
	var b strings.Builder
	pos := 0
	for _, e := range edits {
		b.WriteString(body[pos:e.from])
		b.WriteString(e.repl)
		pos = e.to
	}
	b.WriteString(body[pos:])
	return b.String()
}

// mentionOwns reports whether statement i is the one that sets facet part of elem.
func (p *blockPlan) mentionOwns(i int, elem, part string) bool {
	for _, r := range p.stmts[i].Refs {
		if r.Elem == elem && r.Part == part {
			return true
		}
	}
	return false
}

// nodeEdits are the edits that bring the mention n of node m, in statement i, in
// line with the model.
func (p *blockPlan) nodeEdits(i int, rs *reStmt, n *bNode, m *diagram.Node, inEdge bool) []edit {
	elem := "node:" + m.ID
	var edits []edit
	idEnd := rs.end(n.id.end)
	hasShape := n.open.kind != 0
	haveShape := blockShape(n.typeStr())
	haveLabel := decodeEntities(n.id.text)
	if n.str.kind != 0 {
		haveLabel = decodeEntities(n.str.text)
	}
	haveDirs := make([]string, len(n.dirs))
	for k, t := range n.dirs {
		haveDirs[k] = strings.TrimSpace(t.text)
	}
	wantShape := blockEffShape(m)
	wantLabel := blockLabelOf(m)
	label := p.mentionOwns(i, elem, "label") && wantLabel != haveLabel
	shape := p.mentionOwns(i, elem, "shape") && wantShape != haveShape
	dirs := p.mentionOwns(i, elem, "dirs") && wantShape == diagram.ShapeBlockArrow && strings.Join(blockDirsOf(m.Block), ",") != strings.Join(haveDirs, ",")
	switch {
	case shape || dirs || label && !hasShape:
		from, to := idEnd, idEnd
		if hasShape {
			from = rs.at(n.open.start)
			to = rs.end(n.close.end)
			if n.arrow {
				to = rs.end(rs.trimTokEnd(n.close))
			}
		}
		src := ""
		if wantShape != "" {
			src = blockShapeSrc(wantShape, wantLabel, blockDirsOf(m.Block))
		}
		edits = append(edits, edit{from, to, src})
	case label:
		a, b := rs.tokSpan(n.str)
		edits = append(edits, edit{a, b, strings.ReplaceAll(wantLabel, `"`, "#quot;")})
	}
	if !inEdge && p.mentionOwns(i, elem, "span") {
		want := blockSpanOf(m.Block)
		have := 1
		if n.size.kind != 0 {
			have, _ = numOf(n.size)
		}
		if want != have {
			switch {
			case n.size.kind != 0 && want <= 1:
				a, b := rs.tokSpan(n.size)
				edits = append(edits, edit{a, b, ""})
			case n.size.kind != 0:
				a, b := rs.tokSpan(n.size)
				edits = append(edits, edit{a, b, ":" + strconv.Itoa(want)})
			case want > 1:
				at := rs.nodeEnd(n)
				if k := len(edits) - 1; k >= 0 && edits[k].to == at {
					// the shape is being written: the span goes after it
					edits[k].repl += ":" + strconv.Itoa(want)
				} else {
					edits = append(edits, edit{at, at, ":" + strconv.Itoa(want)})
				}
			}
		}
	}
	return edits
}

// restateNodes restates a node statement, or an edge statement, from the model.
func (p *blockPlan) restateNodes(i int) string {
	rs := p.reparse(i)
	if rs == nil {
		return p.stext(i)
	}
	st := rs.st
	if st.kind != "node" && st.kind != "edge" {
		return p.stext(i)
	}
	indent, body, term := blockSplit(p.stext(i))
	inEdge := len(st.links) > 0
	nodes := make([]*diagram.Node, len(st.nodes))
	alive := make([]bool, len(st.nodes))
	for k := range st.nodes {
		id := decodeEntities(st.nodes[k].id.text)
		nodes[k] = p.cn[id]
		alive[k] = nodes[k] != nil
		if g := p.cg[id]; g != nil {
			alive[k] = true // an edge to a nested block
		}
	}
	var edits []edit
	// The edge of the statement: its key is in the refs.
	var edge *diagram.Edge
	for _, r := range p.stmts[i].Refs {
		if k, ok := strings.CutPrefix(r.Elem, "edge:"); ok {
			edge = p.ce[k]
		}
	}
	keepEdge := inEdge && len(st.nodes) == 2 && alive[0] && alive[1] && edge != nil
	if inEdge && len(st.nodes) == 2 && edge == nil && alive[0] && alive[1] && !p.hadEdge(i) {
		keepEdge = true // an edge the model never held (a hidden end): the text keeps it
	}
	span := func(k int) (int, int) {
		n := &st.nodes[k]
		return rs.at(n.id.start), rs.nodeEnd(n)
	}
	switch {
	case !inEdge:
		if !alive[0] {
			return p.drop(i)
		}
	case !alive[0] && !alive[1]:
		return p.drop(i)
	case !keepEdge:
		// Only some of what the statement said is left: the nodes that are, side by side.
		l := st.links[0]
		lb := rs.end(rs.trimTokEnd(l.link))
		a0, a1 := span(0)
		b0, b1 := span(1)
		switch {
		case alive[0] && alive[1]:
			sep := ""
			if lb < len(body) && !isJSSpace(rune(body[lb])) {
				sep = " "
			}
			edits = append(edits, edit{a1, lb, sep})
		case alive[0]:
			edits = append(edits, edit{a1, b1, ""})
		default:
			edits = append(edits, edit{a0, b0, ""})
		}
	}
	if keepEdge && edge != nil {
		l := st.links[0]
		la := rs.at(l.link.start)
		if l.start.kind != 0 {
			la = rs.at(l.start.start)
		}
		lb := rs.end(rs.trimTokEnd(l.link))
		ek := "edge:" + edge.Key
		haveLabel := ""
		if l.labelled {
			haveLabel = decodeEntities(l.str.text)
		}
		changed := (p.mentionOwns(i, ek, "label") && haveLabel != edge.Label.Raw) || (p.mentionOwns(i, ek, "line") && p.linkChanged(edge, strings.TrimSpace(l.link.text), l))
		if changed {
			src := blockLinkSrc(edge)
			if edge.Label.Raw != "" {
				start, end := blockLinkParts(edge)
				src = start + " " + blockQuote(edge.Label.Raw) + " " + end
			}
			edits = append(edits, edit{la, lb, src})
		}
	}
	for k := range st.nodes {
		if !alive[k] || nodes[k] == nil {
			continue
		}
		edits = append(edits, p.nodeEdits(i, rs, &st.nodes[k], nodes[k], inEdge)...)
	}
	if len(edits) == 0 {
		return p.stext(i)
	}
	return indent + strings.ReplaceAll(patchBody(body, edits), "\n", p.nl) + term
}

// hadEdge reports whether the statement named an edge of the document as it was.
func (p *blockPlan) hadEdge(i int) bool {
	for _, r := range p.stmts[i].Refs {
		if strings.HasPrefix(r.Elem, "edge:") {
			return true
		}
	}
	return false
}

// linkChanged reports whether the link of an edge, as the statement spells it, is
// not the link the model says. The database reads it from the last piece of a link
// with a label (see blockLinkParts), and so does this.
func (p *blockPlan) linkChanged(e *diagram.Edge, tok string, l bLink) bool {
	have := &diagram.Edge{}
	have.Line, have.FromMarker, have.ToMarker, have.MinLen = linkOf(tok)
	return blockLinkSrc(have) != blockLinkSrc(e)
}

// linkOf reads a link token: its stroke, its heads and its length.
func linkOf(tok string) (line diagram.LineKind, from, to diagram.Marker, minLen int) {
	switch {
	case strings.Contains(tok, "=="):
		line = diagram.LineThick
	case strings.Contains(tok, ".-"), strings.HasPrefix(strings.TrimPrefix(tok, "<"), "-."):
		line = diagram.LineDotted
	}
	marker := func(c byte, point byte) diagram.Marker {
		switch c {
		case 'x':
			return diagram.MarkerCross
		case 'o':
			return diagram.MarkerCircle
		case point:
			return diagram.MarkerArrow
		}
		return diagram.MarkerNone
	}
	if tok != "" {
		from = marker(tok[0], '<')
		to = marker(tok[len(tok)-1], '>')
	}
	return line, from, to, linkLength(tok)
}

func (p *blockPlan) restateSpace(i int) string {
	for _, r := range p.stmts[i].Refs {
		if id, ok := strings.CutPrefix(r.Elem, "node:"); ok && r.Part == "decl" {
			n := p.cn[id]
			if n == nil || n.Block == nil || !n.Block.Space {
				return p.drop(i)
			}
			return p.wrap(i, blockNodeSrc(n, true))
		}
	}
	return p.stext(i)
}

func (p *blockPlan) restateColumns(i int) string {
	for _, r := range p.stmts[i].Refs {
		if r.Part != "columns" {
			continue
		}
		want := 0
		if r.Elem == "doc" {
			if p.d.Graph != nil && p.d.Graph.Block != nil {
				want = p.d.Graph.Block.Columns
			}
		} else if g := p.cg[strings.TrimPrefix(r.Elem, "group:")]; g != nil && g.Block != nil {
			want = g.Block.Columns
		}
		if want == 0 {
			return p.drop(i)
		}
		rs := p.reparse(i)
		if rs == nil || rs.st.kind != "columns" {
			return p.wrap(i, blockColumnsSrc(want))
		}
		// keep the white space between the word and its value
		_, body, _ := blockSplit(p.stext(i))
		w := len("columns")
		return p.wrap(i, body[:w]+body[w:w+len(body[w:])-len(strings.TrimLeft(body[w:], " \t\r\n\v\f"))]+strings.TrimPrefix(blockColumnsSrc(want), "columns "))
	}
	return p.stext(i)
}

// classDefStyle is the style the document gives a class name.
func (p *blockPlan) classDefStyle(name string) (string, bool) {
	c := p.d.Classes[name]
	if c == nil {
		return "", false
	}
	return blockStyleSrc(c.Style.Decls), true
}

func (p *blockPlan) restateClassDef(i int) string {
	for _, r := range p.stmts[i].Refs {
		name, ok := strings.CutPrefix(r.Elem, "class:")
		if !ok {
			continue
		}
		style, ok := p.classDefStyle(name)
		if !ok || p.cdFirst[r.Elem] != i {
			// The class is gone, or an earlier statement now says all of it.
			return p.drop(i)
		}
		return p.wrap(i, blockClassDefSrc(name, style))
	}
	return p.stext(i)
}

func (p *blockPlan) restateClass(i int) string {
	rs := p.reparse(i)
	keep := p.classKeep[i]
	if rs == nil || rs.st.kind != "class" || keep == nil {
		return p.stext(i)
	}
	var ids []string
	for _, id := range strings.Split(decodeEntities(rs.st.a.text), ",") {
		if keep[id] {
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		return p.drop(i)
	}
	_, body, _ := blockSplit(p.stext(i))
	a, b := rs.tokSpan(rs.st.a)
	return p.wrap(i, body[:a]+strings.Join(ids, ",")+body[b:])
}

func (p *blockPlan) restateStyle(i int) string {
	for _, r := range p.stmts[i].Refs {
		if r.Part != "style" {
			continue
		}
		var decls []diagram.Decl
		id, group := strings.CutPrefix(r.Elem, "group:")
		if group {
			g := p.cg[id]
			if g == nil {
				return p.drop(i)
			}
			decls = g.Style.Decls
		} else {
			id = strings.TrimPrefix(r.Elem, "node:")
			n := p.cn[id]
			if n == nil {
				return p.drop(i)
			}
			decls = n.Style.Decls
		}
		if len(decls) == 0 {
			return p.drop(i)
		}
		return p.wrap(i, "style "+id+" "+blockStyleSrc(decls))
	}
	return p.stext(i)
}

func (p *blockPlan) restateHeader(i int) string {
	var g *diagram.Group
	for _, r := range p.stmts[i].Refs {
		if id, ok := strings.CutPrefix(r.Elem, "group:"); ok && r.Part == "decl" {
			if g = p.cg[id]; g == nil {
				return p.drop(i)
			}
		}
	}
	if g == nil {
		return p.stext(i)
	}
	if g.Block != nil && g.Block.Anon {
		return p.stext(i) // a block with no id has no label and no span to write
	}
	rs := p.reparse(i)
	if rs == nil || rs.st.kind != "block" || len(rs.st.nodes) != 1 || !rs.st.idBlock {
		return p.stext(i)
	}
	n := &rs.st.nodes[0]
	elem := "group:" + g.ID
	_, body, _ := blockSplit(p.stext(i))
	var edits []edit
	haveLabel := ""
	if n.str.kind != 0 {
		haveLabel = decodeEntities(n.str.text)
	}
	if p.mentionOwns(i, elem, "label") && haveLabel != g.Label.Raw {
		switch {
		case n.str.kind != 0 && g.Label.Raw != "":
			a, b := rs.tokSpan(n.str)
			edits = append(edits, edit{a, b, strings.ReplaceAll(g.Label.Raw, `"`, "#quot;")})
		case n.str.kind != 0:
			edits = append(edits, edit{rs.at(n.open.start), rs.end(n.close.end), ""})
		case g.Label.Raw != "":
			at := rs.end(n.id.end)
			edits = append(edits, edit{at, at, "[" + blockQuote(g.Label.Raw) + "]"})
		}
	}
	if p.mentionOwns(i, elem, "span") {
		want, have := blockSpanOf(g.Block), 1
		if n.size.kind != 0 {
			have, _ = numOf(n.size)
		}
		if want != have {
			switch {
			case n.size.kind != 0 && want <= 1:
				a, b := rs.tokSpan(n.size)
				edits = append(edits, edit{a, b, ""})
			case n.size.kind != 0:
				a, b := rs.tokSpan(n.size)
				edits = append(edits, edit{a, b, ":" + strconv.Itoa(want)})
			case want > 1:
				at := rs.nodeEnd(n)
				edits = append(edits, edit{at, at, ":" + strconv.Itoa(want)})
			}
		}
	}
	if len(edits) == 0 {
		return p.stext(i)
	}
	return p.wrap(i, patchBody(body, edits))
}

// --- additions --------------------------------------------------------------------

// indent is the indentation of the statements of block g: that of the last
// statement already in it, else two spaces beyond its header's, else two spaces.
func (p *blockPlan) indent(g string) string {
	content := func(st diagram.Stmt) bool {
		switch st.Kind {
		case "node", "edge", "space", "columns", "class", "classDef", "style", "subgraph":
			return true
		}
		return false
	}
	for i := len(p.stmts) - 1; i >= 0; i-- {
		// (A statement in the middle of a line has the space between it and the one before.)
		if p.stmts[i].Group == g && content(p.stmts[i]) && (p.stmts[i].Start == 0 || p.text[p.stmts[i].Start-1] == '\n') {
			ind, _, _ := blockSplit(p.stext(i))
			return ind
		}
	}
	if at, ok := p.headAt[g]; ok && g != "" {
		ind, _, _ := blockSplit(p.stext(at))
		return ind + "  "
	}
	return "  "
}

// subtree is a nested block written whole, with the blocks it holds that no
// statement says yet.
func (p *blockPlan) subtree(g *diagram.Group, ind string) string {
	var b strings.Builder
	b.WriteString(ind + blockGroupHeader(g) + p.nl)
	inner := ind + "  "
	empty := true
	if g.Block != nil && g.Block.Columns != 0 {
		b.WriteString(inner + blockColumnsSrc(g.Block.Columns) + p.nl)
		empty = false
	}
	for _, k := range p.tree[g.ID] {
		if s := p.child(k, inner); s != "" {
			b.WriteString(s)
			empty = false
		}
	}
	if empty {
		// The grammar wants a statement in a block.
		b.WriteString(inner + "columns auto" + p.nl)
	}
	b.WriteString(ind + "end" + p.nl)
	return b.String()
}

// child is the text of a block no statement says yet, "" for one that has one.
func (p *blockPlan) child(k diagram.BlockChild, ind string) string {
	if k.Group != nil {
		if _, ok := p.declAt["group:"+k.Group.ID]; ok {
			return ""
		}
		return p.subtree(k.Group, ind)
	}
	if _, ok := p.declAt["node:"+k.Node.ID]; ok {
		return ""
	}
	return ind + blockNodeSrc(k.Node, true) + p.nl
}

func (p *blockPlan) adds() []addition {
	var out []addition
	g := p.d.Graph
	if g == nil {
		return nil
	}
	// The top level's columns come first.
	if cols := 0; g.Block != nil {
		cols = g.Block.Columns
		if cols != 0 && !p.owned[diagram.Ref{Elem: "doc", Part: "columns"}] {
			out = append(out, addition{group: "", verbatim: true, before: p.hdr + 1, text: p.indent("") + blockColumnsSrc(cols) + p.nl})
		}
	}
	// Blocks no statement says, in the place their order gives them.
	var walk func(parent string)
	walk = func(parent string) {
		kids := p.tree[parent]
		for i, k := range kids {
			if k.Group != nil {
				if _, ok := p.declAt["group:"+k.Group.ID]; ok {
					if gr := k.Group; gr.Block != nil && gr.Block.Columns != 0 && !p.owned[diagram.Ref{Elem: "group:" + gr.ID, Part: "columns"}] {
						if at, ok := p.headAt[gr.ID]; ok {
							out = append(out, addition{group: gr.ID, verbatim: true, before: at + 1, text: p.indent(gr.ID) + blockColumnsSrc(gr.Block.Columns) + p.nl})
						}
					}
					walk(k.Group.ID)
					continue
				}
			}
			text := p.child(k, p.indent(parent))
			if text == "" {
				continue
			}
			a := addition{group: parent, verbatim: true, text: text}
			for _, next := range kids[i+1:] {
				if at, ok := p.declAt[map[bool]string{true: "group:", false: "node:"}[next.Group != nil]+next.ID()]; ok {
					a.before = at
					break
				}
			}
			out = append(out, a)
		}
	}
	walk("")
	// Edges, classes and styles after the blocks they name.
	for _, e := range g.Edges {
		if e.Key != "" {
			if _, ok := p.declAt["edge:"+e.Key]; ok {
				continue
			}
		}
		out = append(out, addition{verbatim: true, text: p.indent("") + blockEdgeSrc(e) + p.nl})
	}
	for _, name := range p.d.ClassOrder {
		if _, ok := p.cdFirst["class:"+name]; ok {
			continue
		}
		if style, ok := p.classDefStyle(name); ok {
			out = append(out, addition{verbatim: true, text: p.indent("") + blockClassDefSrc(name, style) + p.nl})
		}
	}
	for _, l := range p.classLeft {
		id := strings.TrimPrefix(strings.TrimPrefix(l.elem, "node:"), "group:")
		if gr := p.cg[id]; gr != nil && gr.Block != nil && gr.Block.Anon {
			continue
		}
		out = append(out, addition{verbatim: true, text: p.indent("") + "class " + id + " " + l.name + p.nl})
	}
	styled := func(elem, id string, decls []diagram.Decl) {
		if len(decls) > 0 && !p.owned[diagram.Ref{Elem: elem, Part: "style"}] {
			out = append(out, addition{verbatim: true, text: p.indent("") + "style " + id + " " + blockStyleSrc(decls) + p.nl})
		}
	}
	for _, n := range g.Nodes {
		if n.Block == nil || !n.Block.Space {
			styled("node:"+n.ID, n.ID, n.Style.Decls)
		}
	}
	for _, gr := range g.Groups {
		if gr.Block == nil || !gr.Block.Anon {
			styled("group:"+gr.ID, gr.ID, gr.Style.Decls)
		}
	}
	return out
}
