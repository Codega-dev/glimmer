package canvas

import (
	"image"
	"image/color"
	"math"
)

// Surface is a 2D drawing target. Implementations: render.EbitenSurface (live)
// and canvas.CPUSurface (headless, pure Go).
//
// **invariant:** every method clips to Bounds(); drawing outside it is a no-op,
// never a panic.
// **invariant:** every colour argument is straight-alpha; an alpha below 0xff
// blends the colour's own chroma over what is already there, identically on
// both backends.
type Surface interface {
	// Bounds is the surface's drawable region: the whole target for a root
	// surface, the clip rectangle for a SubSurface.
	Bounds() image.Rectangle
	// SubSurface returns a view clipped to r (intersected with the current clip);
	// every draw on it is confined to r but keeps this surface's coordinate
	// system. The clip seam for scroll/overflow containers (replaces the old
	// screen.SubImage). Backends share pixels with the parent.
	SubSurface(r image.Rectangle) Surface
	FillRect(r image.Rectangle, c color.Color)
	// Clear resets every pixel in Bounds() to fully transparent, in place. It is
	// what lets a retained cache layer be repainted without being reallocated:
	// a GPU layer is a texture, and on the ebiten backend a discarded one is only
	// reclaimed by the garbage collector — which sees a pointer-sized Go object,
	// not the megabytes of texture behind it. Reusing the layer keeps that
	// pressure off the GC entirely (see core.BaseWidget.DrawCachedSelf).
	Clear()
	Fill(p *Path, c color.Color)
	// Stroke draws p's outline at the given width with round joins and caps.
	Stroke(p *Path, width float64, c color.Color)
	DrawImageRect(src image.Image, dst image.Rectangle)
	// NewLayer returns a transparent offscreen surface of the same backend,
	// w×h in size. Draw into it, then composite it back with DrawSurface — the
	// retained-cache pattern where a widget rasterises static chrome once and
	// blits it each frame (see core.BaseWidget.DrawCachedSelf).
	NewLayer(w, h int) Surface
	// DrawSurface composites src source-over onto this surface with src's
	// top-left at `at`, 1:1 (no scaling). src must belong to this backend —
	// obtain it from this surface's NewLayer; a foreign backend is a no-op.
	DrawSurface(src Surface, at image.Point)
	// DrawSurfaceAlpha is DrawSurface with a uniform opacity in [0,1] applied to
	// the whole source (alpha 1 == DrawSurface). The drag-ghost seam: the dnd
	// overlay paints its cursor follower at half alpha.
	DrawSurfaceAlpha(src Surface, at image.Point, alpha float64)
	// DrawSurfaceClipped composites src onto this surface with src's top-left at
	// `at`, but only where clip (a path in THIS surface's coordinate space)
	// covers — anti-aliased at the path edge. The rounded-corner seam: a gradient
	// or image background rasterised rectangularly into a layer, then stamped so
	// its corners follow the container's rounded shape instead of poking out
	// square. src must belong to this backend.
	DrawSurfaceClipped(src Surface, at image.Point, clip *Path)
	// DrawSurfaceScaled composites src onto this surface, scaling src's full
	// bounds to fill the dst rectangle with smooth filtering. Like DrawSurface,
	// src must belong to this backend (obtain it from this surface's NewLayer);
	// a foreign backend is a no-op. This keeps a scaled offscreen composite on
	// the same backend — a zoomed graph node's cached subtree stays a GPU
	// texture blit instead of round-tripping through a CPU image every frame.
	DrawSurfaceScaled(src Surface, dst image.Rectangle)
	// NewFace returns a Face for THIS backend over the bundled family fam at
	// sizePx, weight (the wght axis), and slant. Text helpers call this so a
	// single drawing path measures and paints on whichever backend it runs on.
	// (The CPU backend ignores weight — see Face.)
	NewFace(fam Family, sizePx float64, weight int, italic bool) Face
	// DrawText draws str as ONE line with its baseline origin at dot (dot.Y is
	// the text baseline, matching render's DrawText contract), in colour c,
	// using face. A line break in str is drawn as a space (SingleLine) — never
	// as a second line, and never overstruck onto the first. The Face must
	// belong to this backend — Surface.NewFace guarantees that; a foreign face
	// is a no-op.
	DrawText(str string, face Face, dot image.Point, c color.Color)
	// DrawImageRectTinted draws src smoothly scaled into dst, multiplying every
	// pixel by tint (straight-alpha components) — the icon path, where a
	// white/monochrome glyph is rasterised once and recoloured per use. An opaque
	// white tint draws src unchanged (DrawImageRect is exactly this).
	DrawImageRectTinted(src image.Image, dst image.Rectangle, tint color.Color)
}

