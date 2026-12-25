package uml

import (
	"errors"
	"strconv"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dnd"
	"github.com/ricochet2200/glimmer/graphs"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/menus"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// Diagram is a UML class-diagram widget. It hosts a Graph (accessible via
// Graph()) and a floating action button (accessible via FAB()). Use the Add*
// helpers to register classes, packages, and the seven canonical UML
// relationship edges; use RegisterNodeKind to add FAB-menu actions that
// consumers can use to spawn their own node types onto the canvas.
//
// Clicking a FAB-menu action places a new node at the graph's visible
// centre; the node can then be dragged to its final position.
//
// ReadOnly turns the diagram into a figure, the Figure variant: it sizes to its
// content at the width it is given (never scaled up, never below half size),
// pans by drag, and cannot be edited. There is no FAB, nothing to drop onto,
// no selection, drag, resize, edge drawing, waypoints or keyboard editing, and
// the wheel is left to the page. Every class shows its methods, since nobody
// can expand them, and a class with an Href follows it on a click (see
// SubscribeLinkFollowed). Set it through SetReadOnly, or by applying the
// variant, so the classes are rebuilt for the mode.
//
// ShowGrid mirrors the inner Graph's ShowGrid field. Exposed as a top-level
// field (rather than reached via Graph()) so the host's goread parser, which
// only handles plain v.Field = expr LHS, can round-trip diagrams that turn
// the grid on. The value is propagated to the inner Graph on each Layout
// pass.
//
// **invariant:** graph and fab are non-nil after construction and
// graph is a child of this widget; fab is a child iff the diagram is not
// effectively read-only (ReadOnly or an ancestor's AccessRead). Classes,
// packages and notes are keyed by the same NodeID used in the inner Graph.
// **invariant:** an effectively read-only diagram accepts no drop and shows
// no control that edits it, whatever kinds were registered.
// **invariant:** panel is nil or a child of this widget holding the
// host's floating control surface.
type Diagram struct {
	*core.BaseWidget

	ShowGrid bool
	ReadOnly bool

	graph *graphs.Graph
	fab   *inputs.FAB

	// panel is the host's floating control surface (a filter list, a
	// legend), pinned to the top-left corner above the graph. Nil hides
	// it. Managed only through SetPanel so the child list stays in sync.
	panel core.Widget

	// Pointer-valued so the OnNodeReparented hook below can mutate TenantID
	// in place without needing to reassign the map entry.
	classes  map[string]*ClassNode
	packages map[string]*Package
	notes    map[string]*Note

	// linkFollowed publishes the Href of a clicked class.
	linkFollowed core.Publisher[string]

	// kinds maps mime → registered NodeKind so OnDrop can dispatch by type.
	kinds map[string]NodeKind

	// dropSeq drives unique IDs for nodes spawned via the FAB menu or OnDrop.
	dropSeq int

	// builtRead is the effective read value the diagram last rebuilt for;
	// it starts at the construction-time value (write).
	builtRead bool
}

// fabMargin is the corner margin pinning the FAB and the panel: 16px from
// the screen edge (ScreenMarginUnits). It stays a raw constant because
// TestDiagram_PanelFloatsTopLeft pins the panel origin to it in pixels and
// that test is outside the spacing plan's surface — convert the two
// together, resolving through Space(theme.ScreenMarginUnits).
const fabMargin = 16 // conformance:ignore custom-spacing -- corner margin pinned by panel_test pixel math; convert with the test

// NewDiagram constructs an empty UML diagram. The underlying Graph is
// pre-wired to keep ClassNode.TenantID synchronised with GraphNode.ParentID
// when the user drags a class into or out of a package. A diagram under an
// ancestor at core.AccessRead behaves as read-only (no FAB, no drop, figure
// measure, classes rebuilt for read), without changing its ReadOnly field.
func NewDiagram(id string) *Diagram {
	d := &Diagram{
		BaseWidget: core.NewBaseWidget(id),
		classes:    map[string]*ClassNode{},
		packages:   map[string]*Package{},
		notes:      map[string]*Note{},
		kinds:      map[string]NodeKind{},
	}
	// Register the outer Diagram as the BaseWidget's self so AddChild
	// installs *Diagram (not the embedded *BaseWidget) as its
	// children's parent. The dispatcher's drop-target walk-up needs
	// the outer pointer to see *Diagram's DropTarget methods.
	d.SetSelf(d)
	d.SetStretch(1, 1)

	d.graph = graphs.NewGraph(id + "_graph")
	d.AddChild(d.graph)

	d.fab = inputs.NewFAB(id+"_dial", theme.IconAdd)
	d.AddChild(d.fab)

	d.graph.SubscribeNodeReparented(func(ev graphs.NodeReparentEvent) {
		if c, ok := d.classes[ev.NodeID]; ok {
			c.TenantID = ev.NewParentID
		}
	})
	return d
}

// Measure returns a 400×300 natural size so parent VerticalLayouts allocate
// meaningful space for the diagram even before content is added.
//
// A ReadOnly diagram measures to its content instead (the Graph's FitWidth
// size), so a figure is as tall as its drawing.
func (d *Diagram) Measure(c render.Constraints) render.Size {
	d.syncRead()
	if d.readOnlyNow() {
		return d.ClampToHints(d.graph.Measure(c), c)
	}
	return d.ClampToHints(render.Size{W: 400, H: 300}, c)
}

// Layout positions the graph to fill the full rect, pins the FAB to the
// bottom-right corner, and pins the panel (when set) to the top-left
// corner, each with a screen margin.
func (d *Diagram) Layout(r render.Rect) {
	d.syncRead()
	d.graph.ShowGrid = d.ShowGrid
	d.SetBounds(r)
	d.graph.Layout(r)

	if !d.readOnlyNow() {
		sz := d.fab.Measure(render.Constraints{MaxW: r.W, MaxH: r.H}).W
		d.fab.Layout(render.Rect{
			X: r.X + r.W - sz - fabMargin,
			Y: r.Y + r.H - sz - fabMargin,
			W: sz,
			H: sz,
		})
	}

	if d.panel != nil {
		ps := d.panel.Measure(render.Constraints{MaxW: r.W, MaxH: r.H})
		d.panel.Layout(render.Rect{
			X: r.X + fabMargin,
			Y: r.Y + fabMargin,
			W: ps.W,
			H: ps.H,
		})
	}
}

// SetPanel installs a floating control surface pinned to the diagram's
// top-left corner, above the graph. A nil panel removes it. The panel is
// an ordinary child — hit-testing, focus, and repaint flow through it, and
// it draws after the graph and FAB so it stays on top.
func (d *Diagram) SetPanel(w core.Widget) {
	if d.panel == w {
		return
	}
	if d.panel != nil {
		// Replacing the panel discards the old one terminally.
		d.RemoveChild(d.panel)
	}
	d.panel = w
	if w != nil {
		d.AddChild(w)
	}
	d.Repaint()
}

// Panel returns the floating control surface, or nil when none is set.
func (d *Diagram) Panel() core.Widget { return d.panel }

// SetReadOnly switches the diagram between an editable canvas and a figure.
// On, it pins the Graph read-only and fit-to-width, takes the FAB out of the
// tree (a control that cannot act is not drawn), and rebuilds every class and
// package at its natural size with its methods expanded. Off puts the FAB back
// above the graph, under the panel, and restores the editable look. It
// changes nothing else the caller set, such as ShowGrid.
func (d *Diagram) SetReadOnly(on bool) {
	if on == d.ReadOnly {
		return
	}
	d.ReadOnly = on
	d.builtRead = on
	d.graph.SetReadOnly(on)
	d.graph.FitWidth = on
	if on {
		// The FAB comes back when read-only turns off; detach rather than
		// unmount it.
		d.DetachChild(d.fab)
	} else {
		panel := d.panel
		if panel != nil {
			// Detach the panel to re-order it above the FAB without
			// unmounting it.
			d.DetachChild(panel)
		}
		d.AddChild(d.fab)
		if panel != nil {
			d.AddChild(panel)
		}
	}
	for id, c := range d.classes {
		d.resizeClass(id, *c)
	}
	for id, p := range d.packages {
		if n := d.graph.Node(id); n != nil {
			n.W, n.H = d.packageSize()
			n.ZBack, n.Container = on, on
			d.graph.SetNodeWidget(id, d.packageWidget(*p))
			d.graph.InvalidateNodeSize(id)
		}
	}
	d.Repaint()
}

// SubscribeLinkFollowed registers fn for clicks on a class that has an Href
// in a ReadOnly diagram. fn receives the address as written.
func (d *Diagram) SubscribeLinkFollowed(fn func(href string)) func() {
	return d.linkFollowed.Subscribe(fn)
}

// resizeClass rebuilds the class's widget and size for the current mode.
func (d *Diagram) resizeClass(id string, c ClassNode) {
	n := d.graph.Node(id)
	if n == nil {
		return
	}
	n.W, n.H = d.classSize(c)
	d.graph.SetNodeWidget(id, classNodeWidget(c, d.readOnlyNow(), d.linkFollowed.Publish))
	d.graph.InvalidateNodeSize(id)
}

// classSize is a class's declared size: the estimate for an editable canvas,
// and zero (the widget's measured size) for a figure, whose members have no
// fixed width.
func (d *Diagram) classSize(c ClassNode) (int, int) {
	if d.readOnlyNow() {
		return 0, 0
	}
	return defaultClassSize(c)
}

// packageWidget is the header of a package in the current mode.
func (d *Diagram) packageWidget(p Package) core.Widget {
	if d.readOnlyNow() {
		return figurePackageWidget(p)
	}
	return PackageWidget(p)
}

// packageSize is a package header's declared size, zero (measured) in a
// figure.
func (d *Diagram) packageSize() (int, int) {
	if d.readOnlyNow() {
		return 0, 0
	}
	return 140, 24
}

// Graph returns the embedded Graph widget for direct edge / pan / zoom /
// subscription access. Callers that previously used the embedded Graph
// (d.Graph.X) call this method now (d.Graph().X).
func (d *Diagram) Graph() *graphs.Graph { return d.graph }

// FAB returns the floating action button. Useful for tests and for callers
// that need to query its menu or wire additional subscriptions.
func (d *Diagram) FAB() *inputs.FAB { return d.fab }

// RegisterNodeKind attaches a FAB-menu action. After registration the
// diagram declares k.Mime in AcceptedTypes, and:
//   - Clicking the FAB-menu action places a fresh node at the graph's
//     visible centre (world coordinates).
//   - An external drag of that mime type dropped onto the graph calls
//     k.Factory at the cursor's world coordinates (same as before).
//
// Re-registering the same Mime overwrites the prior factory.
func (d *Diagram) RegisterNodeKind(k NodeKind) {
	d.kinds[k.Mime] = k
	item := menus.MenuItem{
		Label:    k.Label,
		IconName: k.IconName,
		OnClick: func() {
			id := d.nextNodeID(k.Mime)
			n := k.Factory(id)
			if n == nil {
				return
			}
			n.NodeID = id
			b := d.graph.Bounds()
			centre := d.graph.ScreenToWorld(render.Point{X: b.X + b.W/2, Y: b.Y + b.H/2})
			n.X, n.Y = centre.X, centre.Y
			if n.ParentID == "" {
				n.ParentID = d.graph.EnclosingParentAt(centre)
			}
			_ = d.graph.AddNode(n)
		},
	}
	d.fab.Menu = append(d.fab.Menu, item)
	d.fab.Repaint()
}

// Class returns the ClassNode registered for id, or nil. Mutations through
// this pointer are observed by the diagram on the next layout pass.
func (d *Diagram) Class(id string) *ClassNode { return d.classes[id] }

// Package returns the Package registered for id, or nil.
func (d *Diagram) Package(id string) *Package { return d.packages[id] }

// AddClass registers a UML class node. If c.TenantID is non-empty the named
// package must already be added; the class becomes a graph-level child of
// that package, so dragging the package moves the class with it and the
// chrome auto-expands to enclose it.
func (d *Diagram) AddClass(c ClassNode) error {
	if c.NodeID == "" {
		return errors.New("uml: ClassNode.NodeID required")
	}
	stored := c
	d.classes[c.NodeID] = &stored
	w, h := d.classSize(c)
	return d.graph.AddNode(&graphs.GraphNode{
		NodeID:   c.NodeID,
		ParentID: c.TenantID,
		W:        w,
		H:        h,
		Widget:   classNodeWidget(c, d.readOnlyNow(), d.linkFollowed.Publish),
		UserData: &stored,
	})
}

// AddPackage registers a UML package node. If p.TenantID is non-empty the
// named package must already be added, and this one is drawn inside it. The widget rendered for a
// package is just a label strip — the visible "rectangle around the
// classes" comes from glimmer's containment chrome, which auto-expands once
// any class is parented under this package. In a ReadOnly diagram the package
// is a background frame (ZBack), so the lines between its classes draw over its
// chrome, not under it; an editable one keeps its stacking order.
func (d *Diagram) AddPackage(p Package) error {
	if p.NodeID == "" {
		return errors.New("uml: Package.NodeID required")
	}
	stored := p
	d.packages[p.NodeID] = &stored
	w, h := d.packageSize()
	return d.graph.AddNode(&graphs.GraphNode{
		NodeID:   p.NodeID,
		ParentID: p.TenantID,
		W:        w,
		H:        h,
		ZBack:    d.readOnlyNow(),
		// A figure's package has only the graph's frame for a box, so it needs
		// one while it is empty too; an editable one draws its own strip.
		Container: d.readOnlyNow(),
		Widget:    d.packageWidget(p),
		UserData:  &stored,
	})
}

// defaultClassSize estimates a reasonable starting size for a class node
// based on its content. Header height accommodates stereotype + name +
// separator + fields + separator + methods collapsible. Width is a fixed
// readable column; very long type/validator strings will overflow but the
// caller can override W/H by mutating the GraphNode after AddClass.
func defaultClassSize(c ClassNode) (int, int) {
	const (
		rowH      = 16
		separator = 4
	)
	// paddingY is the card's vertical content inset: panel-grade (12px).
	paddingY := theme.Active().Tokens.Space(theme.InsetUnitMd)
	rows := 0
	if c.Stereotype != "" {
		rows++
	}
	rows++ // name
	rows += len(c.Fields)
	rows++ // collapsible "methods" header (body is collapsed by default)
	h := paddingY + rows*rowH + 2*separator
	if h < 80 {
		h = 80
	}
	return 220, h
}

// --- edge constructors ------------------------------------------------------

// AddAssociation links two classes with a directed solid arrow. label
// renders near the polyline midpoint — typical use is a verb phrase like
// "owns" or "knows about".
func (d *Diagram) AddAssociation(fromID, toID, label string) error {
	return d.graph.AddEdge(&graphs.GraphEdge{
		FromID:       fromID,
		ToID:         toID,
		Style:        graphs.EdgeOrthogonal,
		TargetMarker: graphs.MarkerArrow,
		Label:        label,
	})
}

// AddInheritance links a child class to its parent with the UML
// generalization marker (open triangle pointing at the parent).
func (d *Diagram) AddInheritance(childID, parentID string) error {
	return d.graph.AddEdge(&graphs.GraphEdge{
		FromID:       childID,
		ToID:         parentID,
		Style:        graphs.EdgeOrthogonal,
		TargetMarker: graphs.MarkerOpenTriangle,
	})
}

// AddRealization links an implementing class to an interface with the UML
// realization marker (dashed line, open triangle at the interface).
func (d *Diagram) AddRealization(implID, ifaceID string) error {
	return d.graph.AddEdge(&graphs.GraphEdge{
		FromID:       implID,
		ToID:         ifaceID,
		Style:        graphs.EdgeOrthogonal,
		TargetMarker: graphs.MarkerOpenTriangle,
		Line:         graphs.LineDashed,
	})
}

// AddComposition links an owner to a part with the UML composition marker
// (filled diamond at the owner). multiplicity renders near the part end —
// typical values are "1", "1..*", "0..*".
func (d *Diagram) AddComposition(ownerID, partID, multiplicity string) error {
	return d.graph.AddEdge(&graphs.GraphEdge{
		FromID:       ownerID,
		ToID:         partID,
		Style:        graphs.EdgeOrthogonal,
		SourceMarker: graphs.MarkerFilledDiamond,
		TargetLabel:  multiplicity,
	})
}

// AddAggregation links an owner to a part with the UML aggregation marker
// (open diamond at the owner). Differs from composition in that an
// aggregation's part can outlive the owner.
func (d *Diagram) AddAggregation(ownerID, partID, multiplicity string) error {
	return d.graph.AddEdge(&graphs.GraphEdge{
		FromID:       ownerID,
		ToID:         partID,
		Style:        graphs.EdgeOrthogonal,
		SourceMarker: graphs.MarkerOpenDiamond,
		TargetLabel:  multiplicity,
	})
}

// AddDependency links a dependent to its provider with the UML dependency
// marker (dashed line, arrow at the provider). Typical use is "uses" or
// "calls into".
func (d *Diagram) AddDependency(fromID, toID, label string) error {
	return d.graph.AddEdge(&graphs.GraphEdge{
		FromID:       fromID,
		ToID:         toID,
		Style:        graphs.EdgeOrthogonal,
		TargetMarker: graphs.MarkerArrow,
		Line:         graphs.LineDashed,
		Label:        label,
	})
}

// --- DropTarget -------------------------------------------------------------

// AcceptedTypes returns every Mime registered via RegisterNodeKind so the
// dispatcher only routes drag events for known kinds. A ReadOnly diagram
// accepts none.
func (d *Diagram) AcceptedTypes() []string {
	d.syncRead()
	if d.readOnlyNow() {
		return nil
	}
	out := make([]string, 0, len(d.kinds))
	for m := range d.kinds {
		out = append(out, m)
	}
	return out
}

// OnDragEnter is a no-op.
func (d *Diagram) OnDragEnter(_ *core.DragEvent) {}

// OnDragOver accepts the drag only when the cursor is within the diagram
// and the payload type is a registered kind.
func (d *Diagram) OnDragOver(ev *core.DragEvent) {
	d.syncRead()
	if d.readOnlyNow() || !d.graph.Bounds().ContainsPoint(ev.Pos) {
		ev.Accept = false
		return
	}
	if _, ok := d.kinds[ev.PayloadType]; !ok {
		ev.Accept = false
		return
	}
	ev.Accept = true
}

// OnDragLeave is a no-op.
func (d *Diagram) OnDragLeave(_ *core.DragEvent) {}

// OnDrop converts the cursor's screen position into world coordinates,
// invokes the registered Factory, pre-assigns ParentID if the drop point
// falls inside an existing tenant chrome, and registers the new node.
func (d *Diagram) OnDrop(ev *core.DropEvent) bool {
	d.syncRead()
	if d.readOnlyNow() {
		return false
	}
	k, ok := d.kinds[ev.PayloadType]
	if !ok {
		return false
	}
	if k.Factory == nil {
		return false
	}
	wp := d.graph.ScreenToWorld(ev.Pos)
	id := d.nextNodeID(k.Mime)
	n := k.Factory(id)
	if n == nil {
		return false
	}
	n.NodeID = id
	n.X, n.Y = wp.X, wp.Y
	if n.ParentID == "" {
		n.ParentID = d.graph.EnclosingParentAt(wp)
	}
	if err := d.graph.AddNode(n); err != nil {
		return false
	}
	return true
}

// nextNodeID returns a unique id derived from mime so different kinds
// don't collide. The seq is per-Diagram, not per-mime, which is fine for
// uniqueness.
func (d *Diagram) nextNodeID(mime string) string {
	d.dropSeq++
	return mime + "_" + strconv.Itoa(d.dropSeq)
}

// Compile-time proofs that Diagram keeps the dnd contract it implements.
var _ dnd.DropTarget = (*Diagram)(nil)
