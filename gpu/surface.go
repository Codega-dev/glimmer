package gpu

import (
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/ricochet2200/glimmer/canvas"
)

// whiteSubImage is a 1×1 opaque-white texel used as the DrawTriangles source for
// EbitenSurface's batched rect fills. Mirrors the equivalent private helper
// inside ebiten's vector package.
var (
	whiteImage    = newWhiteTexel()
	whiteSubImage = whiteImage.SubImage(image.Rect(1, 1, 2, 2)).(*ebiten.Image)
)

func init() { whiteImage.Fill(color.White) }

// EbitenSurface is the live-app implementation of canvas.Surface: it draws onto
// an *ebiten.Image through the AA vector pipeline (an ebiten/vector.Path filled
// non-zero by vector.FillPath, premultiplied-alpha, anti-aliased). A widget written once against canvas.Surface runs on the GPU in
// the app and headlessly through canvas.CPUSurface.
//
// **invariant:** every Draw* and Fill call is clipped to the surface's bounds —
// a SubSurface shares the parent's pixels but discards anything outside its
// rectangle.
type EbitenSurface struct{ dst *ebiten.Image }

// NewEbitenSurface wraps an ebiten draw target as a canvas.Surface.
func NewEbitenSurface(dst *ebiten.Image) *EbitenSurface { return &EbitenSurface{dst: dst} }

func (s *EbitenSurface) Bounds() image.Rectangle { return s.dst.Bounds() }

// SubSurface clips to r via an ebiten sub-image, which shares pixels and keeps
// the parent coordinate system — drawing outside r is discarded.
func (s *EbitenSurface) SubSurface(r image.Rectangle) canvas.Surface {
	clip := s.dst.Bounds().Intersect(r)
	if clip.Empty() {
		return &EbitenSurface{dst: s.dst.SubImage(image.Rectangle{}).(*ebiten.Image)}
	}
	return &EbitenSurface{dst: s.dst.SubImage(clip).(*ebiten.Image)}
}

func (s *EbitenSurface) FillRect(r image.Rectangle, c color.Color) {
	drawFilledRectsEbiten(s.dst, []image.Rectangle{r}, canvas.Premultiply(c))
}

// Clear resets the target to transparent in place. ebiten's Fill honours a
// sub-image's own rectangle, so clearing a SubSurface leaves the rest of the
// parent texture untouched.
func (s *EbitenSurface) Clear() { s.dst.Clear() }

// Fill goes through vector.FillPath, whose stencil pass applies the non-zero
// rule. The older AppendVerticesAndIndicesForFilling emits a bare triangle fan
// that is only correct for convex shapes: drawn with the default fill-all rule,
// a concave path (a chart Sankey band, a chart area) overfills and its
// overlapping fan triangles double-blend translucent colours.
func (s *EbitenSurface) Fill(p *canvas.Path, c color.Color) {
	vp := toVectorPath(p)
	vector.FillPath(s.dst, &vp, nil, pathOptions(c))
}

// Stroke outlines through vector.StrokePath, which fills the stroke outline
// non-zero, so a translucent stroke's joins don't double-blend either.
func (s *EbitenSurface) Stroke(p *canvas.Path, width float64, c color.Color) {
	if width <= 0 {
		return
	}
	vp := toVectorPath(p)
	op := &vector.StrokeOptions{Width: float32(width), LineJoin: vector.LineJoinRound, LineCap: vector.LineCapRound}
	vector.StrokePath(s.dst, &vp, op, pathOptions(c))
}

// pathOptions paints a path anti-aliased in c. ColorScale multiplies
// premultiplied channels, so c is premultiplied first (the seam is straight
// alpha).
func pathOptions(c color.Color) *vector.DrawPathOptions {
	op := &vector.DrawPathOptions{AntiAlias: true}
	op.ColorScale.ScaleWithColor(canvas.Premultiply(c))
	return op
}

// toVectorPath replays a canvas.Path into an ebiten/vector.Path.
func toVectorPath(p *canvas.Path) vector.Path {
	var vp vector.Path
	p.Each(func(op canvas.Op, pts []float32) {
		switch op {
		case canvas.OpMove:
			vp.MoveTo(pts[0], pts[1])
		case canvas.OpLine:
			vp.LineTo(pts[0], pts[1])
		case canvas.OpQuad:
			vp.QuadTo(pts[0], pts[1], pts[2], pts[3])
		case canvas.OpCube:
			vp.CubicTo(pts[0], pts[1], pts[2], pts[3], pts[4], pts[5])
		case canvas.OpClose:
			vp.Close()
		}
	})
	return vp
}

