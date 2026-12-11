package inputs

import (
	"image/color"
	"math"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

func absI(a int) int {
	if a < 0 {
		return -a
	}
	return a
}

// TestHSLToRGB_Known pins the canonical HSL corners.
func TestHSLToRGB_Known(t *testing.T) {
	cases := []struct {
		h, s, l float64
		r, g, b uint8
	}{
		{0, 0, 0, 0, 0, 0},       // black
		{0, 0, 1, 255, 255, 255}, // white
		{0, 0, 0.5, 128, 128, 128},
		{0, 1, 0.5, 255, 0, 0},   // red
		{120, 1, 0.5, 0, 255, 0}, // green
		{240, 1, 0.5, 0, 0, 255}, // blue
	}
	for _, c := range cases {
		got := render.HSLToRGB(c.h, c.s, c.l, 0xff)
		if got.R != c.r || got.G != c.g || got.B != c.b {
			t.Errorf("HSLToRGB(%g,%g,%g) = (%d,%d,%d), want (%d,%d,%d)",
				c.h, c.s, c.l, got.R, got.G, got.B, c.r, c.g, c.b)
		}
	}
}

// TestHSL_RoundTrip checks rgb→hsl→rgb is identity within rounding.
func TestHSL_RoundTrip(t *testing.T) {
	samples := []color.RGBA{
		{R: 0x12, G: 0x34, B: 0x56},
		{R: 0xea, G: 0xb8, B: 0x14},
		{R: 0x00, G: 0x80, B: 0xff},
		{R: 0x7f, G: 0x7f, B: 0x7f},
		{R: 0xff, G: 0xff, B: 0xff},
		{R: 0x00, G: 0x00, B: 0x00},
		{R: 0xab, G: 0x05, B: 0x9c},
	}
	for _, s := range samples {
		h, sat, l := render.RGBToHSL(s)
		got := render.HSLToRGB(h, sat, l, 0xff)
		if absI(int(got.R)-int(s.R)) > 1 || absI(int(got.G)-int(s.G)) > 1 || absI(int(got.B)-int(s.B)) > 1 {
			t.Errorf("round-trip %v -> hsl(%.1f,%.3f,%.3f) -> (%d,%d,%d)", s, h, sat, l, got.R, got.G, got.B)
		}
	}
}

// TestDecodeHexColor_RGBA exercises the 8-digit #RRGGBBAA form plus the
// preserved 6-digit and bare variants.
func TestDecodeHexColor_RGBA(t *testing.T) {
	cases := []struct {
		in   string
		want color.RGBA
		ok   bool
	}{
		{"#eab81453", color.RGBA{0xea, 0xb8, 0x14, 0x53}, true},
		{"eab81453", color.RGBA{0xea, 0xb8, 0x14, 0x53}, true},
		{"#ff8800", color.RGBA{0xff, 0x88, 0x00, 0xff}, true},
		{"ff8800", color.RGBA{0xff, 0x88, 0x00, 0xff}, true},
		{"#zzz", color.RGBA{}, false},
		{"#12345", color.RGBA{}, false},
		{"#1234567", color.RGBA{}, false},
	}
	for _, c := range cases {
		got, ok := decodeHexColor(c.in)
		if ok != c.ok || (ok && got != c.want) {
			t.Errorf("decodeHexColor(%q) = %v,%v; want %v,%v", c.in, got, ok, c.want, c.ok)
		}
	}
}

// TestEncodeHexColor_EmitsAlpha confirms the hex field always carries alpha and
// round-trips through decode.
func TestEncodeHexColor_EmitsAlpha(t *testing.T) {
	c := color.RGBA{R: 0xea, G: 0xb8, B: 0x14, A: 0x53}
	s := encodeHexColor(c)
	if s != "#eab81453" {
		t.Fatalf("encodeHexColor = %q, want #eab81453", s)
	}
	got, ok := decodeHexColor(s)
	if !ok || got != c {
		t.Errorf("decode(encode(%v)) = %v,%v", c, got, ok)
	}
}

func laidOutWheel(t *testing.T) *ColorWheel {
	t.Helper()
	c := NewColorWheel("w")
	c.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 200})
	if c.wheelRect.W == 0 {
		t.Fatalf("wheel rect not laid out: %+v", c.wheelRect)
	}
	return c
}

