package mermaid

import (
	"strconv"
	"strings"

	"github.com/ricochet2200/glimmer/diagram"
)

func init() { registerReader(diagram.KindState, readState) }

// readState reads a `stateDiagram` or `stateDiagram-v2` document per
// stateDiagram.jison, stateDb.ts and dataFetcher.ts at Mermaid 12.4.1. Both
// headers draw with the same code in that release, so they read the same.
//
// The model follows what the renderer is given (dataFetcher's nodes and
// edges), not the statements:
//
//   - a state is a Node; a composite state, and each region a `--` splits it
//     into, is a Group (GroupStateComposite, GroupStateRegion);
//   - `[*]` is a node with a start or end shape, named as Mermaid names it
//     (`root_start`, `Composite_end`, `divider-id-1_start`);
//   - a state's descriptions are its Label (the first) and the "descr"
//     extra (the others, one per line);
//   - fork, join and choice are shapes (a join is a fork with the extra
//     "fork-kind" set to "join");
//   - a note is a ShapeNote node, with the extras "note-pos" and "note-of",
//     and a dotted edge from or to the state it is on (extra "note").
//
// Mermaid's database has these habits, and the reader keeps them:
//   - `classDef`, `class`, `style` and the `:::` of a transition's ends count
//     only at the top level of the diagram, never inside a composite;
//   - a `:::` on a statement that is not a transition does nothing;
//   - a state's shape is fixed by its first mention;
//   - a state belongs to the last composite that mentions it;
//   - `class` and `style` make no node of their own.
//
// Statements the grammar accepts and the database does nothing with are
// raw: `click`, `scale`, `hide empty description`, a floating `note "..." as`,
// `state X` with no body, and a `--` with no region after it.
func readState(f *frame, d *diagram.Doc) []core {
	d.Graph = &diagram.GraphData{}
	p := &stParser{f: f, src: f.src, text: f.text}
	p.toks = newScanner(string(f.text.b), stateRules).tokens()
	if p.toks[0].kind != skSD {
		// Mermaid rejects a text that does not start with the keyword.
		if body := f.bodyCore(); body != nil {
			return []core{*body}
		}
		return nil
	}
	hdr := p.next()
	hend := p.tokEnd(hdr)
	if k := strings.IndexByte(hdr.text, '\n'); k >= 0 {
		hend = min(p.text.o[hdr.start+k]+1, len(p.src))
	}
	p.cores = append(p.cores, core{start: p.tokStart(hdr), end: hend, kind: "header"})
	root := p.document(false)

	b := &stBuild{p: p, d: d, refs: map[int][]diagram.Ref{}, byID: map[string]*bnode{}, parentOf: map[string]string{}}
	b.run(root)
	for i := range p.cores {
		if rs := b.refs[i]; len(rs) > 0 && p.cores[i].kind != kindRaw {
			p.cores[i].refs = b.resolve(rs)
		}
	}
	return p.cores
}

// bnode is a state as dataFetcher's nodeDb holds it.
type bnode struct {
	id    string
	kind  string // "state", "note", "notegroup"
	shape string // "rect", "start", "end", "fork", "join", "choice"
	// descrs are the descriptions in the order they were met, and descrCore
	// the core of the statement that gave each.
	descrs    []string
	descrCore []int
	group     bool
	region    bool
	dir       string
	// note: its text, side, the state it is on and the scope its statement sat in.
	text, pos, target, scope string
}

type bedge struct {
	from, to, label string
	note            string
}

type stBuild struct {
	p    *stParser
	d    *diagram.Doc
	refs map[int][]diagram.Ref

	// the database (stateDb.extract), top level only
	classes    map[string][]string
	styles     map[string][]string
	styleOwner map[string]int
	classDefs  map[string]*classDefAcc
	classOrder []string

	// dataFetcher
	nodes    []*bnode
	byID     map[string]*bnode
	inserted map[string]bool
	parentOf map[string]string
	edges    []*bedge
	count    int
	// lastDir is the last direction statement of each scope.
	lastDir      map[string]int
	accTitleCore int
	accDescrCore int
}

