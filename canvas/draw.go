package canvas

import (
	"image"
	"image/color"
	"math"
)

// This file holds the Surface-based Draw* geometry primitives. Every function
// composes only Surface.Fill / Stroke / FillRect over a Path, so none of it
// carries an ebiten dependency: the same call rasterises on the GPU
// (gpu.EbitenSurface) or in pure Go (CPUSurface). Colours are color.Color
// (typically color.RGBA); rectangles are image.Rectangle in the surface's pixel
// space. render/draw.go forwards to these for widgets that work in render.Rect.
//
// Round joins and caps are the fixed stroke style, matching Surface.Stroke.

// DrawRoundedFilled fills r with a uniform corner radius. A radius <= 0 fills a
// plain rectangle. The radius is clamped to half the shorter side by RoundedRect,
// so a radius of min(w,h)/2 yields a pill.
func DrawRoundedFilled(s Surface, r image.Rectangle, radius int, c color.Color) {
	if r.Dx() <= 0 || r.Dy() <= 0 {
		return
	}
	if radius <= 0 {
		s.FillRect(r, c)
		return
	}
	if rs, ok := s.(RoundedRectSurface); ok {
		rs.FillRoundedRect(r, radius, c)
		return
	}
	var p Path
	p.RoundedRect(r, float64(radius))
	s.Fill(&p, c)
}

// DrawRoundedOutline strokes an anti-aliased rounded-rectangle outline of
// strokeWidth, sitting fully inside r (the path is inset by half the stroke so
// r still contains the border). Used for outlined controls whose see-through
// fill rules out the opaque border+fill fast path.
func DrawRoundedOutline(s Surface, r image.Rectangle, radius, strokeWidth int, c color.Color) {
	if r.Dx() <= 0 || r.Dy() <= 0 || strokeWidth <= 0 {
		return
	}
	d := strokeWidth / 2
	inset := image.Rect(r.Min.X+d, r.Min.Y+d, r.Max.X-d, r.Max.Y-d)
	if inset.Dx() <= 0 || inset.Dy() <= 0 {
		return
	}
	rad := radius - d
	if rad < 0 {
		rad = 0
	}
	var p Path
	p.RoundedRect(inset, float64(rad))
	s.Stroke(&p, float64(strokeWidth), c)
}

// DrawRoundedFrame paints the width-wide border ring lying just inside r with
// FULL coverage on the straight runs (AA only on the arcs). It exists to
// re-assert a frame OVER already-painted content: DrawRoundedOutline centers
// its integer-inset stroke ON the rect boundary, so at width 1 each straight
// edge gets two half-covered pixel columns — painted over content, that reads
// as a washed, lighter border. Here the stroke centerline sits at width/2 (a
// half-pixel inset for width 1), so the ink lands exactly on the ring's own
// pixels. Use DrawRoundedOutline for a standalone outline where symmetric AA
// spill is fine.
func DrawRoundedFrame(s Surface, r image.Rectangle, radius, width int, c color.Color) {
	if r.Dx() <= 0 || r.Dy() <= 0 || width <= 0 {
		return
	}
	half := float64(width) / 2
	rad := float64(radius) - half
	if rad < 0 {
		rad = 0
	}
	if rs, ok := s.(RoundedRectSurface); ok {
		rs.StrokeRoundedFrame(r, radius, width, c)
		return
	}
	var p Path
	p.RoundedRectF(float64(r.Min.X)+half, float64(r.Min.Y)+half,
		float64(r.Max.X)-half, float64(r.Max.Y)-half, rad)
	s.Stroke(&p, float64(width), c)
}

// DrawRoundedFilledCornersAA fills r with independent per-corner radii through
// the AA path rasteriser; a zero radius squares that corner. Builds one closed
// path so every rounded corner is anti-aliased, for fusing stacked surfaces into
// one card (a toolbar rounding only its top over a body rounding only its bottom).
func DrawRoundedFilledCornersAA(s Surface, r image.Rectangle, rTL, rTR, rBR, rBL int, c color.Color) {
	if r.Dx() <= 0 || r.Dy() <= 0 {
		return
	}
	if rTL <= 0 && rTR <= 0 && rBR <= 0 && rBL <= 0 {
		s.FillRect(r, c)
		return
	}
	if rs, ok := s.(RoundedRectSurface); ok {
		rs.FillRoundedRectCorners(r, rTL, rTR, rBR, rBL, c)
		return
	}
	var p Path
	p.RoundedRectCorners(r, rTL, rTR, rBR, rBL)
	s.Fill(&p, c)
}

