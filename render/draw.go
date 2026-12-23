package render

// The forwarders in this file exist to bridge render.Rect to image.Rectangle.

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"sort"
	"strings"
	"sync"

	"github.com/ricochet2200/glimmer/canvas"
)

// This file is the render package's public drawing API. As of the Surface flip,
// every helper draws onto a canvas.Surface (the backend-agnostic seam) and
// delegates to the canvas geometry primitives — so a widget's Draw runs on the
// GPU (gpu.EbitenSurface) in the live app or in pure Go (canvas.CPUSurface)
// headless, from the same call. render itself imports no ebiten: the GPU backend
// and its vertex/texel internals live in package gpu.

// ir converts a render.Rect to the image.Rectangle the canvas helpers take.
func ir(r Rect) image.Rectangle { return image.Rect(r.X, r.Y, r.Right(), r.Bottom()) }

// DrawIcon stamps img centred on (cx, cy) at its natural size, tinted to col.
// A nil img no-ops.
func DrawIcon(dst canvas.Surface, img image.Image, cx, cy int, col color.RGBA) {
	canvas.DrawIcon(dst, img, cx, cy, col)
}

// DrawElevationShadow paints a soft Material 3 drop shadow beneath a rectangular r.
func DrawElevationShadow(dst canvas.Surface, r Rect, level int) {
	canvas.DrawElevationShadow(dst, ir(r), 0, level)
}

// DrawElevationShadowRounded is DrawElevationShadow with a corner radius matching
// the foreground shape (radius = min(W,H)/2 for a circle/pill, 0 for a rect).
func DrawElevationShadowRounded(dst canvas.Surface, r Rect, radius, level int) {
	canvas.DrawElevationShadow(dst, ir(r), radius, level)
}

func Lerp(a, b uint8, t float64) uint8 {
	return uint8(float64(a)*(1.0-t) + float64(b)*t)
}

func LerpColor(a, b color.RGBA, t float64) color.RGBA {
	return color.RGBA{R: Lerp(a.R, b.R, t), G: Lerp(a.G, b.G, t), B: Lerp(a.B, b.B, t), A: Lerp(a.A, b.A, t)}
}

// DrawBackgroundBorder paints the widget background (color / gradient / image)
// and border for style s within r.
func DrawBackgroundBorder(dst canvas.Surface, s *Style, r Rect) {
	RenderBackgroundBorder(dst, s, r)
}

// PaintsBackgroundBorder reports whether RenderBackgroundBorder would change
// any pixel for s. It is false for a nil style and exactly when there is no
// background image, no gradient, a background colour that is nil or fully
// transparent, and no border (width 0, or colour nil, or colour fully
// transparent). RenderBackgroundBorder returns at once when this is false, so
// the two cannot disagree.
//
// **invariant:** PaintsBackgroundBorder is false exactly when
// RenderBackgroundBorder changes no pixel.
func (s *Style) PaintsBackgroundBorder() bool {
	if s == nil {
		return false
	}
	if s.BackgroundImage != nil {
		return true
	}
	if s.BackgroundGradient != nil {
		return true
	}
	if s.BackgroundColor != nil && s.BackgroundColor.A != 0 {
		return true
	}
	if s.BorderWidth > 0 && s.BorderColor != nil && s.BorderColor.A != 0 {
		return true
	}
	return false
}

