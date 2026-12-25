package uml

import (
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/dnd"
	"github.com/ricochet2200/glimmer/graphs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
)

// accessDiagram builds a diagram under a real parent container with one class.
func accessDiagram(t *testing.T) (*core.BaseWidget, *Diagram) {
	t.Helper()
	root := core.NewBaseWidget("root")
	d := NewDiagram("d")
	root.AddChild(d)
	if err := d.AddClass(ClassNode{NodeID: "A", Name: "A", Methods: []Method{{Name: "m"}}}); err != nil {
		t.Fatal(err)
	}
	if err := d.AddPackage(Package{NodeID: "P", Name: "P"}); err != nil {
		t.Fatal(err)
	}
	d.Layout(render.Rect{W: 600, H: 400})
	return root, d
}

func dragGesture(t *testing.T, d *Diagram, w, h int) {
	t.Helper()
	disp, si := scripted(t)
	x, y := centreOf(d, "A")
	if problems := testutil.RunGesture(t, d, w, h, testutil.Gesture{Steps: []testutil.Step{
		{Kind: testutil.GestureMove, X: x, Y: y},
		{Kind: testutil.GesturePress, X: x, Y: y},
		{Kind: testutil.GestureMove, X: x + 80, Y: y + 40},
		{Kind: testutil.GestureMove, X: x + 120, Y: y + 60},
		{Kind: testutil.GestureRelease, X: x + 120, Y: y + 60},
	}}, nil, disp, si); len(problems) > 0 {
		t.Fatalf("gesture problems: %v", problems)
	}
}

func TestAccess_DragAtReadMovesNothing(t *testing.T) {
	root, d := accessDiagram(t)
	g := d.Graph()
	start := *g.Node("A")
	moves := 0
	g.SubscribeNodeMoved(func(graphs.NodeMoveEvent) { moves++ })
	root.SetAccess(core.AccessRead)
	d.Layout(render.Rect{W: 600, H: 400})
	dragGesture(t, d, 600, 400)
	if n := g.Node("A"); n.X != start.X || n.Y != start.Y {
		t.Errorf("at read node moved (%d,%d) -> (%d,%d)", start.X, start.Y, n.X, n.Y)
	}
	if moves != 0 {
		t.Errorf("at read %d move events, want 0", moves)
	}
	root.SetAccess(core.AccessWrite)
	d.Layout(render.Rect{W: 600, H: 400})
	dragGesture(t, d, 600, 400)
	if n := g.Node("A"); n.X == start.X && n.Y == start.Y {
		t.Error("at write the drag did not move the node")
	}
	if moves != 1 {
		t.Errorf("at write moves=%d, want 1", moves)
	}
}

func TestAccess_DragCancelledMidGesture(t *testing.T) {
	root, d := accessDiagram(t)
	g := d.Graph()
	start := *g.Node("A")
	moves := 0
	g.SubscribeNodeMoved(func(graphs.NodeMoveEvent) { moves++ })
	disp, si := scripted(t)
	x, y := centreOf(d, "A")
	if problems := testutil.RunGesture(t, d, 600, 400, testutil.Gesture{Steps: []testutil.Step{
		{Kind: testutil.GestureMove, X: x, Y: y},
		{Kind: testutil.GesturePress, X: x, Y: y},
		{Kind: testutil.GestureMove, X: x + 80, Y: y + 40},
	}}, nil, disp, si); len(problems) > 0 {
		t.Fatalf("gesture problems: %v", problems)
	}
	if n := g.Node("A"); n.X == start.X && n.Y == start.Y {
		t.Fatal("setup: drag did not move the node first")
	}
	root.SetAccess(core.AccessRead)
	d.Layout(render.Rect{W: 600, H: 400})
	d.Draw(canvas.NewCPUSurface(600, 400))
	if n := g.Node("A"); n.X != start.X || n.Y != start.Y {
		t.Errorf("cancelled drag left node at (%d,%d), want start (%d,%d)", n.X, n.Y, start.X, start.Y)
	}
	if problems := testutil.RunGesture(t, d, 600, 400, testutil.Gesture{Steps: []testutil.Step{
		{Kind: testutil.GestureMove, X: x + 120, Y: y + 60},
		{Kind: testutil.GestureRelease, X: x + 120, Y: y + 60},
	}}, nil, disp, si); len(problems) > 0 {
		t.Fatalf("release problems: %v", problems)
	}
	if moves != 0 {
		t.Errorf("cancelled drag fired %d move events, want 0", moves)
	}
}

