package dock

import (
	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/overlay"
	"github.com/ricochet2200/glimmer/render"
)

// DockArea is the top-level dock container. It owns a tree whose
// internal nodes are Splitters and whose leaves are DockGroups, plus
// a list of FloatingFrames that float over the main tree as overlays.
//
// Layout shape:
//
//	root: either a single *DockGroup, or a *Splitter whose two
//	children are themselves *DockGroup or *Splitter, recursively.
//
// Tree mutations (Move, ClosePanel) are responsible for keeping the
// invariants:
//   - every panel has exactly one host group
//   - empty groups are collapsed and their parent splitter is replaced
//     by its non-empty sibling (so the tree never carries a placeholder)
//
// **invariant:** panels maps the ID of every panel currently hosted in
// the dock tree; root is nil only for a freshly constructed, empty area.
type DockArea struct {
	*core.BaseWidget
	root core.Widget // *DockGroup or *inputs.Splitter

	// panels indexes by panel.ID for O(1) findPanel during drop
	// dispatch. Kept in sync with attach/detach.
	panels map[string]*DockPanel

	// floats holds floating frames; they paint as overlays after the
	// main tree, in registration order.
	floats []*FloatingFrame

	layoutChanged core.Publisher[LayoutSnapshot]
	panelClosed   core.Publisher[PanelID]
	panelSelected core.Publisher[PanelID]
}

// NewDockArea returns an empty dock area with no root group. Add a
// group via SetRoot or call AddPanel which creates a default group on
// first add.
func NewDockArea(id string) *DockArea {
	bw := core.NewBaseWidget(id)
	bw.SetStretch(1, 1)
	a := &DockArea{
		BaseWidget: bw,
		panels:     map[string]*DockPanel{},
	}
	return a
}

// SetRoot replaces the dock tree with w (must be *DockGroup or
// *inputs.Splitter). Re-parents w under the area, clears float state.
// Use for tests / initial wiring; ordinary movement goes through Move.
func (a *DockArea) SetRoot(w core.Widget) {
	a.root = w
	if w != nil {
		w.SetParent(a)
		a.indexGroupsUnder(w)
	}
	a.Repaint()
}

// Root returns the current root widget (group or splitter).
func (a *DockArea) Root() core.Widget { return a.root }

// AddPanel attaches a panel to the dock area. If no root exists yet,
// a fresh DockGroup is created and made the root. Otherwise the panel
// is appended to the leftmost / topmost DockGroup found in the tree.
func (a *DockArea) AddPanel(p *DockPanel) {
	if p == nil {
		return
	}
	if a.root == nil {
		g := NewDockGroup(p.ID + "_grp")
		a.attachGroup(g)
		a.root = g
		g.SetParent(a)
	}
	g := a.firstGroup(a.root)
	if g == nil {
		// Root was a splitter with no groups (shouldn't happen given
		// the invariant) — recover by replacing root with a fresh
		// group containing the panel.
		g = NewDockGroup(p.ID + "_grp")
		a.attachGroup(g)
		a.root = g
		g.SetParent(a)
	}
	a.bindPanel(p, g)
	g.AddPanel(p)
	a.Repaint()
}

// findPanel returns the panel registered with the given ID, or nil.
func (a *DockArea) findPanel(id string) *DockPanel { return a.panels[id] }

// attachGroup registers g as a leaf in this area. Sets the back-ref
// so g.OnDrop can dispatch to a.Move. Idempotent.
func (a *DockArea) attachGroup(g *DockGroup) {
	if g == nil {
		return
	}
	g.area = a
}

// bindPanel registers p in the area's panel map. Sets host. Caller
// should also call group.AddPanel to wire up the tab/content.
func (a *DockArea) bindPanel(p *DockPanel, g *DockGroup) {
	p.host = g
	a.panels[p.ID] = p
}

// indexGroupsUnder walks w and registers every DockGroup found. Used
// when SetRoot installs a tree built externally.
func (a *DockArea) indexGroupsUnder(w core.Widget) {
	switch n := w.(type) {
	case *DockGroup:
		a.attachGroup(n)
		for _, p := range n.panels {
			a.panels[p.ID] = p
		}
	case *inputs.Splitter:
		if n.First != nil {
			a.indexGroupsUnder(n.First)
		}
		if n.Second != nil {
			a.indexGroupsUnder(n.Second)
		}
	}
}

// firstGroup returns the leftmost / topmost DockGroup under w, or nil
// if the subtree contains no group.
func (a *DockArea) firstGroup(w core.Widget) *DockGroup {
	switch n := w.(type) {
	case *DockGroup:
		return n
	case *inputs.Splitter:
		if g := a.firstGroup(n.First); g != nil {
			return g
		}
		return a.firstGroup(n.Second)
	}
	return nil
}

