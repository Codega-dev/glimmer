package mermaid

import (
	"strconv"
	"strings"

	"github.com/ricochet2200/glimmer/diagram"
)

func init() { registerReader(diagram.KindER, readER) }

// readER reads an `erDiagram` document per erDiagram.jison and erDb.ts at
// Mermaid 12.4.1. The model follows what the renderer is given (the database's
// entities, relationships and subgraphs), not the statements:
//
//   - an entity is a Node named as written (a quoted name loses its quotes); its
//     alias is its Label, and its attributes are Node.Entity;
//   - a relationship is an Edge, solid when identifying and dotted when not,
//     with the cardinality at each end as a marker (FromMarker is the one
//     written first, beside the From entity);
//   - a subgraph is a Group (GroupPlain), nested as the database nests it;
//   - classDef, class, `:::` and style are Doc.Classes, Node.Classes and
//     Node.Style (Group.Classes and Group.Style for a subgraph).
//
// Mermaid's database has habits the reader keeps:
//   - an entity named like a subgraph is that subgraph: it is not a node, and
//     what was said of it (attributes, alias) is not modelled;
//   - the statements inside a subgraph are reduced before the subgraph exists,
//     so `A -- B` in `subgraph A` joins two entities, and `class`, `style` and
//     a relationship name a subgraph only when it was closed before them;
//   - a `class` or `style` of an id nothing declared yet does nothing;
//   - an alias counts only the first time one is given, an entity's styles
//     accumulate, and `direction` in a subgraph sets that subgraph's;
//   - the value of a `class`, `style`, `classDef` and `accTitle` statement is a
//     member of the subgraph that holds it, as a name: an entity that happens
//     to have that name is pulled in.
//
// Statements the grammar accepts and the database does nothing with are raw:
// an empty `accDescr { }`, and a `class` or `style` none of whose ids exist.
func readER(f *frame, d *diagram.Doc) []core {
	d.Graph = &diagram.GraphData{}
	p := newERParser(f)
	p.toks = newScanner(string(f.text.b), erRules).tokens()
	if p.toks[0].kind != ekERDiagram {
		// Mermaid rejects a text that does not start with the keyword.
		if body := f.bodyCore(); body != nil {
			return []core{*body}
		}
		return nil
	}
	hdr := p.next()
	p.cores = append(p.cores, core{start: p.tokStart(hdr), end: p.stmtEnd(hdr), kind: "header"})
	root := p.document(false)

	b := &erBuild{p: p, d: d, refs: map[int][]diagram.Ref{}, entities: map[string]*dbEntity{},
		classes: map[string]*dbClass{}, subLookup: map[string]*dbSub{}}
	b.run(root)
	for i := range p.cores {
		if rs := b.refs[i]; len(rs) > 0 && p.cores[i].kind != kindRaw {
			p.cores[i].refs = b.resolve(rs)
		}
	}
	return p.cores
}

// dbEntity is an entity as erDb's entities map holds it.
type dbEntity struct {
	name, alias string
	attrs       []diagram.EntityAttribute
	classes     []string
	styles      []string
}

type dbRel struct {
	a, b       string
	role       string
	cardL      int
	cardR      int
	identified bool
	core       int
}

type dbClass struct {
	name   string
	styles []string
}

// dbSub is a subgraph as erDb's list holds it.
type dbSub struct {
	id, title string
	nodes     []string
	dir       string
	dirCore   int
	classes   []string
	styles    []string
	node      *eNode
}

// item is one value of a statement's list: a name, or a direction.
type item struct {
	s    string
	dir  bool
	core int
}

type erBuild struct {
	p    *erParser
	d    *diagram.Doc
	refs map[int][]diagram.Ref

	entities   map[string]*dbEntity
	entOrder   []string
	rels       []*dbRel
	classes    map[string]*dbClass
	classOrder []string
	subs       []*dbSub
	subLookup  map[string]*dbSub

	accTitleCore, accDescrCore int
	dirCore                    int
}

func (b *erBuild) ref(core int, elem, part string) {
	if core < 0 {
		return
	}
	b.refs[core] = append(b.refs[core], diagram.Ref{Elem: elem, Part: part})
}