// RenderBackgroundBorder paints background + border into dst at r. Uniform-radius
// fast paths route through the AA rounded-fill/outline primitives; sharp and
// per-corner paths compose fills; a background image is layered over the fill.
func RenderBackgroundBorder(dst canvas.Surface, s *Style, r Rect) {
	if !s.PaintsBackgroundBorder() {
		return
	}
	if r.W <= 0 || r.H <= 0 {
		return
	}

	// Image background: paint the color/gradient backdrop with the image
	// suppressed, then overlay the image so a transparent PNG composes over the
	// chosen fill.
	if s.BackgroundImage != nil {
		base := *s
		base.BackgroundImage = nil
		RenderBackgroundBorder(dst, &base, r)
		renderBackgroundImage(dst, s, r)
		return
	}

	tl, tr, bl, br := s.effectiveCorners()
	anyRadius := tl|tr|bl|br > 0
	uniform := anyRadius && tl == tr && tl == bl && tl == br && s.BackgroundGradient == nil
	hasBorder := s.BorderWidth > 0 && s.BorderColor != nil

	if uniform && !hasBorder && s.BackgroundColor != nil {
		canvas.DrawRoundedFilled(dst, ir(r), tl, *s.BackgroundColor)
		return
	}
	if uniform && hasBorder && s.BackgroundColor != nil && s.BackgroundColor.A == 0xff {
		// Border + OPAQUE fill: border-coloured rounded rect, then an inset
		// fill-coloured rounded rect over it. Both edges stay AA.
		canvas.DrawRoundedFilled(dst, ir(r), tl, *s.BorderColor)
		bw := s.BorderWidth
		inner := Rect{X: r.X + bw, Y: r.Y + bw, W: r.W - 2*bw, H: r.H - 2*bw}
		if inner.W > 0 && inner.H > 0 {
			canvas.DrawRoundedFilled(dst, ir(inner), intMax(0, tl-bw), *s.BackgroundColor)
		}
		return
	}
	if uniform && hasBorder && (s.BackgroundColor == nil || s.BackgroundColor.A < 0xff) {
		// Border with a see-through / translucent fill: paint any fill, then
		// paint the ring with DrawRoundedFrame. The ring lies inside r on whole
		// pixels (full coverage on the straight runs, AA only on the arcs), the
		// same coverage the opaque-fill branch gets.
		if s.BackgroundColor != nil && s.BackgroundColor.A > 0 {
			canvas.DrawRoundedFilled(dst, ir(r), tl, *s.BackgroundColor)
		}
		canvas.DrawRoundedFrame(dst, ir(r), tl, s.BorderWidth, *s.BorderColor)
		return
	}

	if !anyRadius {
		if s.BackgroundGradient != nil {
			drawGradient(dst, ir(r), s.BackgroundGradient)
		} else if s.BackgroundColor != nil {
			dst.FillRect(ir(r), *s.BackgroundColor)
		}
		if hasBorder {
			drawRectBorder(dst, r, s.BorderWidth, *s.BorderColor)
		}
		return
	}

	if hasBorder && s.BackgroundGradient == nil && (s.BackgroundColor == nil || s.BackgroundColor.A < 0xff) {
		// Mismatched radii with a see-through / translucent fill: the
		// border-then-fill composition below would leave the border colour
		// showing through the fill, so paint the fill and then only the ring.
		if s.BackgroundColor != nil && s.BackgroundColor.A > 0 {
			canvas.DrawRoundedFilledCornersAA(dst, ir(r), tl, tr, br, bl, *s.BackgroundColor)
		}
		canvas.DrawRoundedFrameCorners(dst, ir(r), tl, tr, br, bl, s.BorderWidth, *s.BorderColor)
		return
	}

	// Per-corner rounded path (mismatched radii over an opaque fill, or a
	// gradient). Border first as a full rounded fill, then the inner content
	// over it.
	if hasBorder {
		canvas.DrawRoundedFilledCornersAA(dst, ir(r), tl, tr, br, bl, *s.BorderColor)
	}
	bw := s.BorderWidth
	inner := Rect{X: r.X + bw, Y: r.Y + bw, W: r.W - 2*bw, H: r.H - 2*bw}
	if inner.W <= 0 || inner.H <= 0 {
		return
	}
	iTL, iTR, iBL, iBR := intMax(0, tl-bw), intMax(0, tr-bw), intMax(0, bl-bw), intMax(0, br-bw)
	if s.BackgroundGradient != nil {
		// Gradient masked to the inner rounded rect: paint it rectangularly into a
		// layer, then stamp it clipped to the per-corner shape so the corners round.
		fillGradientRounded(dst, ir(inner), iTL, iTR, iBR, iBL, s.BackgroundGradient)
	} else if s.BackgroundColor != nil {
		canvas.DrawRoundedFilledCornersAA(dst, ir(inner), iTL, iTR, iBR, iBL, *s.BackgroundColor)
	}
}

// roundedLayerBucket rounds a requested rounded-clip scratch layer dimension up
// so nearby card sizes share one pooled layer instead of allocating a distinct
// GPU texture for every size.
const roundedLayerBucket = 32

// roundedLayerPoolMax bounds the number of idle scratch layers kept alive.
// Evicted layers are released through canvas.ReleaseLayer so a GPU texture's
// memory returns immediately.
const roundedLayerPoolMax = 16

type roundedLayerKey struct{ w, h int }

var (
	roundedLayerMu    sync.Mutex
	roundedLayerPool  = map[roundedLayerKey][]canvas.Surface{}
	roundedLayerCount int
)

func roundedLayerSize(w, h int) (int, int) {
	round := func(n int) int {
		if n <= 0 {
			return 0
		}
		return (n + roundedLayerBucket - 1) / roundedLayerBucket * roundedLayerBucket
	}
	return round(w), round(h)
}

