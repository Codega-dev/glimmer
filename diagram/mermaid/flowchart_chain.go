package mermaid

import (
	"strconv"
	"strings"

	"github.com/ricochet2200/glimmer/diagram"
)

// linkSrc is an edge's link as written between two vertices: its id, its
// arrow and its label.
func linkSrc(e *diagram.Edge, withID bool) string {
	out := linkToken(e)
	if withID && e.ID != "" {
		out = e.ID + "@" + out
	}
	if e.Label.Raw != "" || e.Label.Markdown {
		out += "|" + labelSrc(e.Label) + "|"
	}
	return out
}

// pairInfo is one edge a chain statement declared: the link it sits in, its
// two vertices, and its key.
type pairInfo struct {
	li, ai, bi int
	key        string
}

// linkSpecKey is what the edges of one link share when the link is written
// once between two sets of vertices.
func linkSpecKey(e *diagram.Edge) string {
	return linkToken(e) + "\x1f" + e.Label.Raw + "\x1f" + strconv.FormatBool(e.Label.Markdown)
}

// restateChain re-emits a vertex or edge-chain statement from the model. It
// writes the statement's own structure again with the current values when
// everything it spelled is still there; when a vertex or an edge is gone or
// changed it writes the part that remains, link by link, and a vertex that
// lost its edges on its own line, so nothing the model still holds goes
// unsaid.
func (p *flowPlan) restateChain(i int, indent, term string) string {
	st := p.stmts[i]
	text := p.text(i)
	rs := p.rec(i)
	if rs == nil || len(rs.sets) == 0 {
		p.keep(i)
		return text
	}
	if len(rs.sets) == 1 && len(rs.sets[0]) == 1 && rs.sets[0][0].data && !rs.sets[0][0].bracket {
		if out, ok := p.restateDataStmt(st, rs.sets[0][0]); ok {
			if out == "" {
				return ""
			}
			return p.wrap(indent, term, []string{out})
		}
	}

	var keys []string
	for _, r := range st.Refs {
		if k, ok := edgeKeyOf(r.Elem); ok && r.Part == "decl" {
			keys = append(keys, k)
		}
	}
	var pairs [][]pairInfo
	n := 0
	for li := range rs.links {
		var ps []pairInfo
		for ai := range rs.sets[li] {
			for bi := range rs.sets[li+1] {
				if n >= len(keys) {
					p.keep(i)
					return text
				}
				ps = append(ps, pairInfo{li, ai, bi, keys[n]})
				n++
			}
		}
		pairs = append(pairs, ps)
	}
	if n != len(keys) || len(rs.sets) != len(rs.links)+1 {
		p.keep(i)
		return text
	}

	alive := func(it rvtx) bool { return p.elemOf(it.id) != "" && !p.evicts(it.id, st.Group) }
	live := func(pr pairInfo) *diagram.Edge {
		e := p.ce[pr.key]
		a, b := rs.sets[pr.li][pr.ai], rs.sets[pr.li+1][pr.bi]
		if e == nil || e.From != a.id || e.To != b.id || !alive(a) || !alive(b) {
			return nil
		}
		return e
	}
	// A link is intact when every edge it declared is live, all of them read
	// the same, and the only id is the one the link carried.
	intact := make([]bool, len(rs.links))
	allIntact := true
	for li, ps := range pairs {
		ok := len(ps) > 0
		var spec string
		for k, pr := range ps {
			e := live(pr)
			if e == nil {
				ok = false
				break
			}
			if k == 0 {
				spec = linkSpecKey(e)
			} else if linkSpecKey(e) != spec {
				ok = false
				break
			}
			wantID := ""
			if pr.ai == len(rs.sets[li])-1 && pr.bi == 0 {
				wantID = strings.TrimSuffix(rs.links[li].id, "@")
			}
			if e.ID != wantID {
				ok = false
				break
			}
		}
		intact[li] = ok
		allIntact = allIntact && ok
	}
	for _, set := range rs.sets {
		for _, it := range set {
			allIntact = allIntact && alive(it)
		}
	}

	done := map[string]bool{}
	setSrc := func(si int) string {
		var parts []string
		for _, it := range rs.sets[si] {
			if alive(it) {
				parts = append(parts, p.itemSrc(it, st.Group, done))
			}
		}
		return strings.Join(parts, " & ")
	}
	emit := func(prs []pairInfo) {
		for _, pr := range prs {
			p.emitEdge(p.ce[pr.key])
		}
	}
	// A link spelled once for a product of vertices carries its id on the edge
	// from the last start to the first end, which is where Mermaid puts it.
	linkAt := func(li int) string {
		out := linkSrc(p.ce[pairs[li][0].key], false)
		for _, pr := range pairs[li] {
			if e := p.ce[pr.key]; pr.ai == len(rs.sets[li])-1 && pr.bi == 0 && e != nil && e.ID != "" {
				out = e.ID + "@" + out
			}
		}
		return out
	}

	if allIntact {
		parts := []string{setSrc(0)}
		for li := range rs.links {
			parts = append(parts, linkAt(li), setSrc(li+1))
			emit(pairs[li])
		}
		return p.wrap(indent, term, []string{strings.Join(parts, " ")})
	}

	var bodies, run []string
	runEnd := -1
	flush := func() {
		if len(run) > 0 {
			bodies = append(bodies, strings.Join(run, " "))
			run = nil
		}
	}
	for li := range rs.links {
		if intact[li] {
			if len(run) == 0 || runEnd != li {
				flush()
				run = []string{setSrc(li)}
			}
			run = append(run, linkAt(li), setSrc(li+1))
			runEnd = li + 1
			emit(pairs[li])
			continue
		}
		flush()
		for _, pr := range pairs[li] {
			e := live(pr)
			if e == nil {
				continue
			}
			a := p.itemSrc(rs.sets[li][pr.ai], st.Group, done)
			b := p.itemSrc(rs.sets[li+1][pr.bi], st.Group, done)
			bodies = append(bodies, a+" "+linkSrc(e, true)+" "+b)
			p.emitEdge(e)
		}
	}
	flush()
	// A vertex that lost its edges stays only where it said more than its id;
	// a bare one is brought back by adds if nothing else mentions it.
	for _, set := range rs.sets {
		for _, it := range set {
			if alive(it) && !done[it.id] && (it.bracket || it.data || it.class != "") {
				bodies = append(bodies, p.itemSrc(it, st.Group, done))
			}
		}
	}
	if len(bodies) == 0 {
		return ""
	}
	return p.wrap(indent, term, bodies)
}