// ringPointAt returns the screen point on the middle of the hue ring at the
// given angle in degrees (0 = twelve o'clock, increasing clockwise).
func ringPointAt(c *ColorWheel, deg float64) render.Point {
	cx, cy := c.wheelCentre()
	ro, ri, _ := wheelMetrics(float64(c.wheelRect.W))
	mid := (ro + ri) / 2
	rad := deg * math.Pi / 180
	return render.Point{
		X: int(math.Round(cx + mid*math.Sin(rad))),
		Y: int(math.Round(cy - mid*math.Cos(rad))),
	}
}

// nearCorner returns a point 15% of the way from one triangle corner toward the
// centroid — safely inside the triangle but overwhelmingly that corner's color.
func nearCorner(c *ColorWheel, which int) render.Point {
	hx, hy, wx, wy, bx, by := c.triVerts()
	cxs := [3]float64{hx, wx, bx}
	cys := [3]float64{hy, wy, by}
	gx, gy := (hx+wx+bx)/3, (hy+wy+by)/3
	const t = 0.15
	return render.Point{
		X: int(math.Round(cxs[which]*(1-t) + gx*t)),
		Y: int(math.Round(cys[which]*(1-t) + gy*t)),
	}
}

// TestColorWheel_RingDragSetsHue verifies the ring's angular mapping: red at
// twelve o'clock, increasing clockwise, with all 360° addressable.
func TestColorWheel_RingDragSetsHue(t *testing.T) {
	c := laidOutWheel(t)
	c.SetColor(color.RGBA{R: 0x00, G: 0x80, B: 0x80, A: 0xff}) // saturated, so hue reads
	cases := []struct{ deg, wantHue float64 }{
		{0, 0}, {90, 90}, {180, 180}, {270, 270},
	}
	for _, tc := range cases {
		p := ringPointAt(c, tc.deg)
		if !c.pointInRing(p) {
			t.Fatalf("point %v at %g° should be on the ring", p, tc.deg)
		}
		c.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: p})
		c.OnMouseUp(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: p})
		if d := math.Abs(c.h - tc.wantHue); d > 3 && d < 357 {
			t.Errorf("ring press at %g° -> hue %g, want ~%g", tc.deg, c.h, tc.wantHue)
		}
	}
}

// TestColorWheel_TriangleCornersMapToHueWhiteBlack pins the triangle's three
// corners: the pure hue at the top, white bottom-right, black bottom-left. The
// black corner is what the old 90° wedge could not reach.
func TestColorWheel_TriangleCornersMapToHueWhiteBlack(t *testing.T) {
	c := laidOutWheel(t)
	c.SetColor(color.RGBA{R: 0xff, G: 0x00, B: 0x00, A: 0xff}) // hue 0 (red)

	c.setTriangleFromPoint(nearCorner(c, 0))
	if got := c.Color(); got.R < 200 || got.G > 45 || got.B > 45 {
		t.Errorf("hue corner -> %v, want a saturated red", got)
	}
	c.setTriangleFromPoint(nearCorner(c, 1))
	if got := c.Color(); got.R < 215 || got.G < 215 || got.B < 215 {
		t.Errorf("white corner -> %v, want near-white", got)
	}
	c.setTriangleFromPoint(nearCorner(c, 2))
	if got := c.Color(); got.R > 45 || got.G > 45 || got.B > 45 {
		t.Errorf("black corner -> %v, want near-black", got)
	}
}

// TestColorWheel_TriangleReachesNeutralAxis walks the white→black edge and
// expects pure grays — the neutral axis the wedge collapsed into its vertex.
func TestColorWheel_TriangleReachesNeutralAxis(t *testing.T) {
	c := laidOutWheel(t)
	c.SetColor(color.RGBA{R: 0xff, G: 0x00, B: 0x00, A: 0xff})
	_, _, wx, wy, bx, by := c.triVerts()
	for _, f := range []float64{0.25, 0.5, 0.75} {
		p := render.Point{
			X: int(math.Round(bx + (wx-bx)*f)),
			Y: int(math.Round(by + (wy-by)*f)),
		}
		c.setTriangleFromPoint(p)
		got := c.Color()
		if absI(int(got.R)-int(got.G)) > 6 || absI(int(got.G)-int(got.B)) > 6 {
			t.Errorf("neutral edge at %.2f -> %v, want a gray", f, got)
		}
	}
}