// takeRoundedLayer borrows an idle layer of key owned by owner, clearing it
// first, or allocates a fresh one through dst when the pool has none. A
// non-owner dst can never verify a pooled layer belongs to its backend, so it
// allocates instead.
func takeRoundedLayer(dst canvas.Surface, owner canvas.LayerOwner, key roundedLayerKey) canvas.Surface {
	if owner != nil {
		roundedLayerMu.Lock()
		list := roundedLayerPool[key]
		var borrowed canvas.Surface
		for i, l := range list {
			if owner.OwnsLayer(l) {
				copy(list[i:], list[i+1:])
				list[len(list)-1] = nil
				list = list[:len(list)-1]
				if len(list) == 0 {
					delete(roundedLayerPool, key)
				} else {
					roundedLayerPool[key] = list
				}
				roundedLayerCount--
				borrowed = l
				break
			}
		}
		roundedLayerMu.Unlock()
		if borrowed != nil {
			borrowed.Clear()
			return borrowed
		}
	}
	return dst.NewLayer(key.w, key.h)
}

// returnRoundedLayer puts layer back in the pool for owner, evicting and
// releasing the oldest idle layer when the pool is full. A layer the owner no
// longer owns, or any layer from a non-owner dst, is released directly.
func returnRoundedLayer(owner canvas.LayerOwner, key roundedLayerKey, layer canvas.Surface) {
	if layer == nil {
		return
	}
	if owner == nil || !owner.OwnsLayer(layer) {
		canvas.ReleaseLayer(layer)
		return
	}
	roundedLayerMu.Lock()
	if roundedLayerCount >= roundedLayerPoolMax {
		for k, list := range roundedLayerPool {
			if len(list) == 0 {
				delete(roundedLayerPool, k)
				continue
			}
			evicted := list[0]
			list = list[1:]
			if len(list) == 0 {
				delete(roundedLayerPool, k)
			} else {
				roundedLayerPool[k] = list
			}
			roundedLayerCount--
			canvas.ReleaseLayer(evicted)
			break
		}
	}
	roundedLayerPool[key] = append(roundedLayerPool[key], layer)
	roundedLayerCount++
	roundedLayerMu.Unlock()
}

// PaintRoundedClipped rasterises paint into an area-sized layer (local origin),
// then stamps it onto dst clipped to the per-corner rounded shape of area — so a
// gradient or image background rounds its corners instead of poking out square.
// A fully-square shape short-circuits to a plain rectangular paint.
//
// The scratch layer comes from a small per-size pool (rounded up to buckets)
// cleared before reuse, so repeated paints of the same surface on one backend
// allocate a layer once instead of one per paint. Ownership is checked through
// canvas.LayerOwner, the same rule the gradient layer cache uses, because
// several backends can share a process.
func PaintRoundedClipped(dst canvas.Surface, area image.Rectangle, c Corners, paint func(layer canvas.Surface, local image.Rectangle)) {
	local := image.Rect(0, 0, area.Dx(), area.Dy())
	if c.IsZero() {
		paint(dst.SubSurface(area), area)
		return
	}
	w, h := area.Dx(), area.Dy()
	key := roundedLayerKey{}
	if w > 0 && h > 0 {
		key.w, key.h = roundedLayerSize(w, h)
	} else {
		key.w, key.h = w, h
	}
	var owner canvas.LayerOwner
	if o, ok := dst.(canvas.LayerOwner); ok && key.w > 0 && key.h > 0 {
		owner = o
	}
	layer := takeRoundedLayer(dst, owner, key)
	paint(layer, local)
	var clip canvas.Path
	clip.RoundedRectCorners(area, c.TL, c.TR, c.BR, c.BL)
	dst.DrawSurfaceClipped(layer, area.Min, &clip)
	returnRoundedLayer(owner, key, layer)
}

// fillGradientRounded paints g into area, clipped to the per-corner rounded shape.
func fillGradientRounded(dst canvas.Surface, area image.Rectangle, rTL, rTR, rBR, rBL int, g *Gradient) {
	PaintRoundedClipped(dst, area, Corners{TL: rTL, TR: rTR, BR: rBR, BL: rBL}, func(layer canvas.Surface, local image.Rectangle) {
		drawGradient(layer, local, g)
	})
}

// gradientKey identifies one rasterised gradient layer.
type gradientKey struct {
	w, h       int
	start, end color.RGBA
	horizontal bool
	stops      string
	angle      float64
}

