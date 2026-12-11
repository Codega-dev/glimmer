package canvas

import (
	"image"
	"image/color"
)

// This file is the vector (PDF) Surface backend: instead of rasterising,
// PDFSurface records every draw as a resolution-independent op — rects,
// vector paths, positioned text runs, images — for the serializer in
// pdf_write.go. The same widget Draw code that paints the GPU and CPU
// backends feeds it, so vector output matches the screen by construction.
//
// Coordinates are recorded in device pixels, y-down, exactly like the CPU
// backend; the serializer flips into PDF user space. Clipping is a stack
// of atoms (rects from SubSurface, paths from DrawSurfaceClipped) carried
// per op, so replay (layers, alpha, scaling) stays exact without Form
// XObjects: a layer's ops are replayed into its parent with an affine
// transform, like stamping pixels but lossless.
//
// **invariant:** every op carries the clip stack in force when recorded;
// replay only ever appends atoms, never removes them.
// **invariant:** text records the shaped string, face, and baseline —
// glyph IDs and advances are resolved at write time from the same
// go-text shaper the raster backends draw with.

type pdfOpKind uint8

const (
	opRectFill pdfOpKind = iota
	opPathFill
	opPathStroke
	opText
	opImage
)

// pdfClipAtom is one clipping layer: an axis-aligned rect (SubSurface,
// viewport) or a vector path (rounded corners, gradient masks).
type pdfClipAtom struct {
	rect image.Rectangle
	path []pdfSeg // nil = rect atom
}

// pdfSeg is one recorded path segment with float32 operands.
type pdfSeg struct {
	op  Op
	pts [6]float32
}

// pdfOp is a single recorded draw.
type pdfOp struct {
	kind  pdfOpKind
	clips []pdfClipAtom
	alpha float64 // uniform multiplier, 1 = opaque
	col   color.RGBA
	rect  image.Rectangle // fill rect, image dst
	path  []pdfSeg        // path ops
	width float64         // stroke width, px
	// text:
	text string
	face *goTextFace
	at   image.Point // baseline origin, device px
	// textScale multiplies the face size (replay scaling; 1 when direct).
	textScale float32
	// image:
	img image.Image
}

// PDFSurface is a recording Surface for vector PDF output. Obtain one from
// PDFDocument.AddPage (a sheet) or NewLayer (an offscreen); draw with the
// ordinary widget calls, then serialize with PDFDocument.Write.
//
// **invariant:** a PDFSurface never rasterises — DrawText with a foreign
// (non-go-text) face is skipped, not approximated.
type PDFSurface struct {
	doc   *PDFDocument
	w, h  int
	clip  image.Rectangle // current view clip (whole surface for roots)
	ops   *[]pdfOp
	owned bool // true when ops is ours (root/layer); views share
}

// Bounds is the surface's drawable region: the whole sheet for a page,
// the narrowed clip for a SubSurface view.
func (s *PDFSurface) Bounds() image.Rectangle { return s.clip }

// SubSurface returns a view clipped to r, sharing this surface's op list
// and coordinate system.
func (s *PDFSurface) SubSurface(r image.Rectangle) Surface {
	return &PDFSurface{doc: s.doc, w: s.w, h: s.h, clip: s.clip.Intersect(r), ops: s.ops}
}

// FillRect records a filled rect, confined to the current clip.
func (s *PDFSurface) FillRect(r image.Rectangle, c color.Color) {
	r = r.Intersect(s.clip)
	if r.Empty() {
		return
	}
	s.add(pdfOp{kind: opRectFill, col: straightRGBA(c), rect: r})
}

// Clear resets a root/layer surface; views ignore it (their ops belong to
// the shared list — painters never clear a subview).
func (s *PDFSurface) Clear() {
	if s.owned {
		*s.ops = (*s.ops)[:0]
	}
}

// Fill records a filled path.
func (s *PDFSurface) Fill(p *Path, c color.Color) {
	if p == nil {
		return
	}
	s.add(pdfOp{kind: opPathFill, col: straightRGBA(c), path: replayPath(p)})
}

// Stroke records a path outline at width with round joins and caps,
// matching the raster backends.
func (s *PDFSurface) Stroke(p *Path, width float64, c color.Color) {
	if p == nil || width <= 0 {
		return
	}
	s.add(pdfOp{kind: opPathStroke, col: straightRGBA(c), path: replayPath(p), width: width})
}

