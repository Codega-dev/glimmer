package mermaid

import (
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/ricochet2200/glimmer/diagram"
)

func init() {
	registerWriter(diagram.KindMindmap, kindWriter{
		facets:    mindFacets,
		plan:      newMindPlan,
		header:    func(*diagram.Doc) string { return "mindmap\n" },
		skeleton:  mindSkeleton,
		signature: mindSignature,
	})
}

// The mindmap writer. A statement is a line (or a few, when a label holds a
// line break): a node, an icon, or a class, and the tree is the order and the
// indentation of the node lines. So an edit that changes the tree moves lines,
// and one that does not changes nothing outside the line it names.
//
// Facets: node:K/label (text and markdown), node:K/shape, node:K/ident (the id
// before the shape, for a node that has a shape), node:K/icon, node:K/classes,
// and doc/tree, the whole shape of the tree, which no statement owns: the plan
// reads it from the statements and the model itself.
//
// What an edit does:
//   - a changed label, shape, id, icon or class list patches that line, and only
//     the part of it that changed (the text between the brackets, the brackets,
//     the id), keeping the indentation, a comment after it, the line break;
//   - a node added to the tree gets a line of its own in the place its parent and
//     siblings give it: after the last line of the subtree before it, indented as
//     the siblings are, or two spaces more than the parent when it is the first;
//   - a node removed (with the edges to it) takes its lines with it, and the lines
//     of its descendants go too, since a node with no path to the root is not
//     drawn and not written;
//   - a branch moved to another parent, or another place among its siblings, moves
//     its lines, each as the line was but for its indentation, which changes only
//     where it must: a node whose indentation already puts it under its new
//     parent keeps it.
//
// The nodes whose lines stay where they are are a heaviest run that keeps its
// order in both the text and the model; the others move. Comments and blank
// lines stay where they are.
//
// What has no spelling in the format is not written: a node's style, link, tooltip and
// position (a mindmap has no statement for them), and a label with a bracket in it
// on a node that has no shape (the node is written with a square bracket instead).

// mindSkeleton is d with every node removed.
func mindSkeleton(d *diagram.Doc) *diagram.Doc {
	return &diagram.Doc{Kind: d.Kind, Graph: &diagram.GraphData{}}
}

// mindShapeOf is the shape a node is written with: the six the grammar has, or
// "" for none. Any other shape reads back as a square.
func mindShapeOf(s diagram.Shape) diagram.Shape {
	switch s {
	case "", diagram.ShapeRound, diagram.ShapeRect, diagram.ShapeCircle, diagram.ShapeMindCloud, diagram.ShapeMindBang, diagram.ShapeHexagon:
		return s
	}
	return diagram.ShapeRect
}

// mindDelims are the brackets a canonical node is written with.
var mindDelims = map[diagram.Shape][2]string{
	diagram.ShapeRect:      {"[", "]"},
	diagram.ShapeRound:     {"(", ")"},
	diagram.ShapeCircle:    {"((", "))"},
	diagram.ShapeMindCloud: {")", "("},
	diagram.ShapeMindBang:  {"))", "(("},
	diagram.ShapeHexagon:   {"{{", "}}"},
}

// --- facets and signature ---------------------------------------------------------

func mindNodeParts(n *diagram.Node) (label, shape, ident, icon, classes string) {
	md := "0"
	if n.Label.Markdown {
		md = "1"
	}
	label = n.Label.Raw + "\x1f" + md
	sh := mindShapeOf(n.Shape)
	shape = string(sh)
	if sh != "" {
		// A node written with a shape and no id has its text for an id.
		ident = n.Label.Raw
		if n.Mind != nil && n.Mind.Ident != "" {
			ident = n.Mind.Ident
		}
	}
	if n.Mind != nil {
		icon = n.Mind.Icon
	}
	classes = strings.Join(n.Classes, " ")
	return
}