// gradientLayers caches rasterised gradient layers so a repainted gradient is
// one blit instead of one FillRect per pixel row. Several Surface backends can
// share a process (CPU print pages beside the GPU window), and a backend's blit
// silently drops a layer from another, so each key holds at most one layer per
// backend and a dst reuses only a layer it owns (canvas.LayerOwner). The cache
// holds at most gradientCacheMax layers and is cleared wholesale when full.
var (
	gradientMu         sync.Mutex
	gradientLayers     = map[gradientKey][]canvas.Surface{}
	gradientLayerCount int
)

const gradientCacheMax = 64

// drawGradient fills r with a linear gradient. On a dst that implements
// canvas.LayerOwner the gradient is painted once per backend into a layer
// cached on (w, h, start, end, direction) and blitted; any other dst is
// painted directly, strip by strip.
func drawGradient(dst canvas.Surface, r image.Rectangle, g *Gradient) {
	w, h := r.Dx(), r.Dy()
	if w <= 0 || h <= 0 || g == nil {
		return
	}
	if len(g.Stops) == 0 {
		owner, ok := dst.(canvas.LayerOwner)
		if !ok {
			paintGradientStrips(dst, r, g)
			return
		}
		key := gradientKey{w: w, h: h, start: g.Start, end: g.End, horizontal: g.Direction == "horizontal"}
		gradientMu.Lock()
		var layer canvas.Surface
		for _, l := range gradientLayers[key] {
			if owner.OwnsLayer(l) {
				layer = l
				break
			}
		}
		if layer == nil {
			layer = dst.NewLayer(w, h)
			paintGradientStrips(layer, image.Rect(0, 0, w, h), g)
			if gradientLayerCount >= gradientCacheMax {
				clear(gradientLayers)
				gradientLayerCount = 0
			}
			gradientLayers[key] = append(gradientLayers[key], layer)
			gradientLayerCount++
		}
		gradientMu.Unlock()
		dst.DrawSurface(layer, r.Min)
		return
	}
	// Multi-stop angled gradient.
	owner, ok := dst.(canvas.LayerOwner)
	if !ok {
		paintGradientStops(dst, r, g)
		return
	}
	angle := normalizeGradientAngle(g.Angle)
	stops := normalizeGradientStops(g.Stops)
	key := gradientKey{w: w, h: h, stops: gradientStopsKey(stops), angle: angle}
	gradientMu.Lock()
	var layer canvas.Surface
	for _, l := range gradientLayers[key] {
		if owner.OwnsLayer(l) {
			layer = l
			break
		}
	}
	if layer == nil {
		layer = dst.NewLayer(w, h)
		paintGradientStops(layer, image.Rect(0, 0, w, h), g)
		if gradientLayerCount >= gradientCacheMax {
			clear(gradientLayers)
			gradientLayerCount = 0
		}
		gradientLayers[key] = append(gradientLayers[key], layer)
		gradientLayerCount++
	}
	gradientMu.Unlock()
	dst.DrawSurface(layer, r.Min)
}

// paintGradientStrips fills r with a linear gradient by painting per-pixel strips.
func gradientPaintKey(g Gradient) string {
	if len(g.Stops) == 0 {
		return fmt.Sprintf("2|%d|%d|%d|%d|%d|%d|%d|%d|%s", g.Start.R, g.Start.G, g.Start.B, g.Start.A, g.End.R, g.End.G, g.End.B, g.End.A, g.Direction)
	}
	return fmt.Sprintf("m|%s|%.17g", gradientStopsKey(normalizeGradientStops(g.Stops)), normalizeGradientAngle(g.Angle))
}

func paintGradientStrips(dst canvas.Surface, r image.Rectangle, g *Gradient) {
	if g.Direction == "horizontal" {
		for i := 0; i < r.Dx(); i++ {
			t := float64(i) / float64(intMax(1, r.Dx()-1))
			x := r.Min.X + i
			dst.FillRect(image.Rect(x, r.Min.Y, x+1, r.Max.Y), LerpColor(g.Start, g.End, t))
		}
		return
	}
	for j := 0; j < r.Dy(); j++ {
		t := float64(j) / float64(intMax(1, r.Dy()-1))
		y := r.Min.Y + j
		dst.FillRect(image.Rect(r.Min.X, y, r.Max.X, y+1), LerpColor(g.Start, g.End, t))
	}
}

func normalizeGradientAngle(a float64) float64 {
	if math.IsNaN(a) || math.IsInf(a, 0) {
		return 180
	}
	a = math.Mod(a, 360)
	if a < 0 {
		a += 360
	}
	return a
}

