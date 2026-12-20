package diagram

import (
	"image/color"
	"reflect"
	"testing"
)

func TestParseStyle_Mermaid(t *testing.T) {
	s := ParseStyle("fill:#f9f,stroke:#333,stroke-width:4px,stroke-dasharray: 5 5,color:rgb(1,2,3),font-weight:bold,rx:5")
	if s.Fill == nil || s.Fill.Literal != (color.RGBA{0xff, 0x99, 0xff, 255}) {
		t.Errorf("fill = %v", s.Fill)
	}
	if s.Color == nil || s.Color.Literal != (color.RGBA{1, 2, 3, 255}) {
		t.Errorf("color = %v (comma inside rgb() must not split)", s.Color)
	}
	if s.StrokeWidth == nil || *s.StrokeWidth != 4 {
		t.Errorf("stroke-width = %v", s.StrokeWidth)
	}
	if !reflect.DeepEqual(s.Dash, []float64{5, 5}) {
		t.Errorf("dash = %v", s.Dash)
	}
	if s.FontWeight != "bold" {
		t.Errorf("font-weight = %q", s.FontWeight)
	}
	if len(s.Decls) != 7 || s.Decls[6] != (Decl{"rx", "5"}) {
		t.Errorf("Decls = %v", s.Decls)
	}
}

func TestParseStyle_CSSAndLaterWins(t *testing.T) {
	s := ParseStyle("fill: red; fill: blue !important; stroke: none")
	if s.Fill == nil || s.Fill.Literal != (color.RGBA{0, 0, 255, 255}) {
		t.Errorf("fill = %v, want blue", s.Fill)
	}
	if s.Stroke == nil || s.Stroke.Literal != (color.RGBA{}) {
		t.Errorf("stroke:none = %v, want transparent", s.Stroke)
	}
	if got := s.Decls[1].Value; got != "blue !important" {
		t.Errorf("Decls keep !important: %q", got)
	}
	if ParseStyle("garbage").Decls != nil || !ParseStyle("").IsZero() {
		t.Error("declaration-free input must give a zero style")
	}
}

func TestStyle_OverOrder(t *testing.T) {
	base := ParseStyle("fill:red,stroke:blue,stroke-width:2,font-weight:bold")
	top := ParseStyle("fill:lime,font-style:italic")
	got := top.Over(base)
	if got.Fill.Literal != (color.RGBA{0, 255, 0, 255}) {
		t.Errorf("top fill must win: %v", got.Fill)
	}
	if got.Stroke == nil || got.Stroke.Literal != (color.RGBA{0, 0, 255, 255}) || *got.StrokeWidth != 2 {
		t.Errorf("unset fields must show through: %+v", got)
	}
	if got.FontWeight != "bold" || got.FontStyle != "italic" {
		t.Errorf("font = %q %q", got.FontWeight, got.FontStyle)
	}
	if len(got.Decls) != 6 || got.Decls[0].Prop != "fill" || got.Decls[0].Value != "red" || got.Decls[4].Value != "lime" {
		t.Errorf("Decls must be base then top: %v", got.Decls)
	}
	// Neither operand is modified, and the result owns its memory.
	got.Fill.Literal.R = 9
	if base.Fill.Literal != (color.RGBA{255, 0, 0, 255}) || top.Fill.Literal != (color.RGBA{0, 255, 0, 255}) {
		t.Error("Over aliased an operand")
	}
}
