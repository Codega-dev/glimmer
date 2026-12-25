package inputs

import (
	"github.com/ricochet2200/glimmer/theme"
	"image"
	"image/color"
	"math"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/undo"
)

// HSLA is a hue/saturation/lightness/alpha color: H in [0,360), S/L in [0,1],
// A in [0,255]. It is the payload of [ColorWheel.SubscribeHSLAChanged] and the
// argument [ColorWheel.SetHSLA] accepts.
type HSLA struct {
	H, S, L float64
	A       uint8
}

// ColorWheel is the standalone HSL color-selection surface: a full 360° hue
// ring around a saturation/lightness triangle. It holds no text fields and no
// alpha track — compose it with numeric inputs and an alpha slider (as
// [ColorWheelChooser] does) when typed entry and transparency are wanted.
//
// Subscribe to changes two ways, both fired together on every observable edit:
// SubscribeChanged delivers the new [color.RGBA]; SubscribeHSLAChanged delivers
// the new [HSLA]. Seed the value with SetColor or SetHSLA. This makes the wheel
// a flexible host building block — drop it and wire either signal.
//
// Geometry: the ring maps angle to hue, red at twelve o'clock increasing
// clockwise, so all 360° of hue are addressable at a uniform angular scale. The
// triangle inside it is equilateral and fixed (it does not rotate with hue), its
// corners being the pure hue at the top, white at the bottom-right and black at
// the bottom-left; a point's barycentric weights mix those three, which makes
// every tint, shade and the full neutral axis reachable. Because the triangle
// does not rotate, changing hue leaves the saturation/lightness handle where the
// user put it.
//
// **invariant:** SubscribeChanged and SubscribeHSLAChanged each fire exactly
// once per observable transition of the RGBA value; internal HSL bookkeeping
// that does not alter RGBA (e.g. adjusting H while S=0) does not publish.
// **invariant:** Hue is preserved across achromatic colors (S=0). Setting gray
// after a saturated color leaves the hue at its previous value so the wheel
// cursor does not snap back to red on the next non-gray edit.
type ColorWheel struct {
	*core.BaseWidget

	rgba color.RGBA

	// HSL mirror. Tracked separately so achromatic colors (S=0) keep their hue
	// while the user drags saturation or lightness toward the neutral edge.
	h float64 // 0..360
	s float64 // 0..1
	l float64 // 0..1

	changed     core.Publisher[color.RGBA]
	hslaChanged core.Publisher[HSLA]

	// Per-channel publishers, fired only for the channels that actually move on
	// each edit, so individual numeric/slider inputs can bind to one channel.
	// Units match conventional color fields: R/G/B 0..255, H 0..360, S/L
	// 0..100 (percent), A 0..255.
	rChanged, gChanged, bChanged, aChanged core.Publisher[float64]
	hChanged, sChanged, lChanged           core.Publisher[float64]

	// wheelRect is the centred square the ring and triangle share.
	wheelRect render.Rect

	// Cached gradient images. The ring depends only on size; the triangle also
	// depends on hue, since its corner colour is the pure hue.
	ringImg     *image.RGBA
	ringImgSize int
	triImg      *image.RGBA
	triImgSize  int
	triImgHue   float64

	dragMode int // 0=none, 1=ring (hue), 2=triangle (sat/light)

	// localHistory brackets one drag (mouse-down through mouse-up) into a single
	// undo entry.
	localHistory  *undo.History
	dragStartRGBA color.RGBA
	dragStartH    float64
	dragStartS    float64
	dragStartL    float64
}

// wheel layout constants.
const (
	cwGapMult          = 2
	cwWheelNaturalMult = 44
	cwWheelMinMult     = 24
	// cwRingThickFrac sizes the hue ring relative to the wheel's side so it
	// stays proportionate as the surface grows; float64(cwRingThickMin()) keeps it a
	// grabbable target at the minimum size.
	cwRingThickFrac    = 0.13
	cwRingThickMinMult = 3
	// float64(cwTriGap()) is the empty band between the ring's inner edge and the
	// triangle's circumcircle, so the two surfaces read as separate targets.
	cwTriGapMult = 1.5
	// cos30 places the triangle's lower corners; hoisted so the pixel loops
	// don't recompute it.
	cwCos30 = 0.8660254037844386
)