// mindTreeString is the reachable tree, one node and its parent per entry, in
// the order the text lists them.
func mindTreeString(g *diagram.GraphData) string {
	if g == nil {
		return ""
	}
	t := diagram.MindTree(g)
	var b strings.Builder
	for _, id := range t.Order {
		b.WriteString(id + ">" + t.Parent[id] + "\x1e")
	}
	return b.String()
}

func mindFacets(d *diagram.Doc) map[diagram.Ref]string {
	f := map[diagram.Ref]string{{Elem: "doc", Part: "tree"}: mindTreeString(d.Graph)}
	if d.Graph == nil {
		return f
	}
	t := diagram.MindTree(d.Graph)
	for _, n := range d.Graph.Nodes {
		if n == nil {
			continue
		}
		if _, in := t.Depth[n.ID]; !in {
			continue // not reachable: not written, so not a facet
		}
		label, shape, ident, icon, classes := mindNodeParts(n)
		e := "node:" + n.ID
		f[diagram.Ref{Elem: e, Part: "label"}] = label
		f[diagram.Ref{Elem: e, Part: "shape"}] = shape
		f[diagram.Ref{Elem: e, Part: "ident"}] = ident
		f[diagram.Ref{Elem: e, Part: "icon"}] = icon
		f[diagram.Ref{Elem: e, Part: "classes"}] = classes
	}
	return f
}

// mindSignature is what a reparse must give back: the tree with each node's
// text, shape, id (when it has a shape), icon and classes, and the number of
// raw statements.
func mindSignature(d *diagram.Doc) []string {
	out := []string{"raw\x1e" + strconv.Itoa(len(d.Raw))}
	if d.Graph == nil {
		return out
	}
	t := diagram.MindTree(d.Graph)
	byID := map[string]*diagram.Node{}
	for _, n := range d.Graph.Nodes {
		if n != nil {
			byID[n.ID] = n
		}
	}
	for _, id := range t.Order {
		label, shape, ident, icon, classes := mindNodeParts(byID[id])
		// A node with no shape has its text for an id.
		out = append(out, strconv.Itoa(t.Depth[id])+"\x1e"+label+"\x1e"+shape+"\x1e"+ident+"\x1e"+icon+"\x1e"+strings.Join(strings.Fields(classes), " "))
	}
	return out
}

// --- spelling -------------------------------------------------------------------

// mindUnquotable are the characters a label cannot hold unquoted: the ones that
// end it.
const mindUnquotable = ")](}"

// mindLabelSrc spells a label for between a node's brackets. prevQuote is how the
// text it replaces was quoted (0, 1 or 2), kept when the new text allows it.
func mindLabelSrc(l diagram.Text, prevQuote int) string {
	raw := l.Raw
	switch {
	case l.Markdown:
		return "\"`" + strings.NewReplacer("`", "'", "\"", "'").Replace(raw) + "`\""
	case raw == "":
		return `" "`
	case prevQuote == 1 || strings.ContainsAny(raw, mindUnquotable+"(\n") || strings.HasPrefix(raw, `"`):
		return `"` + strings.ReplaceAll(raw, `"`, "'") + `"`
	}
	return raw
}

// mindQuoteFor is how a label is quoted after the opening bracket open: as it
// was (prev), but always quoted when the lexer would read the bracket and the
// first character as one token: `(-` is the start of a node with no border, so
// `(-x)` is not a round node holding "-x".
func mindQuoteFor(open string, l diagram.Text, prev int) int {
	if open == "(" && strings.HasPrefix(l.Raw, "-") && !l.Markdown {
		return 1
	}
	return prev
}

// mindBareOK reports whether a label can be a node's whole line: the lexer would
// take nothing in it for a bracket, a comment, a decoration or the keyword, and it
// does not start with the white space that makes an indentation.
func mindBareOK(l diagram.Text) bool {
	raw := l.Raw
	if raw == "" || l.Markdown || strings.ContainsAny(raw, "([)}{\n") {
		return false
	}
	if r, _ := utf8.DecodeRuneInString(raw); isJSSpace(r) {
		return false
	}
	low := strings.ToLower(raw)
	return !strings.HasPrefix(raw, ":::") && !strings.HasPrefix(low, "::icon(") && !strings.HasPrefix(raw, "%%") && !strings.HasPrefix(low, "mindmap")
}