func (s *EbitenSurface) NewLayer(w, h int) canvas.Surface {
	return &EbitenSurface{dst: NewRenderTarget(w, h)}
}

// Release frees the unmanaged texture behind s now rather than waiting for
// the garbage collector to finalise the image wrapper. The surface must not
// be used again.
func (s *EbitenSurface) Release() {
	if s.dst != nil {
		s.dst.Deallocate()
		s.dst = nil
	}
}

// OwnsLayer reports whether src is an ebiten surface, the only source the
// ebiten blits composite (see canvas.LayerOwner).
func (s *EbitenSurface) OwnsLayer(src canvas.Surface) bool {
	_, ok := src.(*EbitenSurface)
	return ok
}

func (s *EbitenSurface) DrawSurface(src canvas.Surface, at image.Point) {
	s.DrawSurfaceAlpha(src, at, 1)
}

func (s *EbitenSurface) DrawSurfaceAlpha(src canvas.Surface, at image.Point, alpha float64) {
	es, ok := src.(*EbitenSurface)
	if !ok || alpha <= 0 {
		return
	}
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(float64(at.X), float64(at.Y))
	if alpha < 1 {
		op.ColorScale.ScaleAlpha(float32(alpha))
	}
	s.dst.DrawImage(es.dst, op)
}

// DrawSurfaceClipped composites src onto this surface at `at`, keeping only the
// pixels the clip path covers. The clip (translated to layer-local coords) is
// filled as an AA coverage mask into a cleared scratch layer, src is drawn over
// the whole mask with source-in so it survives only where the mask has
// coverage, then the carved layer is blitted at `at`.
//
// The mask must come first: a blend only reaches the pixels its draw covers.
// Stamping the clip path itself with destination-in over a copy of src never
// visits the pixels outside the path, so they keep src and the clip does
// nothing there. A full-rect image draw visits every pixel.
func (s *EbitenSurface) DrawSurfaceClipped(src canvas.Surface, at image.Point, clip *canvas.Path) {
	es, ok := src.(*EbitenSurface)
	if !ok || clip == nil {
		return
	}
	b := es.dst.Bounds()
	if b.Dx() <= 0 || b.Dy() <= 0 {
		return
	}
	work := acquireScratch(b.Dx(), b.Dy())

	// The clip is in this surface's coords; the layer's top-left maps to `at`, so
	// translate the mask path by -at into layer-local space.
	var mp canvas.Path
	clip.Each(func(op canvas.Op, pts []float32) {
		switch op {
		case canvas.OpMove:
			mp.MoveTo(pts[0]-float32(at.X), pts[1]-float32(at.Y))
		case canvas.OpLine:
			mp.LineTo(pts[0]-float32(at.X), pts[1]-float32(at.Y))
		case canvas.OpQuad:
			mp.QuadTo(pts[0]-float32(at.X), pts[1]-float32(at.Y), pts[2]-float32(at.X), pts[3]-float32(at.Y))
		case canvas.OpCube:
			mp.CubeTo(pts[0]-float32(at.X), pts[1]-float32(at.Y), pts[2]-float32(at.X), pts[3]-float32(at.Y), pts[4]-float32(at.X), pts[5]-float32(at.Y))
		case canvas.OpClose:
			mp.Close()
		}
	})
	vp := toVectorPath(&mp)
	vector.FillPath(work, &vp, nil, &vector.DrawPathOptions{AntiAlias: true})
	cp := &ebiten.DrawImageOptions{Blend: ebiten.BlendSourceIn}
	cp.GeoM.Translate(-float64(b.Min.X), -float64(b.Min.Y))
	work.DrawImage(es.dst, cp)
	out := &ebiten.DrawImageOptions{}
	out.GeoM.Translate(float64(at.X), float64(at.Y))
	s.dst.DrawImage(work, out)
}