// TestColorWheel_TriangleDragRaisesSaturation confirms a press toward the hue
// corner lifts saturation off a gray.
func TestColorWheel_TriangleDragRaisesSaturation(t *testing.T) {
	c := laidOutWheel(t)
	c.SetColor(color.RGBA{R: 0x80, G: 0x80, B: 0x80, A: 0xff}) // L≈0.5, S=0
	pre := c.Color()
	p := nearCorner(c, 0)
	if !c.pointInTriangle(p) {
		t.Fatalf("point %v near the hue corner should be inside the triangle", p)
	}
	c.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: p})
	if c.s <= 0.01 {
		t.Errorf("triangle press did not raise saturation: s=%g", c.s)
	}
	if c.Color() == pre {
		t.Errorf("triangle press did not change color from %v", pre)
	}
}

// TestColorWheel_HueChangeRebuildsTriangleNotRing guards the cache split: the
// ring shows every hue so it never depends on the current one, while the
// triangle's hue corner does.
func TestColorWheel_HueChangeRebuildsTriangleNotRing(t *testing.T) {
	c := laidOutWheel(t)
	c.SetColor(color.RGBA{R: 0xc0, G: 0x40, B: 0x40, A: 0xff})
	c.ensureRingImage()
	c.ensureTriImage()
	ring, tri := c.ringImg, c.triImg
	if ring == nil || tri == nil {
		t.Fatal("ring/triangle images not built")
	}
	c.SetH(200)
	c.ensureRingImage()
	c.ensureTriImage()
	if c.ringImg != ring {
		t.Error("ring image was rebuilt on a hue change — the ring is hue-independent")
	}
	if c.triImg == tri {
		t.Error("triangle image was not rebuilt on a hue change")
	}
}

// TestColorWheel_TriangleMixRoundTrips checks triWeights inverts triMix, so the
// cursor lands back where the color says it should.
func TestColorWheel_TriangleMixRoundTrips(t *testing.T) {
	for _, hue := range []float64{0, 47, 120, 210, 300} {
		for _, w := range [][2]float64{{1, 0}, {0, 1}, {0, 0}, {0.5, 0.25}, {0.2, 0.7}} {
			r, g, b := triMix(hue, w[0], w[1])
			a2, b2 := triWeights(color.RGBA{R: r, G: g, B: b, A: 0xff})
			if math.Abs(a2-w[0]) > 0.01 || math.Abs(b2-w[1]) > 0.01 {
				t.Errorf("hue %g weights (%.2f,%.2f) -> rgb(%d,%d,%d) -> (%.2f,%.2f)",
					hue, w[0], w[1], r, g, b, a2, b2)
			}
		}
	}
}

// TestColorWheel_StaysSquareAndCentred checks the surface keeps a 1:1 aspect
// inside whatever rect it is given, so the ring never renders as an ellipse.
func TestColorWheel_StaysSquareAndCentred(t *testing.T) {
	for _, r := range []render.Rect{
		{X: 0, Y: 0, W: 320, H: 180},
		{X: 10, Y: 4, W: 120, H: 260},
		{X: 0, Y: 0, W: 130, H: 120},
	} {
		c := NewColorWheel("w")
		c.Layout(r)
		if c.wheelRect.W != c.wheelRect.H {
			t.Errorf("layout %v -> non-square wheel %+v", r, c.wheelRect)
		}
		if c.wheelRect.X < r.X || c.wheelRect.Y < r.Y ||
			c.wheelRect.Right() > r.Right() || c.wheelRect.Bottom() > r.Bottom() {
			t.Errorf("layout %v -> wheel %+v escapes its bounds", r, c.wheelRect)
		}
	}
}