// NewColorWheel builds a wheel pre-set to opaque black. Call SetColor or
// SetHSLA to seed an initial value.
func NewColorWheel(id string) *ColorWheel {
	c := &ColorWheel{
		BaseWidget: core.NewBaseWidget(id),
		rgba:       initialPickerColor(),
	}
	c.SetSelf(c)
	c.localHistory = undo.New(c)
	c.Focusable = true
	c.SetStretch(1, 0)
	c.SetMinSize(cwWheelMin(), cwWheelMin())
	c.SetMaxSize(theme.Active().Tokens.Space(70), theme.Active().Tokens.Space(70))

	c.OnMouseDown = func(ev *core.MouseEvent) {
		if ev.Button != core.MouseButtonLeft || core.EffectiveAccess(c) == core.AccessRead {
			return
		}
		c.dragStartRGBA = c.rgba
		c.dragStartH, c.dragStartS, c.dragStartL = c.h, c.s, c.l
		switch {
		case c.pointInTriangle(ev.Pos):
			c.dragMode = 2
			c.setTriangleFromPoint(ev.Pos)
		case c.pointInRing(ev.Pos):
			c.dragMode = 1
			c.setHueFromPoint(ev.Pos)
		default:
			return
		}
		dispatch.CaptureMouse(c)
		ev.Handled = true
	}
	c.OnMouseMove = func(ev *core.MouseMoveEvent) {
		if c.dragMode == 0 {
			return
		}
		if !ev.Buttons.IsPressed(core.MouseButtonLeft) {
			c.dragMode = 0
			dispatch.ReleaseMouseFor(c)
			return
		}
		switch c.dragMode {
		case 1:
			c.setHueFromPoint(ev.Pos)
		case 2:
			c.setTriangleFromPoint(ev.Pos)
		}
	}
	c.OnMouseUp = func(ev *core.MouseEvent) {
		if c.dragMode == 0 {
			if dispatch.ActiveDispatcher() != nil && dispatch.ActiveDispatcher().Captured() == core.Widget(c) {
				dispatch.ReleaseMouseFor(c)
			}
			return
		}
		c.dragMode = 0
		if dispatch.ActiveDispatcher() != nil && dispatch.ActiveDispatcher().Captured() == core.Widget(c) {
			dispatch.ReleaseMouseFor(c)
		}
		if c.rgba != c.dragStartRGBA || c.h != c.dragStartH || c.s != c.dragStartS || c.l != c.dragStartL {
			c.localHistory.Push(&opSetWheelColor{
				target: c,
				rgba:   c.dragStartRGBA,
				h:      c.dragStartH,
				s:      c.dragStartS,
				l:      c.dragStartL,
			})
		}
	}
	c.OnKeyDown = func(ev *core.KeyEvent) {
		ctrl := ev.Modifiers.Primary()
		shift := ev.Modifiers.Has(core.ModShift)
		switch {
		case ctrl && ev.Key == core.KeyZ && !shift:
			if c.localHistory.CanUndo() {
				c.localHistory.Undo()
				ev.Handled = true
			}
		case (ctrl && ev.Key == core.KeyZ && shift) || (ctrl && ev.Key == core.KeyY):
			if c.localHistory.CanRedo() {
				c.localHistory.Redo()
				ev.Handled = true
			}
		}
	}
	return c
}

// SubscribeChanged registers fn for RGBA change notifications. Returns a handle
// that unsubscribes fn when called.
func (c *ColorWheel) SubscribeChanged(fn func(color.RGBA)) func() {
	return c.changed.Subscribe(fn)
}

// SubscribeHSLAChanged registers fn for HSLA change notifications. Returns a
// handle that unsubscribes fn when called.
func (c *ColorWheel) SubscribeHSLAChanged(fn func(HSLA)) func() {
	return c.hslaChanged.Subscribe(fn)
}

// SubscribeRChanged / G / B / A / H / S / L register fn for a single channel's
// changes (units: R/G/B 0..255, A 0..255, H 0..360, S/L 0..100). Each returns a handle
// that unsubscribes fn. Pair with the matching SetX setter to wire a numeric or
// slider input to one channel both ways.
func (c *ColorWheel) SubscribeRChanged(fn func(float64)) func() { return c.rChanged.Subscribe(fn) }
func (c *ColorWheel) SubscribeGChanged(fn func(float64)) func() { return c.gChanged.Subscribe(fn) }
func (c *ColorWheel) SubscribeBChanged(fn func(float64)) func() { return c.bChanged.Subscribe(fn) }
func (c *ColorWheel) SubscribeAChanged(fn func(float64)) func() { return c.aChanged.Subscribe(fn) }
func (c *ColorWheel) SubscribeHChanged(fn func(float64)) func() { return c.hChanged.Subscribe(fn) }
func (c *ColorWheel) SubscribeSChanged(fn func(float64)) func() { return c.sChanged.Subscribe(fn) }
func (c *ColorWheel) SubscribeLChanged(fn func(float64)) func() { return c.lChanged.Subscribe(fn) }

