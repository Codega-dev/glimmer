package diagram

import "fmt"

// The architecture kind is services and junctions joined by edges that name the
// side each end leaves from. A service is a [Node] with an icon, a title and
// optionally a group; a group is a [Group] of role [GroupArchGroup] and may
// hold groups; a junction is a [Node] that is only a meeting point. An edge
// joins two nodes (never a group) and says which side of each it uses
// ([Edge.FromSide], [Edge.ToSide]); where the nodes stand follows from those
// sides, which [ArchSpatial] works out.

// ArchData is the architecture payload of a node and of a group.
type ArchData struct {
	// Junction marks a node that is a junction: a point where edges meet, with no
	// title and no picture.
	Junction bool
	// Icon is the name written in parentheses, as written: a built-in picture
	// (`database`, `server`, `disk`, `internet`, `cloud`) or a name of an icon
	// pack (`logos:aws`). A group has one too.
	Icon string
	// IconText is the text a service shows in place of an icon, written as a
	// quoted string. A service has an Icon or an IconText, not both.
	IconText string
}

// Names of the alignment directions of [ArchAlign.Dir].
const (
	// ArchRow puts the members on one row (they share a vertical position).
	ArchRow = "row"
	// ArchColumn puts the members in one column (they share a horizontal position).
	ArchColumn = "column"
)

// ArchAlign is an `align row` or `align column` statement: the members stand on
// one row or in one column, in the order given.
type ArchAlign struct {
	// Key is the identity the parser assigns ("a0", "a1", ...); empty for an
	// alignment added in code. Source refs name the statement by it.
	Key string
	// Dir is [ArchRow] or [ArchColumn].
	Dir string
	// Members are the ids of at least two services or junctions, each once.
	Members []string
}

// Defaults of the architecture options, in the renderer's own unit.
const (
	ArchDefaultIconSize   = 80
	ArchDefaultPadding    = 40
	ArchDefaultNodeSep    = 75
	ArchDefaultIdealMult  = 1.5
	ArchDefaultElasticity = 0.45
	ArchDefaultNumIter    = 2500
	ArchDefaultSeed       = 1
)

// ArchSettings are the architecture options a document may set in front matter
// or an init directive. A nil field is unset: the default. They are read-only: a
// codec never writes them back. IconSize, Padding and FontSize are the sizes a
// drawing needs; the rest steer the force layout Mermaid runs and are kept for
// a layout that wants them.
type ArchSettings struct {
	// IconSize is the side of a service's square picture (80 by default).
	IconSize *float64
	// Padding is the room between a group's edge and what it holds (40).
	Padding *float64
	// FontSize is the size Mermaid draws a title at (16 by default). It is kept as
	// data: a drawing reads its text size from a role, and may use this only as a
	// ratio.
	FontSize *float64
	// Randomize starts the force layout from random positions (false).
	Randomize *bool
	// NodeSeparation is the least gap between sibling nodes of a group (75).
	NodeSeparation *float64
	// IdealEdgeLengthMultiplier times the icon size is the length of an edge
	// inside one group (1.5).
	IdealEdgeLengthMultiplier *float64
	// EdgeElasticity is the spring strength of an edge inside one group (0.45).
	EdgeElasticity *float64
	// NumIter is the most iterations of the force layout (2500).
	NumIter *float64
	// Seed selects the reproducible random sequence of the force layout; 0
	// opts out of reproducibility (1).
	Seed *float64
}

func (s ArchSettings) clone() ArchSettings {
	s.IconSize = cloneFloat(s.IconSize)
	s.Padding = cloneFloat(s.Padding)
	s.FontSize = cloneFloat(s.FontSize)
	s.NodeSeparation = cloneFloat(s.NodeSeparation)
	s.IdealEdgeLengthMultiplier = cloneFloat(s.IdealEdgeLengthMultiplier)
	s.EdgeElasticity = cloneFloat(s.EdgeElasticity)
	s.NumIter = cloneFloat(s.NumIter)
	s.Seed = cloneFloat(s.Seed)
	if s.Randomize != nil {
		v := *s.Randomize
		s.Randomize = &v
	}
	return s
}

// archOr is *p, or def when p is nil.
func archOr(p *float64, def float64) float64 {
	if p == nil {
		return def
	}
	return *p
}

// EffIconSize is the icon size in effect.
//
// **Ensures:** the option when set, [ArchDefaultIconSize] otherwise; a nil
// receiver has every default.
func (s *ArchSettings) EffIconSize() float64 {
	if s == nil {
		return ArchDefaultIconSize
	}
	return archOr(s.IconSize, ArchDefaultIconSize)
}

// EffPadding is the group padding in effect (see [ArchSettings.EffIconSize]).
func (s *ArchSettings) EffPadding() float64 {
	if s == nil {
		return ArchDefaultPadding
	}
	return archOr(s.Padding, ArchDefaultPadding)
}

// ArchLink is one entry of a node's adjacency: leaving by the first side of
// Pair, the node To is met at the second side. Pair is two letters of `LRTB`,
// the node's own side first.
type ArchLink struct {
	Pair, To string
}