type classDefAcc struct {
	styles []string
	core   int
}

func (b *stBuild) ref(core int, elem, part string) {
	if core < 0 {
		return
	}
	b.refs[core] = append(b.refs[core], diagram.Ref{Elem: elem, Part: part})
}

func (b *stBuild) run(root []*sNode) {
	top := &sNode{kind: "state", id: "root", composite: true, doc: root, closer: -1}
	b.translate(top, top, true)
	root = top.doc
	b.assignGroups(root, "")

	b.extract(root)
	b.accAndDirections(root)

	b.inserted = map[string]bool{}
	b.setupDoc(top, root)
	b.finish(root)
}

// translate is stateDb's docTranslator: `[*]` is named after the state it is
// in, and a `--` splits a composite into regions.
func (b *stBuild) translate(parent, n *sNode, first bool) {
	switch n.kind {
	case "relation":
		b.translate(parent, n.a, true)
		b.translate(parent, n.b, false)
		return
	case "state":
		if n.id == "[*]" {
			if first {
				n.id, n.pos = parent.id+"_start", 1
			} else {
				n.id, n.pos = parent.id+"_end", 2
			}
		}
	}
	if !n.composite {
		return
	}
	var regions []*sNode
	var cur []*sNode
	split := false
	for _, s := range n.doc {
		if s.kind == "divider" {
			regions = append(regions, &sNode{kind: "state", id: s.divID, typ: "divider", composite: true, region: true, doc: cur, core: s.core, closer: -1})
			cur = nil
			split = true
			continue
		}
		cur = append(cur, s)
	}
	switch {
	case split && len(cur) > 0:
		regions = append(regions, &sNode{kind: "state", id: "divider-tail:" + n.id, typ: "divider", composite: true, region: true, doc: cur, core: -1, closer: -1})
		n.doc = regions
	case split:
		// Nothing after the last `--`: the database keeps the statements flat
		// and draws each `--` as a state of its own.
		for _, s := range n.doc {
			if s.kind == "divider" {
				s.kind = "ignored"
				b.p.cores[s.core].kind = kindRaw
			}
		}
	}
	for _, c := range n.doc {
		b.translate(n, c, true)
	}
}

// assignGroups records, for every core, the scope whose body holds it.
func (b *stBuild) assignGroups(doc []*sNode, scope string) {
	cores := b.p.cores
	for _, n := range doc {
		switch n.kind {
		case "relation":
			cores[n.core].group = scope
		case "state":
			if n.region {
				if n.core >= 0 {
					cores[n.core].group = n.id
				}
				b.assignGroups(n.doc, n.id)
				continue
			}
			cores[n.core].group = scope
			if n.composite {
				cores[n.closer].group = n.id
				b.assignGroups(n.doc, n.id)
			}
		default:
			cores[n.core].group = scope
		}
	}
}

