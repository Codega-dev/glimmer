package core_test

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/render"
)

// widthDependentLeaf simulates a wrapping Label: it lays a fixed amount of text
// out at the available width, so it gets taller as it gets narrower.
type widthDependentLeaf struct{ *core.BaseWidget }

func (w *widthDependentLeaf) Measure(c render.Constraints) render.Size {
	width := c.MaxW
	if width <= 0 || width > 600 {
		width = 600
	}
	lines := (600 + width - 1) / width // 600px of text
	return w.ClampToHints(render.Size{W: width, H: lines * 20}, c)
}

// TestBaseWidget_MeasuresChildrenAtCappedWidth guards a height-for-width bug: a
// container capped to a fixed/max width must measure a wrapping child at THAT
// width, not the looser incoming constraint. Otherwise the child wraps to fewer
// lines during Measure than during Layout, the reported height comes out too
// short, and the content clips below the container's bottom edge. Surfaced by
// the garnish FontCard — a 250-wide, auto-height card whose long wrapped labels
// were cut off when the canvas measured it against its own (wider) width first.
func TestBaseWidget_MeasuresChildrenAtCappedWidth(t *testing.T) {
	leaf := &widthDependentLeaf{BaseWidget: core.NewBaseWidget("leaf")}
	host := core.NewBaseWidget("host")
	host.SetLayout(layout.NewVerticalLayout(0))
	host.AddChild(leaf)
	host.SetFixedSize(150, 0) // fixed width 150, auto height

	wide := host.Measure(render.Constraints{MaxW: 800})
	narrow := host.Measure(render.Constraints{MaxW: 150})
	if wide.H != narrow.H {
		t.Errorf("a width-capped container must report the same height regardless of the incoming constraint: MaxW=800 gave H=%d, MaxW=150 gave H=%d", wide.H, narrow.H)
	}
	if narrow.H != 80 { // 600px of text at width 150 = 4 lines * 20px
		t.Errorf("height-for-width at width 150: want 80, got %d", narrow.H)
	}
}