func (s *EbitenSurface) DrawSurfaceScaled(src canvas.Surface, dst image.Rectangle) {
	es, ok := src.(*EbitenSurface)
	if !ok {
		return
	}
	sb := es.dst.Bounds()
	if sb.Dx() == 0 || sb.Dy() == 0 || dst.Dx() == 0 || dst.Dy() == 0 {
		return
	}
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(float64(dst.Dx())/float64(sb.Dx()), float64(dst.Dy())/float64(sb.Dy()))
	op.GeoM.Translate(float64(dst.Min.X), float64(dst.Min.Y))
	op.Filter = ebiten.FilterLinear
	s.dst.DrawImage(es.dst, op)
}

func (s *EbitenSurface) DrawImageRect(src image.Image, dst image.Rectangle) {
	s.DrawImageRectTinted(src, dst, color.White)
}

func (s *EbitenSurface) DrawImageRectTinted(src image.Image, dst image.Rectangle, tint color.Color) {
	img, ok := src.(*ebiten.Image)
	if !ok {
		img = sourceTexture(src)
	}
	sb := img.Bounds()
	if sb.Dx() == 0 || sb.Dy() == 0 || dst.Dx() == 0 || dst.Dy() == 0 {
		return
	}
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(float64(dst.Dx())/float64(sb.Dx()), float64(dst.Dy())/float64(sb.Dy()))
	op.GeoM.Translate(float64(dst.Min.X), float64(dst.Min.Y))
	// The premultiplied tint is the correct multiplier for a premultiplied
	// source: a translucent tint then scales chroma and coverage together.
	tc := canvas.Premultiply(tint)
	op.ColorScale.Scale(float32(tc.R)/255, float32(tc.G)/255, float32(tc.B)/255, float32(tc.A)/255)
	op.Filter = ebiten.FilterLinear
	s.dst.DrawImage(img, op)
}

// drawFilledRectsEbiten batches many same-colour axis-aligned fills into as few
// DrawTriangles calls as possible. Reused scratch buffers are safe because this
// draws only on ebiten's single render goroutine.
var (
	filledRectVS []ebiten.Vertex
	filledRectIS []uint16
)

func drawFilledRectsEbiten(screen *ebiten.Image, rects []image.Rectangle, col color.RGBA) {
	if len(rects) == 0 {
		return
	}
	vs := filledRectVS[:0]
	is := filledRectIS[:0]
	top := &ebiten.DrawTrianglesOptions{ColorScaleMode: ebiten.ColorScaleModePremultipliedAlpha}
	flush := func() {
		if len(is) == 0 {
			return
		}
		fillVertexColor(vs, col)
		screen.DrawTriangles(vs, is, whiteSubImage, top)
		vs = vs[:0]
		is = is[:0]
	}
	for _, r := range rects {
		if r.Dx() <= 0 || r.Dy() <= 0 {
			continue
		}
		if len(vs) > 65_532 {
			flush()
		}
		base := uint16(len(vs))
		x0, y0 := float32(r.Min.X), float32(r.Min.Y)
		x1, y1 := float32(r.Max.X), float32(r.Max.Y)
		vs = append(vs,
			ebiten.Vertex{DstX: x0, DstY: y0},
			ebiten.Vertex{DstX: x1, DstY: y0},
			ebiten.Vertex{DstX: x1, DstY: y1},
			ebiten.Vertex{DstX: x0, DstY: y1},
		)
		is = append(is, base, base+1, base+2, base, base+2, base+3)
	}
	flush()
	filledRectVS = vs
	filledRectIS = is
}

// fillVertexColor writes col into every vertex's colour slot — used by the
// batched rect fills, which draw against the white source texel.
func fillVertexColor(vs []ebiten.Vertex, col color.RGBA) {
	cr, cg, cb, ca := col.RGBA()
	r := float32(cr) / 0xffff
	g := float32(cg) / 0xffff
	b := float32(cb) / 0xffff
	a := float32(ca) / 0xffff
	for i := range vs {
		vs[i].SrcX, vs[i].SrcY = 1, 1
		vs[i].ColorR = r
		vs[i].ColorG = g
		vs[i].ColorB = b
		vs[i].ColorA = a
	}
}

// Compile-time assertion that EbitenSurface satisfies the seam.
var _ canvas.Surface = (*EbitenSurface)(nil)