// ArchAdjacency is the links of one node, in the order Mermaid keeps them. A
// pair two edges share holds the later edge's node, in the place of the first.
type ArchAdjacency struct {
	ID    string
	Links []ArchLink
}

// ArchCell is where a node stands in a spatial map: X grows to the right and Y
// grows upward (a top side is +1), the first node of a map at 0,0.
type ArchCell struct {
	ID   string
	X, Y int
}

// ArchGroupAlign says how two groups sit against each other: Axis is
// "horizontal" or "vertical", A and B are their ids in alphabetical order.
type ArchGroupAlign struct {
	A, B, Axis string
}

// ArchPlacement is what Mermaid works out from the edges before it draws: a
// spatial map for each connected set of nodes, giving every node a grid cell
// relative to the first node found, and how groups that touch are aligned.
type ArchPlacement struct {
	// Adj is the adjacency of every node, in the order the nodes are listed
	// (services first, then junctions, each in the order of the text).
	Adj []ArchAdjacency
	// Maps are the spatial maps, one per connected set, the set holding the first
	// node first; each lists its cells in the order Mermaid inserts them.
	Maps [][]ArchCell
	// Groups lists how groups that edges join are aligned, in insertion order.
	Groups []ArchGroupAlign
}

// archAxis is "bend" for a pair of sides on different axes, "horizontal" for
// two sides left or right and "vertical" for two sides top or bottom.
func archAxis(a, b Side) string {
	ax := a == SideLeft || a == SideRight
	bx := b == SideLeft || b == SideRight
	switch {
	case ax != bx:
		return "bend"
	case ax:
		return "horizontal"
	}
	return "vertical"
}

func archLetter(s Side) byte {
	switch s {
	case SideLeft:
		return 'L'
	case SideRight:
		return 'R'
	case SideTop:
		return 'T'
	case SideBottom:
		return 'B'
	}
	return 0
}

// archShift moves a cell one step the way a pair of sides says, as
// shiftPositionByArchitectureDirectionPair does: the first side decides the
// step along its axis and, when the second is on the other axis, the step along
// that one.
func archShift(x, y int, pair string) (int, int) {
	l, r := pair[0], pair[1]
	if l == 'L' || l == 'R' {
		dx := 1
		if l == 'L' {
			dx = -1
		}
		if r == 'T' || r == 'B' {
			if r == 'T' {
				return x + dx, y + 1
			}
			return x + dx, y - 1
		}
		return x + dx, y
	}
	dy := -1
	if l == 'T' {
		dy = 1
	}
	if r == 'L' || r == 'R' {
		if r == 'L' {
			return x + 1, y + dy
		}
		return x - 1, y + dy
	}
	return x, y + dy
}

// ArchSpatial works out the placement of an architecture diagram from its
// edges, exactly as Mermaid's database does before the renderer lays it out.
//
// **Requires:** g is non-nil.
// **Ensures:** every node an edge does not name is in a map of its own cell;
// the nodes are taken services first, then junctions, each in list order; the
// first node not yet placed starts a map at 0,0 and the map grows by walking
// the adjacency breadth-first, a neighbour not yet visited going one cell away
// in the direction of the pair of sides that joins them. A neighbour reached by
// two routes takes the cell of the later; two nodes can share a cell (the
// edges contradict each other) and nothing here resolves it. An edge whose two
// sides are the same adds no link, and an edge to a node the graph does not
// hold is skipped. The result is the same for the same graph.
func ArchSpatial(g *GraphData) ArchPlacement {
	var p ArchPlacement
	have := map[string]*Node{}
	var order []*Node
	for _, n := range g.Nodes {
		if n != nil {
			have[n.ID] = n
		}
	}
	for _, n := range g.Nodes {
		if n != nil && (n.Arch == nil || !n.Arch.Junction) {
			order = append(order, n)
		}
	}
	for _, n := range g.Nodes {
		if n != nil && n.Arch != nil && n.Arch.Junction {
			order = append(order, n)
		}
	}
	// An edge belongs to the node lists of both ends (twice to a node it joins to itself).
	var live []*Edge
	for _, e := range g.Edges {
		if e != nil && have[e.From] != nil && have[e.To] != nil {
			live = append(live, e)
		}
	}
	edgesOf := map[string][]*Edge{}
	for _, e := range live {
		edgesOf[e.From] = append(edgesOf[e.From], e)
		edgesOf[e.To] = append(edgesOf[e.To], e)
	}
	groupOf := func(id string) string {
		if n := have[id]; n != nil {
			return n.Group
		}
		return ""
	}
	type align struct{ a, b, axis string }
	var aligns []align
	setAlign := func(a, b, axis string) {
		if a > b {
			a, b = b, a
		}
		for i := range aligns {
			if aligns[i].a == a && aligns[i].b == b {
				aligns[i].axis = axis
				return
			}
		}
		aligns = append(aligns, align{a, b, axis})
	}
	adj := map[string]*ArchAdjacency{}
	for _, n := range order {
		a := &ArchAdjacency{ID: n.ID}
		set := func(pair, to string) {
			for i := range a.Links {
				if a.Links[i].Pair == pair {
					a.Links[i].To = to
					return
				}
			}
			a.Links = append(a.Links, ArchLink{Pair: pair, To: to})
		}
		for _, e := range edgesOf[n.ID] {
			lg, rg := groupOf(e.From), groupOf(e.To)
			if lg != "" && rg != "" && lg != rg {
				if axis := archAxis(e.FromSide, e.ToSide); axis != "bend" {
					setAlign(lg, rg, axis)
				}
			}
			var pair, to string
			if e.From == n.ID {
				pair, to = string([]byte{archLetter(e.FromSide), archLetter(e.ToSide)}), e.To
			} else {
				pair, to = string([]byte{archLetter(e.ToSide), archLetter(e.FromSide)}), e.From
			}
			if pair[0] != 0 && pair[1] != 0 && pair[0] != pair[1] {
				set(pair, to)
			}
		}
		adj[n.ID] = a
		p.Adj = append(p.Adj, *a)
	}
	for _, a := range aligns {
		p.Groups = append(p.Groups, ArchGroupAlign{A: a.a, B: a.b, Axis: a.axis})
	}
	visited := map[string]bool{}
	for _, start := range order {
		if visited[start.ID] {
			continue
		}
		cells := []ArchCell{{ID: start.ID}}
		at := map[string]int{start.ID: 0}
		queue := []string{start.ID}
		for len(queue) > 0 {
			id := queue[0]
			queue = queue[1:]
			visited[id] = true
			cur := cells[at[id]]
			for _, l := range adj[id].Links {
				if visited[l.To] {
					continue
				}
				x, y := archShift(cur.X, cur.Y, l.Pair)
				if i, ok := at[l.To]; ok {
					cells[i].X, cells[i].Y = x, y
				} else {
					at[l.To] = len(cells)
					cells = append(cells, ArchCell{ID: l.To, X: x, Y: y})
				}
				queue = append(queue, l.To)
			}
		}
		p.Maps = append(p.Maps, cells)
	}
	return p
}

