package mermaid

import (
	"strconv"
	"strings"

	"github.com/ricochet2200/glimmer/diagram"
)

func init() { registerReader(diagram.KindBlock, readBlock) }

// readBlock reads a `block` or `block-beta` document per block.jison and
// blockDB.ts at Mermaid 12.4.1 (the lexer is block_lex.go, the grammar
// block_parse.go).
//
// The model follows the database. A block is a Node (a nested block is a Group
// of role GroupBlock, a `space` a Node whose BlockData.Space is set); every
// block has a place among all the blocks of the text, BlockData.Seq, which is
// the order the database lists them in; an edge is an Edge whose ends are the
// ids of two blocks, nested blocks included. A nested block written `block` with
// no id has the id "block:N", and a space "space:N": neither can be written as
// an id, so no edge can name them.
//
// How the database treats a repeated id is kept to the letter. A block is
// placed where its id is first named, and a later mention changes only its
// label (when the mention gives one that is not the id) and its shape (when it
// gives one); its span, arrow directions and place are those of the first
// mention. `columns` sets the columns of the block it is in, the last one
// counting; `columns auto` and no statement are the same. A style statement
// replaces the block's style, and every class statement adds a class. A repeated
// classDef of one name adds to the class.
//
// What Mermaid rejects, or accepts and ignores or garbles, is a raw statement
// and changes nothing in the model, and the rest still reads:
//   - a statement the grammar does not accept (a label that is not quoted or is
//     empty, a link label that is empty, a span after the second node of an edge,
//     `accTitle`, `accDescr`, `title`, `direction`, a `classDef` named DEFAULT,
//     a stray `end`, a block with no `end`: its header is raw and the lines after
//     it are read as the statements of the block around it);
//   - a `style` of an id no block has, or of two ids, which fails in the
//     database;
//   - what the database accepts and makes nothing of: `columns 0`, a span or a
//     `space` of 0 or of more than 1000, a `class` with no name or for ids that
//     are all unknown, a `style` with no declarations, a chain of three or more
//     blocks (`A --> B --> C` gives a block with no id), a nested block that
//     reuses the id of another block, an edge in the header of a nested block, a
//     block arrow or a label given to a nested block's id again;
//   - a mention of an id that an earlier `class` statement named before it was
//     declared, or whose list had a space after a comma (`class A, B x`): the
//     database makes a hidden block of such an id, and the block declared after
//     it is never drawn.
//
// Settings: `block.padding` of the front matter or an init directive.
func readBlock(f *frame, d *diagram.Doc) []core {
	d.Graph = &diagram.GraphData{}
	t := string(f.text.b)
	p := newBlockParser(t)
	if !p.parseHeader() {
		if body := f.bodyCore(); body != nil {
			return []core{*body}
		}
		return nil
	}
	kids := p.parseDocument()
	rd := &blockReader{f: f, d: d, p: p, text: t, entries: map[string]*blockEntry{}, classCSS: map[string]string{}, classAt: map[string][]int{}}
	rd.add(bItem{c: core{kind: "header"}, s: p.header.start, e: p.header.end})
	rd.scope(kids, nil)
	rd.settings()
	return rd.finish()
}

// bItem is a statement the reader produced, with its span in the lexed text.
type bItem struct {
	c    core
	s, e int
}

// blockEntry is what the database holds for an id: a block, or the hidden block
// a `class` statement makes of an id it does not know.
type blockEntry struct {
	node    *diagram.Node
	group   *diagram.Group
	phantom bool
}

type blockReader struct {
	f    *frame
	d    *diagram.Doc
	p    *blockParser
	text string

	items []bItem
	// cur is the id of the block being read, "" at the top level.
	cur     string
	entries map[string]*blockEntry
	seq     int
	anon    int
	spaces  int
	// columnsAt is the item of the latest `columns` statement of each block ("" is
	// the top level), so an earlier one gives up its refs.
	columnsAt map[string]int
	// labelAt, shapeAt and styleAt are the items that last set that facet of a
	// block, classAt the items of the classDef statements of a name.
	labelAt, shapeAt, styleAt map[string]int
	classAt                   map[string][]int
	classCSS                  map[string]string
	// headAt is the item of the header of each nested block. hid counts the blocks
	// being read that the database keeps out of the drawing.
	headAt map[string]int
	hid    int
}

func (r *blockReader) add(it bItem) int {
	if it.c.kind != "subgraph-end" {
		it.c.group = r.cur
	}
	r.items = append(r.items, it)
	return len(r.items) - 1
}