// DrawRoundedFrameCorners is DrawRoundedFrame with independent per-corner
// radii (a zero radius squares that corner). It paints only the ring, so what
// lies under the middle of r stays visible.
func DrawRoundedFrameCorners(s Surface, r image.Rectangle, rTL, rTR, rBR, rBL, width int, c color.Color) {
	if r.Dx() <= 0 || r.Dy() <= 0 || width <= 0 {
		return
	}
	radii := [4]int{rTL, rTR, rBR, rBL}
	if strokeRoundedFrameCornerParts(s, r, radii, width, c) {
		return
	}
	// Too small to split into parts: one closed stroke along the centreline.
	half := float64(width) / 2
	limit := float64(min(r.Dx(), r.Dy())) / 2
	inset := func(v int) float64 { return max(0, min(float64(v), limit)-half) }
	var p Path
	p.roundedRectCornersF(float64(r.Min.X)+half, float64(r.Min.Y)+half,
		float64(r.Max.X)-half, float64(r.Max.Y)-half,
		inset(rTL), inset(rTR), inset(rBR), inset(rBL))
	s.Stroke(&p, float64(width), c)
}

// DrawFilledCircle fills an anti-aliased disc of the given radius centred at
// (cx, cy).
func DrawFilledCircle(s Surface, cx, cy, radius float64, c color.Color) {
	if radius <= 0 {
		return
	}
	var p Path
	p.Circle(cx, cy, radius)
	s.Fill(&p, c)
}

// DrawCircleOutline strokes a full anti-aliased circle outline (a closed ring)
// of strokeWidth centred at (cx, cy).
func DrawCircleOutline(s Surface, cx, cy, radius, strokeWidth float64, c color.Color) {
	if radius <= 0 || strokeWidth <= 0 {
		return
	}
	var p Path
	p.Circle(cx, cy, radius)
	s.Stroke(&p, strokeWidth, c)
}

// DrawArc strokes an anti-aliased circular arc: a band of strokeWidth centred on
// the circle of radius rad around (cx, cy), sweeping from startAngle to endAngle
// (radians, 0 = 3 o'clock, y down). A sweep of a full turn or more renders as a
// seamless ring. Caps are round (matching Surface.Stroke).
func DrawArc(s Surface, cx, cy, rad, startAngle, endAngle, strokeWidth float64, c color.Color) {
	if rad <= 0 || strokeWidth <= 0 || endAngle == startAngle {
		return
	}
	var p Path
	if math.Abs(endAngle-startAngle) >= 2*math.Pi {
		p.Circle(cx, cy, rad)
	} else {
		p.Arc(cx, cy, rad, startAngle, endAngle)
	}
	s.Stroke(&p, strokeWidth, c)
}

// DrawCheckmark strokes an anti-aliased ✓ inside r as one connected polyline of
// width strokeW. The single source for checkbox / selection-check geometry.
func DrawCheckmark(s Surface, r image.Rectangle, strokeW float64, c color.Color) {
	if r.Dx() <= 0 || r.Dy() <= 0 || strokeW <= 0 {
		return
	}
	x0 := float32(r.Min.X + 3)
	y0 := float32(r.Min.Y + r.Dy()/2)
	xm := float32(r.Min.X + r.Dx()/3)
	ym := float32(r.Max.Y - 4)
	x1 := float32(r.Max.X - 3)
	y1 := float32(r.Min.Y + 4)
	var p Path
	p.MoveTo(x0, y0)
	p.LineTo(xm, ym)
	p.LineTo(x1, y1)
	s.Stroke(&p, strokeW, c)
}

// DrawFocusRing draws a 2dp square outline just outside r. Call after painting a
// focused widget's background. The ring is four thin fills, matching render.
func DrawFocusRing(s Surface, r image.Rectangle, c color.Color) {
	const bw = 2
	ring := image.Rect(r.Min.X-bw, r.Min.Y-bw, r.Max.X+bw, r.Max.Y+bw)
	s.FillRect(image.Rect(ring.Min.X, ring.Min.Y, ring.Max.X, ring.Min.Y+bw), c) // top
	s.FillRect(image.Rect(ring.Min.X, ring.Max.Y-bw, ring.Max.X, ring.Max.Y), c) // bottom
	s.FillRect(image.Rect(ring.Min.X, ring.Min.Y, ring.Min.X+bw, ring.Max.Y), c) // left
	s.FillRect(image.Rect(ring.Max.X-bw, ring.Min.Y, ring.Max.X, ring.Max.Y), c) // right
}