// LayerReleaser is an optional Surface capability for a backend whose layers
// own resources beyond Go memory (on the GPU, an unmanaged ebiten texture).
// Release frees them now rather than waiting for the garbage collector to
// finalise the image wrapper. A released surface must not be used again.
//
// **invariant:** Release frees a layer's resources at most once; the layer is
// unusable afterwards.
type LayerReleaser interface {
	Release()
}

// ReleaseLayer releases s now when its backend implements LayerReleaser. A
// backend without the capability (the CPU rasteriser) does nothing and its
// layer is reclaimed by the garbage collector like any other Go value.
func ReleaseLayer(s Surface) {
	if r, ok := s.(LayerReleaser); ok {
		r.Release()
	}
}

// LayerOwner is a Surface that can tell, without drawing, whether src belongs
// to its backend — whether DrawSurface(src, …) composites src rather than
// silently doing nothing. A cache that hands one layer to many destination
// surfaces asks before reusing a layer it did not make from this dst, because
// several backends can live in one process (the CPU print path beside the GPU
// window; cmd/gpu-parity drawing one scene on both).
//
// **invariant:** OwnsLayer(s.NewLayer(w, h)) is true, and OwnsLayer(src) is
// true only when DrawSurface(src, …) would draw src.
type LayerOwner interface {
	Surface
	OwnsLayer(src Surface) bool
}

// RoundedRectSurface is a Surface that paints rounded rectangles through a
// cheaper path than one window-sized anti-aliased path: plain rectangles for
// the straight runs plus one small path per rounded corner (see
// roundedsplit.go). A DrawRounded* helper hands its call to a surface that
// implements this interface and builds the single path otherwise, so a
// backend without a stencil buffer to save (CPUSurface, PDFSurface) never
// opts in.
//
// **invariant:** each method paints what the matching DrawRounded* helper
// paints through Fill or Stroke, to within anti-aliasing on the corner arcs.
type RoundedRectSurface interface {
	Surface
	FillRoundedRect(r image.Rectangle, radius int, c color.Color)
	FillRoundedRectCorners(r image.Rectangle, rTL, rTR, rBR, rBL int, c color.Color)
	StrokeRoundedFrame(r image.Rectangle, radius, width int, c color.Color)
}

// Op is a path-segment kind.
type Op uint8

const (
	OpMove Op = iota
	OpLine
	OpQuad
	OpCube
	OpClose
)

// Path is a backend-agnostic outline. Both backends replay it verbatim — the
// ebiten backend into an ebiten/vector.Path, the CPU backend into a
// golang.org/x/image/vector.Rasterizer — so a shape is described once.
//
// **invariant:** coordinates are float32 pixels in the target surface's space.
type Path struct {
	segs []segment
}

type segment struct {
	op  Op
	pts [6]float32
}

// Bounds is the smallest pixel rectangle containing p, grown by a pixel so an
// anti-aliased edge isn't clipped. A Bézier lies within the convex hull of its
// control points, so taking every point's extent bounds the drawn curve.
// Returns the empty rectangle for an empty path.
//
// The CPU backend rasterises within this box rather than over the whole
// surface: a 12dp dot on a 1400x900 window would otherwise cost a 1400x900
// rasterizer plus a matching alpha mask on every fill.
func (p *Path) Bounds() image.Rectangle {
	if len(p.segs) == 0 {
		return image.Rectangle{}
	}
	minX, minY := float32(math.MaxFloat32), float32(math.MaxFloat32)
	maxX, maxY := -float32(math.MaxFloat32), -float32(math.MaxFloat32)
	seen := false
	for _, sg := range p.segs {
		n := 0
		switch sg.op {
		case OpMove, OpLine:
			n = 1
		case OpQuad:
			n = 2
		case OpCube:
			n = 3
		}
		for i := 0; i < n; i++ {
			x, y := sg.pts[i*2], sg.pts[i*2+1]
			if !seen || x < minX {
				minX = x
			}
			if !seen || y < minY {
				minY = y
			}
			if !seen || x > maxX {
				maxX = x
			}
			if !seen || y > maxY {
				maxY = y
			}
			seen = true
		}
	}
	if !seen {
		return image.Rectangle{}
	}
	return image.Rect(
		int(math.Floor(float64(minX)))-1, int(math.Floor(float64(minY)))-1,
		int(math.Ceil(float64(maxX)))+1, int(math.Ceil(float64(maxY)))+1,
	)
}

