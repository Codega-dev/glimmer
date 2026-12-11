package inputs

import (
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/render"
)

func TestGradientEditor_AssemblesAndPublishes(t *testing.T) {
	ge := NewGradientEditor("ge")

	// Loading a value must not emit Changed, but must round-trip via Gradient().
	got := []render.Gradient{}
	ge.SubscribeChanged(func(g render.Gradient) { got = append(got, g) })

	start := color.RGBA{R: 0x86, G: 0x67, B: 0xF0, A: 0xFF}
	end := color.RGBA{R: 0x5B, G: 0x3F, B: 0xE0, A: 0xFF}
	ge.SetGradient(render.Gradient{Start: start, End: end, Direction: "horizontal"})

	if len(got) != 0 {
		t.Errorf("SetGradient should not emit Changed, got %d events", len(got))
	}
	g := ge.Gradient()
	if g.Start != start || g.End != end || g.Direction != "horizontal" {
		t.Errorf("Gradient() = %+v, want start/end/horizontal", g)
	}

	// Committing a stop colour (the picker's OK path) must re-assemble the
	// gradient and emit Changed once.
	newStart := color.RGBA{R: 0x11, G: 0x22, B: 0x33, A: 0xFF}
	ge.setStop(false, newStart)
	if len(got) != 1 {
		t.Fatalf("stop edit should emit one Changed, got %d", len(got))
	}
	if got[0].Start != newStart || got[0].Direction != "horizontal" {
		t.Errorf("emitted gradient = %+v, want new start + horizontal", got[0])
	}
	if ge.Gradient().Start != newStart {
		t.Errorf("Gradient().Start = %v, want %v", ge.Gradient().Start, newStart)
	}
}

func TestGradientEditor_DirectionDefaultsVertical(t *testing.T) {
	ge := NewGradientEditor("ge")
	if d := ge.Gradient().Direction; d != "vertical" {
		t.Errorf("default direction = %q, want vertical", d)
	}
}