// validateArch checks what only an architecture diagram has: its groups are
// architecture groups, a service has a picture or a text and a junction has
// neither, every edge names a side at each end and joins two nodes, and an
// alignment names two or more distinct nodes.
func (g *GraphData) validateArch() []error {
	var errs []error
	add := func(format string, a ...any) { errs = append(errs, fmt.Errorf("diagram: "+format, a...)) }
	nodes := map[string]*Node{}
	for _, n := range g.Nodes {
		if n == nil {
			continue
		}
		nodes[n.ID] = n
		if n.Arch == nil {
			add("node %q has no architecture payload", n.ID)
			continue
		}
		a := n.Arch
		switch {
		case a.Junction && (a.Icon != "" || a.IconText != "" || n.Label.Raw != ""):
			add("junction %q has an icon, an icon text or a title", n.ID)
		case a.Icon != "" && a.IconText != "":
			add("service %q has both an icon and an icon text", n.ID)
		}
		if n.Shape != "" {
			add("node %q has a shape in an architecture diagram", n.ID)
		}
	}
	for _, gr := range g.Groups {
		if gr == nil {
			continue
		}
		if gr.Role != GroupArchGroup {
			add("group %q of an architecture diagram is not an architecture group", gr.ID)
		}
		if gr.Arch != nil && (gr.Arch.Junction || gr.Arch.IconText != "") {
			add("group %q holds a junction or an icon text", gr.ID)
		}
	}
	for i, e := range g.Edges {
		if e == nil {
			continue
		}
		if e.FromSide == SideNone || e.ToSide == SideNone {
			add("edge %d has no side at one end", i)
		}
		if nodes[e.From] == nil || nodes[e.To] == nil {
			// The generic check reports an unknown id; this says an id that is a group.
			for _, id := range []string{e.From, e.To} {
				if nodes[id] == nil {
					for _, gr := range g.Groups {
						if gr != nil && gr.ID == id {
							add("edge %d joins the group %q: an edge joins services and junctions", i, id)
						}
					}
				}
			}
		}
		if (e.FromMarker != MarkerNone && e.FromMarker != MarkerArrow) || (e.ToMarker != MarkerNone && e.ToMarker != MarkerArrow) {
			add("edge %d has an end that is neither plain nor an arrow", i)
		}
	}
	keys := map[string]bool{}
	for i, a := range g.Aligns {
		switch {
		case a.Dir != ArchRow && a.Dir != ArchColumn:
			add("alignment %d is %q, not row or column", i, a.Dir)
		case len(a.Members) < 2:
			add("alignment %d has %d members", i, len(a.Members))
		}
		if a.Key != "" {
			if keys[a.Key] {
				add("duplicate alignment key %q", a.Key)
			}
			keys[a.Key] = true
		}
		seen := map[string]bool{}
		for _, m := range a.Members {
			switch {
			case nodes[m] == nil:
				add("alignment %d names %q, which is not a service or a junction", i, m)
			case seen[m]:
				add("alignment %d lists %q twice", i, m)
			}
			seen[m] = true
		}
	}
	return errs
}