// restateDataStmt re-emits `id@{ ... }` standing alone when id is an edge or a
// subgraph; ok is false for an ordinary node.
func (p *flowPlan) restateDataStmt(st diagram.Stmt, it rvtx) (string, bool) {
	for _, r := range st.Refs {
		if r.Part != "data" {
			continue
		}
		p.covered[r] = true
		var data string
		if k, ok := edgeKeyOf(r.Elem); ok {
			if e := p.ce[k]; e != nil {
				data = extra(e.Extras, "data")
			}
		} else if id, ok := strings.CutPrefix(r.Elem, "group:"); ok {
			if g := p.cg[id]; g != nil {
				data = extra(g.Extras, "data")
			}
		} else {
			return "", false
		}
		if data == "" {
			return "", true
		}
		return it.id + "@{" + data + "}", true
	}
	return "", false
}

// --- additions --------------------------------------------------------------------

func (p *flowPlan) mentionedIn(elem, group string) bool { return p.mention[elem][group] }

// needsDecl reports whether a node still has to be brought into its group: a
// node of a group needs a mention in the group's body; a top-level node needs
// any statement that creates it.
func (p *flowPlan) needsDecl(n *diagram.Node) bool {
	elem := "node:" + n.ID
	if n.Group != "" {
		return !p.mentionedIn(elem, n.Group)
	}
	return len(p.mention[elem]) == 0 && !p.declared[elem]
}

func (p *flowPlan) edgeText(e *diagram.Edge) string {
	return e.From + " " + linkSrc(e, true) + " " + e.To
}

// declChanged reports whether a part of the node's label, shape or data
// changed and no statement written spelled it.
func (p *flowPlan) declUnsaid(elem string) bool {
	for _, part := range []string{"label", "shape", "data"} {
		r := diagram.Ref{Elem: elem, Part: part}
		if p.w.changed[r] && !p.covered[r] {
			return true
		}
	}
	return false
}

// firstDep is the first statement, in the node's own group, that applies a
// class or a link to the node and so needs the node to exist already; 0 when
// there is none.
func (p *flowPlan) firstDep(n *diagram.Node, in string) int {
	elem := "node:" + n.ID
	for i, st := range p.stmts {
		if st.Kind != "class" && st.Kind != "click" || p.effGroup(st.Group) != in {
			continue
		}
		for _, r := range st.Refs {
			if r.Elem == elem && (r.Part == "classes" || r.Part == "link" || r.Part == "tooltip") {
				return i
			}
		}
	}
	return 0
}

