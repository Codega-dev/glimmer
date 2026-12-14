package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
	"github.com/ricochet2200/glimmer/theme"
)

func TestButtonGroupAddSlotReports(t *testing.T) {
	installLookTheme(t, false)
	bg := NewButtonGroup("bg", theme.ButtonOutlined)
	bg.AddButton("a", "One")
	bg.AddButton("b", "Two")
	bg.Layout(render.Rect{X: 0, Y: 0, W: 240, H: 40})
	if runs := bg.PaintedText(); runs != nil {
		t.Fatalf("no add slot: runs = %+v, want nil", runs)
	}
	bg.SubscribeAddButton(func() {})
	nat := bg.Measure(render.Constraints{MaxW: 400, MaxH: 100})
	bg.Layout(render.Rect{X: 0, Y: 0, W: nat.W, H: nat.H})
	runs := bg.PaintedText()
	if len(runs) != 1 || runs[0].Text != "+" {
		t.Fatalf("runs = %+v, want one run \"+\"", runs)
	}
	if !boxInside(runs[0].Box, bg.Bounds()) {
		t.Fatalf("box %+v outside bounds %+v", runs[0].Box, bg.Bounds())
	}
	testutil.AssertRunsInked(t, bg)
}
