package dock

import (
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/overlay"
	"github.com/ricochet2200/glimmer/render"
)

// PanelID names a DockPanel within its DockArea (DockPanel.ID).
type PanelID = string

// LayoutNode is one node of a serialisable dock tree: a tabbed group
// (Panels non-empty, First and Second nil) or a split (First and Second set).
//
// **invariant:** a node is a group iff First == nil && Second == nil; a split
// always has both children.
type LayoutNode struct {
	// Group fields.
	Panels []PanelID
	Active int

	// Split fields.
	Vertical bool    // true: children side by side (inputs.SplitterVertical)
	Ratio    float64 // fraction given to First; 0 means auto
	First    *LayoutNode
	Second   *LayoutNode
}

// FloatLayout is one floating frame: its tabbed group and screen bounds.
type FloatLayout struct {
	Group  LayoutNode
	Bounds render.Rect
}

// LayoutSnapshot is a plain value describing where every panel sits. It holds
// no widgets, so a host can serialise it and feed it back through
// [DockArea.ApplyLayout]. A nil Root means no docked panels.
type LayoutSnapshot struct {
	Root   *LayoutNode
	Floats []FloatLayout
}

// SubscribeLayoutChanged registers fn to fire after the layout changes
// (Move, Float, ClosePanel, a splitter-handle or floating-frame drag ending,
// ApplyLayout). The snapshot is taken at fire time.
func (a *DockArea) SubscribeLayoutChanged(fn func(LayoutSnapshot)) func() {
	return a.layoutChanged.Subscribe(fn)
}

// SubscribePanelClosed registers fn to fire after a panel is closed.
func (a *DockArea) SubscribePanelClosed(fn func(PanelID)) func() {
	return a.panelClosed.Subscribe(fn)
}

// SubscribePanelSelected registers fn to fire when a tab becomes the active
// panel of its group.
func (a *DockArea) SubscribePanelSelected(fn func(PanelID)) func() {
	return a.panelSelected.Subscribe(fn)
}

func (a *DockArea) publishLayout() { a.layoutChanged.Publish(a.Snapshot()) }

// newSplitter builds a split node of the dock tree. Its finished handle drags
// publish LayoutChanged, so a resize reaches the same subscribers as a Move.
func (a *DockArea) newSplitter(id string, o inputs.SplitterOrientation) *inputs.Splitter {
	sp := inputs.NewSplitter(id, o)
	sp.SubscribeResized(a.publishLayout)
	return sp
}

// Snapshot captures the current layout as a plain value.
func (a *DockArea) Snapshot() LayoutSnapshot {
	var s LayoutSnapshot
	s.Root = snapshotNode(a.root)
	for _, f := range a.floats {
		if f.group == nil {
			continue
		}
		s.Floats = append(s.Floats, FloatLayout{Group: *snapshotNode(f.group), Bounds: f.Bounds()})
	}
	return s
}

func snapshotNode(w core.Widget) *LayoutNode {
	switch n := w.(type) {
	case *DockGroup:
		ln := &LayoutNode{Active: n.Active()}
		for _, p := range n.panels {
			ln.Panels = append(ln.Panels, p.ID)
		}
		return ln
	case *inputs.Splitter:
		return &LayoutNode{
			Vertical: n.Orientation == inputs.SplitterVertical,
			Ratio:    n.Ratio,
			First:    snapshotNode(n.First),
			Second:   snapshotNode(n.Second),
		}
	}
	return nil
}

// ApplyLayout rearranges the panels already added to this area (by ID) into
// the shape snap describes. Panel IDs unknown to the area are ignored; panels
// the snapshot omits are appended to the first docked group so none is lost.
// Fires LayoutChanged once.
func (a *DockArea) ApplyLayout(snap LayoutSnapshot) {
	all := make(map[string]*DockPanel, len(a.panels))
	var order []*DockPanel
	collect := func(g *DockGroup) {
		for _, p := range g.panels {
			all[p.ID] = p
			order = append(order, p)
		}
	}
	if a.root != nil {
		a.walkGroups(a.root, collect)
	}
	for _, f := range a.floats {
		if f.group != nil {
			collect(f.group)
		}
	}
	for _, f := range append([]*FloatingFrame(nil), a.floats...) {
		a.detachFloat(f)
	}
	for _, p := range order {
		if p.host != nil {
			p.host.removePanel(p)
		}
		p.host = nil
	}
	a.root = nil

	used := map[string]bool{}
	var build func(n *LayoutNode) core.Widget
	build = func(n *LayoutNode) core.Widget {
		if n == nil {
			return nil
		}
		if n.First == nil && n.Second == nil {
			var ps []*DockPanel
			for _, id := range n.Panels {
				if p := all[id]; p != nil && !used[id] {
					used[id] = true
					ps = append(ps, p)
				}
			}
			if len(ps) == 0 {
				return nil
			}
			g := NewDockGroup(ps[0].ID + "_grp")
			a.attachGroup(g)
			for _, p := range ps {
				a.bindPanel(p, g)
				g.AddPanel(p)
			}
			if n.Active >= 0 && n.Active < len(g.panels) {
				g.SelectPanel(g.panels[n.Active])
			}
			return g
		}
		first, second := build(n.First), build(n.Second)
		if first == nil || second == nil {
			if first != nil {
				return first
			}
			return second
		}
		o := inputs.SplitterHorizontal
		if n.Vertical {
			o = inputs.SplitterVertical
		}
		sp := a.newSplitter(first.ID()+"_sp", o)
		sp.Ratio = n.Ratio
		sp.SetChildren(first, second)
		return sp
	}
	if root := build(snap.Root); root != nil {
		a.root = root
		root.SetParent(a)
	}
	for _, fl := range snap.Floats {
		g, _ := build(&fl.Group).(*DockGroup)
		if g == nil {
			continue
		}
		frame := NewFloatingFrame(g.ID()+"_float", g)
		frame.SetBounds(fl.Bounds)
		frame.area = a
		a.floats = append(a.floats, frame)
		overlay.PushOverlay(frame)
	}
	for _, p := range order {
		if used[p.ID] {
			continue
		}
		g := a.firstGroup(a.root)
		if g == nil {
			g = NewDockGroup(p.ID + "_grp")
			a.attachGroup(g)
			a.root = g
			g.SetParent(a)
		}
		a.bindPanel(p, g)
		g.AddPanel(p)
	}
	if a.root != nil {
		if rb := a.Bounds(); rb.W > 0 && rb.H > 0 {
			a.Layout(rb)
		}
	}
	a.Repaint()
	a.publishLayout()
}

// walkGroups calls fn on every DockGroup under w.
func (a *DockArea) walkGroups(w core.Widget, fn func(*DockGroup)) {
	switch n := w.(type) {
	case *DockGroup:
		fn(n)
	case *inputs.Splitter:
		a.walkGroups(n.First, fn)
		a.walkGroups(n.Second, fn)
	}
}
