package catalog

import (
	"image/color"
	"reflect"
	"testing"

	"github.com/ricochet2200/glimmer/theme"
)

// TestFieldGradientEncodeDecode pins the FieldGradient storage contract:
// EncodeFieldValue writes a GradientValue's string form, DecodeFieldValue
// reads it back, the empty string decodes to the zero value (as an empty
// colour does), and a string ParseGradientValue refuses is an error naming
// it.
func TestFieldGradientEncodeDecode(t *testing.T) {
	spec := FieldSpec{Name: "Fill", Type: FieldGradient}
	v := theme.GradientValue{
		Angle: 45,
		Stops: []theme.GradientStopValue{
			{Offset: 0, Color: theme.TokenColor(theme.ColorPrimary)},
			{Offset: 1, Color: theme.LiteralColor(color.RGBA{R: 0xff, G: 0, B: 0, A: 0xff}), Opacity: 0.5},
		},
	}
	s, ok := EncodeFieldValue(spec, v)
	if !ok {
		t.Fatalf("EncodeFieldValue refused %+v", v)
	}
	got, err := DecodeFieldValue(spec, s)
	if err != nil {
		t.Fatalf("DecodeFieldValue(%q): %v", s, err)
	}
	gv, isGradient := got.(theme.GradientValue)
	if !isGradient {
		t.Fatalf("DecodeFieldValue gave %T, want theme.GradientValue", got)
	}
	if !reflect.DeepEqual(gv, v) {
		t.Errorf("round trip through %q gave %+v, want %+v", s, gv, v)
	}
	zero, err := DecodeFieldValue(spec, "")
	if err != nil {
		t.Fatalf("DecodeFieldValue(\"\"): %v", err)
	}
	if !reflect.DeepEqual(zero, theme.GradientValue{}) {
		t.Errorf("DecodeFieldValue(\"\") = %+v, want the zero GradientValue", zero)
	}
	for _, bad := range []string{"45deg;nope 0", "45deg;#ff0000ff"} {
		if _, err := DecodeFieldValue(spec, bad); err == nil {
			t.Errorf("DecodeFieldValue(%q) = nil error, want the not-a-gradient error", bad)
		}
	}
	if _, ok := EncodeFieldValue(spec, theme.ColorValue{}); ok {
		t.Error("EncodeFieldValue accepted a ColorValue for a FieldGradient spec")
	}
}
