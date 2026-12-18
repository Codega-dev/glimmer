package mermaid

import (
	"sort"
	"strconv"
	"strings"

	"github.com/ricochet2200/glimmer/diagram"
)

func init() { registerReader(diagram.KindMindmap, readMindmap) }

// readMindmap reads a `mindmap` document per mindmap.jison and mindmapDb.ts at
// Mermaid 12.4.1 (the lexer is mindmap_lex.go, the grammar mindmap_parse.go).
//
// The model follows the database. A node is a Node with the key "m0", "m1", ...
// in the order of the text, a Mind payload (the id the author wrote, and the
// icon) and its classes; the tree is the edges, a parent's to each child. A node
// with no shape has the Shape "" and its text is also its id.
//
// How the database places a node is kept to the letter. The first node is the
// root and its indentation is the base; every other node's level is its
// indentation less that, and its parent is the last node before it whose level
// is lower. The indentation only has to be deeper than the parent's, never a
// multiple of anything: `B` at 8 spaces and `C` at 6 under `A` at 4 are siblings.
// A level counts characters, a tab as much as a space. A node whose level is not
// above 0, which has no parent, is a second root, and Mermaid rejects it.
//
// `::icon(name)` and `:::classes` belong to the node written before them (the last
// of several wins); with no node before them Mermaid rejects them.
//
// What Mermaid rejects, or accepts and ignores, is a raw statement and changes
// nothing in the model, and the rest still reads:
//   - a line the grammar does not accept (an unclosed shape, a second statement
//     on one line, a stray word where the header goes);
//   - a node that would be a second root;
//   - an icon or a class with no node before it, or after a node that was raw;
//   - `:::` and `::icon()` with nothing after them, which Mermaid reads and ignores;
//   - a blank line of spaces right after the header, or after a comment that ends
//     a line, which Mermaid's grammar has no stop for (that line alone is raw).
//
// Settings: `mindmap.colorBy`, `mindmap.padding` and `mindmap.maxNodeWidth` of
// the front matter or an init directive; the layout algorithm is not read.
func readMindmap(f *frame, d *diagram.Doc) []core {
	d.Graph = &diagram.GraphData{}
	t := string(f.text.b)
	p := newMindParser(t)
	if !p.parseHeader() {
		if body := f.bodyCore(); body != nil {
			return []core{*body}
		}
		return nil
	}
	p.parseDocument()

	rd := &mindReader{f: f, d: d, p: p}
	rd.cores = append(rd.cores, core{start: rd.srcAt(p.header.s), end: rd.srcEnd(p.headerEnd), kind: "header"})
	rd.build()
	rd.settings()
	return rd.cores
}

type mindReader struct {
	f     *frame
	d     *diagram.Doc
	p     *mindParser
	cores []core

	// stack holds the open nodes, their levels strictly rising.
	stack []mindOpen
	base  int
	nodes []*diagram.Node
	// last is the node the next icon or class decorates, nil when the line
	// before was rejected or there is none.
	last *diagram.Node
	// icon and class are the cores of the latest icon and class statement of
	// the node, so an earlier one gives up its refs.
	icon, class map[*diagram.Node]int
}

type mindOpen struct {
	level int
	node  *diagram.Node
}

func (r *mindReader) srcAt(i int) int {
	if i >= len(r.f.text.o) {
		return len(r.f.src)
	}
	return min(r.f.text.o[i], len(r.f.src))
}

func (r *mindReader) srcEnd(i int) int {
	if i <= 0 {
		return 0
	}
	return min(r.f.text.o[i-1]+1, len(r.f.src))
}

func (r *mindReader) raw(start, end int) {
	r.cores = append(r.cores, core{start: r.srcAt(start), end: r.srcEnd(end), kind: kindRaw})
}