func normalizeGradientStops(stops []GradientStop) []GradientStop {
	out := make([]GradientStop, len(stops))
	copy(out, stops)
	for i := range out {
		if out[i].Offset < 0 {
			out[i].Offset = 0
		}
		if out[i].Offset > 1 {
			out[i].Offset = 1
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		return out[i].Offset < out[j].Offset
	})
	return out
}

func gradientStopColor(stops []GradientStop, t float64) color.RGBA {
	ns := normalizeGradientStops(stops)
	n := len(ns)
	if n == 0 {
		return color.RGBA{}
	}
	if n == 1 {
		return ns[0].Color
	}
	if t < 0 {
		t = 0
	}
	if t > 1 {
		t = 1
	}
	// before first stop
	if t <= ns[0].Offset {
		if t < ns[0].Offset {
			return ns[0].Color
		}
		// t == first offset: later stop among duplicates at first offset
		j := 0
		for j+1 < n && ns[j+1].Offset == ns[0].Offset {
			j++
		}
		return ns[j].Color
	}
	// after last stop
	if t >= ns[n-1].Offset {
		return ns[n-1].Color
	}
	// largest index with offset <= t
	i := 0
	for i+1 < n && ns[i+1].Offset <= t {
		i++
	}
	if i >= n-1 {
		return ns[n-1].Color
	}
	o0 := ns[i].Offset
	o1 := ns[i+1].Offset
	if o1 <= o0 {
		return ns[i+1].Color
	}
	local := (t - o0) / (o1 - o0)
	a := ns[i].Color
	b := ns[i+1].Color
	return color.RGBA{
		R: uint8(math.Round(float64(a.R)*(1-local) + float64(b.R)*local)),
		G: uint8(math.Round(float64(a.G)*(1-local) + float64(b.G)*local)),
		B: uint8(math.Round(float64(a.B)*(1-local) + float64(b.B)*local)),
		A: uint8(math.Round(float64(a.A)*(1-local) + float64(b.A)*local)),
	}
}

func gradientStopsKey(stops []GradientStop) string {
	ns := normalizeGradientStops(stops)
	var b strings.Builder
	for _, s := range ns {
		fmt.Fprintf(&b, "%.17g|%d|%d|%d|%d;", s.Offset, s.Color.R, s.Color.G, s.Color.B, s.Color.A)
	}
	return b.String()
}

func paintGradientStops(dst canvas.Surface, r image.Rectangle, g *Gradient) {
	w, h := r.Dx(), r.Dy()
	if w <= 0 || h <= 0 || g == nil {
		return
	}
	angle := normalizeGradientAngle(g.Angle)
	rad := angle * math.Pi / 180
	sin := math.Sin(rad)
	cos := math.Cos(rad)
	L := math.Abs(float64(w)*sin) + math.Abs(float64(h)*cos)
	if L == 0 {
		// degenerate; fill first colour
		col := color.RGBA{}
		if len(g.Stops) > 0 {
			col = normalizeGradientStops(g.Stops)[0].Color
		}
		dst.FillRect(r, col)
		return
	}
	halfL := L / 2
	cx := float64(w) / 2
	cy := float64(h) / 2
	stops := normalizeGradientStops(g.Stops)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			px := float64(x) + 0.5
			py := float64(y) + 0.5
			q := (px-cx)*sin + (py-cy)*(-cos)
			t := (q + halfL) / L
			if t < 0 {
				t = 0
			}
			if t > 1 {
				t = 1
			}
			col := gradientStopColor(stops, t)
			dst.FillRect(image.Rect(r.Min.X+x, r.Min.Y+y, r.Min.X+x+1, r.Min.Y+y+1), col)
		}
	}
}

// drawRectBorder strokes a sharp-cornered border of width bw inside r.
func drawRectBorder(dst canvas.Surface, r Rect, bw int, c color.RGBA) {
	dst.FillRect(image.Rect(r.X, r.Y, r.Right(), r.Y+bw), c)
	dst.FillRect(image.Rect(r.X, r.Bottom()-bw, r.Right(), r.Bottom()), c)
	dst.FillRect(image.Rect(r.X, r.Y, r.X+bw, r.Bottom()), c)
	dst.FillRect(image.Rect(r.Right()-bw, r.Y, r.Right(), r.Bottom()), c)
}