// mindNodeSrc spells a node (no indentation, no line break). A node whose text
// has a bracket in it, or starts with a word the lexer reads as something else,
// cannot be written with no shape; it gets a square bracket.
func mindNodeSrc(shape diagram.Shape, ident string, l diagram.Text, prevQuote int) string {
	shape = mindShapeOf(shape)
	if shape == "" {
		if mindBareOK(l) {
			return l.Raw
		}
		shape = diagram.ShapeRect
	}
	d := mindDelims[shape]
	if ident == l.Raw {
		ident = ""
	}
	return ident + d[0] + mindLabelSrc(l, mindQuoteFor(d[0], l, prevQuote)) + d[1]
}

// --- the plan -------------------------------------------------------------------

type mindGroup struct {
	node  int   // the node statement
	decos []int // the icon and class statements after it, in order
	last  int   // the last statement of the group
	ind   string
	col   int
}

// states of a node under an edit
const (
	mindStable = iota
	mindMoved
	mindRemoved
	mindNew
)

type mindPlan struct {
	w     *writer
	d     *diagram.Doc
	stmts []diagram.Stmt
	text  string
	nl    string

	nodes map[string]*diagram.Node
	grp   map[string]*mindGroup
	// owner is the node of each node, icon and class statement, "" for the rest.
	owner []string
	t1    diagram.MindTreeView
	state map[string]int
	// ind and col are the indentation each node ends with.
	ind map[string]string
	col map[string]int
	// unit is the indentation a child has beyond its parent.
	unit string
}

func newMindPlan(w *writer) kindPlan {
	p := &mindPlan{w: w, d: w.d, stmts: w.src.Stmts, text: w.src.Text, nl: w.nl,
		nodes: map[string]*diagram.Node{}, grp: map[string]*mindGroup{}, state: map[string]int{},
		ind: map[string]string{}, col: map[string]int{}}
	p.owner = make([]string, len(p.stmts))
	if w.d.Graph != nil {
		for _, n := range w.d.Graph.Nodes {
			if n != nil {
				p.nodes[n.ID] = n
			}
		}
		p.t1 = diagram.MindTree(w.d.Graph)
	}
	cur := ""
	for i, st := range p.stmts {
		switch st.Kind {
		case "node":
			key := mindStmtKey(st)
			if key == "" {
				cur = ""
				continue
			}
			ind := leadingSpace(p.text[st.Start:st.End])
			p.grp[key] = &mindGroup{node: i, last: i, ind: ind, col: utf8.RuneCountInString(ind)}
			p.owner[i], cur = key, key
		case "icon", "class":
			if g := p.grp[cur]; g != nil {
				g.decos = append(g.decos, i)
				g.last = i
				p.owner[i] = cur
			}
		}
	}
	p.classify()
	p.indent()
	return p
}

// mindStmtKey is the key of the node a node statement declares.
func mindStmtKey(st diagram.Stmt) string {
	for _, r := range st.Refs {
		if k, ok := strings.CutPrefix(r.Elem, "node:"); ok && r.Part == "decl" {
			return k
		}
	}
	return ""
}

// leadingSpace is the white space a line starts with.
func leadingSpace(s string) string { return s[:spaceRunEnd(s, 0)] }

