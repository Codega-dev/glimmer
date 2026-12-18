package mermaid

import (
	"sort"
	"strconv"

	"github.com/ricochet2200/glimmer/diagram"
)

func init() { registerReader(diagram.KindArchitecture, readArchitecture) }

// readArchitecture reads an `architecture-beta` document per
// architecture.langium (and the common and arch grammars it imports), its value
// converters and architectureDb.ts at Mermaid 12.4.1.
//
// The model follows the database:
//   - a group is a Group of role GroupArchGroup with its icon in Group.Arch and its
//     title as its label; a service and a junction are Nodes with Node.Arch, a
//     service's title as its label; `in` is Group.Parent and Node.Group;
//   - an edge joins two nodes, with the side each end leaves from, an arrowhead
//     (MarkerArrow) where the arrow has `<` or `>`, its title as its label, and
//     FromGroup/ToGroup for `{group}`;
//   - `align row` and `align column` are GraphData.Aligns;
//   - `title`, `accTitle` and `accDescr` (a line, or a braced block) are the
//     document's; when one is given twice the last wins, and an earlier one is a
//     statement with no facet;
//   - the options of the `architecture` configuration are GraphData.Arch.
//
// What the database does with the statements is applied in its own order:
// groups, then services, then junctions, then edges, then alignments, each in the
// order of the text. So a service may name a group declared after it and an edge
// may join nodes declared after it, but a group's parent must come first. A
// statement the database rejects is raw: an id already used (by anything), a
// parent that is not a group declared earlier or is the node itself, an edge to
// an id that is not a service or junction (a group's id is no better than an
// unknown one: the database fails on it), a `{group}` end on a node whose group
// is the other end's, an alignment of a name that is not a service or junction or
// that repeats one. Where Mermaid rejects the whole text the reader keeps what
// reads.
//
// What the grammar does not accept is raw too, a statement running to the end of
// its line, with the rest still read: a statement not ended by a line break, an
// id Chevrotain's token order splits (one that starts with L, R, T or B, or with
// `title`), a keyword used as an id (`in`, `row`, `service`), an icon or a title
// in brackets that is not written as the grammar says. A header other than
// `architecture-beta` (`architecture`) makes the whole body one raw statement.
func readArchitecture(f *frame, d *diagram.Doc) []core {
	g := &diagram.GraphData{}
	d.Graph = g
	t := string(f.text.b)
	toks, hidden := lexArch(t)

	i := 0
	for toks[i].kind == atNewline {
		i++
	}
	if toks[i].kind != atHeader {
		if body := f.bodyCore(); body != nil {
			return []core{*body}
		}
		return nil
	}
	r := &archReader{f: f, t: t, toks: toks, d: d, g: g}
	hdr := toks[i]
	end := hdr.end
	if toks[i+1].kind == atNewline {
		end = toks[i+1].end
	}
	r.cores = append(r.cores, core{start: r.srcAt(hdr.start), end: r.srcEnd(end), kind: "header"})
	i++
	var items []*archItem
	for i < len(toks) && toks[i].kind != atEOF {
		if toks[i].kind == atNewline {
			i++
			continue
		}
		st, next, ok := parseArchStmt(toks, i)
		if !ok {
			j := st.first
			if stop := min(next, len(toks)-1); stop > j {
				j = stop
			}
			for j < len(toks)-1 && toks[j].kind != atNewline {
				j++
			}
			e := toks[j].end
			r.cores = append(r.cores, core{start: r.srcAt(toks[st.first].start), end: r.srcEnd(e), kind: kindRaw})
			i = j + 1
			continue
		}
		it := &archItem{st: st, core: len(r.cores)}
		r.cores = append(r.cores, core{start: r.srcAt(toks[st.first].start), end: r.srcEnd(toks[st.nl].end), kind: st.kind})
		items = append(items, it)
		i = next
	}
	r.database(items)
	r.settings()

	// A block the grammar hides is a comment, unless a statement holds it.
	for _, h := range hidden {
		a, b := r.srcAt(h.start), r.srcEnd(h.end)
		inside := false
		for _, c := range r.cores {
			if c.start <= a && b <= c.end {
				inside = true
				break
			}
		}
		if !inside {
			r.cores = append(r.cores, core{start: a, end: b, kind: kindComment})
		}
	}
	sort.SliceStable(r.cores, func(x, y int) bool { return r.cores[x].start < r.cores[y].start })
	return r.cores
}

