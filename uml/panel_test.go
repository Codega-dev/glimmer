package uml

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// TestDiagram_PanelFloatsTopLeft: a set panel becomes a child pinned to the
// top-left margin, above the graph; clearing it removes the child again.
func TestDiagram_PanelFloatsTopLeft(t *testing.T) {
	d := NewDiagram("d")
	if d.Panel() != nil {
		t.Fatal("fresh diagram should have no panel")
	}
	p := core.NewBaseWidget("panel")
	p.SetMinSize(120, 60)
	d.SetPanel(p)
	if d.Panel() != p {
		t.Fatal("Panel did not return the installed widget")
	}
	found := false
	for _, ch := range d.Children() {
		if ch == core.Widget(p) {
			found = true
		}
	}
	if !found {
		t.Fatal("panel is not a child of the diagram (hit-testing would miss it)")
	}

	d.Layout(render.Rect{X: 10, Y: 20, W: 800, H: 600})
	b := p.Bounds()
	if b.X != 10+fabMargin || b.Y != 20+fabMargin {
		t.Errorf("panel at (%d,%d), want top-left margin (%d,%d)", b.X, b.Y, 10+fabMargin, 20+fabMargin)
	}
	if b.W <= 0 || b.H <= 0 {
		t.Errorf("panel laid out at zero size: %+v", b)
	}

	d.SetPanel(nil)
	if d.Panel() != nil {
		t.Fatal("clearing the panel did not unset it")
	}
	for _, ch := range d.Children() {
		if ch == core.Widget(p) {
			t.Fatal("cleared panel is still a child (it would keep intercepting clicks)")
		}
	}
}
