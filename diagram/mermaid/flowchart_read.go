package mermaid

import (
	"sort"
	"strconv"
	"strings"

	"github.com/ricochet2200/glimmer/diagram"
)

func init() { registerReader(diagram.KindFlowchart, readFlowchart) }

// braceEdits is flowParser.ts's `src.replace(/}\s*\n/g, '}\n')`: whitespace
// after a closing brace that ends a line goes, blank lines with it.
func braceEdits(s string) []edit {
	var out []edit
	for i := 0; i < len(s); i++ {
		if s[i] != '}' {
			continue
		}
		end := spaceRunEnd(s, i+1)
		if nl := strings.LastIndexByte(s[i+1:end], '\n'); nl >= 0 {
			out = append(out, edit{i + 1, i + 1 + nl, ""})
			i = end - 1
		}
	}
	return out
}

// readFlowchart reads a `graph` or `flowchart` document per flow.jison and
// flowDb.ts at Mermaid 12.4.1.
func readFlowchart(f *frame, d *diagram.Doc) []core {
	text := f.text.apply(braceEdits(string(f.text.b)))
	sc := newScanner(string(text.b), flowRules)
	p := &parser{src: f.src, text: text, toks: sc.tokens(), b: newBuilder()}
	p.run()

	d.Direction = directionOf(p.dirWord)
	if p.dirWord == "" && p.hasHeader {
		d.Direction = diagram.DirTB
	}
	p.finish(d)
	cores := p.cores
	resolveRefs(cores, d)
	return cores
}

// finish turns the builder into the model.
func (p *parser) finish(d *diagram.Doc) {
	b := p.b
	g := &diagram.GraphData{}
	d.Graph = g
	d.AccTitle, d.AccDescr = b.accTitle, b.accDescr
	if b.hasDefaultStyle {
		d.Extras = d.Extras.Set("mermaid", "linkstyle-default", strings.Join(b.defaultStyle, ","))
	}
	if b.defaultInterp != "" {
		d.Extras = d.Extras.Set("mermaid", "linkstyle-default-interpolate", b.defaultInterp)
	}
	if p.dirWord != "" && directionOf(p.dirWord) == diagram.DirUnset {
		d.Extras = d.Extras.Set("mermaid", "direction", p.dirWord)
	}

	for _, name := range b.clsOrder {
		c := b.classes[name]
		if d.Classes == nil {
			d.Classes = map[string]*diagram.ClassDef{}
		}
		d.Classes[name] = &diagram.ClassDef{Name: name, Style: diagram.ParseStyle(strings.Join(c.decls, ";"))}
		d.ClassOrder = append(d.ClassOrder, name)
	}

	// Groups in the order their headers appear; Mermaid lists them by when
	// they close, innermost first.
	subs := append([]*fsub(nil), b.subs...)
	sort.SliceStable(subs, func(i, j int) bool { return subs[i].seq < subs[j].seq })
	parent := map[string]string{}
	nodeGroup := map[string]string{}
	for _, sg := range b.subs {
		for _, m := range sg.members {
			if b.subMap[m] != nil {
				// Mermaid's wouldCreateContainmentCycle: a group never
				// goes inside one of its own descendants.
				cycle := false
				for cur, n := sg.id, 0; cur != "" && n <= len(b.subs); cur, n = parent[cur], n+1 {
					if cur == m {
						cycle = true
						break
					}
				}
				if !cycle {
					parent[m] = sg.id
				}
			} else {
				nodeGroup[m] = sg.id
			}
		}
	}
	for _, sg := range subs {
		gr := &diagram.Group{
			ID:        sg.id,
			Parent:    parent[sg.id],
			Label:     diagram.Text{Raw: decodeEntities(sg.title), Markdown: sg.typ == "markdown"},
			Direction: directionOf(sg.dir),
			Classes:   sg.classes,
		}
		if v := b.vmap[sg.id]; v != nil && len(v.styles) > 0 {
			gr.Style = diagram.ParseStyle(strings.Join(v.styles, ","))
		}
		if sg.data != "" {
			gr.Extras = gr.Extras.Set("mermaid", "data", sg.data)
		}
		g.Groups = append(g.Groups, gr)
	}

	for _, v := range b.vertices {
		if b.subMap[v.id] != nil {
			continue
		}
		n := &diagram.Node{
			ID:      v.id,
			Label:   diagram.Text{Raw: decodeEntities(v.text), Markdown: v.labelType == "markdown"},
			Group:   nodeGroup[v.id],
			Classes: v.classes,
		}
		if len(v.styles) > 0 {
			n.Style = diagram.ParseStyle(strings.Join(v.styles, ","))
		}
		switch {
		case v.typ == "":
		case v.named:
			if s, ok := namedShapes[v.typ]; ok {
				n.Shape = s
			} else {
				n.Shape = diagram.ShapeRect
				n.Extras = n.Extras.Set("mermaid", "shape", v.typ)
			}
		default:
			n.Shape = classicShapes[v.typ]
		}
		if v.link != nil {
			l := *v.link
			n.Link = &l
			if v.linkArgs != "" {
				n.Extras = n.Extras.Set("mermaid", "callback-args", v.linkArgs)
			}
		}
		if tip, ok := b.tooltips[v.id]; ok {
			n.Tooltip = tip
		}
		if v.data != "" {
			n.Extras = n.Extras.Set("mermaid", "data", v.data)
		}
		for _, k := range []string{"icon", "img", "form", "constraint", "w", "h", "pos"} {
			if s := v.doc.str(k); s != "" {
				n.Extras = n.Extras.Set("mermaid", k, s)
			}
		}
		for k, val := range v.props {
			n.Extras = n.Extras.Set("mermaid", "prop."+k, val)
		}
		g.Nodes = append(g.Nodes, n)
	}

	// An id that is also an edge id never becomes a vertex (addVertex takes it
	// as edge data), so an edge can end at one that has no node. Mermaid draws
	// nothing there; the model needs the node to hold the edge.
	have := map[string]bool{}
	for _, n := range g.Nodes {
		have[n.ID] = true
	}
	for _, gr := range g.Groups {
		have[gr.ID] = true
	}
	for _, e := range b.edges {
		for _, id := range []string{e.start, e.end} {
			if !have[id] {
				have[id] = true
				g.Nodes = append(g.Nodes, &diagram.Node{ID: id, Label: diagram.Text{Raw: id}, Group: nodeGroup[id]})
			}
		}
	}

	for _, e := range b.edges {
		ed := &diagram.Edge{Key: e.key, From: e.start, To: e.end, MinLen: e.length, Classes: e.classes}
		if e.userID {
			ed.ID = e.id
		}
		if e.hasText {
			ed.Label = diagram.Text{Raw: decodeEntities(e.text), Markdown: e.labelType == "markdown"}
		}
		ed.Line, ed.FromMarker, ed.ToMarker = edgeLook(e.typ, e.stroke)
		if e.hasStyle {
			ed.Style = diagram.ParseStyle(strings.Join(e.style, ","))
		}
		if e.interp != "" {
			ed.Extras = ed.Extras.Set("mermaid", "interpolate", e.interp)
		}
		if e.data != "" {
			ed.Extras = ed.Extras.Set("mermaid", "data", e.data)
			for _, k := range []string{"animate", "animation", "curve", "step"} {
				if s := e.doc.str(k); s != "" {
					ed.Extras = ed.Extras.Set("mermaid", k, s)
				}
			}
		}
		g.Edges = append(g.Edges, ed)
	}
}

