package canvas

import (
	"image"
	"image/color"
	"math"
	"testing"
)

// straightOver is the reference composite: source-over of a STRAIGHT-alpha
// colour onto an opaque ground, in float, rounded. Every assertion below is
// against this — it is what the theme layer means when it writes
// withAlpha(Primary, 0x30).
func straightOver(src color.RGBA, dst color.RGBA) color.RGBA {
	a := float64(src.A) / 255
	mix := func(s, d uint8) uint8 {
		return uint8(float64(s)*a + float64(d)*(1-a) + 0.5)
	}
	return color.RGBA{mix(src.R, dst.R), mix(src.G, dst.G), mix(src.B, dst.B), 0xff}
}

func near(a, b color.RGBA, tol int) bool {
	d := func(x, y uint8) int {
		if x > y {
			return int(x) - int(y)
		}
		return int(y) - int(x)
	}
	return d(a.R, b.R) <= tol && d(a.G, b.G) <= tol && d(a.B, b.B) <= tol && d(a.A, b.A) <= tol
}

func TestPremultiplyScalesStraightRGBA(t *testing.T) {
	cases := []struct {
		name string
		in   color.RGBA
		want color.RGBA
	}{
		{"opaque passes through", color.RGBA{202, 196, 208, 0xff}, color.RGBA{202, 196, 208, 0xff}},
		{"fully transparent is zero", color.RGBA{202, 196, 208, 0}, color.RGBA{}},
		{"faint gridline", color.RGBA{202, 196, 208, 0x30}, color.RGBA{38, 37, 39, 0x30}},
		{"half", color.RGBA{255, 255, 255, 128}, color.RGBA{128, 128, 128, 128}},
		{"black keeps zero chroma", color.RGBA{0, 0, 0, 0x90}, color.RGBA{0, 0, 0, 0x90}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Premultiply(tc.in); got != tc.want {
				t.Fatalf("Premultiply(%v) = %v, want %v", tc.in, got, tc.want)
			}
		})
	}
}

// A premultiplied colour is only valid when no channel exceeds its alpha; that
// is precisely the invariant a straight-alpha colour violates, and the one the
// rasteriser overflows on.
func TestPremultiplyProducesValidPremultipliedColours(t *testing.T) {
	for _, v := range []uint8{0, 1, 63, 128, 200, 254, 255} {
		for _, a := range []uint8{0, 1, 0x30, 0x90, 0xc0, 254, 255} {
			got := Premultiply(color.RGBA{v, v, v, a})
			if got.R > got.A || got.G > got.A || got.B > got.A {
				t.Fatalf("Premultiply({%d,%d,%d,%d}) = %v exceeds its own alpha", v, v, v, a, got)
			}
		}
	}
}

// Colours that are not color.RGBA already satisfy Go's premultiplied contract
// through Color.RGBA(); they must pass through untouched rather than be scaled
// a second time.
func TestPremultiplyLeavesNonRGBAColoursAlone(t *testing.T) {
	// NRGBA is straight by definition and its RGBA() premultiplies correctly.
	if got, want := Premultiply(color.NRGBA{202, 196, 208, 0x30}), (color.RGBA{38, 37, 39, 0x30}); !near(got, want, 1) {
		t.Fatalf("NRGBA: got %v, want %v", got, want)
	}
	if got, want := Premultiply(color.Alpha{A: 0x80}), (color.RGBA{0x80, 0x80, 0x80, 0x80}); got != want {
		t.Fatalf("Alpha: got %v, want %v", got, want)
	}
	if got, want := Premultiply(color.Gray{Y: 0x40}), (color.RGBA{0x40, 0x40, 0x40, 0xff}); got != want {
		t.Fatalf("Gray: got %v, want %v", got, want)
	}
}