// Color returns the current RGBA.
func (c *ColorWheel) Color() color.RGBA { return c.rgba }

// HSLA returns the current color in HSLA form.
func (c *ColorWheel) HSLA() HSLA { return HSLA{H: c.h, S: c.s, L: c.l, A: c.rgba.A} }

// SetColor replaces the current color (deriving HSL from it) and notifies
// subscribers when the value differs. Hue is preserved when the new color is
// achromatic (S=0).
func (c *ColorWheel) SetColor(col color.RGBA) { c.setColorDerive(col) }

// SetHSLA replaces the current color from an HSLA value (S/L in [0,1]).
func (c *ColorWheel) SetHSLA(v HSLA) {
	h := clampHue(v.H)
	s := clamp01(v.S)
	l := clamp01(v.L)
	c.setState(render.HSLToRGB(h, s, l, v.A), h, s, l)
}

// Per-channel setters. R/G/B/A take 0..255, H takes 0..360, S/L take 0..100
// (percent) — the conventional units for numeric color fields, so each can be
// driven directly by a NumberInput. Each clamps and notifies only the channels
// that actually change.
func (c *ColorWheel) SetR(v float64) { n := c.rgba; n.R = clampUint8(v); c.setColorDerive(n) }
func (c *ColorWheel) SetG(v float64) { n := c.rgba; n.G = clampUint8(v); c.setColorDerive(n) }
func (c *ColorWheel) SetB(v float64) { n := c.rgba; n.B = clampUint8(v); c.setColorDerive(n) }

// SetA sets the alpha channel; alpha does not affect the HSL mirror.
func (c *ColorWheel) SetA(v float64) {
	n := c.rgba
	n.A = clampUint8(v)
	c.setState(n, c.h, c.s, c.l)
}

// SetH sets the hue (degrees), keeping saturation and lightness.
func (c *ColorWheel) SetH(v float64) {
	h := clampHue(v)
	c.setState(render.HSLToRGB(h, c.s, c.l, c.rgba.A), h, c.s, c.l)
}

// SetS sets the saturation (percent), keeping hue and lightness.
func (c *ColorWheel) SetS(v float64) {
	s := clamp01(v / 100)
	c.setState(render.HSLToRGB(c.h, s, c.l, c.rgba.A), c.h, s, c.l)
}

// SetL sets the lightness (percent), keeping hue and saturation.
func (c *ColorWheel) SetL(v float64) {
	l := clamp01(v / 100)
	c.setState(render.HSLToRGB(c.h, c.s, l, c.rgba.A), c.h, c.s, l)
}

// setColorDerive sets RGBA and re-derives HSL (preserving hue when the new
// color is achromatic). Used by SetColor and the R/G/B setters.
func (c *ColorWheel) setColorDerive(col color.RGBA) {
	h, s, l := render.RGBToHSL(col)
	if s == 0 {
		h = c.h
	}
	c.setState(col, h, s, l)
}

// setState is the single mutator: it assigns the full color state, publishes a
// notification for each channel that actually moved, and — when the RGBA value
// itself changed — the aggregate Changed / HSLAChanged. No-op when nothing
// changed, so each subscription fires exactly once per observable transition.
func (c *ColorWheel) setState(rgba color.RGBA, h, s, l float64) {
	if rgba == c.rgba && h == c.h && s == c.s && l == c.l {
		return
	}
	prev := c.rgba
	ph, ps, pl := c.h, c.s, c.l
	c.rgba, c.h, c.s, c.l = rgba, h, s, l

	if c.rgba.R != prev.R {
		c.rChanged.Publish(float64(c.rgba.R))
	}
	if c.rgba.G != prev.G {
		c.gChanged.Publish(float64(c.rgba.G))
	}
	if c.rgba.B != prev.B {
		c.bChanged.Publish(float64(c.rgba.B))
	}
	if c.rgba.A != prev.A {
		c.aChanged.Publish(float64(c.rgba.A))
	}
	if c.h != ph {
		c.hChanged.Publish(c.h)
	}
	if c.s != ps {
		c.sChanged.Publish(c.s * 100)
	}
	if c.l != pl {
		c.lChanged.Publish(c.l * 100)
	}
	if c.rgba != prev {
		c.changed.Publish(c.rgba)
		c.hslaChanged.Publish(c.HSLA())
	}
	c.Repaint()
}