// Move repositions panel within the tree according to the zone the
// user dropped onto target.
//
//   - ZoneCenter: detach from current host, append to target's tabs
//   - ZoneTop / Bottom / Left / Right: split target into a Splitter,
//     putting target on one side and a fresh DockGroup containing the
//     panel on the other
//   - ZoneNone: no-op
//
// After the structural change, if the panel's previous host is empty
// it gets collapsed (and the surrounding splitter rebalanced).
func (a *DockArea) Move(panel *DockPanel, target *DockGroup, zone DockZone) {
	if panel == nil || target == nil || zone == ZoneNone {
		return
	}
	prev := panel.host
	if prev == target && zone == ZoneCenter {
		return // already in this group's tabs
	}
	if prev != nil {
		prev.removePanel(panel)
	}
	switch zone {
	case ZoneCenter:
		target.AddPanel(panel)
	default:
		a.splitGroup(target, panel, zone)
	}
	if prev != nil && prev != target {
		a.collapseIfEmpty(prev)
	}
	if a.root != nil {
		// Re-layout so the new tree picks up bounds.
		if rb := a.Bounds(); rb.W > 0 && rb.H > 0 {
			a.Layout(rb)
		}
	}
	a.Repaint()
	a.publishLayout()
}

// splitGroup replaces target's slot in the tree with a new Splitter
// that contains target plus a fresh DockGroup holding panel. The split
// orientation and order match the requested zone.
func (a *DockArea) splitGroup(target *DockGroup, panel *DockPanel, zone DockZone) {
	newGroup := NewDockGroup(panel.ID + "_grp")
	a.attachGroup(newGroup)
	a.bindPanel(panel, newGroup)
	newGroup.AddPanel(panel)

	var orientation inputs.SplitterOrientation
	var newGroupFirst bool
	switch zone {
	case ZoneTop:
		orientation = inputs.SplitterHorizontal
		newGroupFirst = true
	case ZoneBottom:
		orientation = inputs.SplitterHorizontal
		newGroupFirst = false
	case ZoneLeft:
		orientation = inputs.SplitterVertical
		newGroupFirst = true
	case ZoneRight:
		orientation = inputs.SplitterVertical
		newGroupFirst = false
	default:
		// Shouldn't happen — Move filters Center / None upstream.
		return
	}
	sp := a.newSplitter(target.ID()+"_sp", orientation)
	sp.Ratio = 0.5
	if newGroupFirst {
		sp.SetChildren(newGroup, target)
	} else {
		sp.SetChildren(target, newGroup)
	}
	a.replaceInParent(target, sp)
}

// replaceInParent swaps old → new wherever old appears as the area's
// root or as a child of a Splitter in the tree.
func (a *DockArea) replaceInParent(old, new core.Widget) {
	if a.root == old {
		a.root = new
		new.SetParent(a)
		return
	}
	a.replaceUnder(a.root, old, new)
}

// replaceUnder recursively descends w looking for old in a Splitter
// child slot; when found, swaps it for new.
func (a *DockArea) replaceUnder(w core.Widget, old, new core.Widget) bool {
	sp, ok := w.(*inputs.Splitter)
	if !ok {
		return false
	}
	if sp.First == old {
		sp.SetChildren(new, sp.Second)
		return true
	}
	if sp.Second == old {
		sp.SetChildren(sp.First, new)
		return true
	}
	if a.replaceUnder(sp.First, old, new) {
		return true
	}
	return a.replaceUnder(sp.Second, old, new)
}

// collapseIfEmpty removes g from the tree when it has no panels left.
// If g is the root, the area is left rootless. Otherwise the splitter
// holding g is itself replaced by its non-empty sibling — that's the
// "rebalance after remove" the plan calls out.
func (a *DockArea) collapseIfEmpty(g *DockGroup) {
	if g == nil || !g.Empty() {
		return
	}
	if a.root == g {
		a.root = nil
		return
	}
	// Find the splitter parent and the sibling.
	sp := a.findSplitterParent(a.root, g)
	if sp == nil {
		return
	}
	var sibling core.Widget
	if sp.First == g {
		sibling = sp.Second
	} else {
		sibling = sp.First
	}
	if sibling == nil {
		// Both children empty — collapse the splitter itself.
		a.replaceInParent(sp, nil)
		return
	}
	a.replaceInParent(sp, sibling)
}

// findSplitterParent walks the tree under w and returns the Splitter
// whose direct child is target, or nil.
func (a *DockArea) findSplitterParent(w core.Widget, target core.Widget) *inputs.Splitter {
	sp, ok := w.(*inputs.Splitter)
	if !ok {
		return nil
	}
	if sp.First == target || sp.Second == target {
		return sp
	}
	if r := a.findSplitterParent(sp.First, target); r != nil {
		return r
	}
	return a.findSplitterParent(sp.Second, target)
}