// The regression this file exists for: a translucent theme colour drawn over a
// light ground used to truncate to near-black on the CPU backend. Every
// colour-taking primitive shares one conversion, so all of them are checked.
func TestTranslucentDrawsCompositeAsStraightAlpha(t *testing.T) {
	ground := color.RGBA{222, 216, 224, 0xff}
	gridline := color.RGBA{202, 196, 208, 0x30}
	want := straightOver(gridline, ground)

	t.Run("FillRect", func(t *testing.T) {
		s := NewCPUSurface(40, 40)
		s.FillRect(image.Rect(0, 0, 40, 40), ground)
		s.FillRect(image.Rect(5, 5, 35, 35), gridline)
		if got := s.Image().RGBAAt(20, 20); !near(got, want, 1) {
			t.Fatalf("FillRect: got %v, want %v", got, want)
		}
	})

	t.Run("Fill", func(t *testing.T) {
		s := NewCPUSurface(40, 40)
		s.FillRect(image.Rect(0, 0, 40, 40), ground)
		var p Path
		p.RoundedRect(image.Rect(5, 5, 35, 35), 6)
		s.Fill(&p, gridline)
		if got := s.Image().RGBAAt(20, 20); !near(got, want, 1) {
			t.Fatalf("Fill: got %v, want %v", got, want)
		}
	})

	t.Run("Stroke", func(t *testing.T) {
		s := NewCPUSurface(40, 40)
		s.FillRect(image.Rect(0, 0, 40, 40), ground)
		var p Path
		p.MoveTo(5, 20)
		p.LineTo(35, 20)
		s.Stroke(&p, 8, gridline)
		if got := s.Image().RGBAAt(20, 20); !near(got, want, 1) {
			t.Fatalf("Stroke: got %v, want %v", got, want)
		}
	})
}

// Stacking the same translucent colour must converge towards it, never past it.
// The truncating composite produced a different (and much darker) colour on
// every pass, which is how the bug showed up as purple noise where bands
// overlapped.
func TestTranslucentDrawsAccumulateMonotonically(t *testing.T) {
	ground := color.RGBA{222, 216, 224, 0xff}
	band := color.RGBA{60, 90, 200, 0x40}

	s := NewCPUSurface(20, 20)
	s.FillRect(image.Rect(0, 0, 20, 20), ground)

	// Each channel must step towards the band's own value and stop there,
	// whichever side of the ground it started on.
	channels := []struct {
		name string
		of   func(color.RGBA) uint8
	}{
		{"R", func(c color.RGBA) uint8 { return c.R }},
		{"G", func(c color.RGBA) uint8 { return c.G }},
		{"B", func(c color.RGBA) uint8 { return c.B }},
	}
	prev := ground
	for i := 0; i < 12; i++ {
		s.FillRect(image.Rect(0, 0, 20, 20), band)
		got := s.Image().RGBAAt(10, 10)
		for _, ch := range channels {
			was, now, target := int(ch.of(prev)), int(ch.of(got)), int(ch.of(band))
			if (target-was)*(now-was) < 0 {
				t.Fatalf("pass %d channel %s: moved from %d to %d, away from %d", i, ch.name, was, now, target)
			}
			if (now-target)*(was-target) < 0 {
				t.Fatalf("pass %d channel %s: %d overshot %d coming from %d", i, ch.name, now, target, was)
			}
		}
		prev = got
	}
	// n passes at opacity a leave (1-a)^n of the ground showing, so the endpoint
	// is predictable rather than merely "close to the band".
	residual := math.Pow(1-float64(band.A)/255, 12)
	settle := func(b, g uint8) uint8 {
		return uint8(float64(b) + (float64(g)-float64(b))*residual + 0.5)
	}
	want := color.RGBA{settle(band.R, ground.R), settle(band.G, ground.G), settle(band.B, ground.B), 0xff}
	if got := s.Image().RGBAAt(10, 10); !near(got, want, 2) {
		t.Fatalf("after 12 passes got %v, want %v", got, want)
	}
}

// A translucent tint on the icon path is the same conversion in multiplier form.
func TestTranslucentTintMultipliesPremultiplied(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 4, 4))
	for y := 0; y < 4; y++ {
		for x := 0; x < 4; x++ {
			src.SetRGBA(x, y, color.RGBA{0xff, 0xff, 0xff, 0xff})
		}
	}
	ground := color.RGBA{222, 216, 224, 0xff}
	tint := color.RGBA{202, 196, 208, 0x30}

	s := NewCPUSurface(20, 20)
	s.FillRect(image.Rect(0, 0, 20, 20), ground)
	s.DrawImageRectTinted(src, image.Rect(0, 0, 20, 20), tint)

	want := straightOver(tint, ground)
	if got := s.Image().RGBAAt(10, 10); !near(got, want, 2) {
		t.Fatalf("tinted blit: got %v, want %v", got, want)
	}
}