func (b *erBuild) run(root []*eNode) {
	b.accTitleCore, b.accDescrCore, b.dirCore = -1, -1, -1
	b.assignGroups(root, "")
	b.execDoc(root, 0)
	b.finish(root)
}

// assignGroups records, for every core, the scope whose body holds it.
func (b *erBuild) assignGroups(doc []*eNode, scope string) {
	cores := b.p.cores
	for _, n := range doc {
		cores[n.core].group = scope
		switch n.kind {
		case "entity":
			if n.hasBlock {
				// The block's own statements sit in a group of their own, so a
				// statement written on the same line as one does not set the
				// indentation of the diagram's body.
				for _, a := range n.attrs {
					cores[a.core].group = erBlockGroup(n.end.name)
				}
				cores[n.closer].group = erBlockGroup(n.end.name)
			}
		case "subgraph":
			cores[n.closer].group = n.id
			b.assignGroups(n.body, n.id)
		}
	}
}

// erBlockGroup is the Stmt.Group of the attributes and the closing brace of an
// entity's block: not a group of the model (its name starts with a NUL).
func erBlockGroup(entity string) string { return "\x00attrs:" + entity }

// addEntity is erDb.addEntity.
func (b *erBuild) addEntity(name, alias string, core int) *dbEntity {
	e := b.entities[name]
	if e == nil {
		e = &dbEntity{name: name, alias: alias}
		b.entities[name] = e
		b.entOrder = append(b.entOrder, name)
		if alias != "" {
			b.ref(core, "id:"+name, "label")
		}
	} else if e.alias == "" && alias != "" {
		e.alias = alias
		b.ref(core, "id:"+name, "label")
	}
	b.ref(core, "id:"+name, "decl")
	return e
}

// setClass is erDb.setClass: the names go to an entity and to a subgraph of that
// id that exist now.
func (b *erBuild) setClass(ids, names []string, core int) {
	for _, id := range ids {
		if e := b.entities[id]; e != nil {
			e.classes = append(e.classes, names...)
			b.ref(core, "id:"+id, "classes")
		} else if s := b.subLookup[id]; s != nil {
			b.ref(core, "id:"+id, "classes")
		}
		if s := b.subLookup[id]; s != nil {
			s.classes = append(s.classes, names...)
		}
	}
}

// addCSSStyles is erDb.addCssStyles.
func (b *erBuild) addCSSStyles(ids, styles []string, core int) bool {
	any := false
	for _, id := range ids {
		e, s := b.entities[id], b.subLookup[id]
		if e != nil {
			e.styles = append(e.styles, styles...)
		}
		if s != nil {
			s.styles = append(s.styles, styles...)
		}
		if e != nil || s != nil {
			b.ref(core, "id:"+id, "style")
			any = true
		}
	}
	return any
}

func (b *erBuild) addClass(ids, styles []string, core int) {
	for _, id := range ids {
		c := b.classes[id]
		if c == nil {
			c = &dbClass{name: id}
			b.classes[id] = c
			b.classOrder = append(b.classOrder, id)
		}
		c.styles = append(c.styles, styles...)
		b.ref(core, "class:"+id, "style")
	}
}

// endNames lists the names of a relationship's ends, which the statement's value holds.
func (b *erBuild) endNames(es ...*eEnd) []item {
	var out []item
	for _, e := range es {
		out = append(out, item{s: e.name})
	}
	return out
}

