package charts

import (
	"math"
	"testing"

	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/render"
)

// A count axis running to -10 asks the reader to consider minus ten events,
// which is not a thing. Padding must not invent negative territory for data
// that has none.
func TestValueAxisDoesNotInventNegatives(t *testing.T) {
	c := NewChart("c")
	c.Layers = []Layer{{Mark: MarkBar, Y: "n"}}
	c.XScale = ScaleLinear
	c.SetFrames(data.NewFrame("f",
		data.NumberField("i", []float64{0, 1, 2, 3}),
		data.NumberField("n", []float64{8, 20, 11, 5}),
	))
	c.Layout(render.Rect{W: 400, H: 240})

	g := c.geometry()
	if g.ys.lo < 0 {
		t.Errorf("axis floor = %v for all-positive data, want 0 or above", g.ys.lo)
	}
	for _, tk := range g.yTicks {
		if tk.value < 0 {
			t.Errorf("negative tick %v on an all-positive axis", tk.value)
		}
	}
}

// Data that genuinely crosses zero must keep its negative half.
func TestValueAxisKeepsRealNegatives(t *testing.T) {
	c := NewChart("c")
	c.XScale = ScaleLinear
	c.SetFrames(data.NewFrame("f",
		data.NumberField("i", []float64{0, 1, 2}),
		data.NumberField("v", []float64{-30, 10, 40}),
	))
	c.Layout(render.Rect{W: 400, H: 240})
	if g := c.geometry(); g.ys.lo >= 0 {
		t.Errorf("axis floor = %v, want room for the negative samples", g.ys.lo)
	}
}

// A log axis should open at the decade the data starts in, not several empty
// decades below it.
func TestLogAxisFloorsAtTheDataDecade(t *testing.T) {
	c := NewChart("c")
	c.YScale = ScaleLog
	c.XScale = ScaleLinear
	c.SetFrames(data.NewFrame("f",
		data.NumberField("i", []float64{0, 1, 2, 3}),
		data.NumberField("v", []float64{1.4, 12, 140, 1100}),
	))
	c.Layout(render.Rect{W: 460, H: 260})

	g := c.geometry()
	if g.ys.lo <= 0 {
		t.Fatalf("log axis floor = %v, must be positive", g.ys.lo)
	}
	// The data starts at 1.4, so the floor belongs in the 1..10 decade.
	if g.ys.lo < 1 || g.ys.lo > 1.4 {
		t.Errorf("log axis floor = %v, want the decade at or just below 1.4", g.ys.lo)
	}
	// And no more than one empty decade before the first sample.
	decades := math.Log10(1.4 / g.ys.lo)
	if decades > 1 {
		t.Errorf("log axis opens %.1f decades below the data", decades)
	}
}
