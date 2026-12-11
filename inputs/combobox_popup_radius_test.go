package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// TestComboBoxPopupRadiusMatchesTrigger locks in the fix for the dropdown whose
// corners curved differently than its input box: the Popover resolves the paper
// radius from the ANCHOR's shape and size (mirrored here), so it equals the
// trigger's own resolved radius instead of a hardcoded render.Soft off the tall
// paper. Both derive from the same shape token, so they can't diverge.
func TestComboBoxPopupRadiusMatchesTrigger(t *testing.T) {
	c := NewComboBox("cb", []string{"alpha", "bravo", "charlie"})
	c.Layout(render.Rect{X: 0, Y: 0, W: 220, H: 44})

	// Trigger radius, the way TextInput.drawChrome resolves it.
	st := c.input.themedStyle()
	trig := theme.ShapeRadius(c.input.Shape(), c.input.Bounds().W, c.input.bodyBoxHeight(st))

	// Popup radius, the way Popover.Draw now resolves it (anchor shape + size).
	b := c.Bounds()
	pop := theme.ShapeRadius(c.Shape(), b.W, b.H)

	if pop != trig {
		t.Errorf("dropdown popup radius %d != trigger radius %d — they must share the anchor's shape token", pop, trig)
	}

	// And the two surfaces must resolve the SAME role (the token), not one
	// hardcoded and one inherited.
	if c.Shape() != c.input.Shape() {
		t.Errorf("ComboBox shape role %v != trigger shape role %v", c.Shape(), c.input.Shape())
	}
}