// extract is stateDb.extract: the statements at the top of the diagram feed
// the class and style tables.
func (b *stBuild) extract(root []*sNode) {
	b.classes = map[string][]string{}
	b.styles = map[string][]string{}
	b.styleOwner = map[string]int{}
	b.classDefs = map[string]*classDefAcc{}
	for _, n := range root {
		switch n.kind {
		case "relation":
			for _, e := range []*sNode{n.a, n.b} {
				for _, c := range e.classes {
					b.classes[e.id] = append(b.classes[e.id], c)
					b.ref(n.core, "id:"+e.id, "classes")
				}
			}
		case "classDef":
			acc := b.classDefs[n.name]
			if acc == nil {
				acc = &classDefAcc{core: n.core}
				b.classDefs[n.name] = acc
				b.classOrder = append(b.classOrder, n.name)
				b.ref(n.core, "class:"+n.name, "style")
			}
			if n.styles != "" {
				for _, s := range strings.Split(n.styles, ",") {
					s = strings.TrimSpace(strings.Replace(s, ";", "", 1))
					acc.styles = append(acc.styles, s)
				}
			}
		case "style":
			var entries []string
			for _, s := range strings.Split(n.styles, ",") {
				entries = append(entries, strings.TrimSpace(strings.ReplaceAll(s, ";", "")))
			}
			for _, id := range n.ids {
				b.styles[id] = entries
				b.styleOwner[id] = n.core
			}
		case "class":
			for _, id := range n.ids {
				b.classes[id] = append(b.classes[id], n.styles)
				b.ref(n.core, "id:"+id, "classes")
			}
		}
	}
	for id, core := range b.styleOwner {
		b.ref(core, "id:"+id, "style")
	}
}

// accAndDirections finds the statements that win: the last accTitle, the last
// accDescr and the last direction of each scope, wherever they sit.
func (b *stBuild) accAndDirections(root []*sNode) {
	b.lastDir = map[string]int{}
	b.accTitleCore, b.accDescrCore = -1, -1
	var walk func(doc []*sNode, scope string)
	walk = func(doc []*sNode, scope string) {
		for _, n := range doc {
			switch n.kind {
			case "accTitle":
				b.accTitleCore = n.core
				b.d.AccTitle = n.value
			case "accDescr":
				b.accDescrCore = n.core
				b.d.AccDescr = n.value
			case "dir":
				b.lastDir[scope] = n.core
				if scope == "" {
					b.d.Direction = directionOf(n.value)
				}
			case "state":
				if n.composite {
					walk(n.doc, n.id)
				}
			}
		}
	}
	walk(root, "")
	b.ref(b.accTitleCore, "doc", "accTitle")
	b.ref(b.accDescrCore, "doc", "accDescr")
	if c, ok := b.lastDir[""]; ok {
		b.ref(c, "doc", "direction")
	}
	for scope, c := range b.lastDir {
		if scope != "" {
			b.ref(c, "group:"+scope, "direction")
		}
	}
}

// dirIn is dataFetcher's getDir: the last direction statement of a document.
func dirIn(doc []*sNode) string {
	dir := "TB"
	for _, n := range doc {
		if n.kind == "dir" {
			dir = n.value
		}
	}
	return dir
}

func (b *stBuild) setupDoc(parent *sNode, doc []*sNode) {
	for _, it := range doc {
		switch it.kind {
		case "state":
			b.fetch(parent, it, it.core)
		case "relation":
			b.fetch(parent, it.a, it.core)
			b.fetch(parent, it.b, it.core)
			b.edges = append(b.edges, &bedge{from: it.a.id, to: it.b.id, label: it.rdescr})
			b.ref(it.core, "edge:e"+strconv.Itoa(len(b.edges)-1), "decl")
			b.ref(it.core, "edge:e"+strconv.Itoa(len(b.edges)-1), "label")
			b.count++
		}
	}
}

func (b *stBuild) wouldCycle(child, parent string) bool {
	seen := map[string]bool{}
	for cur := parent; cur != "" && !seen[cur]; cur = b.parentOf[cur] {
		if cur == child {
			return true
		}
		seen[cur] = true
	}
	return false
}

func (b *stBuild) insert(n *bnode) {
	if n.id == "" {
		return
	}
	if !b.inserted[n.id] {
		b.inserted[n.id] = true
		b.nodes = append(b.nodes, n)
	}
}