// trimEnd is where a token's text ends before the white space the lexer took
// into it.
func (r *blockReader) trimEnd(s, e int) int {
	for e > s {
		c, n := lastRune(r.text[:e])
		if !isJSSpace(c) {
			break
		}
		e -= n
	}
	return e
}

// raw makes a raw statement of the lexed span s to e, where e is the end of a line.
func (r *blockReader) raw(s, e int) int {
	return r.add(bItem{c: core{kind: kindRaw}, s: s, e: e})
}

// rawStmt makes a raw statement of st, which the parser read but whose meaning
// the database rejects or ignores. It spans the statement and no more: what
// follows it on its line is read as statements of its own.
func (r *blockReader) rawStmt(st *bStmt) {
	e := st.e
	if st.kind != "raw" {
		e = r.trimEnd(st.s, e)
	}
	r.raw(st.s, e)
}

func numOf(t token) (int, bool) {
	n, err := strconv.Atoi(strings.TrimSpace(t.text))
	if err != nil {
		return 0, false
	}
	return n, true
}

// maxSpan is the widest span, and the longest `space`, the reader keeps: past it
// the database holds a block whose layout has no use.
const maxSpan = 1000

// blockShape is the model's shape of a database node type, from the delimiters
// the shape was written with; "" for no shape and for the delimiters the
// database has no type for.
func blockShape(typeStr string) diagram.Shape {
	switch typeStr {
	case "[]":
		return diagram.ShapeRect
	case "()":
		return diagram.ShapeRound
	case "(())":
		return diagram.ShapeCircle
	case ">]":
		return diagram.ShapeAsymmetric
	case "{}":
		return diagram.ShapeDiamond
	case "{{}}":
		return diagram.ShapeHexagon
	case "([])":
		return diagram.ShapeStadium
	case "[[]]":
		return diagram.ShapeSubroutine
	case "[()]":
		return diagram.ShapeCylinder
	case "((()))":
		return diagram.ShapeDoubleCircle
	case "[//]":
		return diagram.ShapeLeanRight
	case `[\\]`:
		return diagram.ShapeLeanLeft
	case `[/\]`:
		return diagram.ShapeTrapezoid
	case `[\/]`:
		return diagram.ShapeTrapezoidAlt
	case "<[]>":
		return diagram.ShapeBlockArrow
	}
	return ""
}

func (r *blockReader) nextSeq() int { r.seq++; return r.seq }

// scope reads the statements of one block: parent is nil at the top level.
func (r *blockReader) scope(kids []*bStmt, parent *diagram.Group) {
	pid := ""
	if parent != nil {
		pid = parent.ID
	}
	outer := r.cur
	r.cur = pid
	defer func() { r.cur = outer }()
	for _, st := range kids {
		switch st.kind {
		case "raw":
			r.rawStmt(st)
		case "columns":
			r.columns(st, parent)
		case "space":
			r.space(st, pid)
		case "classDef":
			r.classDef(st)
		case "class":
			r.classStmt(st)
		case "style":
			r.styleStmt(st)
		case "node", "edge":
			r.nodeStmt(st, pid)
		case "block":
			r.block(st, parent)
		}
	}
}

// columns reads a `columns` statement.
func (r *blockReader) columns(st *bStmt, parent *diagram.Group) {
	n, ok := numOf(st.num)
	if !ok || n == 0 || n > maxSpan || n < -1 || r.hid > 0 {
		r.rawStmt(st)
		return
	}
	pid, ref := "", diagram.Ref{Elem: "doc", Part: "columns"}
	if parent != nil {
		pid, ref = parent.ID, diagram.Ref{Elem: "group:" + parent.ID, Part: "columns"}
	}
	if r.columnsAt == nil {
		r.columnsAt = map[string]int{}
	}
	if prev, again := r.columnsAt[pid]; again {
		r.items[prev].c.refs = nil
	}
	if parent != nil {
		if parent.Block == nil {
			parent.Block = &diagram.BlockData{}
		}
		parent.Block.Columns = n
	} else {
		if r.d.Graph.Block == nil {
			r.d.Graph.Block = &diagram.BlockSettings{}
		}
		r.d.Graph.Block.Columns = n
	}
	r.columnsAt[pid] = r.add(bItem{c: core{kind: "columns", refs: []diagram.Ref{ref}}, s: st.s, e: r.trimEnd(st.s, st.e)})
}