// renderBackgroundImage paints s.BackgroundImage over the drawn backdrop, inset
// inside the border and masked to the inner rounded rect so the image's corners
// follow the container's shape.
func renderBackgroundImage(dst canvas.Surface, s *Style, r Rect) {
	img := s.BackgroundImage
	if img == nil {
		return
	}
	if img.Bounds().Dx() <= 0 || img.Bounds().Dy() <= 0 {
		return
	}
	bw := s.BorderWidth
	inner := Rect{X: r.X + bw, Y: r.Y + bw, W: r.W - 2*bw, H: r.H - 2*bw}
	if inner.W <= 0 || inner.H <= 0 {
		return
	}
	tl, tr, bl, br := s.effectiveCorners()
	iTL, iTR, iBL, iBR := intMax(0, tl-bw), intMax(0, tr-bw), intMax(0, bl-bw), intMax(0, br-bw)
	PaintRoundedClipped(dst, ir(inner), Corners{TL: iTL, TR: iTR, BR: iBR, BL: iBL}, func(layer canvas.Surface, local image.Rectangle) {
		drawFittedImage(layer, img, local, s.BackgroundImageFit)
	})
}

// FittedImageRect returns the rectangle img is painted into when fitted into
// area per fit: Cover, Contain and Stretch scale img and centre it inside
// area; BackgroundTile repeats img at its natural size, so there is no single
// rectangle it is drawn into and FittedImageRect returns the empty one. A
// degenerate img or area also returns the empty rectangle.
func FittedImageRect(img image.Image, area image.Rectangle, fit BackgroundFit) image.Rectangle {
	iw, ih := img.Bounds().Dx(), img.Bounds().Dy()
	dw, dh := area.Dx(), area.Dy()
	if iw <= 0 || ih <= 0 || dw <= 0 || dh <= 0 || fit == BackgroundTile {
		return image.Rectangle{}
	}
	sx := float64(dw) / float64(iw)
	sy := float64(dh) / float64(ih)
	switch fit {
	case BackgroundStretch:
		// independent axes
	case BackgroundContain:
		if sy < sx {
			sx = sy
		} else {
			sy = sx
		}
	default: // BackgroundCover
		if sy > sx {
			sx = sy
		} else {
			sy = sx
		}
	}
	nw, nh := int(float64(iw)*sx), int(float64(ih)*sy)
	ox := area.Min.X + (dw-nw)/2
	oy := area.Min.Y + (dh-nh)/2
	return image.Rect(ox, oy, ox+nw, oy+nh)
}

// drawFittedImage scales img into area per fit, clipped by dst.
func drawFittedImage(dst canvas.Surface, img image.Image, area image.Rectangle, fit BackgroundFit) {
	iw, ih := img.Bounds().Dx(), img.Bounds().Dy()
	dw, dh := area.Dx(), area.Dy()
	if iw <= 0 || ih <= 0 || dw <= 0 || dh <= 0 {
		return
	}
	if fit == BackgroundTile {
		for y := area.Min.Y; y < area.Max.Y; y += ih {
			for x := area.Min.X; x < area.Max.X; x += iw {
				dst.DrawImageRect(img, image.Rect(x, y, x+iw, y+ih))
			}
		}
		return
	}
	dst.DrawImageRect(img, FittedImageRect(img, area, fit))
}

// RuntimeResizeHandleSize is the side length of the SE corner resize handle.
const RuntimeResizeHandleSize = canvas.RuntimeResizeHandleSize

// DrawRuntimeResizeHandle paints the SE corner resize handle as a faded dot pyramid.
func DrawRuntimeResizeHandle(dst canvas.Surface, bounds Rect, col color.RGBA) {
	canvas.DrawRuntimeResizeHandle(dst, ir(bounds), col)
}

// DrawFilledCircle paints a filled, anti-aliased disc of the given radius.
func DrawFilledCircle(dst canvas.Surface, cx, cy, radius float64, col color.RGBA) {
	canvas.DrawFilledCircle(dst, cx, cy, radius, col)
}

// DrawRoundedFilled draws a filled rounded rectangle with AA corners.
func DrawRoundedFilled(dst canvas.Surface, r Rect, radius int, col color.RGBA) {
	canvas.DrawRoundedFilled(dst, ir(r), radius, col)
}

// DrawRoundedFilledCornersAA fills r with independent per-corner radii, AA.
func DrawRoundedFilledCornersAA(dst canvas.Surface, r Rect, rTL, rTR, rBR, rBL int, col color.RGBA) {
	canvas.DrawRoundedFilledCornersAA(dst, ir(r), rTL, rTR, rBR, rBL, col)
}

// DrawRoundedFrame paints the strokeWidth-wide border ring just inside r with
// full coverage on the straight runs — the primitive for re-asserting a frame
// over already-painted content. See canvas.DrawRoundedFrame.
func DrawRoundedFrame(dst canvas.Surface, r Rect, radius, strokeWidth int, col color.RGBA) {
	canvas.DrawRoundedFrame(dst, ir(r), radius, strokeWidth, col)
}