// blockDep is firstDep for a new group's members, nested groups included.
func (p *flowPlan) blockDep(g *diagram.Group, newGroup map[string]bool) int {
	first := 0
	note := func(i int) {
		if i > 0 && (first == 0 || i < first) {
			first = i
		}
	}
	for _, n := range p.d.Graph.Nodes {
		if n.Group == g.ID {
			note(p.firstDep(n, g.Parent))
		}
	}
	for _, c := range p.d.Graph.Groups {
		if c.Parent == g.ID && newGroup[c.ID] {
			note(p.blockDep(c, newGroup))
		}
	}
	return first
}

// nodeAdd is the statement that says what a node's statements no longer do.
func (p *flowPlan) nodeAdd(n *diagram.Node, needDecl bool) (string, bool) {
	elem := "node:" + n.ID
	moved := p.moved[n.ID] && !p.decorOK[n.ID]
	needDecor := nonDefault(n) && (needDecl || p.declUnsaid(elem) || moved)
	if !needDecl && !needDecor {
		return "", false
	}
	for _, part := range []string{"label", "shape", "data"} {
		p.covered[diagram.Ref{Elem: elem, Part: part}] = true
	}
	p.markMention(elem, n.Group)
	if needDecor {
		return nodeDecor(n, true), true
	}
	return n.ID, true
}

// groupBlock is a subgraph that has no statement yet, with its members and its
// nested new subgraphs.
func (p *flowPlan) groupBlock(g *diagram.Group, newGroup map[string]bool) []string {
	lines := []string{groupHeader(g)}
	p.markMention("group:"+g.ID, g.Parent)
	if g.Direction != diagram.DirUnset {
		lines = append(lines, "    direction "+dirWord(g.Direction))
		p.covered[diagram.Ref{Elem: "group:" + g.ID, Part: "direction"}] = true
	}
	if p.d.Graph != nil {
		for _, n := range p.d.Graph.Nodes {
			if n.Group != g.ID {
				continue
			}
			if text, ok := p.nodeAdd(n, p.needsDecl(n)); ok {
				lines = append(lines, "    "+text)
			}
		}
		for _, c := range p.d.Graph.Groups {
			if c.Parent == g.ID && newGroup[c.ID] {
				for _, l := range p.groupBlock(c, newGroup) {
					lines = append(lines, "    "+l)
				}
			}
		}
	}
	return append(lines, "end")
}

func (p *flowPlan) autoEdgeID(e *diagram.Edge) string {
	if e.ID != "" {
		return e.ID
	}
	n := 0
	for _, x := range p.edgeOrder {
		if x == e {
			break
		}
		if x.From == e.From && x.To == e.To {
			n++
		}
	}
	counter := 0
	if n > 0 {
		counter = n + 1
	}
	return "L_" + e.From + "_" + e.To + "_" + strconv.Itoa(counter)
}

