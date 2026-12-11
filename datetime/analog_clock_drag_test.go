package datetime

import (
	"image/color"
	"math"
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// dragProbe renders a 2:00 hours-view clock and returns a sampler for the
// pixel at distance d from the hand tip along the radial direction.
func dragProbe(t *testing.T, dragging bool) (at func(d float64) color.RGBA, centreAt func(d float64) color.RGBA, hand, face color.RGBA) {
	t.Helper()
	tok := theme.Active().Tokens
	c := NewAnalogClock("c")
	c.SetView(ClockHours)
	c.SetValue(time.Date(2026, 1, 1, 2, 0, 0, 0, time.UTC))
	c.SetDragging(dragging)
	sz := c.Measure(render.Constraints{})
	c.Layout(render.Rect{W: sz.W, H: sz.H})
	surf := canvas.NewCPUSurface(sz.W, sz.H)
	c.Draw(surf)

	f := float64(tok.ClockFaceSize)
	cx, cy := f/2, f/2
	r := f/2 - 4
	tickR := r - 22
	th := c.handAngle()
	hx, hy := cx+tickR*math.Cos(th), cy+tickR*math.Sin(th)
	px := func(x, y float64) color.RGBA {
		return color.RGBAModel.Convert(surf.Image().At(int(math.Round(x)), int(math.Round(y)))).(color.RGBA)
	}
	at = func(d float64) color.RGBA { return px(hx+d*math.Cos(th), hy+d*math.Sin(th)) }
	centreAt = func(d float64) color.RGBA { return px(cx+d*math.Cos(th), cy+d*math.Sin(th)) }
	p := tok.Primary
	return at, centreAt, color.RGBA{p.R, p.G, p.B, p.A}, color.RGBA{}
}

func chanDiff(a, b color.RGBA) int {
	d := func(x, y uint8) int {
		if x > y {
			return int(x - y)
		}
		return int(y - x)
	}
	m := d(a.R, b.R)
	for _, v := range []int{d(a.G, b.G), d(a.B, b.B)} {
		if v > m {
			m = v
		}
	}
	return m
}

func TestAnalogClock_DraggingHaloIsASingleWashInsideTheRim(t *testing.T) {
	tok := theme.Active().Tokens
	at, centreAt, hand, _ := dragProbe(t, true)
	fc := tok.SurfaceHighest
	face := color.RGBA{fc.R, fc.G, fc.B, fc.A}
	dragDisc := float64(tok.Space(3) + tok.Space(0.25))
	haloR := dragDisc + float64(tok.Space(1))

	if p := at(dragDisc + float64(tok.Space(0.75))); chanDiff(p, hand) <= 40 || chanDiff(p, face) <= 4 {
		t.Errorf("no translucent wash at the halo: %v (hand %v, face %v)", p, hand, face)
	}
	for d := haloR + float64(tok.Space(0.25)); d <= haloR+float64(tok.Space(0.75)); d++ {
		if p := at(d); chanDiff(p, hand) <= 20 {
			t.Errorf("crisp ring at distance %v: %v", d, p)
		}
	}
	f := float64(tok.ClockFaceSize)
	if p := centreAt(f/2 - 4 - 2); p != face {
		t.Errorf("pixel 2px inside the rim = %v, want face %v", p, face)
	}
}

func TestAnalogClock_NotDraggingDrawsNoHalo(t *testing.T) {
	tok := theme.Active().Tokens
	at, _, _, _ := dragProbe(t, false)
	fc := tok.SurfaceHighest
	face := color.RGBA{fc.R, fc.G, fc.B, fc.A}
	dragDisc := float64(tok.Space(3) + tok.Space(0.25))
	if p := at(dragDisc + float64(tok.Space(0.75))); p != face {
		t.Errorf("halo drawn while not dragging: %v, want %v", p, face)
	}
}