// classify decides which nodes keep their lines where they are: the heaviest
// run of the nodes the model still holds whose order in the model is their order
// in the text.
func (p *mindPlan) classify() {
	var kept []string // in model order, nodes that have a statement
	for _, id := range p.t1.Order {
		if p.grp[id] != nil {
			kept = append(kept, id)
		} else {
			p.state[id] = mindNew
		}
	}
	for id := range p.grp {
		if _, in := p.t1.Depth[id]; !in {
			p.state[id] = mindRemoved
		}
	}
	// The run to keep is the heaviest increasing run of statement positions. A
	// node that still has the parent it had weighs two and one that was moved to
	// another parent one, so when the edit could be read as moving either of two
	// runs, the branch whose parent changed is the one that moves.
	var orig diagram.MindTreeView
	if p.w.orig != nil && p.w.orig.Graph != nil {
		orig = diagram.MindTree(p.w.orig.Graph)
	}
	weight := make([]int, len(kept))
	pos := make([]int, len(kept))
	for i, id := range kept {
		pos[i] = p.grp[id].node
		weight[i] = 1
		if prev, had := orig.Parent[id]; had == (p.t1.Parent[id] != "") && prev == p.t1.Parent[id] {
			weight[i] = 2
		}
	}
	for _, id := range kept {
		p.state[id] = mindMoved
	}
	for _, i := range heaviestRun(pos, weight) {
		p.state[kept[i]] = mindStable
	}
}

// heaviestRun returns the indices of the increasing run of pos (strictly rising)
// with the greatest total weight, in order.
func heaviestRun(pos, weight []int) []int {
	n := len(pos)
	if n == 0 {
		return nil
	}
	// Ranks of the positions, for a Fenwick tree of the best run ending at or
	// below each.
	sorted := append([]int(nil), pos...)
	sort.Ints(sorted)
	rank := func(v int) int { return sort.SearchInts(sorted, v) + 1 }
	type best struct{ total, at int }
	tree := make([]best, n+2)
	for i := range tree {
		tree[i].at = -1
	}
	query := func(r int) best {
		out := best{0, -1}
		for ; r > 0; r -= r & -r {
			if tree[r].total > out.total {
				out = tree[r]
			}
		}
		return out
	}
	update := func(r int, v best) {
		for ; r <= n; r += r & -r {
			if v.total > tree[r].total {
				tree[r] = v
			}
		}
	}
	prev := make([]int, n)
	total := make([]int, n)
	top := best{0, -1}
	for i := 0; i < n; i++ {
		b := query(rank(pos[i]) - 1)
		prev[i], total[i] = b.at, b.total+weight[i]
		update(rank(pos[i]), best{total[i], i})
		if total[i] > top.total {
			top = best{total[i], i}
		}
	}
	var run []int
	for i := top.at; i >= 0; i = prev[i] {
		run = append(run, i)
	}
	for l, r := 0, len(run)-1; l < r; l, r = l+1, r-1 {
		run[l], run[r] = run[r], run[l]
	}
	return run
}

// indent gives every node of the model the indentation it ends with, parent
// first: the one it has when that puts it under its parent, else its previous
// sibling's, else the parent's plus the document's step.
func (p *mindPlan) indent() {
	p.unit = p.step()
	var prevSib map[string]string = map[string]string{}
	for _, kids := range p.t1.Children {
		for i := 1; i < len(kids); i++ {
			prevSib[kids[i]] = kids[i-1]
		}
	}
	for _, id := range p.t1.Order {
		par, hasPar := p.t1.Parent[id]
		g := p.grp[id]
		if !hasPar || par == "" {
			if g != nil {
				p.ind[id], p.col[id] = g.ind, g.col
			} else {
				p.ind[id], p.col[id] = "  ", 2
			}
			continue
		}
		lo := p.col[par] + 1
		hi := 1 << 30
		sib, hasSib := prevSib[id]
		if hasSib {
			hi = p.col[sib]
		}
		switch {
		case g != nil && g.col >= lo && g.col <= hi:
			p.ind[id], p.col[id] = g.ind, g.col
		case hasSib:
			p.ind[id], p.col[id] = p.ind[sib], p.col[sib]
		default:
			p.ind[id] = p.ind[par] + p.unit
			p.col[id] = p.col[par] + utf8.RuneCountInString(p.unit)
		}
	}
}