// DrawElevationShadow paints a soft Material 3 drop shadow beneath r at the given
// elevation level (0–5), as a series of low-alpha rings whose source-over stack
// forms the gradient. radius matches the foreground corner shape (0 = rectangle).
func DrawElevationShadow(s Surface, r image.Rectangle, radius, level int) {
	if level <= 0 {
		return
	}
	spreads := []int{0, 1, 3, 6, 8, 12}
	if level >= len(spreads) {
		level = len(spreads) - 1
	}
	spread := spreads[level]
	const perLayerAlpha = uint8(9)
	for i := spread; i > 0; i-- {
		drop := i / 3
		if drop < 1 {
			drop = 1
		}
		sh := image.Rect(r.Min.X-i, r.Min.Y-i+drop, r.Max.X+i, r.Max.Y+i+drop)
		col := color.RGBA{A: perLayerAlpha}
		if radius > 0 {
			shr := radius + i
			if maxR := min(sh.Dx(), sh.Dy()) / 2; shr > maxR {
				shr = maxR
			}
			DrawRoundedFilled(s, sh, shr, col)
		} else {
			s.FillRect(sh, col)
		}
	}
}

// RuntimeResizeHandleSize is the side length of the SE corner resize handle.
const RuntimeResizeHandleSize = 14

// DrawRuntimeResizeHandle paints the SE corner resize handle as a triangular
// pyramid of faded dots pointing at the corner.
func DrawRuntimeResizeHandle(s Surface, bounds image.Rectangle, c color.RGBA) {
	if bounds.Dx() < RuntimeResizeHandleSize || bounds.Dy() < RuntimeResizeHandleSize {
		return
	}
	right := bounds.Max.X
	bottom := bounds.Max.Y
	const (
		dotSize    = 2
		dotSpacing = 4
		inset      = 2
	)
	dotCol := color.RGBA{R: c.R, G: c.G, B: c.B, A: uint8(float64(c.A) * 0.6)}
	for i := 0; i < 3; i++ {
		for j := 0; j < 3-i; j++ {
			dx := right - inset - dotSize - i*dotSpacing
			dy := bottom - inset - dotSize - j*dotSpacing
			s.FillRect(image.Rect(dx, dy, dx+dotSize, dy+dotSize), dotCol)
		}
	}
}

// DrawFilledRects fills every rect with c. Axis-aligned, no anti-alias needed.
func DrawFilledRects(s Surface, rects []image.Rectangle, c color.Color) {
	for _, r := range rects {
		if r.Dx() <= 0 || r.Dy() <= 0 {
			continue
		}
		s.FillRect(r, c)
	}
}

// DrawAALine strokes a single anti-aliased line segment with round caps.
func DrawAALine(s Surface, x0, y0, x1, y1, strokeWidth float64, c color.Color) {
	if strokeWidth <= 0 {
		return
	}
	var p Path
	p.MoveTo(float32(x0), float32(y0))
	p.LineTo(float32(x1), float32(y1))
	s.Stroke(&p, strokeWidth, c)
}

// DrawAAPolyline strokes a connected sequence of points with AA edges, round
// caps and round joins. Silent for fewer than two points.
func DrawAAPolyline(s Surface, points [][2]float64, strokeWidth float64, c color.Color) {
	if len(points) < 2 || strokeWidth <= 0 {
		return
	}
	var p Path
	p.MoveTo(float32(points[0][0]), float32(points[0][1]))
	for i := 1; i < len(points); i++ {
		p.LineTo(float32(points[i][0]), float32(points[i][1]))
	}
	s.Stroke(&p, strokeWidth, c)
}

// DrawAAFilledTriangle fills a triangle p0-p1-p2 with anti-aliased edges.
func DrawAAFilledTriangle(s Surface, p0, p1, p2 [2]float64, c color.Color) {
	var p Path
	p.MoveTo(float32(p0[0]), float32(p0[1]))
	p.LineTo(float32(p1[0]), float32(p1[1]))
	p.LineTo(float32(p2[0]), float32(p2[1]))
	p.Close()
	s.Fill(&p, c)
}

// DrawAAFilledQuad fills a convex quad p0-p1-p2-p3 with anti-aliased edges.
func DrawAAFilledQuad(s Surface, p0, p1, p2, p3 [2]float64, c color.Color) {
	var p Path
	p.MoveTo(float32(p0[0]), float32(p0[1]))
	p.LineTo(float32(p1[0]), float32(p1[1]))
	p.LineTo(float32(p2[0]), float32(p2[1]))
	p.LineTo(float32(p3[0]), float32(p3[1]))
	p.Close()
	s.Fill(&p, c)
}