// DrawImageRect records an image blit.
func (s *PDFSurface) DrawImageRect(src image.Image, dst image.Rectangle) {
	if src == nil || dst.Empty() {
		return
	}
	s.add(pdfOp{kind: opImage, img: src, rect: dst})
}

// DrawImageRectTinted records a tinted blit, resolving the tint now (a
// white/monochrome glyph recoloured per use, mirroring the raster icon
// path). The tint multiplier is premultiplied, so a translucent tint
// scales chroma and coverage together.
func (s *PDFSurface) DrawImageRectTinted(src image.Image, dst image.Rectangle, tint color.Color) {
	if src == nil || dst.Empty() {
		return
	}
	s.add(pdfOp{kind: opImage, img: pdfTint(src, tint), rect: dst})
}

// NewLayer returns an independent recording surface w×h in size.
func (s *PDFSurface) NewLayer(w, h int) Surface {
	ops := make([]pdfOp, 0)
	return &PDFSurface{doc: s.doc, w: w, h: h,
		clip: image.Rect(0, 0, w, h), ops: &ops, owned: true}
}

// DrawSurface replays src 1:1 with its top-left at `at`. A foreign backend
// is a no-op, mirroring the raster seam.
func (s *PDFSurface) DrawSurface(src Surface, at image.Point) {
	ps, ok := src.(*PDFSurface)
	if !ok {
		return
	}
	s.replay(ps, float64(at.X), float64(at.Y), 1, 1, 1, nil)
}

// DrawSurfaceAlpha is DrawSurface with a uniform opacity in [0,1].
func (s *PDFSurface) DrawSurfaceAlpha(src Surface, at image.Point, alpha float64) {
	ps, ok := src.(*PDFSurface)
	if !ok || alpha <= 0 {
		return
	}
	if alpha > 1 {
		alpha = 1
	}
	s.replay(ps, float64(at.X), float64(at.Y), 1, 1, alpha, nil)
}

// DrawSurfaceClipped replays src at `at`, confined to clip (a path in this
// surface's coordinates) — the rounded-corner seam.
func (s *PDFSurface) DrawSurfaceClipped(src Surface, at image.Point, clip *Path) {
	ps, ok := src.(*PDFSurface)
	if !ok || clip == nil {
		return
	}
	// The clip path is in this surface's space; replayed ops arrive already
	// offset, so the atom applies untranslated.
	atom := pdfClipAtom{path: replayPath(clip)}
	s.replay(ps, float64(at.X), float64(at.Y), 1, 1, 1, []pdfClipAtom{atom})
}

// DrawSurfaceScaled replays src scaled to fill dst with smooth filtering
// at write time. Text scales by the horizontal factor (uniform in
// practice); a non-uniform scale keeps positions exact and sizes
// approximate, documented at the call.
func (s *PDFSurface) DrawSurfaceScaled(src Surface, dst image.Rectangle) {
	ps, ok := src.(*PDFSurface)
	if !ok || dst.Empty() {
		return
	}
	sb := src.Bounds()
	sw, sh := sb.Dx(), sb.Dy()
	if sw <= 0 || sh <= 0 {
		return
	}
	sx := float64(dst.Dx()) / float64(sw)
	sy := float64(dst.Dy()) / float64(sh)
	s.replay(ps, float64(dst.Min.X)-float64(sb.Min.X)*sx, float64(dst.Min.Y)-float64(sb.Min.Y)*sy, sx, sy, 1, nil)
}

// NewFace returns the shared CPU face over the bundled family — metrics
// identical to every other backend — and registers its font key on the
// document for the serializer.
func (s *PDFSurface) NewFace(fam Family, sizePx float64, weight int, italic bool) Face {
	f := cpuFaceFor(fam, sizePx, weight, italic)
	s.doc.registerFace(f, bundledFontKey(fam, italic))
	return f
}

// DrawText records one line with its baseline origin at dot. The face must
// unwrap to a *goTextFace (bundled, DualFace CPU half, or host-registered
// CPU face); anything else is skipped — vector output cannot shape what
// it cannot read.
func (s *PDFSurface) DrawText(str string, face Face, dot image.Point, c color.Color) {
	if str == "" {
		return
	}
	if df, ok := face.(*DualFace); ok {
		face = df.CPU
	}
	gf, ok := face.(*goTextFace)
	if !ok {
		return
	}
	s.add(pdfOp{kind: opText, text: SingleLine(str), face: gf, at: dot, col: straightRGBA(c), textScale: 1})
}