// TestColorWheel_PreservesHueOnAchromatic mirrors the invariant: setting gray
// after a saturated color keeps the hue.
func TestColorWheel_PreservesHueOnAchromatic(t *testing.T) {
	c := NewColorWheel("w")
	c.SetColor(color.RGBA{R: 0x00, G: 0xff, B: 0x00, A: 0xff}) // green, h=120
	if math.Abs(c.h-120) > 0.5 {
		t.Fatalf("seed hue should be 120, got %g", c.h)
	}
	c.SetColor(color.RGBA{R: 0x80, G: 0x80, B: 0x80, A: 0xff}) // gray, s=0
	if math.Abs(c.h-120) > 0.5 {
		t.Errorf("hue should be preserved across achromatic color, got %g", c.h)
	}
}

// TestColorWheel_PublishesRGBAandHSLA confirms both subscriptions fire (once)
// per observable change, with consistent payloads.
func TestColorWheel_PublishesRGBAandHSLA(t *testing.T) {
	c := NewColorWheel("w")
	var gotRGBA color.RGBA
	var gotHSLA HSLA
	nRGBA, nHSLA := 0, 0
	c.SubscribeChanged(func(v color.RGBA) { nRGBA++; gotRGBA = v })
	c.SubscribeHSLAChanged(func(v HSLA) { nHSLA++; gotHSLA = v })

	c.SetColor(color.RGBA{R: 0xff, G: 0x00, B: 0x00, A: 0xff}) // red
	if nRGBA != 1 || nHSLA != 1 {
		t.Fatalf("expected one of each publish, got rgba=%d hsla=%d", nRGBA, nHSLA)
	}
	if gotRGBA != (color.RGBA{R: 0xff, A: 0xff}) {
		t.Errorf("rgba payload = %v", gotRGBA)
	}
	if math.Abs(gotHSLA.H-0) > 0.5 || math.Abs(gotHSLA.S-1) > 0.01 || math.Abs(gotHSLA.L-0.5) > 0.01 || gotHSLA.A != 0xff {
		t.Errorf("hsla payload = %+v, want H0 S1 L0.5 A255", gotHSLA)
	}

	c.SetColor(color.RGBA{R: 0xff, G: 0x00, B: 0x00, A: 0xff}) // identical → no publish
	if nRGBA != 1 || nHSLA != 1 {
		t.Errorf("identical SetColor should not publish: rgba=%d hsla=%d", nRGBA, nHSLA)
	}
}

// TestColorWheel_PerChannelSettersAndSignals exercises the individual channel
// setters and confirms each fires only its own signal (plus the aggregate).
func TestColorWheel_PerChannelSettersAndSignals(t *testing.T) {
	c := NewColorWheel("w")
	c.SetColor(color.RGBA{R: 0x40, G: 0x40, B: 0x40, A: 0xff}) // mid gray, S=0

	nR, nG := 0, 0
	var gotR float64
	c.SubscribeRChanged(func(v float64) { nR++; gotR = v })
	c.SubscribeGChanged(func(v float64) { nG++ })

	c.SetR(200)
	if nR != 1 || gotR != 200 {
		t.Errorf("SetR(200): R signal n=%d v=%g, want 1/200", nR, gotR)
	}
	if nG != 0 {
		t.Errorf("SetR should not fire the G signal, got %d", nG)
	}
	if c.Color().R != 200 {
		t.Errorf("SetR(200) -> R=%d, want 200", c.Color().R)
	}

	// Hue setter (degrees) on a saturated color moves the color and fires H.
	c.SetColor(color.RGBA{R: 0xff, G: 0x00, B: 0x00, A: 0xff}) // red, h=0
	nH := 0
	var gotH float64
	c.SubscribeHChanged(func(v float64) { nH++; gotH = v })
	c.SetH(120)
	if nH != 1 || gotH < 119 || gotH > 121 {
		t.Errorf("SetH(120): H signal n=%d v=%g, want 1/~120", nH, gotH)
	}
	got := c.Color()
	if !(got.G > got.R && got.G > got.B) {
		t.Errorf("SetH(120) should yield green-dominant, got %v", got)
	}

	// S setter takes percent.
	nS := 0
	var gotS float64
	c.SubscribeSChanged(func(v float64) { nS++; gotS = v })
	c.SetS(50)
	if nS != 1 || gotS < 49 || gotS > 51 {
		t.Errorf("SetS(50): S signal n=%d v=%g, want 1/~50(percent)", nS, gotS)
	}
}