// adds says what no statement says: new groups, nodes, edges, and the
// classes, styles, links and directions the written statements left out.
func (p *flowPlan) adds() []addition {
	var out []addition
	top := func(text string) { out = append(out, addition{text: text}) }
	d := p.d
	if d.Graph == nil {
		return nil
	}
	ids := map[string]bool{}
	for _, n := range d.Graph.Nodes {
		ids[n.ID] = true
	}
	for _, g := range d.Graph.Groups {
		ids[g.ID] = true
	}

	// Classes first: a class may be used by the nodes below.
	for _, name := range d.ClassOrder {
		c := d.Classes[name]
		elem := "class:" + name
		if c == nil || !p.w.changed[diagram.Ref{Elem: elem, Part: "style"}] || p.covered[diagram.Ref{Elem: elem, Part: "style"}] {
			continue
		}
		if rest := p.leftover(elem, c.Style.Decls); len(rest) > 0 {
			top("classDef " + name + " " + classDeclSrc(rest))
		}
	}

	// Groups with no header, outermost first, each inside its parent's body.
	newGroup := map[string]bool{}
	for _, g := range d.Graph.Groups {
		if len(p.mention["group:"+g.ID]) == 0 {
			newGroup[g.ID] = true
		}
	}
	for _, g := range d.Graph.Groups {
		if newGroup[g.ID] && !newGroup[g.Parent] {
			a := addition{group: g.Parent, text: strings.Join(p.groupBlock(g, newGroup), "\x00")}
			a.before = p.blockDep(g, newGroup)
			out = append(out, a)
		}
	}

	// Nodes with no statement in their group, or a decoration nothing says.
	for _, n := range d.Graph.Nodes {
		if newGroup[n.Group] {
			continue
		}
		decl := p.needsDecl(n)
		if text, ok := p.nodeAdd(n, decl); ok {
			a := addition{group: n.Group, text: text}
			if decl {
				a.before = p.firstDep(n, n.Group)
			}
			out = append(out, a)
		}
	}
	// A subgraph that sat in another only because an edge named it there.
	for _, g := range d.Graph.Groups {
		if g.Parent != "" && !newGroup[g.ID] && !p.mentionedIn("group:"+g.ID, g.Parent) {
			out = append(out, addition{group: g.Parent, text: g.ID})
		}
	}

	// Edges no statement carries, in model order, after everything they join.
	for _, e := range d.Graph.Edges {
		if _, ok := p.edgePos[e]; ok || !ids[e.From] || !ids[e.To] {
			continue
		}
		p.emitEdge(e)
		top(p.edgeText(e))
	}

	// Classes, styles and clicks.
	elems := []string{}
	for _, n := range d.Graph.Nodes {
		elems = append(elems, "node:"+n.ID)
	}
	for _, g := range d.Graph.Groups {
		elems = append(elems, "group:"+g.ID)
	}
	for _, e := range d.Graph.Edges {
		if e.Key != "" {
			elems = append(elems, "edge:"+e.Key)
		}
	}
	nameOf := func(elem string) string {
		if k, ok := edgeKeyOf(elem); ok {
			return p.autoEdgeID(p.ce[k])
		}
		return elem[strings.IndexByte(elem, ':')+1:]
	}
	for _, e := range d.Graph.Edges {
		if _, ok := p.edgePos[e]; e.Key == "" && ok {
			for _, c := range e.Classes {
				top("class " + p.autoEdgeID(e) + " " + c)
			}
		}
	}
	for _, elem := range elems {
		if !p.classesChanged(elem) {
			continue
		}
		w := p.wantFor(elem)
		for _, c := range p.classesOf(elem) {
			if w[c] > 0 {
				w[c]--
				top("class " + nameOf(elem) + " " + c)
			}
		}
	}
	for _, elem := range elems {
		if strings.HasPrefix(elem, "edge:") || !p.w.changed[diagram.Ref{Elem: elem, Part: "style"}] {
			continue
		}
		if rest := p.leftover(elem+"/style", p.styleOf(elem)); len(rest) > 0 {
			top("style " + nameOf(elem) + " " + styleSrc(rest))
		}
	}
	for _, n := range d.Graph.Nodes {
		link, tip := diagram.Ref{Elem: "node:" + n.ID, Part: "link"}, diagram.Ref{Elem: "node:" + n.ID, Part: "tooltip"}
		if (p.w.changed[link] || p.w.changed[tip]) && !p.covered[link] {
			if rest := clickRest(n); rest != "" {
				top("click " + n.ID + " " + rest)
			}
		}
	}

	// linkStyle for the edges no linkStyle statement numbers, by final order.
	defInterp := extra(d.Extras, "linkstyle-default-interpolate")
	for _, e := range p.edgeOrder {
		if p.styled[e] {
			continue
		}
		style := ""
		if len(e.Style.Decls) > 0 {
			style = styleSrc(e.Style.Decls)
		}
		interp := interpOf(e)
		if interp == defInterp {
			interp = ""
		}
		if style != "" || interp != "" {
			top(linkStyleSrc([]int{p.edgePos[e]}, interp, style))
		}
	}

	// Directions, data and the document's own lines.
	for _, g := range d.Graph.Groups {
		r := diagram.Ref{Elem: "group:" + g.ID, Part: "direction"}
		if p.w.changed[r] && !p.covered[r] && g.Direction != diagram.DirUnset && !newGroup[g.ID] {
			out = append(out, addition{group: g.ID, text: "direction " + dirWord(g.Direction)})
		}
		if r := (diagram.Ref{Elem: "group:" + g.ID, Part: "data"}); p.w.changed[r] && !p.covered[r] {
			if data := extra(g.Extras, "data"); data != "" {
				top(g.ID + "@{" + data + "}")
			}
		}
	}
	for _, e := range d.Graph.Edges {
		if r := (diagram.Ref{Elem: "edge:" + e.Key, Part: "data"}); e.Key != "" && p.w.changed[r] && !p.covered[r] {
			if data := extra(e.Extras, "data"); data != "" && e.ID != "" {
				top(e.ID + "@{" + data + "}")
			}
		}
	}
	for _, part := range []string{"accTitle", "accDescr"} {
		r := diagram.Ref{Elem: "doc", Part: part}
		if p.w.changed[r] && !p.covered[r] {
			if part == "accTitle" && d.AccTitle != "" {
				top("accTitle: " + d.AccTitle)
			} else if part == "accDescr" && d.AccDescr != "" {
				top(strings.ReplaceAll(accDescrSrc(d.AccDescr), "\n", "\x00"))
			}
		}
	}
	if r := (diagram.Ref{Elem: "doc", Part: "linkstyle-default"}); p.w.changed[r] && !p.covered[r] {
		for _, l := range linkStyleDefault(d) {
			top(l)
		}
	}
	return out
}