// mindShape is the model's shape of a database node type.
func mindShape(typ int) diagram.Shape {
	switch typ {
	case mindRounded:
		return diagram.ShapeRound
	case mindRect:
		return diagram.ShapeRect
	case mindCircle:
		return diagram.ShapeCircle
	case mindCloud:
		return diagram.ShapeMindCloud
	case mindBang:
		return diagram.ShapeMindBang
	case mindHexagon:
		return diagram.ShapeHexagon
	}
	return ""
}

// build walks the parser's items in text order, as the database's actions run.
func (r *mindReader) build() {
	r.icon, r.class = map[*diagram.Node]int{}, map[*diagram.Node]int{}
	g := r.d.Graph
	for _, it := range r.p.out {
		if it.raw != nil {
			r.raw(it.raw.start, it.raw.end)
			if !it.raw.bare {
				r.last = nil
			}
			continue
		}
		st := it.stmt
		switch st.kind {
		case "node":
			n := st.node
			level := n.level
			isRoot := len(r.nodes) == 0
			if isRoot {
				r.base, level = level, 0
			} else {
				level -= r.base
			}
			at := sort.Search(len(r.stack), func(i int) bool { return r.stack[i].level >= level }) - 1
			if at < 0 && !isRoot {
				// mindmapDb.addNode: "There can be only one root."
				r.raw(st.start, st.end)
				r.last = nil
				continue
			}
			key := "m" + strconv.Itoa(len(r.nodes))
			node := &diagram.Node{
				ID:    key,
				Label: diagram.Text{Raw: decodeEntities(n.descr), Markdown: n.quote == 2},
				Shape: mindShape(n.typ),
				Mind:  &diagram.MindData{Ident: decodeEntities(n.id)},
			}
			g.Nodes = append(g.Nodes, node)
			if at >= 0 {
				g.Edges = append(g.Edges, &diagram.Edge{Key: "e" + strconv.Itoa(len(g.Edges)), From: r.stack[at].node.ID, To: key})
			}
			r.stack = append(r.stack[:at+1], mindOpen{level, node})
			r.nodes = append(r.nodes, node)
			r.last = node
			r.cores = append(r.cores, core{start: r.srcAt(st.start), end: r.srcEnd(st.end), kind: "node", refs: mindNodeRefs(key)})
		case "icon", "class":
			node := r.last
			if node == nil {
				// decorateNode on no node: a TypeError in Mermaid.
				r.raw(st.start, st.end)
				continue
			}
			c := core{start: r.srcAt(st.start), end: r.srcEnd(st.end), kind: st.kind}
			part, seen := "icon", r.icon
			if st.kind == "icon" {
				node.Mind.Icon = decodeEntities(st.value)
			} else {
				part, seen = "classes", r.class
				node.Classes = strings.Fields(decodeEntities(st.value))
			}
			if prev, ok := seen[node]; ok {
				// The last of a repeated decoration is the one that counts.
				r.cores[prev].refs = nil
			}
			c.refs = []diagram.Ref{{Elem: "node:" + node.ID, Part: part}}
			r.cores = append(r.cores, c)
			seen[node] = len(r.cores) - 1
		}
	}
}

func mindNodeRefs(key string) []diagram.Ref {
	e := "node:" + key
	return []diagram.Ref{{Elem: e, Part: "decl"}, {Elem: e, Part: "label"}, {Elem: e, Part: "shape"}, {Elem: e, Part: "ident"}}
}

// settings copies the options of the `mindmap` section of the document's
// configuration the view can honour.
func (r *mindReader) settings() {
	cfg := cfgMap(frameConfig(r.f, "mindmap"), "mindmap")
	s := diagram.MindSettings{ColorBy: cfgStr(cfg, "colorBy"), Padding: cfgNum(cfg, "padding"), MaxNodeWidth: cfgNum(cfg, "maxNodeWidth")}
	if s.ColorBy != diagram.MindColorByBranch && s.ColorBy != diagram.MindColorByDepth {
		s.ColorBy = ""
	}
	if s != (diagram.MindSettings{}) {
		r.d.Graph.Mind = &s
	}
}
