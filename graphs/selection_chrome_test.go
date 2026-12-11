package graphs

import (
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// TestSelectionRingColorReadsDerivedSlot pins the derive-once contract
// for the selection ring: the builder computes PrimaryStates.Selected
// from the Primary seed, and the ring reads that slot instead of the raw
// seed or a local re-derivation. Falls back to Primary on an unbuilt
// theme (the lazily-created empty Active in headless tests).
func TestSelectionRingColorReadsDerivedSlot(t *testing.T) {
	prev := theme.Active()
	defer theme.SetTheme(prev)
	derived := color.RGBA{R: 10, G: 20, B: 30, A: 0xff}
	seed := color.RGBA{R: 200, G: 100, B: 50, A: 0xff}
	theme.SetTheme(&theme.Theme{
		Tokens:        theme.Tokens{Primary: seed},
		PrimaryStates: theme.RoleStates{Selected: derived},
	})
	if got := selectionRingColor(); got != derived {
		t.Errorf("selectionRingColor = %v, want the derived Selected slot %v", got, derived)
	}
	if got := graphPaletteFor(theme.Active().Tokens).Selection; got != derived {
		t.Errorf("palette Selection = %v, want the derived slot %v", got, derived)
	}
	theme.SetTheme(&theme.Theme{Tokens: theme.Tokens{Primary: seed}})
	if got := selectionRingColor(); got != seed {
		t.Errorf("selectionRingColor on unbuilt theme = %v, want Primary fallback %v", got, seed)
	}
}

// ringShapeStub reports a fixed shape role for ring-radius tests.
type ringShapeStub struct {
	*core.BaseWidget
	role render.ShapeRole
}

func (f *ringShapeStub) Shape() render.ShapeRole { return f.role }

// TestRingRadiusFollowsWidgetShape pins the ring geometry contract: the
// ring runs concentric with the node's own chrome (widget radius plus
// ring offset), square only when the widget reports no shape.
func TestRingRadiusFollowsWidgetShape(t *testing.T) {
	b := render.Rect{X: 0, Y: 0, W: 100, H: 60}
	if got := ringRadius(nil, b, 2); got != 0 {
		t.Errorf("ringRadius(nil) = %d, want square fallback 0", got)
	}
	stub := &ringShapeStub{BaseWidget: core.NewBaseWidget("ring-stub"), role: render.Soft}
	want := theme.ShapeRadius(render.Soft, b.W, b.H) + 2
	if got := ringRadius(stub, b, 2); got != want {
		t.Errorf("ringRadius = %d, want widget radius + offset %d", got, want)
	}
}
