package graphs

// SetSelected toggles a node's selection state and fires OnSelectionChanged.
func (g *Graph) SetSelected(id string, sel bool) {
	n := g.nodeIdx[id]
	if n == nil || n.Selected == sel || (sel && g.readOnlyNow()) {
		return
	}
	n.Selected = sel
	g.fireSelectionChanged()
	g.Repaint()
}

// ClearSelection deselects every node.
func (g *Graph) ClearSelection() {
	changed := false
	for _, n := range g.nodes {
		if n.Selected {
			n.Selected = false
			changed = true
		}
	}
	if changed {
		g.fireSelectionChanged()
		g.Repaint()
	}
}

// SelectedIDs returns the IDs of currently selected nodes in insertion order.
func (g *Graph) SelectedIDs() []string {
	var out []string
	for _, n := range g.nodes {
		if n.Selected {
			out = append(out, n.NodeID)
		}
	}
	return out
}

func (g *Graph) clearSelectionInternal() {
	for _, n := range g.nodes {
		n.Selected = false
	}
}

func (g *Graph) fireSelectionChanged() {
	g.selectionChanged.Publish(g.SelectedIDs())
}
