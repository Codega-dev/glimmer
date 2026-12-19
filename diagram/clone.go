package diagram

// Clone returns a deep copy: writing through it leaves d unchanged. The source
// map and its Orig snapshot are copied too. A nil Doc clones to nil.
//
// Payload structs are copied by value, except ClassData, EntityData and
// Sequence, whose slices are copied too; a payload that gains a slice or map
// field must extend its clone here.
func (d *Doc) Clone() *Doc {
	if d == nil {
		return nil
	}
	c := *d
	if d.Graph != nil {
		c.Graph = d.Graph.clone()
	}
	if d.Sequence != nil {
		c.Sequence = d.Sequence.clone()
	}
	if d.Pie != nil {
		c.Pie = d.Pie.clone()
	}
	if d.XY != nil {
		c.XY = d.XY.clone()
	}
	if d.Sankey != nil {
		c.Sankey = d.Sankey.clone()
	}
	if d.Gantt != nil {
		c.Gantt = d.Gantt.clone()
	}
	if d.Classes != nil {
		c.Classes = make(map[string]*ClassDef, len(d.Classes))
		for k, cd := range d.Classes {
			if cd == nil {
				c.Classes[k] = nil
				continue
			}
			v := ClassDef{Name: cd.Name, Style: cd.Style.clone()}
			c.Classes[k] = &v
		}
	}
	c.ClassOrder = cloneStrings(d.ClassOrder)
	c.Extras = d.Extras.Clone()
	if d.Raw != nil {
		c.Raw = append([]RawStatement(nil), d.Raw...)
	}
	c.Source = d.Source.clone()
	return &c
}

func (g *GraphData) clone() *GraphData {
	c := &GraphData{}
	if g.Mind != nil {
		v := g.Mind.clone()
		c.Mind = &v
	}
	if g.Block != nil {
		v := g.Block.clone()
		c.Block = &v
	}
	if g.Arch != nil {
		v := g.Arch.clone()
		c.Arch = &v
	}
	if g.Aligns != nil {
		c.Aligns = make([]ArchAlign, len(g.Aligns))
		for i, a := range g.Aligns {
			a.Members = cloneStrings(a.Members)
			c.Aligns[i] = a
		}
	}
	if g.Nodes != nil {
		c.Nodes = make([]*Node, len(g.Nodes))
		for i, n := range g.Nodes {
			c.Nodes[i] = n.clone()
		}
	}
	if g.Edges != nil {
		c.Edges = make([]*Edge, len(g.Edges))
		for i, e := range g.Edges {
			c.Edges[i] = e.clone()
		}
	}
	if g.Groups != nil {
		c.Groups = make([]*Group, len(g.Groups))
		for i, gr := range g.Groups {
			c.Groups[i] = gr.clone()
		}
	}
	return c
}

func (n *Node) clone() *Node {
	if n == nil {
		return nil
	}
	c := *n
	c.Classes = cloneStrings(n.Classes)
	c.Style = n.Style.clone()
	if n.Link != nil {
		v := *n.Link
		c.Link = &v
	}
	if n.Pos != nil {
		v := *n.Pos
		c.Pos = &v
	}
	if n.Class != nil {
		v := n.Class.clone()
		c.Class = &v
	}
	if n.Entity != nil {
		v := EntityData{}
		if n.Entity.Attributes != nil {
			v.Attributes = make([]EntityAttribute, len(n.Entity.Attributes))
			for i, a := range n.Entity.Attributes {
				a.Keys = cloneStrings(a.Keys)
				v.Attributes[i] = a
			}
		}
		c.Entity = &v
	}
	if n.C4 != nil {
		v := *n.C4
		c.C4 = &v
	}
	if n.Arch != nil {
		v := *n.Arch
		c.Arch = &v
	}
	if n.Mind != nil {
		v := *n.Mind
		c.Mind = &v
	}
	if n.Block != nil {
		v := n.Block.clone()
		c.Block = &v
	}
	c.Extras = n.Extras.Clone()
	return &c
}

func (e *Edge) clone() *Edge {
	if e == nil {
		return nil
	}
	c := *e
	c.Classes = cloneStrings(e.Classes)
	c.Style = e.Style.clone()
	c.Extras = e.Extras.Clone()
	return &c
}

func (g *Group) clone() *Group {
	if g == nil {
		return nil
	}
	c := *g
	c.Classes = cloneStrings(g.Classes)
	c.Style = g.Style.clone()
	if g.Block != nil {
		v := g.Block.clone()
		c.Block = &v
	}
	if g.Arch != nil {
		v := *g.Arch
		c.Arch = &v
	}
	c.Extras = g.Extras.Clone()
	return &c
}

func cloneStrings(s []string) []string {
	if s == nil {
		return nil
	}
	return append([]string{}, s...)
}