// DrawAAStrokePolygon strokes a closed polygon (n >= 3 points) with AA edges and
// round joins. For outlined markers (open triangle, open diamond).
func DrawAAStrokePolygon(s Surface, points [][2]float64, strokeWidth float64, c color.Color) {
	if len(points) < 3 || strokeWidth <= 0 {
		return
	}
	var p Path
	p.MoveTo(float32(points[0][0]), float32(points[0][1]))
	for i := 1; i < len(points); i++ {
		p.LineTo(float32(points[i][0]), float32(points[i][1]))
	}
	p.Close()
	s.Stroke(&p, strokeWidth, c)
}

// DrawDottedRoundedOutline places AA dots of dotRadius at dotSpacing (centre-to-
// centre arc length) around the inset rounded-rect perimeter of r. For empty-
// state / placeholder outlines. Distributed evenly so the pattern closes cleanly.
func DrawDottedRoundedOutline(s Surface, r image.Rectangle, radius int, dotRadius, dotSpacing float64, c color.Color) {
	if r.Dx() <= 0 || r.Dy() <= 0 || dotRadius <= 0 || dotSpacing <= 0 {
		return
	}
	d := dotRadius
	ix, iy := float64(r.Min.X)+d, float64(r.Min.Y)+d
	iw, ih := float64(r.Dx())-2*d, float64(r.Dy())-2*d
	if iw <= 0 || ih <= 0 {
		return
	}
	cr := float64(radius) - d
	if cr < 0 {
		cr = 0
	}
	half := iw
	if ih < half {
		half = ih
	}
	if cr > half/2 {
		cr = half / 2
	}
	const quarter = math.Pi / 2
	ls := iw - 2*cr
	lv := ih - 2*cr
	la := quarter * cr
	perim := 2*ls + 2*lv + 4*la
	if perim <= 0 {
		return
	}
	n := int(perim / dotSpacing)
	if n < 4 {
		n = 4
	}
	step := perim / float64(n)
	point := func(sd float64) (float64, float64) {
		if sd < ls {
			return ix + cr + sd, iy
		}
		sd -= ls
		if sd < la {
			a := -quarter + (sd/la)*quarter
			return ix + iw - cr + cr*math.Cos(a), iy + cr + cr*math.Sin(a)
		}
		sd -= la
		if sd < lv {
			return ix + iw, iy + cr + sd
		}
		sd -= lv
		if sd < la {
			a := (sd / la) * quarter
			return ix + iw - cr + cr*math.Cos(a), iy + ih - cr + cr*math.Sin(a)
		}
		sd -= la
		if sd < ls {
			return ix + iw - cr - sd, iy + ih
		}
		sd -= ls
		if sd < la {
			a := quarter + (sd/la)*quarter
			return ix + cr + cr*math.Cos(a), iy + ih - cr + cr*math.Sin(a)
		}
		sd -= la
		if sd < lv {
			return ix, iy + ih - cr - sd
		}
		sd -= lv
		a := math.Pi + (sd/la)*quarter
		return ix + cr + cr*math.Cos(a), iy + cr + cr*math.Sin(a)
	}
	for i := 0; i < n; i++ {
		x, y := point(float64(i) * step)
		DrawFilledCircle(s, x, y, dotRadius, c)
	}
}

// DrawIcon stamps img centred on (cx, cy) at its natural size, recoloured to
// tint. A nil img no-ops. Mirrors render.DrawIcon on the Surface seam.
func DrawIcon(s Surface, img image.Image, cx, cy int, tint color.Color) {
	if img == nil {
		return
	}
	b := img.Bounds()
	if b.Dx() <= 0 || b.Dy() <= 0 {
		return
	}
	dst := image.Rect(cx-b.Dx()/2, cy-b.Dy()/2, cx-b.Dx()/2+b.Dx(), cy-b.Dy()/2+b.Dy())
	s.DrawImageRectTinted(img, dst, tint)
}

// DrawAADashedPolyline strokes points as one dashed polyline: pattern (on, off
// lengths in px) runs on across vertices, and the whole dashed path goes to the
// surface in a single Stroke call, so every backend draws the same dashes. An
// invalid pattern strokes solid. Silent for fewer than two points.
func DrawAADashedPolyline(s Surface, points [][2]float64, strokeWidth float64, pattern []float64, c color.Color) {
	if len(points) < 2 || strokeWidth <= 0 {
		return
	}
	var p Path
	p.MoveTo(float32(points[0][0]), float32(points[0][1]))
	for i := 1; i < len(points); i++ {
		p.LineTo(float32(points[i][0]), float32(points[i][1]))
	}
	s.Stroke(DashPath(&p, pattern, 0), strokeWidth, c)
}