// space reads a `space` statement.
func (r *blockReader) space(st *bStmt, pid string) {
	n, ok := numOf(st.num)
	if !ok || n < 1 || n > maxSpan || r.hid > 0 {
		r.rawStmt(st)
		return
	}
	id := "space:" + strconv.Itoa(r.spaces)
	r.spaces++
	node := &diagram.Node{ID: id, Group: pid, Block: &diagram.BlockData{Space: true, Span: n, Seq: r.nextSeq()}}
	r.d.Graph.Nodes = append(r.d.Graph.Nodes, node)
	r.entries[id] = &blockEntry{node: node}
	e := "node:" + id
	r.add(bItem{c: core{kind: "space", refs: []diagram.Ref{{Elem: e, Part: "decl"}, {Elem: e, Part: "span"}}}, s: st.s, e: r.trimEnd(st.s, st.e)})
}

// classDef reads a `classDef` statement.
func (r *blockReader) classDef(st *bStmt) {
	if st.defaultID {
		r.rawStmt(st)
		return
	}
	name := strings.TrimSpace(st.a.text)
	css := strings.TrimSpace(decodeEntities(st.b.text))
	if r.d.Classes == nil {
		r.d.Classes = map[string]*diagram.ClassDef{}
	}
	if prev, ok := r.classCSS[name]; ok && prev != "" && css != "" {
		css = prev + "," + css
	} else if ok && css == "" {
		css = prev
	}
	r.classCSS[name] = css
	cd := r.d.Classes[name]
	if cd == nil {
		cd = &diagram.ClassDef{Name: name}
		r.d.Classes[name] = cd
		r.d.ClassOrder = append(r.d.ClassOrder, name)
	}
	cd.Style = diagram.ParseStyle(css)
	ref := diagram.Ref{Elem: "class:" + name, Part: "style"}
	r.classAt[name] = append(r.classAt[name], r.add(bItem{c: core{kind: "classDef", refs: []diagram.Ref{ref}}, s: st.s, e: r.trimEnd(st.s, st.e)}))
}

// target is what an id names, for a class or style statement: a node or a
// nested block.
func (r *blockReader) target(id string) (elem string, classes *[]string, style *diagram.Style, ok bool) {
	e := r.entries[id]
	switch {
	case e == nil || e.phantom:
		return "", nil, nil, false
	case e.group != nil:
		return "group:" + e.group.ID, &e.group.Classes, &e.group.Style, true
	}
	return "node:" + e.node.ID, &e.node.Classes, &e.node.Style, true
}

// classStmt reads a `class` statement. Its ids are split at the commas only:
// an id after a comma and a space does not match, and the database makes a
// hidden block of it, replacing any block it had.
func (r *blockReader) classStmt(st *bStmt) {
	name := strings.TrimSpace(decodeEntities(st.b.text))
	var refs []diagram.Ref
	applied := false
	for _, id := range strings.Split(decodeEntities(st.a.text), ",") {
		elem, classes, _, ok := r.target(id)
		if !ok {
			if r.entries[id] == nil {
				r.entries[strings.TrimSpace(id)] = &blockEntry{phantom: true}
			}
			continue
		}
		if name == "" {
			continue
		}
		applied = true
		*classes = append(*classes, name)
		refs = append(refs, diagram.Ref{Elem: elem, Part: "classes"})
	}
	if !applied {
		r.rawStmt(st)
		return
	}
	r.add(bItem{c: core{kind: "class", refs: refs}, s: st.s, e: r.trimEnd(st.s, st.e)})
}

// styleStmt reads a `style` statement.
func (r *blockReader) styleStmt(st *bStmt) {
	id := strings.TrimSpace(decodeEntities(st.a.text))
	data := strings.TrimSpace(decodeEntities(st.b.text))
	elem, _, style, ok := r.target(id)
	if !ok || data == "" {
		r.rawStmt(st)
		return
	}
	if r.styleAt == nil {
		r.styleAt = map[string]int{}
	}
	if prev, again := r.styleAt[elem]; again {
		r.items[prev].c.refs = nil
	}
	*style = diagram.ParseStyle(data)
	r.styleAt[elem] = r.add(bItem{c: core{kind: "style", refs: []diagram.Ref{{Elem: elem, Part: "style"}}}, s: st.s, e: r.trimEnd(st.s, st.e)})
}

