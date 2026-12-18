package view

import (
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/diagram"
	"github.com/ricochet2200/glimmer/graphs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

func init() { registerBuilder(diagram.KindState, buildState) }

// buildState turns a state diagram into its figure.
//
// **Requires:** d.Kind is KindState; d.Graph may be nil (an empty figure).
// **Ensures:** every model node is a graph node, every composite a group with
// its label, every concurrency region a frameless group that is divided from
// its siblings, every transition and note link an edge; the arrangement is the
// same on every call for the same document. Raw statements are not drawn and
// change nothing else.
func buildState(d *diagram.Doc, host Host) core.Widget {
	return newGraphFigure("diagram.state", stateGraph(d, host), Summary(d))
}

// noteSuffix and noteSuffixLeft name the frameless group that keeps a state
// beside the notes on one side of it. Mermaid does the same, with a group per
// state that has a note.
const (
	noteSuffix     = "----notes"
	noteSuffixLeft = "----notes-left"
)

// stateComponentSepMult is the gap, in Space multiples, between parts of a
// level that no edge joins: concurrent regions, mostly. The layout's own is
// wide, to keep unrelated parts of a flowchart apart; regions belong together.
const stateComponentSepMult = 4

// stateItem is one graph node of a state diagram before it is added: parents
// must exist first, so the items are added parent-first.
type stateItem struct {
	id   string
	make func(parent string) *graphs.GraphNode
}

// stateGraph is the Figure graph of d, arranged.
//
// Notes sit beside their state by the same layout as everything else: a state
// with notes is wrapped, with them, in a frameless group that flows left to
// right, and the note's own edge (from the state to a note on the right, from
// the note to a state on its left) puts it on the side the document names. The
// wrapper has no frame, so the picture is the state, the dotted link and the
// note.
func stateGraph(d *diagram.Doc, host Host) *graphs.Graph {
	gid := "state"
	g := newFigureGraph(gid)
	data := d.Graph
	if data == nil {
		return g
	}
	tk := theme.Active().Tokens
	flow := newFlowOf(d)
	groupDir := map[string]graphs.ArrangeDirection{}
	for _, gr := range data.Groups {
		if gr.Direction != diagram.DirUnset {
			groupDir[gr.ID] = arrangeDirection(gr.Direction)
		}
	}

	parent := map[string]string{}
	exists := map[string]bool{}
	for _, gr := range data.Groups {
		parent[gr.ID], exists[gr.ID] = gr.Parent, true
	}
	for _, n := range data.Nodes {
		parent[n.ID], exists[n.ID] = n.Group, true
	}
	wraps, rooms, even := wrapNotes(data, parent, exists, groupDir, flow)

	// Members are laid out in the order they are added, and the layout breaks
	// a cycle at the edge that closes it as it walks them in that order. So
	// the start dots go first, then the other states, then the composites: the
	// walk begins where the flow does, and a state that returns to an earlier
	// one is the edge drawn backward, not the way in.
	byModel := map[string]*graphs.GraphNode{}
	// wide is the width notes are drawn at when they must match another's.
	wide := map[string]int{}
	for _, ids := range even {
		w := 0
		for _, id := range ids {
			w = max(w, noteWidth(d, id, gid, host, flow))
		}
		for _, id := range ids {
			wide[id] = w
		}
	}
	var items []stateItem
	addNodes := func(start bool) {
		for _, n := range data.Nodes {
			n := n
			if (n.Shape == diagram.ShapeStateStart) != start {
				continue
			}
			items = append(items, stateItem{n.ID, func(p string) *graphs.GraphNode {
				drawn, opts := stateNodeAs(n, flow)
				gn := &graphs.GraphNode{NodeID: n.ID, ParentID: p, Widget: newShapeNode(gid+"."+n.ID, drawn, nodeStyle(d, n), host, opts)}
				byModel[n.ID] = gn
				if w, ok := wide[n.ID]; ok {
					gn.W, gn.H = w, gn.Widget.Measure(render.Constraints{MaxW: 1024, MaxH: 1024}).H
				}
				return gn
			}})
		}
	}
	addNodes(true)
	addNodes(false)
	for _, w := range wraps {
		w := w
		items = append(items, stateItem{w, func(p string) *graphs.GraphNode {
			return &graphs.GraphNode{NodeID: w, ParentID: p, ZBack: true, Frameless: true}
		}})
	}
	for _, r := range rooms {
		r := r
		items = append(items, stateItem{r.id, func(p string) *graphs.GraphNode {
			// The room is as big as the biggest note it stands in for.
			gn := &graphs.GraphNode{NodeID: r.id, ParentID: p, Phantom: true}
			for _, id := range r.notes {
				if n := byModel[id]; n != nil && n.Widget != nil {
					sz := n.Widget.Measure(render.Constraints{MaxW: 1024, MaxH: 1024})
					gn.W, gn.H = max(gn.W, sz.W), max(gn.H, sz.H)
				}
			}
			return gn
		}})
	}
	for _, gr := range data.Groups {
		gr := gr
		items = append(items, stateItem{gr.ID, func(p string) *graphs.GraphNode {
			if gr.Role == diagram.GroupStateRegion {
				return &graphs.GraphNode{NodeID: gr.ID, ParentID: p, ZBack: true, Frameless: true, Divided: true}
			}
			gn := groupNode(d, gr, gid, p)
			evenSize(gn)
			return gn
		}})
	}
	added := map[string]bool{}
	byID := map[string]stateItem{}
	for _, it := range items {
		byID[it.id] = it
	}
	var add func(it stateItem)
	add = func(it stateItem) {
		if added[it.id] {
			return
		}
		added[it.id] = true
		p := parent[it.id]
		if up, ok := byID[p]; ok && p != "" {
			add(up)
		} else {
			p = ""
		}
		_ = g.AddNode(it.make(p))
	}
	for _, it := range items {
		add(it)
	}
	for i, e := range data.Edges {
		ge := graphEdge(d, e, i, tk)
		if e.From == e.To {
			// A loop's label sits above it: on it, the label would cover the
			// loop itself.
			ge.LabelPlacement = graphs.LabelAbove
		}
		_ = g.AddEdge(ge)
	}
	for _, r := range rooms {
		from, to := r.id, r.anchor
		if !r.before {
			from, to = r.anchor, r.id
		}
		_ = g.AddEdge(&graphs.GraphEdge{EdgeID: r.id + "----link", FromID: from, ToID: to, Style: graphs.EdgeOrthogonal, Hidden: true})
	}
	arrangeFigure(g, d, nil, groupDir, tk.Space(stateComponentSepMult))
	return g
}

// flowOf answers which way the flow runs where a node sits: the direction of
// its group, else of the groups around it, else of the diagram.
type flowOf struct {
	d      *diagram.Doc
	groups map[string]*diagram.Group
}

func newFlowOf(d *diagram.Doc) flowOf {
	f := flowOf{d: d, groups: map[string]*diagram.Group{}}
	for _, gr := range d.Graph.Groups {
		f.groups[gr.ID] = gr
	}
	return f
}

// dir is the direction of the flow inside group id ("" is the top level).
func (f flowOf) dir(id string) diagram.Direction {
	for hops := 0; id != "" && hops <= len(f.groups); hops++ {
		gr := f.groups[id]
		if gr == nil {
			break
		}
		if gr.Direction != diagram.DirUnset {
			return gr.Direction
		}
		id = gr.Parent
	}
	return f.d.Direction
}

// sideways reports whether the flow inside group id runs left to right or
// right to left, so a bar across it stands upright.
func (f flowOf) sideways(id string) bool {
	d := f.dir(id)
	return d == diagram.DirLR || d == diagram.DirRL
}

// noteRoom is the empty space that keeps a state centred in its wrapper: a
// state with notes on one side has a phantom as big as them on the other.
type noteRoom struct {
	id string
	// anchor is the state the room sits beside, in the same wrapper.
	anchor string
	// before is true when the room is on the left of the anchor.
	before bool
	// notes are the notes the room stands in for.
	notes []string
}

// wrapNotes gives every state (or composite) that has notes a frameless
// wrapper that holds it and its notes, and returns the wrappers' ids, the
// rooms they hold, and the groups of notes that are drawn equally wide. It moves the state and its notes under the wrapper in
// parent, and fixes the wrapper's direction to left to right. A state with
// notes on both sides gets two wrappers, the one for the left notes around the
// one for the right; a state with notes on one side gets a room opposite them,
// so the edges into and out of the state stay in line with it.
//
// Only the wrapper flows left to right: a composite that is wrapped keeps the
// direction it had, written to groupDir, so it does not take the wrapper's.
func wrapNotes(data *diagram.GraphData, parent map[string]string, exists map[string]bool, groupDir map[string]graphs.ArrangeDirection, flow flowOf) ([]string, []noteRoom, [][]string) {
	type sides struct{ right, left []*diagram.Node }
	var order []string
	notes := map[string]*sides{}
	for _, n := range data.Nodes {
		if n.Shape != diagram.ShapeNote {
			continue
		}
		of, _ := n.Extras.Get("mermaid", "note-of")
		if !exists[of] || of == n.ID {
			continue
		}
		s := notes[of]
		if s == nil {
			s = &sides{}
			notes[of] = s
			order = append(order, of)
		}
		if pos, _ := n.Extras.Get("mermaid", "note-pos"); pos == "left of" {
			s.left = append(s.left, n)
		} else {
			s.right = append(s.right, n)
		}
	}
	fresh := func(base string) string {
		for exists[base] {
			base += "_"
		}
		exists[base] = true
		return base
	}
	ids := func(ns []*diagram.Node) []string {
		var out []string
		for _, n := range ns {
			out = append(out, n.ID)
		}
		return out
	}
	var wraps []string
	var rooms []noteRoom
	var even [][]string
	for _, target := range order {
		s := notes[target]
		up := parent[target]
		if _, isGroup := flow.groups[target]; isGroup {
			if _, ok := groupDir[target]; !ok {
				groupDir[target] = arrangeDirection(flow.dir(target))
			}
		}
		cur := target
		for _, side := range []struct {
			suffix string
			notes  []*diagram.Node
		}{{noteSuffix, s.right}, {noteSuffixLeft, s.left}} {
			if len(side.notes) == 0 {
				continue
			}
			w := fresh(target + side.suffix)
			wraps = append(wraps, w)
			parent[w] = up
			parent[cur] = w
			for _, n := range side.notes {
				parent[n.ID] = w
			}
			groupDir[w] = graphs.ArrangeLR
			cur = w
		}
		switch {
		case len(s.left) == 0:
			// Notes on the right only: the room is on the left, in the wrapper
			// that holds the state.
			room := noteRoom{id: fresh(target + "----room"), anchor: target, before: true, notes: ids(s.right)}
			parent[room.id] = cur
			rooms = append(rooms, room)
		case len(s.right) == 0:
			room := noteRoom{id: fresh(target + "----room"), anchor: target, notes: ids(s.left)}
			parent[room.id] = cur
			rooms = append(rooms, room)
		default:
			// Notes on both sides: they are drawn as wide as the widest, so
			// the two sides of the wrapper match and need no room.
			even = append(even, append(ids(s.right), ids(s.left)...))
		}
	}
	return wraps, rooms, even
}

// stateNodeAs is the node as the diagram draws it, and the options its widget
// needs. A plain state is a rounded box; the other shapes are the model's. A
// state's second and later descriptions are the node's detail, drawn under a
// rule; a bar across a left-to-right flow stands upright.
func stateNodeAs(n *diagram.Node, flow flowOf) (*diagram.Node, nodeOpts) {
	drawn := *n
	opts := nodeOpts{Even: true}
	switch n.Shape {
	case "", diagram.ShapeRect:
		drawn.Shape = diagram.ShapeRound
	case diagram.ShapeFork:
		opts.Vertical = flow.sideways(n.Group)
	}
	if descr, ok := n.Extras.Get("mermaid", "descr"); ok && drawn.Shape == diagram.ShapeRound {
		opts.Detail = descr
	}
	return &drawn, opts
}

// evenSize gives a group's header an even width and height, for the reason
// nodeOpts.Even gives.
func evenSize(gn *graphs.GraphNode) {
	sz := gn.Widget.Measure(render.Constraints{MaxW: 1024, MaxH: 1024})
	gn.W, gn.H = sz.W+sz.W%2, sz.H+sz.H%2
}

// noteWidth is the width note id would be drawn at on its own.
func noteWidth(d *diagram.Doc, id, gid string, host Host, flow flowOf) int {
	for _, n := range d.Graph.Nodes {
		if n.ID == id {
			drawn, opts := stateNodeAs(n, flow)
			return newShapeNode(gid+"."+id, drawn, nodeStyle(d, n), host, opts).Measure(render.Constraints{MaxW: 1024, MaxH: 1024}).W
		}
	}
	return 0
}