// DrawRoundedOutline strokes an AA rounded-rectangle outline inside r.
func DrawRoundedOutline(dst canvas.Surface, r Rect, radius, strokeWidth int, col color.RGBA) {
	canvas.DrawRoundedOutline(dst, ir(r), radius, strokeWidth, col)
}

// DrawDottedRoundedOutline places AA dots around the inset rounded perimeter of r.
func DrawDottedRoundedOutline(dst canvas.Surface, r Rect, radius int, dotRadius, dotSpacing float32, col color.RGBA) {
	canvas.DrawDottedRoundedOutline(dst, ir(r), radius, float64(dotRadius), float64(dotSpacing), col)
}

// dashEpsilon is the shortest dash run worth drawing, in pixels.
const dashEpsilon = 1e-6

// DrawDashedRoundedOutline strokes an AA dashed rounded-rectangle outline
// inside r: dash pixels on, gap pixels off, flowing continuously around the
// corners. A dashed ring reads as an annotation or a provisional boundary
// rather than as data, which is why a matrix cell (a value that may or may
// not clear a threshold) wears it and a measured container never does.
// Non-positive dash or gap falls back to a solid outline.
func DrawDashedRoundedOutline(dst canvas.Surface, r Rect, radius int, strokeWidth, dash, gap float64, col color.RGBA) {
	if dash <= 0 || gap <= 0 {
		DrawRoundedOutline(dst, r, radius, int(strokeWidth), col)
		return
	}
	pts := dashedPerimeter(r, radius, strokeWidth)
	if len(pts) < 2 {
		return
	}
	period := dash + gap
	segStart := 0.0 // arclength at pts[i-1]; the dash phase runs on arclength
	var run [][2]float64
	flush := func() {
		if len(run) >= 2 {
			DrawAAPolyline(dst, run, strokeWidth, col)
		}
		run = nil
	}
	lerp := func(a, b [2]float64, f float64) [2]float64 {
		return [2]float64{a[0] + (b[0]-a[0])*f, a[1] + (b[1]-a[1])*f}
	}
	for i := 1; i < len(pts); i++ {
		segLen := math.Hypot(pts[i][0]-pts[i-1][0], pts[i][1]-pts[i-1][1])
		t := 0.0 // offset walked within this segment
		for t < segLen {
			phase := math.Mod(segStart+t, period)
			if phase >= dash {
				t += max(period-phase, dashEpsilon) // inside a gap: skip to the next on-run
				continue
			}
			// Inside a dash: emit until the dash ends or the segment does.
			runLen := dash - phase
			if runLen < dashEpsilon {
				// The phase sits within rounding of the dash's end, and a step
				// this small would not move t at all (a hang on dashes that
				// are not whole numbers, as a zoomed dash is).
				t += dashEpsilon
				continue
			}
			if runLen > segLen-t {
				runLen = segLen - t
			}
			f0, f1 := 0.0, 1.0
			if segLen > 0 {
				f0 = t / segLen
				f1 = (t + runLen) / segLen
			}
			if len(run) == 0 {
				run = append(run, lerp(pts[i-1], pts[i], f0))
			}
			run = append(run, lerp(pts[i-1], pts[i], f1))
			t += runLen
			if t < segLen {
				flush() // the dash ends mid-segment; the gap starts a new run
			}
		}
		segStart += segLen
	}
	flush()
}

// dashedPerimeter flattens the stroke-centred rounded-rect path of r into a
// dense polyline, starting at the top edge's left corner run and going
// clockwise (y down). The path is inset by half the stroke width so the
// stroke lands inside r, matching DrawRoundedOutline. Corner arcs are sampled
// finely enough that the dash walk above sees them as smooth runs.
func dashedPerimeter(r Rect, radius int, strokeWidth float64) [][2]float64 {
	if r.W <= 0 || r.H <= 0 {
		return nil
	}
	maxR := r.W
	if r.H < maxR {
		maxR = r.H
	}
	maxR /= 2
	if radius > maxR {
		radius = maxR
	}
	if radius < 0 {
		radius = 0
	}
	in := strokeWidth / 2
	x0, y0 := float64(r.X)+in, float64(r.Y)+in
	x1, y1 := float64(r.Right())-in, float64(r.Bottom())-in
	rr := float64(radius)
	var pts [][2]float64
	push := func(x, y float64) { pts = append(pts, [2]float64{x, y}) }
	// Top edge, then clockwise: right edge, bottom edge, left edge. Each
	// corner arc sweeps 90° sampled in ~4° steps.
	push(x0+rr, y0)
	push(x1-rr, y0)
	arc := func(cx, cy, start float64) {
		steps := 24
		for i := 1; i <= steps; i++ {
			a := start + (math.Pi/2)*float64(i)/float64(steps)
			push(cx+rr*math.Cos(a), cy+rr*math.Sin(a))
		}
	}
	arc(x1-rr, y0+rr, -math.Pi/2) // top-right
	push(x1, y1-rr)
	arc(x1-rr, y1-rr, 0) // bottom-right
	push(x0+rr, y1)
	arc(x0+rr, y1-rr, math.Pi/2) // bottom-left
	push(x0, y0+rr)
	arc(x0+rr, y0+rr, math.Pi) // top-left
	return pts
}