// ClosePanel removes panel from the tree entirely (and from the panels
// map). Triggers a collapse on the host group so the tree stays clean.
// No-op if panel isn't in this area.
func (a *DockArea) ClosePanel(panel *DockPanel) {
	if panel == nil {
		return
	}
	host := panel.host
	if host == nil {
		return
	}
	host.removePanel(panel)
	// Closing discards the panel: its content is unmounted terminally.
	if panel.Content != nil {
		core.FireUnmount(panel.Content)
		panel.Content.SetParent(nil)
	}
	delete(a.panels, panel.ID)
	panel.host = nil
	a.collapseIfEmpty(host)
	a.Repaint()
	a.panelClosed.Publish(panel.ID)
	a.publishLayout()
}

// Float pops panel out into a FloatingFrame registered as an overlay.
// The frame is positioned at pos in screen coordinates with a default
// size; callers can resize it after via the returned frame.
func (a *DockArea) Float(panel *DockPanel, pos render.Point) *FloatingFrame {
	if panel == nil {
		return nil
	}
	if host := panel.host; host != nil {
		host.removePanel(panel)
		a.collapseIfEmpty(host)
	}
	g := NewDockGroup(panel.ID + "_grp")
	a.attachGroup(g)
	a.bindPanel(panel, g)
	g.AddPanel(panel)
	frame := NewFloatingFrame(panel.ID+"_float", g)
	frame.SetBounds(render.Rect{X: pos.X, Y: pos.Y, W: 320, H: 240})
	frame.area = a
	a.floats = append(a.floats, frame)
	overlay.PushOverlay(frame)
	a.Repaint()
	a.publishLayout()
	return frame
}

// detachFloat unregisters frame from the floats list and pops it from
// the overlay stack. Used when a floating frame is dragged back into
// the docked tree.
func (a *DockArea) detachFloat(frame *FloatingFrame) {
	for i, f := range a.floats {
		if f == frame {
			a.floats = append(a.floats[:i], a.floats[i+1:]...)
			overlay.PopOverlay(f)
			return
		}
	}
}

// Children exposes the root for the dispatcher's tree walk. Floating
// frames render via the Overlay protocol, not as children.
func (a *DockArea) Children() []core.Widget {
	if a.root == nil {
		return nil
	}
	return []core.Widget{a.root}
}

// AddChild adapts the generic core.Widget.AddChild contract to the dock
// model: any widget added via AddChild is auto-wrapped in a fresh
// DockPanel and routed through AddPanel. This is the hook host
// drag-drop pipelines use to drop arbitrary
// widgets into a DockArea — without it, BaseWidget.AddChild would
// just append to the children slice and Children() would never see
// the widget because Children() returns only [a.root].
//
// The synthesized panel uses the widget's ID as its title; users can
// edit the title later through the panel-aware UI (or directly).
func (a *DockArea) AddChild(w core.Widget) {
	if w == nil {
		return
	}
	a.AddPanel(NewDockPanel(w.ID()+"_panel", w.ID(), w))
}

// InsertChild adds w as a new panel; the index is ignored. A DockArea's
// children are a tree of splits and tabbed groups, not a list, so there is no
// slot an index could name — AddPanel picks the placement. Overriding it keeps
// the child out of BaseWidget's own list, which Children() never returns.
func (a *DockArea) InsertChild(w core.Widget, _ int) { a.AddChild(w) }

// HonorsChildIndex reports false — see InsertChild. Satisfies [core.ChildHost].
func (a *DockArea) HonorsChildIndex() bool { return false }

// RemoveChild closes whichever panel hosts w. Mirrors AddChild's
// auto-wrap so the drag-drop pipeline can detach widgets uniformly.
func (a *DockArea) RemoveChild(w core.Widget) {
	if w == nil {
		return
	}
	for _, p := range a.panels {
		if p.Content == w {
			a.ClosePanel(p)
			return
		}
	}
}

// Measure delegates to the root, defaulting to a 200×200 hint when the
// area is empty so a host using stretch hints still gets a non-zero
// natural.
func (a *DockArea) Measure(c render.Constraints) render.Size {
	if a.root == nil {
		return a.ClampToHints(render.Size{W: 200, H: 200}, c)
	}
	return a.ClampToHints(a.root.Measure(c), c)
}

func (a *DockArea) Layout(r render.Rect) {
	a.SetBounds(r)
	if a.root != nil {
		a.root.Layout(r)
	}
}

func (a *DockArea) Draw(s canvas.Surface) {
	if a.root != nil {
		a.root.Draw(s)
	}
}