// --- Geometry ---------------------------------------------------------

// wheelMetrics returns the ring's outer and inner radii and the triangle's
// circumradius for a square wheel of the given side length. Shared by the
// screen-space hit tests and the image-local pixel loops so the two can never
// disagree about where the ring ends and the triangle begins.
func wheelMetrics(size float64) (rOuter, rInner, rTri float64) {
	rOuter = size/2 - 1
	if rOuter < 1 {
		rOuter = 1
	}
	t := size * cwRingThickFrac
	if t < float64(cwRingThickMin()) {
		t = float64(cwRingThickMin())
	}
	if t > rOuter*0.55 {
		t = rOuter * 0.55
	}
	rInner = rOuter - t
	rTri = rInner - float64(cwTriGap())
	if rTri < 1 {
		rTri = 1
	}
	return rOuter, rInner, rTri
}

// triCorners returns the triangle's hue, white and black corners for a centre
// and circumradius. The hue corner is at twelve o'clock; the neutral (white →
// black) edge is the base.
func triCorners(cx, cy, rt float64) (hx, hy, wx, wy, bx, by float64) {
	return cx, cy - rt,
		cx + rt*cwCos30, cy + rt*0.5,
		cx - rt*cwCos30, cy + rt*0.5
}

// baryOf returns p's barycentric weights for the (hue, white, black) corners.
// The weights sum to 1 and are all non-negative exactly when p is inside.
func baryOf(px, py, hx, hy, wx, wy, bx, by float64) (a, b, k float64) {
	den := (wy-by)*(hx-bx) + (bx-wx)*(hy-by)
	if den == 0 {
		return 1, 0, 0
	}
	a = ((wy-by)*(px-bx) + (bx-wx)*(py-by)) / den
	b = ((by-hy)*(px-bx) + (hx-bx)*(py-by)) / den
	return a, b, 1 - a - b
}

// clampBary projects weights back into the triangle by zeroing the negative
// components and renormalising, so a drag that leaves the surface slides along
// the nearest edge instead of jumping.
func clampBary(a, b, k float64) (float64, float64, float64) {
	if a < 0 {
		a = 0
	}
	if b < 0 {
		b = 0
	}
	if k < 0 {
		k = 0
	}
	sum := a + b + k
	if sum <= 0 {
		return 1, 0, 0
	}
	return a / sum, b / sum, k / sum
}

// triMix returns the colour at barycentric weights (a=hue, b=white); the black
// corner contributes nothing, so it need not be passed. Mixing in RGB keeps the
// triangle's gradients linear and makes the inverse (triWeights) exact.
func triMix(h, a, b float64) (uint8, uint8, uint8) {
	hc := render.HSLToRGB(h, 1, 0.5, 0)
	w := b * 255
	return clampUint8(a*float64(hc.R) + w),
		clampUint8(a*float64(hc.G) + w),
		clampUint8(a*float64(hc.B) + w)
}

// triWeights inverts triMix for any tint of the current hue: the hue weight is
// the colour's chroma and the white weight is its darkest channel.
func triWeights(c color.RGBA) (a, b float64) {
	maxC, minC := c.R, c.R
	if c.G > maxC {
		maxC = c.G
	}
	if c.B > maxC {
		maxC = c.B
	}
	if c.G < minC {
		minC = c.G
	}
	if c.B < minC {
		minC = c.B
	}
	return float64(maxC-minC) / 255, float64(minC) / 255
}

// wheelCentre returns the wheel square's centre in screen coordinates.
func (c *ColorWheel) wheelCentre() (cx, cy float64) {
	return float64(c.wheelRect.X) + float64(c.wheelRect.W)/2,
		float64(c.wheelRect.Y) + float64(c.wheelRect.H)/2
}

// triVerts returns the triangle's corners in screen coordinates.
func (c *ColorWheel) triVerts() (hx, hy, wx, wy, bx, by float64) {
	cx, cy := c.wheelCentre()
	_, _, rt := wheelMetrics(float64(c.wheelRect.W))
	return triCorners(cx, cy, rt)
}