// fetch is dataFetcher for one state mention; core is the statement it is in.
func (b *stBuild) fetch(parent, n *sNode, core int) {
	id := n.id
	bn := b.byID[id]
	if bn == nil {
		shape := "rect"
		switch {
		case n.pos == 1:
			shape = "start"
		case n.pos == 2:
			shape = "end"
		}
		if n.typ != "default" && n.typ != "" {
			shape = n.typ
		}
		bn = &bnode{id: id, kind: "state", shape: shape}
		b.byID[id] = bn
		if n.typ == "fork" || n.typ == "join" || n.typ == "choice" {
			b.ref(core, "id:"+id, "shape")
		}
	}
	b.ref(core, "id:"+id, "decl")
	if n.descr != "" {
		if k := len(bn.descrs); k == 0 {
			b.ref(core, "id:"+id, "label")
		} else {
			b.ref(core, "id:"+id, "descr:"+strconv.Itoa(k))
		}
		bn.descrs = append(bn.descrs, n.descr)
		bn.descrCore = append(bn.descrCore, core)
	}
	if !bn.group && n.composite {
		bn.group = true
		bn.region = n.region
		bn.dir = dirIn(n.doc)
	}
	if n.region {
		b.ref(core, "group:"+id, "end")
	}
	if n.composite && !n.region {
		b.ref(n.closer, "id:"+id, "end")
	}

	hasParent := parent.id != "root" && !b.wouldCycle(id, parent.id)
	if n.note != nil {
		noteID := id + "----note-" + strconv.Itoa(b.count)
		gid := id + "----parent"
		g := b.byID[gid]
		if g == nil {
			g = &bnode{id: gid}
			b.byID[gid] = g
		}
		g.kind, g.group = "notegroup", true
		b.insert(g)
		nn := b.byID[noteID]
		if nn == nil {
			nn = &bnode{id: noteID}
			b.byID[noteID] = nn
		}
		nn.kind, nn.group, nn.shape = "note", false, "note"
		nn.text, nn.pos, nn.target = n.note.text, n.note.position, id
		nn.scope = ""
		if parent.id != "root" {
			nn.scope = parent.id
		}
		b.insert(nn)
		b.count++
		from, to := id, noteID
		if n.note.position == "left of" {
			from, to = noteID, id
		}
		b.edges = append(b.edges, &bedge{from: from, to: to, note: n.note.position})
		b.ref(core, "id:"+id, "decl")
		b.ref(core, "node:"+noteID, "decl")
		b.ref(core, "node:"+noteID, "label")
	}
	if hasParent {
		b.parentOf[id] = parent.id
	}
	b.insert(bn)
	if n.composite {
		b.setupDoc(n, n.doc)
	}
}

// resolve turns the id: placeholders of refs into node: or group: elements.
func (b *stBuild) resolve(rs []diagram.Ref) []diagram.Ref {
	var out []diagram.Ref
	seen := map[diagram.Ref]bool{}
	for _, r := range rs {
		if id, ok := strings.CutPrefix(r.Elem, "id:"); ok {
			if bn := b.byID[id]; bn != nil && bn.group && bn.kind == "state" {
				r.Elem = "group:" + id
			} else {
				r.Elem = "node:" + id
			}
		}
		if !seen[r] {
			seen[r] = true
			out = append(out, r)
		}
	}
	return out
}