// labelOf is the label a node mention gives: its string, or "" when there is none.
func labelOf(n *bNode) string { return decodeEntities(n.str.text) }

// mentionOK reports whether the database does something visible with a mention
// of a block: a mention of a hidden block, or one that would turn a nested
// block into a node, does not.
func (r *blockReader) mentionOK(n *bNode, st *bStmt) bool {
	id := decodeEntities(n.id.text)
	e := r.entries[id]
	switch {
	case e == nil:
		return n.size.kind == 0 || len(st.links) > 0 || spanOK(n.size)
	case e.phantom:
		return true // hidden: the mention does nothing, and the others in the statement still count
	case e.group != nil:
		return n.open.kind == 0
	}
	return true
}

func spanOK(t token) bool {
	n, ok := numOf(t)
	return ok && n >= 1 && n <= maxSpan
}

// nodeStmt reads a node or an edge.
func (r *blockReader) nodeStmt(st *bStmt, pid string) {
	if len(st.nodes) > 2 {
		r.rawStmt(st)
		return
	}
	for i := range st.nodes {
		if !r.mentionOK(&st.nodes[i], st) {
			r.rawStmt(st)
			return
		}
	}
	var refs []diagram.Ref
	var ids []string
	hidden, shown := 0, 0
	for i := range st.nodes {
		n := &st.nodes[i]
		id := decodeEntities(n.id.text)
		ids = append(ids, id)
		if r.hid > 0 && r.entries[id] == nil {
			r.entries[id] = &blockEntry{phantom: true}
		}
		if e := r.entries[id]; e != nil && e.phantom {
			hidden++
			continue
		}
		shown++
		refs = append(refs, r.mention(n, pid, len(st.links) > 0)...)
	}
	if shown == 0 {
		// Every block it names is hidden: the database does nothing with it.
		r.rawStmt(st)
		return
	}
	it := r.add(bItem{c: core{kind: st.kind}, s: st.s, e: r.trimEnd(st.s, st.e)})
	for _, ref := range refs {
		r.noteRef(ref, it)
	}
	r.items[it].c.refs = refs
	if len(st.links) == 1 && hidden == 0 {
		e := r.edge(&st.links[0], ids[0], ids[1])
		key := "edge:" + e.Key
		r.items[it].c.refs = append(r.items[it].c.refs, diagram.Ref{Elem: key, Part: "decl"}, diagram.Ref{Elem: key, Part: "label"}, diagram.Ref{Elem: key, Part: "line"})
	}
}

// noteRef takes a facet away from the statement that set it before, when item it
// sets it now.
func (r *blockReader) noteRef(ref diagram.Ref, it int) {
	var at map[string]int
	switch ref.Part {
	case "label":
		if r.labelAt == nil {
			r.labelAt = map[string]int{}
		}
		at = r.labelAt
	case "shape":
		if r.shapeAt == nil {
			r.shapeAt = map[string]int{}
		}
		at = r.shapeAt
	default:
		return
	}
	if prev, ok := at[ref.Elem]; ok && prev != it {
		keep := r.items[prev].c.refs[:0:0]
		for _, x := range r.items[prev].c.refs {
			if x != ref {
				keep = append(keep, x)
			}
		}
		r.items[prev].c.refs = keep
	}
	at[ref.Elem] = it
}

// mention applies a node mention to the model and returns the facets the
// mention sets.
func (r *blockReader) mention(n *bNode, pid string, inEdge bool) []diagram.Ref {
	id := decodeEntities(n.id.text)
	label := labelOf(n)
	shape := blockShape(n.typeStr())
	e := r.entries[id]
	if e != nil && e.group != nil {
		return []diagram.Ref{{Elem: "group:" + id, Part: "decl"}}
	}
	elem := "node:" + id
	refs := []diagram.Ref{{Elem: elem, Part: "decl"}}
	if e == nil {
		node := &diagram.Node{ID: id, Label: diagram.Text{Raw: id}, Group: pid, Shape: shape, Block: &diagram.BlockData{Seq: r.nextSeq()}}
		if n.str.kind != 0 {
			node.Label.Raw = label
		}
		if n.size.kind != 0 && !inEdge {
			node.Block.Span, _ = numOf(n.size)
		}
		for _, dr := range n.dirs {
			node.Block.Dirs = append(node.Block.Dirs, strings.TrimSpace(dr.text))
		}
		r.d.Graph.Nodes = append(r.d.Graph.Nodes, node)
		r.entries[id] = &blockEntry{node: node}
		refs = append(refs, diagram.Ref{Elem: elem, Part: "label"}, diagram.Ref{Elem: elem, Part: "shape"}, diagram.Ref{Elem: elem, Part: "dirs"})
		if !inEdge {
			// A node an edge names has no span: the database drops it.
			refs = append(refs, diagram.Ref{Elem: elem, Part: "span"})
		}
		return refs
	}
	node := e.node
	if n.str.kind != 0 && label != id {
		node.Label.Raw = label
		refs = append(refs, diagram.Ref{Elem: elem, Part: "label"})
	}
	if shape != "" {
		node.Shape = shape
		refs = append(refs, diagram.Ref{Elem: elem, Part: "shape"})
	}
	return refs
}

