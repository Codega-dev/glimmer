package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
	"github.com/ricochet2200/glimmer/theme"
)

func newComposeFAB(t *testing.T) *FAB {
	t.Helper()
	installLookTheme(t, false)
	f := NewFAB("f", theme.IconEdit)
	f.SetLabel("Compose")
	return f
}

func TestExtendedFABReportsLabel(t *testing.T) {
	f := newComposeFAB(t)
	nat := f.Measure(render.Constraints{MaxW: 400, MaxH: 200})
	f.Layout(render.Rect{X: 0, Y: 0, W: nat.W, H: nat.H})
	runs := f.PaintedText()
	if len(runs) != 1 || runs[0].Text != "Compose" {
		t.Fatalf("runs = %+v, want one run \"Compose\"", runs)
	}
	if !boxInside(runs[0].Box, f.Bounds()) {
		t.Fatalf("box %+v outside bounds %+v", runs[0].Box, f.Bounds())
	}
	testutil.AssertRunsInked(t, f)
}

func TestSqueezedExtendedFABReportsShortBox(t *testing.T) {
	f := newComposeFAB(t)
	nat := f.Measure(render.Constraints{MaxW: 400, MaxH: 200})
	f.Layout(render.Rect{X: 0, Y: 0, W: nat.W - 30, H: nat.H})
	runs := f.PaintedText()
	if len(runs) != 1 {
		t.Fatalf("runs = %+v", runs)
	}
	if runs[0].NaturalW <= runs[0].Box.W {
		t.Fatalf("NaturalW %d <= Box.W %d", runs[0].NaturalW, runs[0].Box.W)
	}
}