// archItem is a statement the grammar accepted and the database may reject.
type archItem struct {
	st   archStmt
	core int
	// bad is set when the database rejects the statement.
	bad bool
}

type archReader struct {
	f     *frame
	t     string
	toks  []atok
	d     *diagram.Doc
	g     *diagram.GraphData
	cores []core
}

// srcAt is the source offset of text position i.
func (r *archReader) srcAt(i int) int {
	if i >= len(r.f.text.o) {
		return len(r.f.src)
	}
	return min(r.f.text.o[i], len(r.f.src))
}

// srcEnd is the source offset just after the text byte before position i.
func (r *archReader) srcEnd(i int) int {
	if i <= 0 {
		return 0
	}
	return min(r.f.text.o[i-1]+1, len(r.f.src))
}

var archSides = map[byte]diagram.Side{'L': diagram.SideLeft, 'R': diagram.SideRight, 'T': diagram.SideTop, 'B': diagram.SideBottom}

// database applies the statements to the model in the order of
// architectureParser.ts's populateDb, and makes raw the ones the database throws
// on.
func (r *archReader) database(items []*archItem) {
	g, d := r.g, r.d
	registered := map[string]string{} // id -> "node" or "group"
	nodes := map[string]*diagram.Node{}
	var nodeOrder []*archItem
	var edges, aligns []*archItem

	parentOK := func(id, parent string) bool {
		return parent == "" || (parent != id && registered[parent] == "group")
	}
	for _, it := range items {
		if it.st.kind == "group" {
			s := it.st
			if registered[s.id] != "" || !parentOK(s.id, s.in) {
				it.bad = true
				continue
			}
			registered[s.id] = "group"
			gr := &diagram.Group{ID: s.id, Parent: s.in, Role: diagram.GroupArchGroup, Label: diagram.Text{Raw: s.title},
				Arch: &diagram.ArchData{Icon: s.icon}}
			g.Groups = append(g.Groups, gr)
			e := "group:" + s.id
			r.cores[it.core].refs = []diagram.Ref{{Elem: e, Part: "decl"}, {Elem: e, Part: "label"}, {Elem: e, Part: "icon"}, {Elem: e, Part: "parent"}}
		}
	}
	for _, kind := range []string{"service", "junction"} {
		for _, it := range items {
			s := it.st
			if s.kind != kind {
				continue
			}
			if registered[s.id] != "" || !parentOK(s.id, s.in) {
				it.bad = true
				continue
			}
			registered[s.id] = "node"
			n := &diagram.Node{ID: s.id, Group: s.in, Label: diagram.Text{Raw: s.title},
				Arch: &diagram.ArchData{Junction: kind == "junction", Icon: s.icon, IconText: s.text}}
			nodes[s.id] = n
			nodeOrder = append(nodeOrder, it)
			e := "node:" + s.id
			r.cores[it.core].refs = []diagram.Ref{{Elem: e, Part: "decl"}, {Elem: e, Part: "label"}, {Elem: e, Part: "icon"}, {Elem: e, Part: "icontext"}, {Elem: e, Part: "group"}}
		}
	}
	// The model lists nodes in the order of the text, services and junctions
	// together.
	sort.SliceStable(nodeOrder, func(a, b int) bool { return nodeOrder[a].st.first < nodeOrder[b].st.first })
	for _, it := range nodeOrder {
		g.Nodes = append(g.Nodes, nodes[it.st.id])
	}
	for _, it := range items {
		switch it.st.kind {
		case "edge":
			edges = append(edges, it)
		case "align":
			aligns = append(aligns, it)
		}
	}
	for _, it := range edges {
		s := it.st
		l, rr := nodes[s.lhs], nodes[s.rhs]
		// An id that is a group passes the database's existence check and then
		// fails on its `in`, so it is no better than one that does not exist.
		if l == nil || rr == nil {
			it.bad = true
			continue
		}
		if s.lhsGroup && l.Group != "" && rr.Group != "" && l.Group == rr.Group {
			it.bad = true
			continue
		}
		if s.rhsGroup && l.Group != "" && rr.Group != "" && l.Group == rr.Group {
			it.bad = true
			continue
		}
		e := &diagram.Edge{Key: "e" + strconv.Itoa(len(g.Edges)), From: s.lhs, To: s.rhs, Label: diagram.Text{Raw: s.label},
			FromSide: archSides[s.lhsDir], ToSide: archSides[s.rhsDir], FromGroup: s.lhsGroup, ToGroup: s.rhsGroup}
		if s.lhsInto {
			e.FromMarker = diagram.MarkerArrow
		}
		if s.rhsInto {
			e.ToMarker = diagram.MarkerArrow
		}
		g.Edges = append(g.Edges, e)
		el := "edge:" + e.Key
		r.cores[it.core].refs = []diagram.Ref{{Elem: el, Part: "decl"}, {Elem: el, Part: "from-side"}, {Elem: el, Part: "to-side"},
			{Elem: el, Part: "from-head"}, {Elem: el, Part: "to-head"}, {Elem: el, Part: "label"},
			{Elem: el, Part: "from-group"}, {Elem: el, Part: "to-group"}}
	}
	for _, it := range aligns {
		s := it.st
		seen := map[string]bool{}
		bad := false
		for _, m := range s.members {
			if nodes[m] == nil || seen[m] {
				bad = true
			}
			seen[m] = true
		}
		if bad {
			it.bad = true
			continue
		}
		a := diagram.ArchAlign{Key: "a" + strconv.Itoa(len(g.Aligns)), Dir: s.dir, Members: append([]string(nil), s.members...)}
		g.Aligns = append(g.Aligns, a)
		r.cores[it.core].refs = []diagram.Ref{{Elem: "align:" + a.Key, Part: "decl"}}
	}

	// The title statements: the last of each kind counts.
	last := map[string]int{}
	for _, it := range items {
		switch s := it.st; s.kind {
		case "title":
			d.Title = s.value
		case "accTitle":
			d.AccTitle = s.value
		case "accDescr":
			d.AccDescr = s.value
		default:
			continue
		}
		last[it.st.kind] = it.core
	}
	for kind, idx := range last {
		r.cores[idx].refs = []diagram.Ref{{Elem: "doc", Part: kind}}
	}
	for _, it := range items {
		if it.bad {
			r.cores[it.core].kind = kindRaw
			r.cores[it.core].refs = nil
		}
	}
}

// settings copies the options of the `architecture` section of the document's
// configuration. Left out: `useMaxWidth`, which the page decides.
func (r *archReader) settings() {
	cfg := cfgMap(frameConfig(r.f, "architecture"), "architecture")
	s := diagram.ArchSettings{
		IconSize: cfgNum(cfg, "iconSize"), Padding: cfgNum(cfg, "padding"), FontSize: cfgNum(cfg, "fontSize"),
		Randomize: cfgBool(cfg, "randomize"), NodeSeparation: cfgNum(cfg, "nodeSeparation"),
		IdealEdgeLengthMultiplier: cfgNum(cfg, "idealEdgeLengthMultiplier"), EdgeElasticity: cfgNum(cfg, "edgeElasticity"),
		NumIter: cfgNum(cfg, "numIter"), Seed: cfgNum(cfg, "seed"),
	}
	if s != (diagram.ArchSettings{}) {
		r.g.Arch = &s
	}
}
