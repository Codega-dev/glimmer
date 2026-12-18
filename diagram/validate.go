package diagram

import (
	"errors"
	"fmt"
)

// Validate reports every structural problem of d, joined into one error, or nil.
// It checks the model's own consistency (payload matches Kind, unique ids,
// edges and parents resolve, source map covers its text); it never judges
// whether a format would accept the diagram.
func (d *Doc) Validate() error {
	if d == nil {
		return errors.New("diagram: nil Doc")
	}
	var errs []error
	add := func(format string, a ...any) { errs = append(errs, fmt.Errorf("diagram: "+format, a...)) }

	set := map[string]bool{
		"Graph": d.Graph != nil, "Sequence": d.Sequence != nil, "Pie": d.Pie != nil,
		"XY": d.XY != nil, "Sankey": d.Sankey != nil, "Gantt": d.Gantt != nil,
	}
	want := ""
	switch {
	case d.Kind.IsGraph():
		want = "Graph"
	case d.Kind == KindSequence:
		want = "Sequence"
	case d.Kind == KindPie:
		want = "Pie"
	case d.Kind == KindXYChart:
		want = "XY"
	case d.Kind == KindSankey:
		want = "Sankey"
	case d.Kind == KindGantt:
		want = "Gantt"
	case d.Kind == KindUnsupported:
	default:
		add("unknown kind %q", d.Kind)
	}
	for _, name := range []string{"Graph", "Sequence", "Pie", "XY", "Sankey", "Gantt"} {
		switch {
		case name == want && !set[name]:
			add("kind %q needs payload %s", d.Kind, name)
		case name != want && set[name]:
			add("kind %q must not carry payload %s", d.Kind, name)
		}
	}

	if d.Graph != nil {
		errs = append(errs, d.Graph.validate()...)
		if d.Kind == KindMindmap {
			errs = append(errs, d.Graph.validateMindmap()...)
		}
		if d.Kind == KindC4 {
			for _, n := range d.Graph.Nodes {
				if n != nil && (n.C4 == nil || !ValidC4Type(n.C4.Type)) {
					add("C4 element %q has no valid element type", n.ID)
				}
			}
		} else {
			for _, n := range d.Graph.Nodes {
				if n != nil && n.C4 != nil {
					add("node %q has a C4 payload in a %s diagram", n.ID, d.Kind)
				}
			}
		}
		if d.Kind == KindBlock {
			errs = append(errs, d.Graph.validateBlock()...)
		}
		if d.Kind == KindArchitecture {
			errs = append(errs, d.Graph.validateArch()...)
		} else {
			for _, n := range d.Graph.Nodes {
				if n != nil && n.Arch != nil {
					add("node %q has an architecture payload in a %s diagram", n.ID, d.Kind)
				}
			}
		}
	}
	if d.Sequence != nil {
		errs = append(errs, d.Sequence.validate()...)
	}
	if d.Pie != nil {
		errs = append(errs, d.Pie.validate()...)
	}
	if d.XY != nil {
		errs = append(errs, d.XY.validate()...)
	}
	if d.Sankey != nil {
		errs = append(errs, d.Sankey.validate()...)
	}
	if d.Gantt != nil {
		errs = append(errs, d.Gantt.validate()...)
	}

	if len(d.ClassOrder) != len(d.Classes) {
		add("ClassOrder has %d names, Classes has %d", len(d.ClassOrder), len(d.Classes))
	}
	seen := map[string]bool{}
	for _, name := range d.ClassOrder {
		if seen[name] {
			add("ClassOrder repeats %q", name)
		}
		seen[name] = true
		if _, ok := d.Classes[name]; !ok {
			add("ClassOrder names %q, not in Classes", name)
		}
	}

	if d.Source != nil {
		if err := d.Source.Check(); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

func (g *GraphData) validate() []error {
	var errs []error
	add := func(format string, a ...any) { errs = append(errs, fmt.Errorf("diagram: "+format, a...)) }

	ids := map[string]bool{}
	groups := map[string]*Group{}
	for _, gr := range g.Groups {
		switch {
		case gr == nil:
			add("nil group")
		case gr.ID == "":
			add("group with empty ID")
		case ids[gr.ID]:
			add("duplicate id %q", gr.ID)
		default:
			ids[gr.ID] = true
			groups[gr.ID] = gr
		}
	}
	for _, n := range g.Nodes {
		switch {
		case n == nil:
			add("nil node")
		case n.ID == "":
			add("node with empty ID")
		case ids[n.ID]:
			add("duplicate id %q", n.ID)
		default:
			ids[n.ID] = true
		}
	}
	for _, n := range g.Nodes {
		if n != nil && n.Group != "" && groups[n.Group] == nil {
			add("node %q is in unknown group %q", n.ID, n.Group)
		}
	}
	for _, gr := range groups {
		if gr.Parent != "" && groups[gr.Parent] == nil {
			add("group %q has unknown parent %q", gr.ID, gr.Parent)
			continue
		}
		// A parent chain longer than the group count must loop.
		cur, steps := gr, 0
		for cur != nil && cur.Parent != "" {
			cur = groups[cur.Parent]
			if steps++; steps > len(groups) {
				add("group %q is its own ancestor", gr.ID)
				break
			}
		}
	}
	keys := map[string]bool{}
	for i, e := range g.Edges {
		if e == nil {
			add("nil edge at %d", i)
			continue
		}
		if e.Key != "" {
			if keys[e.Key] {
				add("duplicate edge key %q", e.Key)
			}
			keys[e.Key] = true
		}
		if !ids[e.From] {
			add("edge %d starts at unknown id %q", i, e.From)
		}
		if !ids[e.To] {
			add("edge %d ends at unknown id %q", i, e.To)
		}
	}
	return errs
}