// edge adds the edge of a link.
func (r *blockReader) edge(l *bLink, from, to string) *diagram.Edge {
	tok := strings.TrimSpace(l.link.text)
	e := &diagram.Edge{Key: "e" + strconv.Itoa(len(r.d.Graph.Edges)), From: from, To: to}
	if l.labelled {
		e.Label = diagram.Text{Raw: decodeEntities(l.str.text)}
	}
	switch {
	case strings.Contains(tok, "=="):
		e.Line = diagram.LineThick
	case strings.Contains(tok, ".-"):
		e.Line = diagram.LineDotted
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
		e.FromMarker = marker(tok[0], '<')
		e.ToMarker = marker(tok[len(tok)-1], '>')
	}
	e.MinLen = linkLength(tok)
	r.d.Graph.Edges = append(r.d.Graph.Edges, e)
	return e
}

// linkLength is the number of line characters a link has beyond the first, the
// way the model counts a longer link: `-->` and `---` are 1, `--->` and `----`
// are 2, and `-..->` has two dots.
func linkLength(tok string) int {
	body := strings.TrimPrefix(tok, "<")
	headed := false
	if n := len(body); n > 0 && strings.IndexByte(">xo", body[n-1]) >= 0 {
		body, headed = body[:n-1], true
	}
	if dots := strings.Count(body, "."); dots > 0 {
		return dots
	}
	n := len(body) - 1
	if !headed {
		n--
	}
	return max(n, 1)
}

// block reads a nested block with its statements.
func (r *blockReader) block(st *bStmt, parent *diagram.Group) {
	pid := ""
	if parent != nil {
		pid = parent.ID
	}
	var head *bNode
	if st.idBlock {
		head = &st.nodes[0]
	}
	id, anon := "", true
	if head != nil {
		id, anon = decodeEntities(head.id.text), false
	}
	if r.hid > 0 || head != nil && r.entries[id] != nil {
		r.hiddenBlock(st, parent, head, id)
		return
	}
	bad := len(st.links) > 0 || len(st.nodes) > 1 || len(st.kids) == 0
	if head != nil && head.size.kind != 0 && !spanOK(head.size) {
		bad = true
	}
	if bad {
		// A header the database garbles: it is raw, and what the block holds is read as
		// part of the block around it.
		r.raw(st.s, r.trimEnd(st.s, st.e))
		r.scope(st.kids, parent)
		r.raw(st.end.start, st.end.start+len("end"))
		return
	}
	if anon {
		id = "block:" + strconv.Itoa(r.anon)
		r.anon++
	}
	g := &diagram.Group{ID: id, Parent: pid, Role: diagram.GroupBlock, Block: &diagram.BlockData{Anon: anon, Seq: r.nextSeq()}}
	if head != nil {
		if head.str.kind != 0 {
			g.Label = diagram.Text{Raw: labelOf(head)}
		}
		if head.size.kind != 0 {
			g.Block.Span, _ = numOf(head.size)
		}
	}
	r.d.Graph.Groups = append(r.d.Graph.Groups, g)
	r.entries[id] = &blockEntry{group: g}
	e := "group:" + id
	hs, he := st.s, st.e
	if st.idBlock {
		he = max(he, st.nodes[0].id.end)
	}
	if r.headAt == nil {
		r.headAt = map[string]int{}
	}
	r.headAt[id] = r.add(bItem{c: core{kind: "subgraph", group: pid, refs: []diagram.Ref{{Elem: e, Part: "decl"}, {Elem: e, Part: "label"}, {Elem: e, Part: "span"}}}, s: hs, e: r.trimEnd(hs, he)})
	r.scope(st.kids, g)
	// The `end` is the word; the white space the lexer took after it belongs to what follows.
	r.add(bItem{c: core{kind: "subgraph-end", group: id, refs: []diagram.Ref{{Elem: e, Part: "end"}}}, s: st.end.start, e: st.end.start + len("end")})
}