// step is the indentation a child has beyond its parent in this document: the
// difference at the first parent and child that have statements, else two spaces.
func (p *mindPlan) step() string {
	for _, id := range p.t1.Order {
		par := p.t1.Parent[id]
		g, gp := p.grp[id], p.grp[par]
		if g != nil && gp != nil && strings.HasPrefix(g.ind, gp.ind) && len(g.ind) > len(gp.ind) {
			return g.ind[len(gp.ind):]
		}
	}
	return "  "
}

func (p *mindPlan) dirty(i int, byRefs bool) bool {
	key := p.owner[i]
	if key == "" {
		return false
	}
	switch p.state[key] {
	case mindRemoved, mindMoved:
		return true
	}
	st := p.stmts[i]
	g := p.grp[key]
	if g.col != p.col[key] || g.ind != p.ind[key] {
		return true
	}
	if byRefs && (st.Kind == "node" || len(st.Refs) > 0) {
		return true
	}
	if len(st.Refs) == 0 && (st.Kind == "icon" || st.Kind == "class") {
		// An earlier icon or class line, which the last one overrides, goes
		// when the node ends with none.
		n := p.nodes[key]
		if st.Kind == "icon" {
			return p.w.changed[diagram.Ref{Elem: "node:" + key, Part: "icon"}] && (n.Mind == nil || n.Mind.Icon == "")
		}
		return p.w.changed[diagram.Ref{Elem: "node:" + key, Part: "classes"}] && len(n.Classes) == 0
	}
	return false
}

func (p *mindPlan) keep(int) {}

// terminator is the line break a statement ends with.
func terminator(s string) string {
	switch {
	case strings.HasSuffix(s, "\r\n"):
		return "\r\n"
	case strings.HasSuffix(s, "\n"):
		return "\n"
	case strings.HasSuffix(s, "\r"):
		return "\r"
	}
	return ""
}

func (p *mindPlan) restate(i int) string {
	key := p.owner[i]
	switch p.state[key] {
	case mindRemoved, mindMoved:
		return ""
	}
	st := p.stmts[i]
	text := p.text[st.Start:st.End]
	n := p.nodes[key]
	g := p.grp[key]
	reind := g.col != p.col[key] || g.ind != p.ind[key]
	ind := p.ind[key]
	switch st.Kind {
	case "node":
		return p.restateNode(text, n, key, ind, reind)
	case "icon", "class":
		if len(st.Refs) == 0 {
			return "" // an overridden line that has to go
		}
		if !p.refsChanged(st) {
			if reind {
				return ind + strings.TrimLeft(text, " \t")
			}
			return text
		}
		var line string
		if st.Kind == "icon" {
			if n.Mind != nil && n.Mind.Icon != "" {
				line = "::icon(" + n.Mind.Icon + ")"
			}
		} else if len(n.Classes) > 0 {
			line = ":::" + strings.Join(n.Classes, " ")
		}
		if line == "" {
			return ""
		}
		own, _, _ := splitStmt(text)
		if reind {
			own = ind
		}
		return own + line + terminator(text)
	}
	return text
}

// refsChanged reports whether a facet the statement declares changed.
func (p *mindPlan) refsChanged(st diagram.Stmt) bool {
	for _, r := range st.Refs {
		if p.w.changed[r] {
			return true
		}
	}
	return false
}