// execDoc runs the statements in the order the parser reduces them and returns
// the list the enclosing `document` collects: names, and directions that sit in
// a subgraph.
func (b *erBuild) execDoc(doc []*eNode, depth int) []item {
	var list []item
	for _, n := range doc {
		switch n.kind {
		case "entity":
			var alias string
			if n.hasAlias {
				alias = n.alias
			}
			b.addEntity(n.end.name, alias, n.core)
			if n.hasBlock {
				e := b.entities[n.end.name]
				for _, a := range n.attrs {
					b.ref(a.core, "id:"+n.end.name, "decl")
					b.ref(a.core, "id:"+n.end.name, "attr:"+strconv.Itoa(len(e.attrs)))
					e.attrs = append(e.attrs, diagram.EntityAttribute{Type: a.typ, Name: a.name, Keys: a.keys, Comment: a.comment})
				}
				b.ref(n.closer, "id:"+n.end.name, "decl")
			}
			if len(n.end.classes) > 0 {
				b.setClass([]string{n.end.name}, n.end.classes, n.core)
			}
			list = append(list, item{s: n.end.name})
		case "relation":
			b.addEntity(n.a.name, "", n.core)
			b.addEntity(n.b.name, "", n.core)
			r := &dbRel{a: n.a.name, b: n.b.name, role: n.role, cardL: n.cardL, cardR: n.cardR, identified: n.identifying, core: n.core}
			b.rels = append(b.rels, r)
			k := "edge:e" + strconv.Itoa(len(b.rels)-1)
			b.ref(n.core, k, "decl")
			b.ref(n.core, k, "label")
			if len(n.a.classes) > 0 {
				b.setClass([]string{n.a.name}, n.a.classes, n.core)
			}
			if len(n.b.classes) > 0 {
				b.setClass([]string{n.b.name}, n.b.classes, n.core)
			}
			list = append(list, b.endNames(n.a, n.b)...)
		case "classDef":
			b.addClass(n.ids, n.styles, n.core)
			list = append(list, item{s: n.word})
		case "style":
			if !b.addCSSStyles(n.ids, n.styles, n.core) {
				b.p.cores[n.core].kind = kindRaw
				b.refs[n.core] = nil
			}
			list = append(list, item{s: n.word})
		case "class":
			before := len(b.refs[n.core])
			b.setClass(n.ids, n.names, n.core)
			if len(b.refs[n.core]) == before {
				b.p.cores[n.core].kind = kindRaw
			}
			list = append(list, item{s: n.word})
		case "dir":
			if depth == 0 {
				b.d.Direction = directionOf(n.value)
				b.dirCore = n.core
			} else {
				list = append(list, item{s: n.value, dir: true, core: n.core})
			}
		case "accTitle":
			b.accTitleCore = n.core
			b.d.AccTitle = n.value
			list = append(list, item{s: n.value})
		case "accDescr":
			b.accDescrCore = n.core
			b.d.AccDescr = n.value
			list = append(list, item{s: n.value})
		case "subgraph":
			inner := b.execDoc(n.body, depth+1)
			b.addSubGraph(n, inner)
			list = append(list, item{s: n.id})
		}
	}
	return list
}

// addSubGraph is erDb.addSubGraph, with its uniq and makeUniq.
func (b *erBuild) addSubGraph(n *eNode, list []item) {
	s := &dbSub{id: strings.TrimSpace(n.id), title: strings.TrimSpace(n.title), dirCore: -1, node: n}
	seen := map[string]bool{}
	for _, it := range list {
		if it.dir {
			s.dir, s.dirCore = it.s, it.core
			continue
		}
		t := strings.TrimSpace(it.s)
		if t == "" || seen[t] {
			continue
		}
		seen[t] = true
		s.nodes = append(s.nodes, t)
	}
	taken := map[string]bool{}
	for _, o := range b.subs {
		for _, id := range o.nodes {
			taken[id] = true
		}
	}
	var keep []string
	for _, id := range s.nodes {
		if !taken[id] {
			keep = append(keep, id)
		}
	}
	s.nodes = keep
	first := b.subLookup[s.id] == nil
	b.subs = append(b.subs, s)
	b.subLookup[s.id] = s
	if first {
		b.ref(n.core, "group:"+s.id, "decl")
		b.ref(n.core, "group:"+s.id, "label")
		b.ref(n.closer, "group:"+s.id, "end")
		if s.dirCore >= 0 {
			b.ref(s.dirCore, "group:"+s.id, "direction")
		}
	}
}