func TestAccess_MeasureMatchesSetReadOnly(t *testing.T) {
	root, d := accessDiagram(t)
	// Compare against a SetReadOnly(true) twin built the same way.
	twin := NewDiagram("twin")
	_ = twin.AddClass(ClassNode{NodeID: "A", Name: "A", Methods: []Method{{Name: "m"}}})
	_ = twin.AddPackage(Package{NodeID: "P", Name: "P"})
	twin.SetReadOnly(true)
	want := twin.Measure(render.Constraints{MaxW: 600})
	// First Measure after the ancestor turns read, with no Layout in between.
	root.SetAccess(core.AccessRead)
	if got := d.Measure(render.Constraints{MaxW: 600}); got != want {
		t.Errorf("first Measure at read = %v, want SetReadOnly size %v", got, want)
	}
	// Back at write it returns the editable size.
	root.SetAccess(core.AccessWrite)
	if got := d.Measure(render.Constraints{MaxW: 600}); got.W != 400 || got.H != 300 {
		t.Errorf("Measure at write = %v, want 400x300", got)
	}
}

func TestAccess_FABAndDrop(t *testing.T) {
	root, d := accessDiagram(t)
	d.RegisterNodeKind(NodeKind{Mime: "x", Label: "X", Factory: func(id string) *graphs.GraphNode {
		return &graphs.GraphNode{NodeID: id}
	}})
	if !hasChild(d, d.FAB()) {
		t.Fatal("setup: no FAB at write")
	}
	if got := d.AcceptedTypes(); len(got) != 1 {
		t.Fatalf("at write AcceptedTypes=%v, want 1", got)
	}
	root.SetAccess(core.AccessRead)
	d.Layout(render.Rect{W: 600, H: 400})
	if hasChild(d, d.FAB()) {
		t.Error("at read the FAB is still a child")
	}
	if got := d.AcceptedTypes(); len(got) != 0 {
		t.Errorf("at read AcceptedTypes=%v, want none", got)
	}
	if d.OnDrop(&core.DropEvent{PayloadType: "x", Pos: render.Point{X: 50, Y: 50}}) {
		t.Error("at read OnDrop accepted")
	}
	ev := &core.DragEvent{PayloadType: "x", Pos: render.Point{X: 50, Y: 50}, Accept: true}
	d.OnDragOver(ev)
	if ev.Accept {
		t.Error("at read OnDragOver accepts")
	}
	root.SetAccess(core.AccessWrite)
	d.Layout(render.Rect{W: 600, H: 400})
	count := 0
	for _, ch := range d.Children() {
		if ch == core.Widget(d.FAB()) {
			count++
		}
	}
	if count != 1 {
		t.Errorf("after read period FAB child count=%d, want exactly 1", count)
	}
}

func TestAccess_NoRebuildAtWrite(t *testing.T) {
	root, d := accessDiagram(t)
	// A fresh write diagram: Layout/Draw must not rebuild (widget identity
	// stays the same across frames).
	widgetBefore := d.Graph().Node("A").Widget
	d.Layout(render.Rect{W: 600, H: 400})
	d.Draw(canvas.NewCPUSurface(600, 400))
	if d.Graph().Node("A").Widget != widgetBefore {
		t.Error("write Layout/Draw rebuilt the class widget")
	}
	_ = root
	_ = dispatch.NewDispatcher
	_ = dnd.NewController
}