// hiddenBlock reads a nested block the database does not draw: one that reuses
// an id (the database keeps the first block of an id), or any block inside such a
// block. Its header and its `end` are raw, and what it holds still acts on the
// blocks that are drawn: a style, a class, a label that is given again, an edge
// between two of them. A block of a new id inside it is hidden too. A node of the
// id becomes a nested block, empty, where the node was, and the label the second
// header gives (none is an empty label) replaces the label of the first block.
func (r *blockReader) hiddenBlock(st *bStmt, parent *diagram.Group, head *bNode, id string) {
	if head != nil {
		switch e := r.entries[id]; {
		case e == nil:
			r.entries[id] = &blockEntry{phantom: true}
		case e.node != nil:
			r.becomeBlock(e, head)
		case e.group != nil:
			label := ""
			if head.str.kind != 0 {
				label = labelOf(head)
			}
			e.group.Label = diagram.Text{Raw: label}
			if at, ok := r.headAt[id]; ok {
				keep := r.items[at].c.refs[:0:0]
				for _, x := range r.items[at].c.refs {
					if x.Part != "label" {
						keep = append(keep, x)
					}
				}
				r.items[at].c.refs = keep
			}
		}
	}
	at := r.raw(st.s, r.trimEnd(st.s, st.e))
	if head != nil && r.entries[id] != nil && r.entries[id].group != nil {
		// The header is the only statement of a block that became one: it says the block is there.
		r.items[at].c.refs = []diagram.Ref{{Elem: "group:" + id, Part: "decl"}}
	}
	r.hid++
	r.scope(st.kids, parent)
	r.hid--
	r.raw(st.end.start, st.end.start+len("end"))
}

// becomeBlock turns the node an entry holds into a nested block of the same id
// and place, with the label the block header gives (none is an empty label), as
// the database does when a `block:ID` names an id a node has.
func (r *blockReader) becomeBlock(e *blockEntry, head *bNode) {
	n := e.node
	g := &diagram.Group{ID: n.ID, Parent: n.Group, Role: diagram.GroupBlock, Classes: n.Classes, Style: n.Style, Block: &diagram.BlockData{Span: n.Block.Span, Seq: n.Block.Seq}}
	if head.str.kind != 0 {
		g.Label = diagram.Text{Raw: labelOf(head)}
	}
	nodes := r.d.Graph.Nodes[:0]
	for _, x := range r.d.Graph.Nodes {
		if x != n {
			nodes = append(nodes, x)
		}
	}
	r.d.Graph.Nodes = nodes
	r.d.Graph.Groups = append(r.d.Graph.Groups, g)
	e.node, e.group = nil, g
}

// settings reads the options of the `block` section of the configuration.
func (r *blockReader) settings() {
	cfg := cfgMap(frameConfig(r.f, "block"), "block")
	if pad := cfgNum(cfg, "padding"); pad != nil {
		if r.d.Graph.Block == nil {
			r.d.Graph.Block = &diagram.BlockSettings{}
		}
		r.d.Graph.Block.Padding = pad
	}
}

// finish turns the items into cores in source offsets. A statement ends at its
// last token, or at the end of its line when the next statement is on a line
// after it.
func (r *blockReader) finish() []core {
	var cores []core
	for i, it := range r.items {
		next := len(r.text)
		if i+1 < len(r.items) {
			next = r.items[i+1].s
		}
		e := min(it.e, len(r.text))
		hi := min(max(next, e), len(r.text))
		if nl := strings.IndexByte(r.text[e:hi], '\n'); nl >= 0 {
			e += nl + 1
		}
		c := it.c
		c.start = r.srcAt(it.s)
		c.end = r.srcEnd(e)
		cores = append(cores, c)
	}
	return cores
}

func (r *blockReader) srcAt(i int) int {
	if i >= len(r.f.text.o) {
		return len(r.f.src)
	}
	return min(r.f.text.o[i], len(r.f.src))
}

func (r *blockReader) srcEnd(i int) int {
	if i <= 0 {
		return 0
	}
	if i > len(r.f.text.o) {
		i = len(r.f.text.o)
	}
	return min(r.f.text.o[i-1]+1, len(r.f.src))
}