// resolve turns the id: placeholders of refs into node: or group: elements, and
// drops the parts only a node has from a group.
func (b *erBuild) resolve(rs []diagram.Ref) []diagram.Ref {
	var out []diagram.Ref
	seen := map[diagram.Ref]bool{}
	for _, r := range rs {
		if id, ok := strings.CutPrefix(r.Elem, "id:"); ok {
			if b.subLookup[id] != nil {
				switch {
				case r.Part == "label", r.Part == "attrs", strings.HasPrefix(r.Part, "attr:"):
					continue
				}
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
func (b *erBuild) finish(root []*eNode) {
	d := b.d
	g := d.Graph
	b.ref(b.accTitleCore, "doc", "accTitle")
	b.ref(b.accDescrCore, "doc", "accDescr")
	b.ref(b.dirCore, "doc", "direction")

	for _, name := range b.classOrder {
		if d.Classes == nil {
			d.Classes = map[string]*diagram.ClassDef{}
		}
		d.Classes[name] = &diagram.ClassDef{Name: name, Style: diagram.ParseStyle(strings.Join(b.classes[name].styles, ","))}
		d.ClassOrder = append(d.ClassOrder, name)
	}

	// erDb.getData: the parent of each name, from the last subgraph to the
	// first, so the inner one (listed first) has the last word.
	parent := map[string]string{}
	for i := len(b.subs) - 1; i >= 0; i-- {
		s := b.subs[i]
		for _, id := range s.nodes {
			if !wouldCycle(id, s.id, parent) {
				parent[id] = s.id
			}
		}
	}

	cls := func(in []string) []string {
		var out []string
		seen := map[string]bool{}
		for _, c := range in {
			if !seen[c] {
				seen[c] = true
				out = append(out, c)
			}
		}
		return out
	}
	style := func(in []string) diagram.Style {
		if len(in) == 0 {
			return diagram.Style{}
		}
		return diagram.ParseStyle(strings.Join(in, ","))
	}

	// Groups are in the order of their headers, outer first.
	var subs []*dbSub
	seenSub := map[string]bool{}
	var walk func(doc []*eNode)
	walk = func(doc []*eNode) {
		for _, n := range doc {
			if n.kind != "subgraph" {
				continue
			}
			if !seenSub[n.id] {
				seenSub[n.id] = true
				for _, s := range b.subs {
					if s.node == n {
						subs = append(subs, s)
					}
				}
			}
			walk(n.body)
		}
	}
	walk(root)
	for _, s := range subs {
		last := b.subLookup[s.id]
		gr := &diagram.Group{ID: s.id, Parent: parent[s.id], Label: diagram.Text{Raw: s.title},
			Direction: directionOf(s.dir), Classes: cls(last.classes), Style: style(last.styles)}
		if s.dir == "" {
			gr.Direction = diagram.DirUnset
		}
		g.Groups = append(g.Groups, gr)
	}

	for _, name := range b.entOrder {
		if b.subLookup[name] != nil {
			continue
		}
		e := b.entities[name]
		label := name
		if e.alias != "" {
			label = e.alias
		}
		n := &diagram.Node{ID: name, Label: diagram.Text{Raw: label}, Group: parent[name], Classes: cls(e.classes), Style: style(e.styles),
			Entity: &diagram.EntityData{Attributes: e.attrs}}
		g.Nodes = append(g.Nodes, n)
	}

	for i, r := range b.rels {
		e := &diagram.Edge{Key: "e" + strconv.Itoa(i), From: r.a, To: r.b, MinLen: 1, Label: diagram.Text{Raw: r.role},
			FromMarker: cardMarker(r.cardL), ToMarker: cardMarker(r.cardR)}
		if !r.identified {
			e.Line = diagram.LineDotted
		}
		g.Edges = append(g.Edges, e)
	}
}

// wouldCycle is wouldCreateContainmentCycle: parent is child or one of its
// descendants.
func wouldCycle(child, parent string, parentOf map[string]string) bool {
	seen := map[string]bool{}
	for cur, ok := parent, true; ok && !seen[cur]; cur, ok = parentOf[cur], parentOf[cur] != "" {
		if cur == child {
			return true
		}
		seen[cur] = true
	}
	return false
}

// cardMarker maps a cardinality token to the marker drawn for it.
func cardMarker(kind int) diagram.Marker {
	switch kind {
	case ekZeroOrOne:
		return diagram.MarkerZeroOrOne
	case ekZeroOrMore:
		return diagram.MarkerZeroOrMore
	case ekOneOrMore:
		return diagram.MarkerOneOrMore
	case ekMDParent:
		return diagram.MarkerMDParent
	}
	return diagram.MarkerOne
}