// restateNode rewrites a node's line for the node's current facets: only the
// parts that changed, unless the shape changed, when the node is spelled afresh.
// reind says the indentation is to become ind.
func (p *mindPlan) restateNode(text string, n *diagram.Node, key, ind string, reind bool) string {
	ch := func(part string) bool { return p.w.changed[diagram.Ref{Elem: "node:" + key, Part: part}] }
	ident := ""
	if n.Mind != nil {
		ident = n.Mind.Ident
	}
	shape := mindShapeOf(n.Shape)
	old, x, ok := readMindStatement(text)
	if !ok || old.node == nil {
		return ind + mindNodeSrc(shape, ident, n.Label, 0) + terminator(text)
	}
	on := old.node
	at := func(i int) int { return x.o[min(i, len(x.o)-1)] }
	end := func(i int) int { return x.o[max(i-1, 0)] + 1 }
	var edits []chartEdit
	if reind {
		if on.indent.ok() {
			edits = append(edits, chartEdit{0, end(on.indent.e), ind})
		} else {
			edits = append(edits, chartEdit{0, 0, ind})
		}
	}
	oldShape := mindShape(on.typ)
	if ch("shape") && shape != oldShape {
		start, tail := at(on.idSp.s), end(on.idSp.e)
		if on.close != "" {
			tail = end(on.closeSp.e)
			if !on.idSp.ok() {
				start = at(on.openSp.s)
			}
		}
		head := text[:start]
		if reind {
			head = ind
		}
		out := mindNodeSrc(shape, ident, n.Label, on.quote)
		if !strings.ContainsAny(out, "[({)") {
			// With no bracket the rest of the line is the text, so a comment
			// after the node cannot stay.
			return head + out + terminator(text)
		}
		return head + out + text[tail:]
	}
	if on.close == "" {
		// No shape: the text is the id and the label at once.
		if ch("label") {
			edits = append(edits, chartEdit{at(on.idSp.s), end(on.idSp.e), mindBareSrc(n)})
		}
		return applyChartEdits(text, edits)
	}
	if ch("label") {
		edits = append(edits, chartEdit{end(on.openSp.e), at(on.closeSp.s), mindLabelSrc(n.Label, mindQuoteFor(on.open, n.Label, on.quote))})
	}
	if ch("ident") {
		if ident == n.Label.Raw {
			ident = ""
		}
		switch {
		case on.idSp.ok():
			edits = append(edits, chartEdit{at(on.idSp.s), end(on.idSp.e), ident})
		case ident != "":
			edits = append(edits, chartEdit{at(on.openSp.s), at(on.openSp.s), ident})
		}
	}
	return applyChartEdits(text, edits)
}

// mindBareSrc is the text of a node written with no shape.
func mindBareSrc(n *diagram.Node) string {
	if mindBareOK(n.Label) {
		return n.Label.Raw
	}
	return mindNodeSrc("", "", n.Label, 0)
}

// adds writes what no statement says: the lines of nodes added or moved, each at
// the place the tree gives it, and the icon or classes a node gained.
func (p *mindPlan) adds() []addition {
	var out []addition
	order := p.t1.Order
	// The text position after which, and before which, a line goes: a node that
	// is not stable goes before the next stable node's line, or after the last
	// line of the stable ones.
	endAt := 0
	for _, id := range order {
		if p.state[id] == mindStable {
			endAt = max(endAt, p.grp[id].last+1)
		}
	}
	nextStable := make([]int, len(order))
	next := endAt
	for i := len(order) - 1; i >= 0; i-- {
		if p.state[order[i]] == mindStable {
			next = p.leadIn(p.grp[order[i]].node)
		} else {
			nextStable[i] = next
		}
	}
	// What a stable node gained goes straight after its own lines.
	for _, id := range order {
		if p.state[id] != mindStable {
			continue
		}
		g := p.grp[id]
		n := p.nodes[id]
		var lines []string
		if n.Mind != nil && n.Mind.Icon != "" && !p.has(g, "icon") {
			lines = append(lines, p.ind[id]+"::icon("+n.Mind.Icon+")"+p.nl)
		}
		if len(n.Classes) > 0 && !p.has(g, "class") {
			lines = append(lines, p.ind[id]+":::"+strings.Join(n.Classes, " ")+p.nl)
		}
		if len(lines) > 0 {
			out = append(out, addition{text: strings.Join(lines, ""), verbatim: true, before: g.last + 1})
		}
	}
	for i, id := range order {
		if p.state[id] == mindStable {
			continue
		}
		out = append(out, addition{text: p.lines(id), verbatim: true, before: nextStable[i]})
	}
	return out
}