// pointInRing reports whether p lies on the hue ring, so a mouse-down there
// starts a hue drag.
func (c *ColorWheel) pointInRing(p render.Point) bool {
	if c.wheelRect.W <= 1 {
		return false
	}
	cx, cy := c.wheelCentre()
	ro, ri, _ := wheelMetrics(float64(c.wheelRect.W))
	d := math.Hypot(float64(p.X)-cx, float64(p.Y)-cy)
	return d >= ri-1 && d <= ro+1
}

// pointInTriangle reports whether p lies inside the saturation/lightness
// triangle. The tolerance lets a click on the anti-aliased edge still land.
func (c *ColorWheel) pointInTriangle(p render.Point) bool {
	if c.wheelRect.W <= 1 {
		return false
	}
	hx, hy, wx, wy, bx, by := c.triVerts()
	a, b, k := baryOf(float64(p.X), float64(p.Y), hx, hy, wx, wy, bx, by)
	const eps = -0.02
	return a >= eps && b >= eps && k >= eps
}

// --- Drag handlers ---------------------------------------------------

func (c *ColorWheel) setHueFromPoint(p render.Point) {
	if c.wheelRect.W <= 1 {
		return
	}
	cx, cy := c.wheelCentre()
	dx, dy := float64(p.X)-cx, float64(p.Y)-cy
	if dx == 0 && dy == 0 {
		return
	}
	h := clampHue(math.Atan2(dx, -dy) * 180 / math.Pi)
	c.setState(render.HSLToRGB(h, c.s, c.l, c.rgba.A), h, c.s, c.l)
}

func (c *ColorWheel) setTriangleFromPoint(p render.Point) {
	if c.wheelRect.W <= 1 {
		return
	}
	hx, hy, wx, wy, bx, by := c.triVerts()
	a, b, k := baryOf(float64(p.X), float64(p.Y), hx, hy, wx, wy, bx, by)
	a, b, _ = clampBary(a, b, k)
	r, g, bl := triMix(c.h, a, b)
	next := color.RGBA{R: r, G: g, B: bl, A: c.rgba.A}
	// Take S/L from the mixed colour but keep the ring's hue: a neutral mix
	// reports hue 0, which would snap the ring marker back to red.
	_, s, l := render.RGBToHSL(next)
	c.setState(next, c.h, s, l)
}

// --- Layout ----------------------------------------------------------

func (c *ColorWheel) Measure(con render.Constraints) render.Size {
	return c.ClampToHints(render.Size{W: cwWheelNatural(), H: cwWheelNatural()}, con)
}

func (c *ColorWheel) Layout(r render.Rect) {
	c.SetBounds(r)

	size := r.W
	if r.H < size {
		size = r.H
	}
	if size < 1 {
		size = 1
	}
	c.wheelRect = render.Rect{
		X: r.X + (r.W-size)/2,
		Y: r.Y + (r.H-size)/2,
		W: size,
		H: size,
	}
}

// --- Draw ------------------------------------------------------------

func (c *ColorWheel) Draw(s canvas.Surface) {
	if st := c.Style(); st != nil {
		render.DrawBackgroundBorder(s, st, c.Bounds())
	}
	c.drawRing(s)
	c.drawTriangle(s)
}

func (c *ColorWheel) drawRing(s canvas.Surface) {
	if c.wheelRect.W <= 1 {
		return
	}
	c.ensureRingImage()
	if c.ringImg != nil {
		s.DrawImageRect(c.ringImg, image.Rect(c.wheelRect.X, c.wheelRect.Y,
			c.wheelRect.X+c.ringImg.Bounds().Dx(), c.wheelRect.Y+c.ringImg.Bounds().Dy()))
	}
	cx, cy := c.wheelCentre()
	ro, ri, _ := wheelMetrics(float64(c.wheelRect.W))
	mid := (ro + ri) / 2
	ang := c.h * math.Pi / 180
	drawSelectorRing(s, render.Point{
		X: int(math.Round(cx + mid*math.Sin(ang))),
		Y: int(math.Round(cy - mid*math.Cos(ang))),
	})
}

func (c *ColorWheel) drawTriangle(s canvas.Surface) {
	if c.wheelRect.W <= 1 {
		return
	}
	c.ensureTriImage()
	if c.triImg != nil {
		s.DrawImageRect(c.triImg, image.Rect(c.wheelRect.X, c.wheelRect.Y,
			c.wheelRect.X+c.triImg.Bounds().Dx(), c.wheelRect.Y+c.triImg.Bounds().Dy()))
	}
	hx, hy, wx, wy, bx, by := c.triVerts()
	a, b := triWeights(c.rgba)
	k := 1 - a - b
	drawSelectorRing(s, render.Point{
		X: int(math.Round(a*hx + b*wx + k*bx)),
		Y: int(math.Round(a*hy + b*wy + k*by)),
	})
}

