package canvas

import (
	"image"
	"image/color"
	"image/draw"

	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/vector"
)

// CPUSurface is the pure-Go Surface backend: it rasterizes into an *image.RGBA
// with golang.org/x/image (whose vector rasterizer is the same scanline-AA
// algorithm ebiten's vector package is built on), so it builds and runs with no
// cgo and no ebiten — on a headless Linux box, in CI, wherever. Its output is a
// plain image, ready for png.Encode or a golden comparison.
//
// A SubSurface shares the same backing image but carries a smaller clip; every
// draw confines to it. The retained-cache seam (NewLayer/DrawSurface) allocates a
// fresh backing image.
//
// **invariant:** clip ⊆ img.Bounds(); every draw op confines its writes to clip.
// **invariant:** Fill composites source-over via the rasterizer's default
// draw.Over, so translucent state-layers stack the same way the ebiten backend
// stacks them.
type CPUSurface struct {
	img  *image.RGBA
	clip image.Rectangle
	// ras is the scratch rasteriser Fill and DrawSurfaceClipped reuse; Reset
	// keeps its buffers when the size fits, so steady-state fills allocate none.
	ras *vector.Rasterizer
}

// scratch returns the surface's rasteriser reset to w×h.
func (s *CPUSurface) scratch(w, h int) *vector.Rasterizer {
	if s.ras == nil {
		s.ras = vector.NewRasterizer(w, h)
	} else {
		s.ras.Reset(w, h)
	}
	return s.ras
}

// tracePath replays p into ras with its origin shifted to (ox, oy).
func tracePath(ras *vector.Rasterizer, p *Path, ox, oy float32) {
	p.Each(func(op Op, pts []float32) {
		switch op {
		case OpMove:
			ras.MoveTo(pts[0]-ox, pts[1]-oy)
		case OpLine:
			ras.LineTo(pts[0]-ox, pts[1]-oy)
		case OpQuad:
			ras.QuadTo(pts[0]-ox, pts[1]-oy, pts[2]-ox, pts[3]-oy)
		case OpCube:
			ras.CubeTo(pts[0]-ox, pts[1]-oy, pts[2]-ox, pts[3]-oy, pts[4]-ox, pts[5]-oy)
		case OpClose:
			ras.ClosePath()
		}
	})
}

// NewCPUSurface returns a w×h transparent surface.
func NewCPUSurface(w, h int) *CPUSurface {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	return &CPUSurface{img: img, clip: img.Bounds()}
}

// Image returns the backing image for encoding or inspection.
func (s *CPUSurface) Image() *image.RGBA { return s.img }

// Bounds is the surface's drawable region: the whole image for a root surface,
// the clip rectangle for a SubSurface.
func (s *CPUSurface) Bounds() image.Rectangle { return s.clip }

// dst narrows the backing image to the clip so ops that honour image bounds
// (font.Drawer, xdraw.Scale) confine to it. An unclipped surface returns img
// unchanged; an empty clip returns a zero-bounds image so every op no-ops.
func (s *CPUSurface) dst() *image.RGBA {
	if s.clip == s.img.Bounds() {
		return s.img
	}
	if s.clip.Empty() {
		return &image.RGBA{}
	}
	return s.img.SubImage(s.clip).(*image.RGBA)
}

// SubSurface returns a view clipped to r (intersected with the current clip),
// sharing this surface's backing pixels and coordinate system.
func (s *CPUSurface) SubSurface(r image.Rectangle) Surface {
	return &CPUSurface{img: s.img, clip: s.clip.Intersect(r)}
}

func (s *CPUSurface) FillRect(r image.Rectangle, c color.Color) {
	draw.Draw(s.img, r.Intersect(s.clip), image.NewUniform(Premultiply(c)), image.Point{}, draw.Over)
}

// Clear zeroes the clip region in place. draw.Src (not Over) so the region ends
// up fully transparent rather than composited with what was already there.
func (s *CPUSurface) Clear() {
	draw.Draw(s.img, s.clip, image.Transparent, image.Point{}, draw.Src)
}

