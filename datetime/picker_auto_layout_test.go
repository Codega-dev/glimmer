package datetime

import (
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

// buildAutoPickerScene is the standalone proof from the Responsive investigation:
// a vertical Container holding a Container with a 4-column grid of
// (TextInput, Auto DatePicker, TextInput, TextInput).
func buildAutoPickerScene(overflow inputs.Overflow) (*inputs.Container, *DatePicker) {
	outer := inputs.NewContainer("outer")
	outer.SetLayout(layout.NewVerticalLayout(0))
	outer.OverflowY = overflow
	inner := inputs.NewContainer("inner")
	inner.SetLayout(layout.NewGridLayout(4, 8, 8))
	inner.AddChild(inputs.NewTextInput("t1"))
	dp := NewDatePicker("dp")
	inner.AddChild(dp)
	inner.AddChild(inputs.NewTextInput("t2"))
	inner.AddChild(inputs.NewTextInput("t3"))
	outer.AddChild(inner)
	return outer, dp
}

// inkInBounds counts pixels inside b that differ from the most common pixel
// there, so the container fill is the baseline and field ink is what counts.
// A picker that draws nothing leaves a uniform fill: 0.
func inkInBounds(img *canvas.CPUSurface, b render.Rect) int {
	freq := map[[4]uint8]int{}
	for y := b.Y; y < b.Bottom(); y++ {
		for x := b.X; x < b.Right(); x++ {
			p := img.Image().RGBAAt(x, y)
			freq[[4]uint8{p.R, p.G, p.B, p.A}]++
		}
	}
	var bg [4]uint8
	best := -1
	for k, n := range freq {
		if n > best {
			best, bg = n, k
		}
	}
	n := 0
	for y := b.Y; y < b.Bottom(); y++ {
		for x := b.X; x < b.Right(); x++ {
			p := img.Image().RGBAAt(x, y)
			if [4]uint8{p.R, p.G, p.B, p.A} != bg {
				n++
			}
		}
	}
	return n
}

// TestDatePickerAuto_DrawsInsideScrollingGrid: an Auto-mode DatePicker in a
// grid cell of a vertically-scrolling body must draw its field. A per-frame
// re-measure during Draw used to flip its Responsive back to the Desktop case
// — never laid out, empty bounds — so the cell painted a blank gap.
func TestDatePickerAuto_DrawsInsideScrollingGrid(t *testing.T) {
	prev := theme.Active()
	defer theme.SetTheme(prev)
	theme.SetTheme(themes.Light())

	run := func(overflow inputs.Overflow) int {
		outer, dp := buildAutoPickerScene(overflow)
		outer.Measure(render.Constraints{MaxW: 1000, MaxH: 400})
		outer.Layout(render.Rect{X: 0, Y: 0, W: 1000, H: 400})
		surf := canvas.NewCPUSurface(1000, 400)
		outer.Draw(surf)
		return inkInBounds(surf, dp.Bounds())
	}

	plain := run(inputs.OverflowVisible)
	scrolling := run(inputs.OverflowAuto)
	if scrolling <= 100 {
		t.Fatalf("scrolling picker ink = %d non-background pixels, want > 100", scrolling)
	}
	if scrolling != plain {
		t.Errorf("scrolling picker ink = %d, want %d (equal to the non-scrolling case)", scrolling, plain)
	}
}