// TestColorWheel_SetHSLA sets color via HSLA and reads it back as RGBA.
func TestColorWheel_SetHSLA(t *testing.T) {
	c := NewColorWheel("w")
	c.SetHSLA(HSLA{H: 120, S: 1, L: 0.5, A: 0x80})
	got := c.Color()
	want := color.RGBA{R: 0x00, G: 0xff, B: 0x00, A: 0x80}
	if got != want {
		t.Errorf("SetHSLA green/half-alpha -> %v, want %v", got, want)
	}
}

// TestColorWheel_BAndAAndLChannelSignals exercises the B/A/L channel
// subscriptions added beside R/G/H/S: each fires once with conventional
// units when its channel moves, stays silent for other channels, and goes
// silent again on a repeated identical set or after unsubscribing.
func TestColorWheel_BAndAAndLChannelSignals(t *testing.T) {
	c := NewColorWheel("wbal")

	// B channel: SetB(10) publishes once with 10, not R/G.
	var bVals []float64
	nR, nG := 0, 0
	unsubB := c.SubscribeBChanged(func(v float64) { bVals = append(bVals, v) })
	unsubR := c.SubscribeRChanged(func(v float64) { nR++ })
	unsubG := c.SubscribeGChanged(func(v float64) { nG++ })
	c.SetB(10)
	if len(bVals) != 1 || bVals[0] != 10 {
		t.Fatalf("SetB(10): B publishes = %v, want [10]", bVals)
	}
	if nR != 0 || nG != 0 {
		t.Fatalf("SetB should not fire the R/G signals, got R=%d G=%d", nR, nG)
	}
	// A second identical SetB(10) publishes nothing.
	c.SetB(10)
	if len(bVals) != 1 {
		t.Fatalf("second SetB(10) published: B publishes = %v, want [10]", bVals)
	}
	unsubB()
	unsubR()
	unsubG()
	c.SetB(20)
	if len(bVals) != 1 {
		t.Errorf("unsubscribed B handler still fires: %v", bVals)
	}

	// A channel: SetA(100) publishes once with 100, not H/S/L.
	var aVals []float64
	nH, nS, nL := 0, 0, 0
	unsubA := c.SubscribeAChanged(func(v float64) { aVals = append(aVals, v) })
	unsubH := c.SubscribeHChanged(func(v float64) { nH++ })
	unsubS := c.SubscribeSChanged(func(v float64) { nS++ })
	unsubL := c.SubscribeLChanged(func(v float64) { nL++ })
	c.SetA(100)
	if len(aVals) != 1 || aVals[0] != 100 {
		t.Fatalf("SetA(100): A publishes = %v, want [100]", aVals)
	}
	if nH != 0 || nS != 0 || nL != 0 {
		t.Fatalf("SetA should not fire the H/S/L signals, got H=%d S=%d L=%d", nH, nS, nL)
	}
	unsubA()
	unsubH()
	unsubS()
	unsubL()

	// L channel: SetL(80) publishes once with 80 (percent).
	var lVals []float64
	unsubL2 := c.SubscribeLChanged(func(v float64) { lVals = append(lVals, v) })
	c.SetL(80)
	if len(lVals) != 1 || lVals[0] < 79 || lVals[0] > 81 {
		t.Fatalf("SetL(80): L publishes = %v, want [~80]", lVals)
	}
	unsubL2()
}

// TestColorWheel_Smoke runs Measure/Layout/Draw.
func TestColorWheel_Smoke(t *testing.T) {
	c := NewColorWheel("w")
	c.SetColor(color.RGBA{R: 0x33, G: 0x99, B: 0xcc, A: 0xc0})
	smokeTest(t, "ColorWheel", c)
}