func (p *Path) MoveTo(x, y float32) {
	p.segs = append(p.segs, segment{op: OpMove, pts: [6]float32{x, y}})
}
func (p *Path) LineTo(x, y float32) {
	p.segs = append(p.segs, segment{op: OpLine, pts: [6]float32{x, y}})
}

func (p *Path) QuadTo(cx, cy, x, y float32) {
	p.segs = append(p.segs, segment{op: OpQuad, pts: [6]float32{cx, cy, x, y}})
}

func (p *Path) CubeTo(c1x, c1y, c2x, c2y, x, y float32) {
	p.segs = append(p.segs, segment{op: OpCube, pts: [6]float32{c1x, c1y, c2x, c2y, x, y}})
}

func (p *Path) Close() { p.segs = append(p.segs, segment{op: OpClose}) }

// Each replays the path's segments in order — the seam both backends consume.
// pts holds the operand coordinates: 2 for Move/Line, 4 for Quad, 6 for Cube,
// 0 for Close.
func (p *Path) Each(fn func(op Op, pts []float32)) {
	for _, s := range p.segs {
		switch s.op {
		case OpMove, OpLine:
			fn(s.op, s.pts[:2])
		case OpQuad:
			fn(s.op, s.pts[:4])
		case OpCube:
			fn(s.op, s.pts[:6])
		default: // OpClose
			fn(OpClose, nil)
		}
	}
}

// RoundedRect appends a closed rounded-rectangle outline, its corners
// approximated by cubic quarter-arcs (kappa). radius is clamped to half the
// shorter side, so radius == min(w,h)/2 is a pill/stadium and radius <= 0 is a
// plain rectangle. This is the shape behind DrawRoundedFilled / a Container's
// Soft/Pill background.
func (p *Path) RoundedRect(r image.Rectangle, radius float64) {
	x0, y0 := float32(r.Min.X), float32(r.Min.Y)
	x1, y1 := float32(r.Max.X), float32(r.Max.Y)
	rr := float32(radius)
	if m := float32(min(r.Dx(), r.Dy())) / 2; rr > m {
		rr = m
	}
	if rr <= 0 {
		p.MoveTo(x0, y0)
		p.LineTo(x1, y0)
		p.LineTo(x1, y1)
		p.LineTo(x0, y1)
		p.Close()
		return
	}
	const kappa = 0.5522847498
	k := rr * kappa
	p.MoveTo(x0+rr, y0)
	p.LineTo(x1-rr, y0)
	p.CubeTo(x1-rr+k, y0, x1, y0+rr-k, x1, y0+rr)
	p.LineTo(x1, y1-rr)
	p.CubeTo(x1, y1-rr+k, x1-rr+k, y1, x1-rr, y1)
	p.LineTo(x0+rr, y1)
	p.CubeTo(x0+rr-k, y1, x0, y1-rr+k, x0, y1-rr)
	p.LineTo(x0, y0+rr)
	p.CubeTo(x0, y0+rr-k, x0+rr-k, y0, x0+rr, y0)
	p.Close()
}

// RoundedRectF appends the same closed rounded-rectangle outline as
// RoundedRect, from float coordinates. The float form exists for stroke
// centerlines: a width-w frame ring's centerline sits at a half-pixel inset
// (w/2), which integer rectangles cannot express. Radius is clamped to half
// the shorter side, as in RoundedRect.
func (p *Path) RoundedRectF(fx0, fy0, fx1, fy1, radius float64) {
	x0, y0 := float32(fx0), float32(fy0)
	x1, y1 := float32(fx1), float32(fy1)
	if x1 <= x0 || y1 <= y0 {
		return
	}
	rr := float32(radius)
	if m := min(x1-x0, y1-y0) / 2; rr > m {
		rr = m
	}
	if rr <= 0 {
		p.MoveTo(x0, y0)
		p.LineTo(x1, y0)
		p.LineTo(x1, y1)
		p.LineTo(x0, y1)
		p.Close()
		return
	}
	const kappa = 0.5522847498
	k := rr * kappa
	p.MoveTo(x0+rr, y0)
	p.LineTo(x1-rr, y0)
	p.CubeTo(x1-rr+k, y0, x1, y0+rr-k, x1, y0+rr)
	p.LineTo(x1, y1-rr)
	p.CubeTo(x1, y1-rr+k, x1-rr+k, y1, x1-rr, y1)
	p.LineTo(x0+rr, y1)
	p.CubeTo(x0+rr-k, y1, x0, y1-rr+k, x0, y1-rr)
	p.LineTo(x0, y0+rr)
	p.CubeTo(x0, y0+rr-k, x0+rr-k, y0, x0+rr, y0)
	p.Close()
}

