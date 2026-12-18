package render

import (
	"image"
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
)

func within3(a, b color.RGBA) bool {
	d := func(x, y uint8) bool {
		if x > y {
			return int(x-y) <= 3
		}
		return int(y-x) <= 3
	}
	return d(a.R, b.R) && d(a.G, b.G) && d(a.B, b.B) && d(a.A, b.A)
}

func TestGradientThreeStopsHorizontal(t *testing.T) {
	g := &Gradient{
		Stops: []GradientStop{
			{Offset: 0, Color: color.RGBA{255, 0, 0, 255}},
			{Offset: 0.5, Color: color.RGBA{0, 255, 0, 255}},
			{Offset: 1, Color: color.RGBA{0, 0, 255, 255}},
		},
		Angle: 90,
	}
	s := canvas.NewCPUSurface(101, 1)
	drawGradient(s, image.Rect(0, 0, 101, 1), g)
	if c := s.Image().RGBAAt(50, 0); c != (color.RGBA{0, 255, 0, 255}) {
		t.Fatalf("x=50 = %v, want green", c)
	}
	if !within3(s.Image().RGBAAt(0, 0), color.RGBA{255, 0, 0, 255}) {
		t.Fatalf("x=0 = %v, want red", s.Image().RGBAAt(0, 0))
	}
	if !within3(s.Image().RGBAAt(100, 0), color.RGBA{0, 0, 255, 255}) {
		t.Fatalf("x=100 = %v, want blue", s.Image().RGBAAt(100, 0))
	}
}

func TestGradientAngle45(t *testing.T) {
	g := &Gradient{
		Stops: []GradientStop{
			{Offset: 0, Color: color.RGBA{255, 0, 0, 255}},
			{Offset: 1, Color: color.RGBA{0, 0, 255, 255}},
		},
		Angle: 45,
	}
	s := canvas.NewCPUSurface(64, 64)
	drawGradient(s, image.Rect(0, 0, 64, 64), g)
	if !within3(s.Image().RGBAAt(0, 63), color.RGBA{255, 0, 0, 255}) {
		t.Fatalf("bottom-left = %v, want red", s.Image().RGBAAt(0, 63))
	}
	if !within3(s.Image().RGBAAt(63, 0), color.RGBA{0, 0, 255, 255}) {
		t.Fatalf("top-right = %v, want blue", s.Image().RGBAAt(63, 0))
	}
}

func TestGradientStopEdgeCases(t *testing.T) {
	// one stop fills area
	{
		g := &Gradient{Stops: []GradientStop{{Offset: 0.3, Color: color.RGBA{10, 20, 30, 255}}}}
		s := canvas.NewCPUSurface(8, 8)
		drawGradient(s, image.Rect(0, 0, 8, 8), g)
		for y := 0; y < 8; y++ {
			for x := 0; x < 8; x++ {
				if s.Image().RGBAAt(x, y) != (color.RGBA{10, 20, 30, 255}) {
					t.Fatalf("one-stop pixel mismatch at %d,%d", x, y)
				}
			}
		}
	}

	// out of order renders like sorted, caller slice unchanged
	{
		orig := []GradientStop{
			{Offset: 1, Color: color.RGBA{0, 0, 255, 255}},
			{Offset: 0, Color: color.RGBA{255, 0, 0, 255}},
		}
		before := append([]GradientStop(nil), orig...)
		gUnsorted := &Gradient{Stops: orig, Angle: 90}
		s1 := canvas.NewCPUSurface(10, 10)
		drawGradient(s1, image.Rect(0, 0, 10, 10), gUnsorted)

		gSorted := &Gradient{Stops: []GradientStop{
			{Offset: 0, Color: color.RGBA{255, 0, 0, 255}},
			{Offset: 1, Color: color.RGBA{0, 0, 255, 255}},
		}, Angle: 90}
		s2 := canvas.NewCPUSurface(10, 10)
		drawGradient(s2, image.Rect(0, 0, 10, 10), gSorted)

		for y := 0; y < 10; y++ {
			for x := 0; x < 10; x++ {
				if s1.Image().RGBAAt(x, y) != s2.Image().RGBAAt(x, y) {
					t.Fatalf("unsorted mismatch at %d,%d", x, y)
				}
			}
		}
		for i := range orig {
			if orig[i] != before[i] {
				t.Fatalf("caller slice changed")
			}
		}
	}

	// two stops at offset 0.5
	{
		g := &Gradient{
			Stops: []GradientStop{
				{Offset: 0.5, Color: color.RGBA{255, 0, 0, 255}},
				{Offset: 0.5, Color: color.RGBA{0, 0, 255, 255}},
			},
			Angle: 90,
		}
		s := canvas.NewCPUSurface(101, 1)
		drawGradient(s, image.Rect(0, 0, 101, 1), g)
		if !within3(s.Image().RGBAAt(49, 0), color.RGBA{255, 0, 0, 255}) {
			t.Fatalf("x=49 = %v, want red", s.Image().RGBAAt(49, 0))
		}
		if !within3(s.Image().RGBAAt(51, 0), color.RGBA{0, 0, 255, 255}) {
			t.Fatalf("x=51 = %v, want blue", s.Image().RGBAAt(51, 0))
		}
	}

	// angle normalization
	{
		stops := []GradientStop{
			{Offset: 0, Color: color.RGBA{255, 0, 0, 255}},
			{Offset: 1, Color: color.RGBA{0, 0, 255, 255}},
		}
		run := func(angle float64) *canvas.CPUSurface {
			g := &Gradient{Stops: append([]GradientStop(nil), stops...), Angle: angle}
			s := canvas.NewCPUSurface(20, 20)
			drawGradient(s, image.Rect(0, 0, 20, 20), g)
			return s
		}
		a := run(-90)
		b := run(270)
		for y := 0; y < 20; y++ {
			for x := 0; x < 20; x++ {
				if a.Image().RGBAAt(x, y) != b.Image().RGBAAt(x, y) {
					t.Fatalf("-90 vs 270 mismatch at %d,%d", x, y)
				}
			}
		}
		c := run(450)
		d := run(90)
		for y := 0; y < 20; y++ {
			for x := 0; x < 20; x++ {
				if c.Image().RGBAAt(x, y) != d.Image().RGBAAt(x, y) {
					t.Fatalf("450 vs 90 mismatch at %d,%d", x, y)
				}
			}
		}
	}
}

func TestTwoStopGradientUnchanged(t *testing.T) {
	gradientMu.Lock()
	clear(gradientLayers)
	gradientLayerCount = 0
	gradientMu.Unlock()

	for _, dir := range []string{"vertical", "horizontal"} {
		g := &Gradient{Start: color.RGBA{255, 0, 0, 255}, End: color.RGBA{0, 0, 255, 255}, Direction: dir}
		rect := image.Rect(5, 4, 35, 24)
		want := canvas.NewCPUSurface(40, 30)
		paintGradientStrips(want, rect, g)
		got := canvas.NewCPUSurface(40, 30)
		drawGradient(got, rect, g)
		assertSamePixels(t, dir, got, want)
	}
}