// add appends op stamped with the current clip stack. A zero uniform
// alpha means opaque (the field's zero value): only DrawSurfaceAlpha sets
// anything else, and it rejects non-positive values.
func (s *PDFSurface) add(op pdfOp) {
	if op.alpha == 0 {
		op.alpha = 1
	}
	op.clips = append(op.clips, pdfClipAtom{rect: s.clip})
	*s.ops = append(*s.ops, op)
}

// replay appends src's ops transformed by (translate dx,dy; scale sx,sy),
// with uniform alpha multiplied in and extra clip atoms appended.
func (s *PDFSurface) replay(src *PDFSurface, dx, dy, sx, sy, alpha float64, extra []pdfClipAtom) {
	for _, op := range *src.ops {
		out := op
		out.alpha *= alpha
		out.clips = append(append([]pdfClipAtom(nil), op.clips...), extra...)
		for i := range out.clips {
			out.clips[i] = transformAtom(out.clips[i], dx, dy, sx, sy)
		}
		switch out.kind {
		case opRectFill, opImage:
			out.rect = transformRect(out.rect, dx, dy, sx, sy)
		case opPathFill, opPathStroke:
			out.path = transformSegs(out.path, dx, dy, sx, sy)
			out.width *= sx
		case opText:
			out.at = image.Point{
				X: int(float64(out.at.X)*sx + dx),
				Y: int(float64(out.at.Y)*sy + dy),
			}
			// Sizes scale with the replay; the serializer reads the
			// scaled size from the op (see pdfTextOp).
			out.textScale = float32(sx)
		}
		s.addReplayed(out)
	}
}

// addReplayed appends an already-transformed op, stamping the current clip.
func (s *PDFSurface) addReplayed(op pdfOp) {
	op.clips = append(op.clips, pdfClipAtom{rect: s.clip})
	*s.ops = append(*s.ops, op)
}

// replayPath flattens a Path into segments.
func replayPath(p *Path) []pdfSeg {
	var out []pdfSeg
	p.Each(func(op Op, pts []float32) {
		var s pdfSeg
		s.op = op
		copy(s.pts[:], pts)
		out = append(out, s)
	})
	return out
}

// replayPathTranslated flattens a Path with an affine applied.
func replayPathTranslated(p *Path, dx, dy, sx, sy float64) []pdfSeg {
	return transformSegs(replayPath(p), dx, dy, sx, sy)
}

func transformRect(r image.Rectangle, dx, dy, sx, sy float64) image.Rectangle {
	return image.Rect(
		int(float64(r.Min.X)*sx+dx), int(float64(r.Min.Y)*sy+dy),
		int(float64(r.Max.X)*sx+dx), int(float64(r.Max.Y)*sy+dy),
	)
}

func transformSegs(segs []pdfSeg, dx, dy, sx, sy float64) []pdfSeg {
	out := make([]pdfSeg, len(segs))
	for i, sg := range segs {
		out[i].op = sg.op
		for j := 0; j < 6; j += 2 {
			out[i].pts[j] = float32(float64(sg.pts[j])*sx + dx)
			out[i].pts[j+1] = float32(float64(sg.pts[j+1])*sy + dy)
		}
	}
	return out
}

func transformAtom(a pdfClipAtom, dx, dy, sx, sy float64) pdfClipAtom {
	if a.path != nil {
		a.path = transformSegs(a.path, dx, dy, sx, sy)
		return a
	}
	a.rect = transformRect(a.rect, dx, dy, sx, sy)
	return a
}

// straightRGBA converts any color to straight-alpha RGBA.
func straightRGBA(c color.Color) color.RGBA {
	if c == nil {
		return color.RGBA{}
	}
	if r, ok := c.(color.RGBA); ok {
		return r
	}
	rr, gg, bb, aa := c.RGBA()
	return color.RGBA{R: uint8(rr >> 8), G: uint8(gg >> 8), B: uint8(bb >> 8), A: uint8(aa >> 8)}
}

// pdfTint returns a copy of src with every pixel multiplied by tint,
// mirroring tintImage in cpu.go (the ebiten backend's ColorScale on the
// icon path). Kept separate so the CPU raster path stays untouched.
func pdfTint(src image.Image, tint color.Color) *image.RGBA {
	b := src.Bounds()
	out := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	tc := Premultiply(tint)
	fr, fg, fb, fa := float64(tc.R)/255, float64(tc.G)/255, float64(tc.B)/255, float64(tc.A)/255
	for y := 0; y < b.Dy(); y++ {
		for x := 0; x < b.Dx(); x++ {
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
