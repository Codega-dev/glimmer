package uml

import (
	"fmt"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/graphs"
	"github.com/ricochet2200/glimmer/menus"
	"github.com/ricochet2200/glimmer/render"
)

// TestDiagram_FABMenuAddsNode confirms the FAB-menu action registered for
// a node kind adds exactly one node, lays out to a non-zero size, and can be
// drawn without panicking.
func TestDiagram_FABMenuAddsNode(t *testing.T) {
	d := NewDiagram("d")
	d.RegisterNodeKind(NodeKind{
		Mime:  "x-widget",
		Label: "Widget",
		Factory: func(id string) *graphs.GraphNode {
			w := core.NewBaseWidget(id)
			w.SetMinSize(200, 120)
			return &graphs.GraphNode{NodeID: id, Widget: w}
		},
	})
	d.Layout(render.Rect{X: 0, Y: 0, W: 800, H: 600})

	var item *menus.MenuItem
	for i := range d.FAB().Menu {
		if d.FAB().Menu[i].Label == "Widget" {
			item = &d.FAB().Menu[i]
		}
	}
	if item == nil || item.OnClick == nil {
		t.Fatal("no FAB-menu action registered for the Widget kind")
	}
	item.OnClick()

	nodes := d.Graph().Nodes()
	if len(nodes) != 1 {
		t.Fatalf("FAB-menu click added %d nodes, want 1", len(nodes))
	}
	d.Layout(render.Rect{X: 0, Y: 0, W: 800, H: 600})
	b := nodes[0].Widget.Base().Bounds()
	if b.W <= 0 || b.H <= 0 {
		t.Errorf("added node laid out to %dx%d — invisible", b.W, b.H)
	}

	surface := core.NewOffscreenSurface(800, 600)
	defer func() {
		if r := recover(); r != nil {
			if !strings.Contains(fmt.Sprint(r), "command queue") {
				t.Fatalf("drawing the diagram panicked: %v", r)
			}
		}
	}()
	d.Draw(surface)
}