// finish builds the model from what the walk found.
func (b *stBuild) finish(root []*sNode) {
	d := b.d
	g := d.Graph
	for _, name := range b.classOrder {
		acc := b.classDefs[name]
		if d.Classes == nil {
			d.Classes = map[string]*diagram.ClassDef{}
		}
		d.Classes[name] = &diagram.ClassDef{Name: name, Style: diagram.ParseStyle(strings.Join(acc.styles, ";"))}
		d.ClassOrder = append(d.ClassOrder, name)
	}

	// A composite with two descriptions is an error the database raises.
	for _, bn := range b.nodes {
		if bn.kind == "state" && bn.group && len(bn.descrs) > 1 {
			for _, c := range bn.descrCore[1:] {
				b.p.cores[c].kind = kindRaw
				b.refs[c] = nil
			}
			bn.descrs, bn.descrCore = bn.descrs[:1], bn.descrCore[:1]
		}
	}

	classesOf := func(id string) []string {
		var out []string
		seen := map[string]bool{}
		for _, c := range b.classes[id] {
			for _, w := range strings.Fields(c) {
				if !seen[w] {
					seen[w] = true
					out = append(out, w)
				}
			}
		}
		return out
	}
	styleOf := func(id string) diagram.Style {
		if s, ok := b.styles[id]; ok {
			return diagram.ParseStyle(strings.Join(s, ","))
		}
		return diagram.Style{}
	}
	labelOf := func(bn *bnode) string {
		if len(bn.descrs) > 0 {
			return decodeEntities(bn.descrs[0])
		}
		return bn.id
	}

	for _, bn := range b.nodes {
		switch {
		case bn.kind == "state" && bn.group:
			gr := &diagram.Group{ID: bn.id, Parent: b.parentOf[bn.id], Label: diagram.Text{Raw: labelOf(bn)},
				Direction: directionOf(bn.dir), Role: diagram.GroupStateComposite, Classes: classesOf(bn.id), Style: styleOf(bn.id)}
			if bn.region {
				gr.Role, gr.Label = diagram.GroupStateRegion, diagram.Text{}
			}
			if bn.dir == "TB" && !b.explicitDir(root, bn.id) {
				gr.Direction = diagram.DirUnset
			}
			g.Groups = append(g.Groups, gr)
		case bn.kind == "state":
			n := &diagram.Node{ID: bn.id, Group: b.parentOf[bn.id], Classes: classesOf(bn.id), Style: styleOf(bn.id)}
			n.Label = diagram.Text{Raw: labelOf(bn)}
			switch bn.shape {
			case "start":
				n.Shape, n.Label = diagram.ShapeStateStart, diagram.Text{}
			case "end":
				n.Shape, n.Label = diagram.ShapeStateEnd, diagram.Text{}
			case "fork":
				n.Shape = diagram.ShapeFork
			case "join":
				n.Shape = diagram.ShapeFork
				n.Extras = n.Extras.Set("mermaid", "fork-kind", "join")
			case "choice":
				n.Shape = diagram.ShapeChoice
			}
			if len(bn.descrs) > 1 {
				n.Extras = n.Extras.Set("mermaid", "descr", decodeEntities(strings.Join(bn.descrs[1:], "\n")))
			}
			g.Nodes = append(g.Nodes, n)
		case bn.kind == "note":
			n := &diagram.Node{ID: bn.id, Group: bn.scope, Shape: diagram.ShapeNote, Label: diagram.Text{Raw: decodeEntities(bn.text)}}
			n.Extras = n.Extras.Set("mermaid", "note-pos", bn.pos).Set("mermaid", "note-of", bn.target)
			g.Nodes = append(g.Nodes, n)
		}
	}
	// A state whose composite was overwritten by a note is in no group.
	known := map[string]bool{}
	for _, gr := range g.Groups {
		known[gr.ID] = true
	}
	for _, n := range g.Nodes {
		if !known[n.Group] {
			n.Group = ""
		}
	}
	for _, gr := range g.Groups {
		if !known[gr.Parent] {
			gr.Parent = ""
		}
	}
	for i, e := range b.edges {
		ed := &diagram.Edge{Key: "e" + strconv.Itoa(i), From: e.from, To: e.to, MinLen: 1, Label: diagram.Text{Raw: decodeEntities(e.label)}}
		if e.note != "" {
			ed.Line = diagram.LineDotted
			ed.Extras = ed.Extras.Set("mermaid", "note", e.note)
		} else {
			ed.ToMarker = diagram.MarkerArrow
		}
		g.Edges = append(g.Edges, ed)
	}
}

// explicitDir reports whether the document of group id has a direction
// statement.
func (b *stBuild) explicitDir(root []*sNode, id string) bool {
	_, ok := b.lastDir[id]
	return ok
}
