package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// embeddedLeaf is a fixed-size stand-in for a widget hosted inside a
// RadioCard tile (a ComboBox, a TextInput).
func embeddedLeaf(id string, w, h int) core.Widget {
	l := core.NewBaseWidget(id)
	l.SetFixedSize(w, h)
	return l
}

// TestRadioCard_MeasureIncludesOptionWidgets: a card with an embedded widget
// must measure taller than the same card without one — by at least the
// widget's height — or the parent layout under-allocates and the tiles
// overlap / overflow (the configure-binding wizard bug).
func TestRadioCard_MeasureIncludesOptionWidgets(t *testing.T) {
	bare := NewRadioButton("bare", []string{"A", "B"})
	bare.SetVariant(RadioCard)
	bare.Descriptions = []string{"a desc", "b desc"}
	h0 := bare.Measure(render.Constraints{MaxW: 400}).H

	with := NewRadioButton("with", []string{"A", "B"})
	with.SetVariant(RadioCard)
	with.Descriptions = []string{"a desc", "b desc"}
	with.AddChild(embeddedLeaf("emb", 200, 38))
	h1 := with.Measure(render.Constraints{MaxW: 400}).H

	if h1 < h0+38 {
		t.Errorf("measure with embedded widget = %d, want >= %d (+38 for the widget)", h1, h0+38)
	}
}

// TestRadioCard_LayoutContainsOptionWidgets: laid out at its measured size,
// every embedded widget must sit inside the radio's bounds and inside its own
// tile (above the next tile's top) — measure and layout must agree.
func TestRadioCard_LayoutContainsOptionWidgets(t *testing.T) {
	r := NewRadioButton("r", []string{"A", "B"})
	r.SetVariant(RadioCard)
	r.Descriptions = []string{"a desc", "b desc"}
	emb := embeddedLeaf("emb", 200, 38)
	r.AddChild(emb) // slot 0 — inside card A

	sz := r.Measure(render.Constraints{MaxW: 400})
	r.Layout(render.Rect{X: 0, Y: 0, W: 400, H: sz.H})

	eb := emb.Bounds()
	if eb.H != 38 {
		t.Fatalf("embedded widget height = %d, want 38", eb.H)
	}
	if bottom := eb.Y + eb.H; bottom > sz.H {
		t.Errorf("embedded widget bottom %d overflows the measured radio height %d", bottom, sz.H)
	}
	// The widget must stay inside tile 0: above tile 1's top edge.
	tile1Top := r.cardTileTop(1)
	if bottom := eb.Y + eb.H; bottom > tile1Top {
		t.Errorf("embedded widget bottom %d overlaps tile 1 (top %d)", bottom, tile1Top)
	}
}