// RoundedRectCorners appends a closed rounded rectangle with independent
// per-corner radii (a zero radius squares that corner). Radii are clamped to
// half the shorter side. Shared by the per-corner fill helper and the rounded
// clip path, so a filled card and a gradient/image clipped to the same shape
// agree to the pixel.
func (p *Path) RoundedRectCorners(r image.Rectangle, rTL, rTR, rBR, rBL int) {
	if r.Dx() <= 0 || r.Dy() <= 0 {
		return
	}
	half := min(r.Dx(), r.Dy())
	clamp := func(v int) float64 {
		if v < 0 {
			v = 0
		}
		if v > half/2 {
			v = half / 2
		}
		return float64(v)
	}
	p.roundedRectCornersF(float64(r.Min.X), float64(r.Min.Y), float64(r.Max.X), float64(r.Max.Y),
		clamp(rTL), clamp(rTR), clamp(rBR), clamp(rBL))
}

// roundedRectCornersF is RoundedRectCorners on float edges with radii the
// caller has already clamped.
func (p *Path) roundedRectCornersF(x0, y0, x1, y1, tl, tr, br, bl float64) {
	const halfPi = math.Pi / 2
	p.MoveTo(float32(x0+tl), float32(y0))
	p.LineTo(float32(x1-tr), float32(y0))
	if tr > 0 {
		p.Arc(x1-tr, y0+tr, tr, -halfPi, 0)
	} else {
		p.LineTo(float32(x1), float32(y0))
	}
	p.LineTo(float32(x1), float32(y1-br))
	if br > 0 {
		p.Arc(x1-br, y1-br, br, 0, halfPi)
	} else {
		p.LineTo(float32(x1), float32(y1))
	}
	p.LineTo(float32(x0+bl), float32(y1))
	if bl > 0 {
		p.Arc(x0+bl, y1-bl, bl, halfPi, math.Pi)
	} else {
		p.LineTo(float32(x0), float32(y1))
	}
	p.LineTo(float32(x0), float32(y0+tl))
	if tl > 0 {
		p.Arc(x0+tl, y0+tl, tl, math.Pi, 3*halfPi)
	} else {
		p.LineTo(float32(x0), float32(y0))
	}
	p.Close()
}

// Arc appends a circular arc of radius rad centred at (cx, cy), sweeping from
// startAngle to endAngle in radians. Angles are screen-space: 0 points along +x
// and increase clockwise because y points down. The arc is approximated by cubic
// Béziers of at most a quarter turn each, so both backends replay it identically
// and smoothly (the ebiten backend's own Arc and this cubic form differ by less
// than a pixel). When the path is non-empty a straight line connects the current
// point to the arc's start; otherwise the arc begins a new subpath. |sweep| may
// be up to a full turn; a negative sweep runs counter-clockwise.
func (p *Path) Arc(cx, cy, rad, startAngle, endAngle float64) {
	sweep := endAngle - startAngle
	if sweep == 0 || rad <= 0 {
		return
	}
	const maxSeg = math.Pi / 2
	n := int(math.Ceil(math.Abs(sweep)/maxSeg - 1e-9))
	if n < 1 {
		n = 1
	}
	delta := sweep / float64(n)
	k := (4.0 / 3.0) * math.Tan(delta/4)
	sx := cx + rad*math.Cos(startAngle)
	sy := cy + rad*math.Sin(startAngle)
	if len(p.segs) == 0 {
		p.MoveTo(float32(sx), float32(sy))
	} else {
		p.LineTo(float32(sx), float32(sy))
	}
	for i := 0; i < n; i++ {
		a0 := startAngle + delta*float64(i)
		a1 := a0 + delta
		x0, y0 := cx+rad*math.Cos(a0), cy+rad*math.Sin(a0)
		x1, y1 := cx+rad*math.Cos(a1), cy+rad*math.Sin(a1)
		// Control points offset along the tangent by k·r so the cubic matches
		// the circle to within the standard arc-approximation error.
		c1x := x0 - rad*k*math.Sin(a0)
		c1y := y0 + rad*k*math.Cos(a0)
		c2x := x1 + rad*k*math.Sin(a1)
		c2y := y1 - rad*k*math.Cos(a1)
		p.CubeTo(float32(c1x), float32(c1y), float32(c2x), float32(c2y), float32(x1), float32(y1))
	}
}

// Circle appends a closed full-circle outline of radius rad centred at (cx, cy),
// as four cubic quarter-arcs. Fill it for a disc, Stroke it for a ring.
func (p *Path) Circle(cx, cy, rad float64) {
	p.Arc(cx, cy, rad, 0, 2*math.Pi)
	p.Close()
}