func (s *CPUSurface) Fill(p *Path, c color.Color) {
	// Rasterize only where the path can actually land — its own bounds, clipped.
	// Sizing the rasterizer to the whole surface instead costs a full-surface
	// float32 buffer AND a full-surface alpha mask on every fill, so a handful
	// of small shapes per frame ran to tens of megabytes a frame.
	box := p.Bounds().Intersect(s.clip)
	if box.Empty() {
		return
	}
	// Path coordinates are global, the rasterizer's are box-local; ras.Draw maps
	// the rasterizer's origin onto box.Min, putting the shape back where it
	// belongs. Everything outside box is clipped by the rasterizer itself, which
	// is exactly the clip the old full-size mask enforced by hand.
	ox, oy := float32(box.Min.X), float32(box.Min.Y)
	ras := s.scratch(box.Dx(), box.Dy())
	tracePath(ras, p, ox, oy)
	ras.Draw(s.img, box, image.NewUniform(Premultiply(c)), image.Point{})
}

func (s *CPUSurface) DrawImageRect(src image.Image, dst image.Rectangle) {
	xdraw.CatmullRom.Scale(s.dst(), dst, src, src.Bounds(), xdraw.Over, nil)
}

func (s *CPUSurface) DrawSurfaceScaled(src Surface, dst image.Rectangle) {
	cs, ok := src.(*CPUSurface)
	if !ok {
		return
	}
	xdraw.CatmullRom.Scale(s.dst(), dst, cs.img, cs.img.Bounds(), xdraw.Over, nil)
}

func (s *CPUSurface) DrawImageRectTinted(src image.Image, dst image.Rectangle, tint color.Color) {
	xdraw.CatmullRom.Scale(s.dst(), dst, tintImage(src, tint), src.Bounds(), xdraw.Over, nil)
}

// tintImage returns a premultiplied copy of src with every pixel multiplied by
// tint, mirroring the ebiten backend's ColorScale on the icon path (a white
// glyph becomes the tint colour). The multiplier is the PREMULTIPLIED tint, so
// a translucent tint scales chroma and coverage together and the product stays
// a valid premultiplied pixel.
func tintImage(src image.Image, tint color.Color) *image.RGBA {
	b := src.Bounds()
	out := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	tc := Premultiply(tint)
	fr, fg, fb, fa := float64(tc.R)/255, float64(tc.G)/255, float64(tc.B)/255, float64(tc.A)/255
	// Fast path: *image.RGBA is already premultiplied 8-bit, so scale Pix directly.
	if rgba, ok := src.(*image.RGBA); ok {
		for y := 0; y < b.Dy(); y++ {
			row := rgba.Pix[rgba.PixOffset(b.Min.X, b.Min.Y+y):]
			o := out.Pix[y*out.Stride:]
			for x := 0; x < b.Dx()*4; x += 4 {
				o[x] = uint8(float64(row[x]) * fr)
				o[x+1] = uint8(float64(row[x+1]) * fg)
				o[x+2] = uint8(float64(row[x+2]) * fb)
				o[x+3] = uint8(float64(row[x+3]) * fa)
			}
		}
		return out
	}
	// NRGBA is straight alpha: premultiply as we scale.
	if nrgba, ok := src.(*image.NRGBA); ok {
		for y := 0; y < b.Dy(); y++ {
			row := nrgba.Pix[nrgba.PixOffset(b.Min.X, b.Min.Y+y):]
			o := out.Pix[y*out.Stride:]
			for x := 0; x < b.Dx()*4; x += 4 {
				// Same arithmetic as color.NRGBA.RGBA, then >>8, so the result
				// matches the generic path bit for bit.
				a := uint32(row[x+3]) * 0x101
				pr := (uint32(row[x]) * 0x101 * a / 0xffff) >> 8
				pg := (uint32(row[x+1]) * 0x101 * a / 0xffff) >> 8
				pb := (uint32(row[x+2]) * 0x101 * a / 0xffff) >> 8
				o[x] = uint8(float64(pr) * fr)
				o[x+1] = uint8(float64(pg) * fg)
				o[x+2] = uint8(float64(pb) * fb)
				o[x+3] = uint8(float64(a>>8) * fa)
			}
		}
		return out
	}
	for y := 0; y < b.Dy(); y++ {
		for x := 0; x < b.Dx(); x++ {
			// src.RGBA() is premultiplied 16-bit; scale by the tint fraction and
			// store back as premultiplied 8-bit (image.RGBA's model).
			sr, sg, sb, sa := src.At(b.Min.X+x, b.Min.Y+y).RGBA()
			out.SetRGBA(x, y, color.RGBA{
				R: uint8(float64(sr>>8) * fr),
				G: uint8(float64(sg>>8) * fg),
				B: uint8(float64(sb>>8) * fb),
				A: uint8(float64(sa>>8) * fa),
			})
		}
	}
	return out
}