// leadIn is the first statement of the comments and blank lines that stand
// straight above statement i: a line added above a node goes above them, so a
// comment about the node stays with it.
func (p *mindPlan) leadIn(i int) int {
	for i > 1 && (p.stmts[i-1].Kind == kindComment || p.stmts[i-1].Kind == kindBlank) {
		i--
	}
	return i
}

// has reports whether the group has a statement of the kind.
func (p *mindPlan) has(g *mindGroup, kind string) bool {
	for _, i := range g.decos {
		if p.stmts[i].Kind == kind {
			return true
		}
	}
	return false
}

// lines is the text of a node that moves or is new: for a node that has lines, the
// same lines with the new indentation; else its canonical lines.
func (p *mindPlan) lines(id string) string {
	n := p.nodes[id]
	ind := p.ind[id]
	g := p.grp[id]
	var b strings.Builder
	line := func(s string) {
		b.WriteString(s)
		if !strings.HasSuffix(s, "\n") && !strings.HasSuffix(s, "\r") {
			b.WriteString(p.nl)
		}
	}
	if g == nil {
		ident := ""
		if n.Mind != nil {
			ident = n.Mind.Ident
		}
		line(ind + mindNodeSrc(n.Shape, ident, n.Label, 0))
		if n.Mind != nil && n.Mind.Icon != "" {
			line(ind + "::icon(" + n.Mind.Icon + ")")
		}
		if len(n.Classes) > 0 {
			line(ind + ":::" + strings.Join(n.Classes, " "))
		}
		return b.String()
	}
	// A node that moves keeps its text, but what the facets changed is written
	// as they say.
	idx := append([]int{g.node}, g.decos...)
	for _, i := range idx {
		st := p.stmts[i]
		text := p.text[st.Start:st.End]
		switch {
		case i == g.node:
			text = p.restateMoved(text, n, id)
		case st.Kind == "icon" && p.refsChanged(st):
			text = ""
			if n.Mind != nil && n.Mind.Icon != "" {
				text = ind + "::icon(" + n.Mind.Icon + ")" + p.nl
			}
		case st.Kind == "class" && p.refsChanged(st):
			text = ""
			if len(n.Classes) > 0 {
				text = ind + ":::" + strings.Join(n.Classes, " ") + p.nl
			}
		default:
			text = ind + strings.TrimLeft(text, " \t")
		}
		if text != "" {
			line(text)
		}
	}
	if n.Mind != nil && n.Mind.Icon != "" && !p.has(g, "icon") {
		line(ind + "::icon(" + n.Mind.Icon + ")")
	}
	if len(n.Classes) > 0 && !p.has(g, "class") {
		line(ind + ":::" + strings.Join(n.Classes, " "))
	}
	return b.String()
}

// restateMoved is a moved node's line with its new indentation and its changed facets.
func (p *mindPlan) restateMoved(text string, n *diagram.Node, key string) string {
	return p.restateNode(text, n, key, p.ind[key], true)
}

// --- reading one statement again --------------------------------------------------

// readMindStatement reads text, the source of one statement (or of a line with a
// statement and a comment), for the places the writer patches. x maps a position
// of the text it lexed (line breaks as \n, a final one added) to one of text.
func readMindStatement(text string) (*mmStmt, *buf, bool) {
	var edits []edit
	for i := 0; i < len(text); i++ {
		if text[i] != '\r' {
			continue
		}
		if i+1 < len(text) && text[i+1] == '\n' {
			edits = append(edits, edit{i, i + 1, ""})
		} else {
			edits = append(edits, edit{i, i + 1, "\n"})
		}
	}
	x := newBuf(text).apply(edits)
	if len(x.b) == 0 || x.b[len(x.b)-1] != '\n' {
		x = x.apply([]edit{{len(x.b), len(x.b), "\n"}})
	}
	p := newMindParser(string(x.b))
	st, bare, ok := p.statement()
	if !ok || bare || st == nil || !p.stop() || p.lx.peek().kind != tkEOF {
		return nil, nil, false
	}
	return st, x, true
}