// edgeLook maps Mermaid's edge type and stroke to the model's line and ends.
func edgeLook(typ, stroke string) (diagram.LineKind, diagram.Marker, diagram.Marker) {
	line := diagram.LineSolid
	switch stroke {
	case "dotted":
		line = diagram.LineDotted
	case "thick":
		line = diagram.LineThick
	case "invisible":
		line = diagram.LineInvisible
	}
	end := diagram.MarkerNone
	switch strings.TrimPrefix(typ, "double_") {
	case "arrow_point", "arrow":
		end = diagram.MarkerArrow
	case "arrow_cross":
		end = diagram.MarkerCross
	case "arrow_circle":
		end = diagram.MarkerCircle
	}
	start := diagram.MarkerNone
	if strings.HasPrefix(typ, "double_") {
		start = end
	}
	if stroke == "invisible" {
		return line, diagram.MarkerNone, diagram.MarkerNone
	}
	return line, start, end
}

// resolveRefs turns the placeholder elements in refs into node, group or doc
// elements, now that every group is known.
func resolveRefs(cores []core, d *diagram.Doc) {
	groups := map[string]bool{}
	for _, g := range d.Graph.Groups {
		groups[g.ID] = true
	}
	for i := range cores {
		for k, r := range cores[i].refs {
			switch {
			case strings.HasPrefix(r.Elem, "id:"):
				id := r.Elem[3:]
				if groups[id] {
					cores[i].refs[k].Elem = "group:" + id
				} else {
					cores[i].refs[k].Elem = "node:" + id
				}
			case r.Elem == "cur-group":
				cores[i].refs[k].Elem = "doc"
			}
		}
	}
}

var _ = strconv.Itoa
