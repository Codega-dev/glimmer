package inputs_test

import (
	"testing"

	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// TestTextInput_LabelRowSurvivesShortLayout guards a Measure/labelRow feedback
// loop. labelRow() derives from current bounds so a squashed field degrades
// gracefully at draw time, but Measure must reserve the label row independent of
// bounds (naturalLabelRow): otherwise one short layout collapses the reported
// height to fieldHeight, and because Measure then keeps reporting the short
// height the field is locked there and its floated label clips for good. This
// surfaced in the garnish inspector for the Outlined variant, whose label
// floats up onto the top border (a reserved row above the field body).
func TestTextInput_LabelRowSurvivesShortLayout(t *testing.T) {
	for _, v := range []theme.TextInputVariant{theme.TextInputOutlined} {
		in := inputs.NewTextInput("f")
		in.SetVariant(v)
		in.SetLabel("Widget ID")
		in.SetText("Value")

		natural := in.Measure(render.Constraints{}).H
		if natural <= render.UITextHeight {
			t.Fatalf("variant %d: a labelled field should reserve a label row above its body, got natH=%d", v, natural)
		}
		in.Layout(render.Rect{X: 0, Y: 0, W: 120, H: natural / 2}) // squashed once
		if got := in.Measure(render.Constraints{}).H; got != natural {
			t.Errorf("variant %d: after a short layout, Measure must still reserve the label row: got %d, want %d", v, got, natural)
		}
	}
}