// DrawCheckmark strokes an AA ✓ inside r.
func DrawCheckmark(dst canvas.Surface, r Rect, strokeW float32, col color.RGBA) {
	canvas.DrawCheckmark(dst, ir(r), float64(strokeW), col)
}

// DrawArc strokes an AA circular arc; the canvas stroke always uses round caps.
func DrawArc(dst canvas.Surface, cx, cy, r, startAngle, endAngle, strokeWidth float64, col color.RGBA) {
	canvas.DrawArc(dst, cx, cy, r, startAngle, endAngle, strokeWidth, col)
}

// DrawCircleOutline strokes a full AA circle ring.
func DrawCircleOutline(dst canvas.Surface, cx, cy, r, strokeWidth float64, col color.RGBA) {
	canvas.DrawCircleOutline(dst, cx, cy, r, strokeWidth, col)
}

// DrawAALine strokes a single AA line segment with round caps.
func DrawAALine(dst canvas.Surface, x0, y0, x1, y1, strokeWidth float64, col color.RGBA) {
	canvas.DrawAALine(dst, x0, y0, x1, y1, strokeWidth, col)
}

// DrawAAPolyline strokes a connected AA polyline with round caps/joins.
func DrawAAPolyline(dst canvas.Surface, points [][2]float64, strokeWidth float64, col color.RGBA) {
	canvas.DrawAAPolyline(dst, points, strokeWidth, col)
}

// DrawDashedLine strokes an AA dashed segment: dash pixels on, gap pixels off.
// A dashed stroke reads as an annotation rather than as data, which is why a
// threshold or a fitted trend is drawn with it and a measured series never is.
// Non-positive dash or gap falls back to a solid line. It is
// DrawDashedPolyline of the two points.
func DrawDashedLine(dst canvas.Surface, x0, y0, x1, y1, strokeWidth, dash, gap float64, col color.RGBA) {
	DrawDashedPolyline(dst, [][2]float64{{x0, y0}, {x1, y1}}, strokeWidth, dash, gap, col)
}

// DrawDashedPolyline strokes an AA dashed polyline: dash pixels on, gap pixels
// off, the pattern running on across vertices. Non-positive dash or gap falls
// back to a solid polyline.
func DrawDashedPolyline(dst canvas.Surface, points [][2]float64, strokeWidth, dash, gap float64, col color.RGBA) {
	if dash <= 0 || gap <= 0 {
		DrawAAPolyline(dst, points, strokeWidth, col)
		return
	}
	canvas.DrawAADashedPolyline(dst, points, strokeWidth, []float64{dash, gap}, col)
}

// DrawAAFilledTriangle fills an AA triangle.
func DrawAAFilledTriangle(dst canvas.Surface, p0, p1, p2 [2]float64, col color.RGBA) {
	canvas.DrawAAFilledTriangle(dst, p0, p1, p2, col)
}

// DrawAAFilledQuad fills a convex AA quad.
func DrawAAFilledQuad(dst canvas.Surface, p0, p1, p2, p3 [2]float64, col color.RGBA) {
	canvas.DrawAAFilledQuad(dst, p0, p1, p2, p3, col)
}

// DrawFilledRects fills every rect with col (axis-aligned, no AA).
func DrawFilledRects(dst canvas.Surface, rects []Rect, col color.RGBA) {
	irs := make([]image.Rectangle, len(rects))
	for i, r := range rects {
		irs[i] = ir(r)
	}
	canvas.DrawFilledRects(dst, irs, col)
}

// DrawAAStrokePolygon strokes a closed AA polygon.
func DrawAAStrokePolygon(dst canvas.Surface, points [][2]float64, strokeWidth float64, col color.RGBA) {
	canvas.DrawAAStrokePolygon(dst, points, strokeWidth, col)
}

func intMax(a, b int) int {
	if a > b {
		return a
	}
	return b
}