func (s *CPUSurface) NewLayer(w, h int) Surface { return NewCPUSurface(w, h) }

// Release is a no-op: a CPU layer is a plain Go image with nothing to free
// explicitly. It lets canvas.ReleaseLayer treat both backends uniformly.
func (s *CPUSurface) Release() {}

// OwnsLayer reports whether src is a CPU surface, the only source the CPU
// blits composite (see LayerOwner).
func (s *CPUSurface) OwnsLayer(src Surface) bool {
	_, ok := src.(*CPUSurface)
	return ok
}

func (s *CPUSurface) DrawSurface(src Surface, at image.Point) {
	cs, ok := src.(*CPUSurface)
	if !ok {
		return
	}
	b := cs.img.Bounds()
	dst := image.Rect(at.X, at.Y, at.X+b.Dx(), at.Y+b.Dy()).Intersect(s.clip)
	draw.Draw(s.img, dst, cs.img, b.Min.Add(dst.Min.Sub(image.Pt(at.X, at.Y))), draw.Over)
}

func (s *CPUSurface) DrawSurfaceAlpha(src Surface, at image.Point, alpha float64) {
	if alpha >= 1 {
		s.DrawSurface(src, at)
		return
	}
	cs, ok := src.(*CPUSurface)
	if !ok || alpha <= 0 {
		return
	}
	b := cs.img.Bounds()
	dst := image.Rect(at.X, at.Y, at.X+b.Dx(), at.Y+b.Dy()).Intersect(s.clip)
	// A uniform alpha mask scales the whole source's coverage; sp keeps the
	// source sampled at the same offset the clipped dst starts at.
	sp := b.Min.Add(dst.Min.Sub(image.Pt(at.X, at.Y)))
	mask := image.NewUniform(color.Alpha{A: uint8(alpha*255 + 0.5)})
	draw.DrawMask(s.img, dst, cs.img, sp, mask, image.Point{}, draw.Over)
}

// DrawSurfaceClipped composites src onto this surface at `at`, keeping only the
// pixels the clip path covers. The path (in this surface's global coordinates)
// is rasterised into an AA coverage mask; the source is blitted through it, so
// rounded corners come out smooth, not stair-stepped.
func (s *CPUSurface) DrawSurfaceClipped(src Surface, at image.Point, clip *Path) {
	cs, ok := src.(*CPUSurface)
	if !ok || clip == nil {
		return
	}
	b := cs.img.Bounds()
	region := image.Rect(at.X, at.Y, at.X+b.Dx(), at.Y+b.Dy()).Intersect(s.clip)
	if region.Empty() {
		return
	}
	// Rasterise only region: the mask is region-sized and box-local, so a small
	// clipped blit no longer allocates a full-surface rasteriser and mask.
	ras := s.scratch(region.Dx(), region.Dy())
	tracePath(ras, clip, float32(region.Min.X), float32(region.Min.Y))
	mask := image.NewAlpha(image.Rect(0, 0, region.Dx(), region.Dy()))
	ras.Draw(mask, mask.Bounds(), image.Opaque, image.Point{})
	sp := b.Min.Add(region.Min.Sub(image.Pt(at.X, at.Y)))
	draw.DrawMask(s.img, region, cs.img, sp, mask, image.Point{}, draw.Over)
}

// DrawText draws str with its baseline origin at dot in face, in colour c. The
// face must be a canvas CPU face (NewCPUFace / NewUIFace / …); a foreign face is
// a no-op. Pure-Go via the go-text engine, so this path stays cgo-free.
func (s *CPUSurface) DrawText(str string, face Face, dot image.Point, c color.Color) {
	if df, ok := face.(*DualFace); ok {
		face = df.CPU
	}
	cf, ok := face.(*goTextFace)
	if !ok || str == "" {
		return
	}
	cf.drawString(s.img, s.clip, SingleLine(str), dot.X, dot.Y, c)
}