// --- gradient cache helpers ------------------------------------------

// ensureRingImage paints the hue ring. Coverage is the distance to the nearer
// of the two radii, so both edges anti-alias; pixels are written
// alpha-premultiplied as ebiten expects.
func (c *ColorWheel) ensureRingImage() {
	size := c.wheelRect.W
	if size <= 1 {
		c.ringImg = nil
		return
	}
	if c.ringImg != nil && c.ringImgSize == size {
		return
	}
	ro, ri, _ := wheelMetrics(float64(size))
	mid := float64(size) / 2
	pixels := make([]byte, size*size*4)
	for y := 0; y < size; y++ {
		dy := float64(y) + 0.5 - mid
		for x := 0; x < size; x++ {
			dx := float64(x) + 0.5 - mid
			d := math.Hypot(dx, dy)
			cov := math.Min(ro-d, d-ri) + 0.5
			if cov <= 0 {
				continue
			}
			if cov > 1 {
				cov = 1
			}
			hue := clampHue(math.Atan2(dx, -dy) * 180 / math.Pi)
			hc := render.HSLToRGB(hue, 1, 0.5, 0)
			i := (y*size + x) * 4
			pixels[i+0] = uint8(float64(hc.R) * cov)
			pixels[i+1] = uint8(float64(hc.G) * cov)
			pixels[i+2] = uint8(float64(hc.B) * cov)
			pixels[i+3] = uint8(math.Round(cov * 255))
		}
	}
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	copy(img.Pix, pixels)
	c.ringImg = img
	c.ringImgSize = size
}

// ensureTriImage paints the saturation/lightness triangle for the current hue.
// A pixel's distance to the nearest edge is its smallest barycentric weight
// times the triangle's height, which gives coverage-based anti-aliasing on all
// three edges without a separate outline pass.
func (c *ColorWheel) ensureTriImage() {
	size := c.wheelRect.W
	if size <= 1 {
		c.triImg = nil
		return
	}
	if c.triImg != nil && c.triImgSize == size && math.Abs(c.triImgHue-c.h) < 0.5 {
		return
	}
	_, _, rt := wheelMetrics(float64(size))
	mid := float64(size) / 2
	hx, hy, wx, wy, bx, by := triCorners(mid, mid, rt)
	height := 1.5 * rt // equilateral: every vertex-to-opposite-edge height
	hc := render.HSLToRGB(c.h, 1, 0.5, 0)

	pixels := make([]byte, size*size*4)
	for y := 0; y < size; y++ {
		py := float64(y) + 0.5
		for x := 0; x < size; x++ {
			a, b, k := baryOf(float64(x)+0.5, py, hx, hy, wx, wy, bx, by)
			m := math.Min(a, math.Min(b, k))
			cov := m*height + 0.5
			if cov <= 0 {
				continue
			}
			if cov > 1 {
				cov = 1
			}
			ca, cb, _ := clampBary(a, b, k)
			w := cb * 255
			i := (y*size + x) * 4
			pixels[i+0] = uint8((ca*float64(hc.R) + w) * cov)
			pixels[i+1] = uint8((ca*float64(hc.G) + w) * cov)
			pixels[i+2] = uint8((ca*float64(hc.B) + w) * cov)
			pixels[i+3] = uint8(math.Round(cov * 255))
		}
	}
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	copy(img.Pix, pixels)
	c.triImg = img
	c.triImgSize = size
	c.triImgHue = c.h
}

// clampHue wraps/clamps a hue into [0,360).
func clampHue(h float64) float64 {
	h = math.Mod(h, 360)
	if h < 0 {
		h += 360
	}
	if h >= 360 {
		h = 359.999
	}
	return h
}

var _ core.Widget = (*ColorWheel)(nil)

func cwGap() int          { return theme.Active().Tokens.Space(cwGapMult) }
func cwWheelNatural() int { return theme.Active().Tokens.Space(cwWheelNaturalMult) }
func cwWheelMin() int     { return theme.Active().Tokens.Space(cwWheelMinMult) }
func cwRingThickMin() int { return theme.Active().Tokens.Space(cwRingThickMinMult) }
func cwTriGap() int       { return theme.Active().Tokens.Space(cwTriGapMult) }
