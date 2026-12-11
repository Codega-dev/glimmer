package uml

import (
	"sort"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/graphs"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
)

const (
	mimeA = "application/x-test-a"
	mimeB = "application/x-test-b"
)

func newTestKind(mime, label string) NodeKind {
	return NodeKind{
		Mime:  mime,
		Label: label,
		Factory: func(id string) *graphs.GraphNode {
			return &graphs.GraphNode{
				NodeID: id,
				W:      80,
				H:      40,
				Widget: inputs.NewLabel(id+"_w", label),
			}
		},
	}
}

func TestDiagram_FABMenuGetsActionOnRegister(t *testing.T) {
	d := NewDiagram("d")
	if len(d.FAB().Menu) != 0 {
		t.Fatal("FAB menu should have no items before RegisterNodeKind")
	}
	d.RegisterNodeKind(newTestKind(mimeA, "Alpha"))
	if len(d.FAB().Menu) != 1 {
		t.Fatalf("expected 1 menu item after RegisterNodeKind, got %d", len(d.FAB().Menu))
	}
	if d.FAB().Menu[0].Label != "Alpha" {
		t.Errorf("menu item label = %q, want %q", d.FAB().Menu[0].Label, "Alpha")
	}
}

func TestDiagram_AcceptedTypesUnionsRegisteredMimes(t *testing.T) {
	d := NewDiagram("d")
	d.RegisterNodeKind(newTestKind(mimeA, "A"))
	d.RegisterNodeKind(newTestKind(mimeB, "B"))
	got := d.AcceptedTypes()
	sort.Strings(got)
	want := []string{mimeA, mimeB}
	if len(got) != 2 || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("AcceptedTypes = %v, want %v", got, want)
	}
}

func TestDiagram_OnDropCreatesNodeAtWorldPos(t *testing.T) {
	d := NewDiagram("d")
	d.RegisterNodeKind(newTestKind(mimeA, "A"))

	// Lay out the diagram so the graph pane has bounds.
	d.Layout(render.Rect{X: 0, Y: 0, W: 800, H: 600})

	// Drop at a point inside the graph pane.
	dropPt := render.Point{X: 100, Y: 100}
	ev := &core.DropEvent{
		ID:          core.NextEventID(),
		Pos:         dropPt,
		PayloadType: mimeA,
		Payload:     mimeA,
	}
	if !d.OnDrop(ev) {
		t.Fatal("OnDrop should accept registered mime")
	}
	nodes := d.Graph().Nodes()
	if len(nodes) != 1 {
		t.Fatalf("expected 1 node after drop, got %d", len(nodes))
	}
	want := d.Graph().ScreenToWorld(dropPt)
	if nodes[0].X != want.X || nodes[0].Y != want.Y {
		t.Errorf("dropped node at (%d,%d), want world (%d,%d)", nodes[0].X, nodes[0].Y, want.X, want.Y)
	}
}

func TestDiagram_OnDropAssignsTenantWhenInsideChrome(t *testing.T) {
	d := NewDiagram("d")
	d.RegisterNodeKind(newTestKind(mimeA, "A"))

	// Set up a tenant with one existing child so its chrome is non-trivial.
	if err := d.AddPackage(Package{NodeID: "school", Name: "school"}); err != nil {
		t.Fatalf("AddPackage: %v", err)
	}
	d.Graph().SetNodePosition("school", 50, 50)
	if err := d.AddClass(ClassNode{NodeID: "Seed", Name: "Seed", TenantID: "school"}); err != nil {
		t.Fatalf("AddClass seed: %v", err)
	}
	d.Graph().SetNodePosition("Seed", 70, 80)
	d.Layout(render.Rect{X: 0, Y: 0, W: 800, H: 600})

	// Drop a fresh node at world point inside the school chrome.
	worldDrop := render.Point{X: 80, Y: 90}
	screenDrop := d.Graph().WorldToScreen(worldDrop)
	ev := &core.DropEvent{
		ID:          core.NextEventID(),
		Pos:         screenDrop,
		PayloadType: mimeA,
		Payload:     mimeA,
	}
	if !d.OnDrop(ev) {
		t.Fatal("OnDrop should succeed inside tenant chrome")
	}
	nodes := d.Graph().Nodes()
	var fresh *graphs.GraphNode
	for _, n := range nodes {
		if n.NodeID != "school" && n.NodeID != "Seed" {
			fresh = n
			break
		}
	}
	if fresh == nil {
		t.Fatal("expected a freshly-added node")
	}
	if fresh.ParentID != "school" {
		t.Errorf("fresh node ParentID = %q, want school", fresh.ParentID)
	}
}

func TestDiagram_OnDropRejectsUnknownMime(t *testing.T) {
	d := NewDiagram("d")
	d.RegisterNodeKind(newTestKind(mimeA, "A"))
	d.Layout(render.Rect{X: 0, Y: 0, W: 800, H: 600})

	ev := &core.DropEvent{
		PayloadType: "application/x-unknown",
		Pos:         render.Point{X: 50, Y: 50},
	}
	if d.OnDrop(ev) {
		t.Fatal("unknown mime should be rejected")
	}
	if got := len(d.Graph().Nodes()); got != 0 {
		t.Fatalf("graph should remain empty after reject, got %d nodes", got)
	}
}

func TestDiagram_FABMenuActionPlacesNodeAtGraphCentre(t *testing.T) {
	d := NewDiagram("d")
	d.RegisterNodeKind(newTestKind(mimeA, "Alpha"))
	d.Layout(render.Rect{X: 0, Y: 0, W: 800, H: 600})

	// Invoke the first FAB-menu action directly.
	if len(d.FAB().Menu) == 0 {
		t.Fatal("expected at least one FAB-menu action")
	}
	d.FAB().Menu[0].OnClick()

	nodes := d.Graph().Nodes()
	if len(nodes) != 1 {
		t.Fatalf("expected 1 node after FAB-menu action, got %d", len(nodes))
	}
	b := d.Graph().Bounds()
	centre := d.Graph().ScreenToWorld(render.Point{X: b.X + b.W/2, Y: b.Y + b.H/2})
	if nodes[0].X != centre.X || nodes[0].Y != centre.Y {
		t.Errorf("node placed at (%d,%d), want graph centre (%d,%d)", nodes[0].X, nodes[0].Y, centre.X, centre.Y)
	}
}

// TestDiagram_GraphAndFABParentReachesDiagram is a regression test for the
// parent-chain bug where the dispatcher's findAcceptingTarget walked past the
// Diagram wrapper. Without the AddChild override, drops from external sources
// never found Diagram as a DropTarget.
func TestDiagram_GraphAndFABParentReachesDiagram(t *testing.T) {
	d := NewDiagram("d")
	if got := d.Graph().Parent(); got != core.Widget(d) {
		t.Fatalf("graph.Parent() = %T, want *Diagram (%p), got %p", got, d, got)
	}
	if got := d.FAB().Parent(); got != core.Widget(d) {
		t.Fatalf("fab.Parent() = %T, want *Diagram (%p), got %p", got, d, got)
	}
}
