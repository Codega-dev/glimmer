package canvas

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"math"
)

// This file turns recorded pdfOps into PDF content streams: flipped,
// scaled coordinates, grouped clip/alpha runs, shaped text with TJ
// kerning, and JPEG images (with soft masks when they carry alpha).

// serializePage renders one sheet's ops into a pdfPage. Text runs shape
// through the document fonts (interning glyphs); images JPEG-encode now.
func (s *pdfSerializer) serializePage(p *PDFSurface) *pdfPage {
	out := &pdfPage{fontObjs: map[int]string{}}
	var buf bytes.Buffer
	buf.WriteString("1 J 1 j\n") // round caps/joins, like the raster strokes
	ops := *p.ops
	runStart := 0
	flush := func(upto int) {
		if upto <= runStart {
			return
		}
		s.emitRun(&buf, out, ops[runStart:upto])
		runStart = upto
	}
	for i := 1; i <= len(ops); i++ {
		if i == len(ops) || !sameRun(ops[i-1], ops[i]) {
			flush(i)
		}
	}
	out.content = buf.Bytes()
	return out
}

// sameRun reports whether two consecutive ops share one graphics-state
// run: identical clip stacks and equal effective alpha.
func sameRun(a, b pdfOp) bool {
	if math.Abs(a.alpha-b.alpha) > 1e-9 || a.col.A != b.col.A {
		return false
	}
	if len(a.clips) != len(b.clips) {
		return false
	}
	for i := range a.clips {
		if !sameAtom(a.clips[i], b.clips[i]) {
			return false
		}
	}
	return true
}

func sameAtom(a, b pdfClipAtom) bool {
	if (a.path == nil) != (b.path == nil) {
		return false
	}
	if a.path == nil {
		return a.rect == b.rect
	}
	if len(a.path) != len(b.path) {
		return false
	}
	for i := range a.path {
		if a.path[i] != b.path[i] {
			return false
		}
	}
	return true
}

// emitRun wraps ops in one q…Q with the shared clips and alpha state.
func (s *pdfSerializer) emitRun(buf *bytes.Buffer, out *pdfPage, ops []pdfOp) {
	alpha := s.effAlpha(ops[0])
	buf.WriteString("q\n")
	for _, c := range ops[0].clips {
		s.emitClip(buf, c)
	}
	if alpha < 1 {
		name := s.alphaName(out, alpha)
		fmt.Fprintf(buf, "/%s gs\n", name)
	}
	for _, op := range ops {
		s.emitOp(buf, out, op, alpha)
	}
	buf.WriteString("Q\n")
}

// effAlpha combines the op's uniform multiplier with its color's own
// alpha, rounded for ExtGState dedup.
func (s *pdfSerializer) effAlpha(op pdfOp) float64 {
	a := op.alpha * float64(op.col.A) / 255
	a = math.Round(a*1000) / 1000
	if a > 1 {
		a = 1
	}
	return a
}

func (s *pdfSerializer) alphaName(out *pdfPage, a float64) string {
	for _, v := range out.alphas {
		if v == a {
			return alphaName(v)
		}
	}
	out.alphas = append(out.alphas, a)
	return alphaName(a)
}

func (s *pdfSerializer) emitClip(buf *bytes.Buffer, c pdfClipAtom) {
	if c.path == nil {
		r := c.rect
		fmt.Fprintf(buf, "%s %s %s %s re W n\n",
			pdfNum(s.X(float64(r.Min.X))), pdfNum(s.Y(float64(r.Max.Y))),
			pdfNum(float64(r.Dx())*s.k), pdfNum(float64(r.Dy())*s.k))
		return
	}
	s.emitSegs(buf, c.path)
	buf.WriteString("W n\n")
}

func (s *pdfSerializer) emitOp(buf *bytes.Buffer, out *pdfPage, op pdfOp, alpha float64) {
	switch op.kind {
	case opRectFill:
		s.emitColor(buf, op.col)
		r := op.rect
		fmt.Fprintf(buf, "%s %s %s %s re f\n",
			pdfNum(s.X(float64(r.Min.X))), pdfNum(s.Y(float64(r.Max.Y))),
			pdfNum(float64(r.Dx())*s.k), pdfNum(float64(r.Dy())*s.k))
	case opPathFill:
		s.emitColor(buf, op.col)
		s.emitSegs(buf, op.path)
		buf.WriteString("f\n")
	case opPathStroke:
		s.emitColorStroke(buf, op.col)
		fmt.Fprintf(buf, "%s w\n", pdfNum(op.width*s.k))
		s.emitSegs(buf, op.path)
		buf.WriteString("S\n")
	case opText:
		s.emitText(buf, out, op, alpha)
	case opImage:
		s.emitImage(buf, out, op)
	}
}

func (s *pdfSerializer) emitColor(buf *bytes.Buffer, c color.RGBA) {
	fmt.Fprintf(buf, "%s %s %s rg\n", pdfNum(float64(c.R)/255), pdfNum(float64(c.G)/255), pdfNum(float64(c.B)/255))
}

func (s *pdfSerializer) emitColorStroke(buf *bytes.Buffer, c color.RGBA) {
	fmt.Fprintf(buf, "%s %s %s RG\n", pdfNum(float64(c.R)/255), pdfNum(float64(c.G)/255), pdfNum(float64(c.B)/255))
}

// emitSegs writes path segments flipped into user space, converting
// quadratics to cubics. Tracks the current point for the conversion.
func (s *pdfSerializer) emitSegs(buf *bytes.Buffer, segs []pdfSeg) {
	var cx, cy float64
	var sx, sy float64 // subpath start
	pt := func(x, y float32) (float64, float64) { return s.X(float64(x)), s.Y(float64(y)) }
	for _, sg := range segs {
		switch sg.op {
		case OpMove:
			cx, cy = pt(sg.pts[0], sg.pts[1])
			sx, sy = cx, cy
			fmt.Fprintf(buf, "%s %s m\n", pdfNum(cx), pdfNum(cy))
		case OpLine:
			cx, cy = pt(sg.pts[0], sg.pts[1])
			fmt.Fprintf(buf, "%s %s l\n", pdfNum(cx), pdfNum(cy))
		case OpQuad:
			qx, qy := pt(sg.pts[0], sg.pts[1])
			ex, ey := pt(sg.pts[2], sg.pts[3])
			c1x, c1y := cx+(qx-cx)*2/3, cy+(qy-cy)*2/3
			c2x, c2y := ex+(qx-ex)*2/3, ey+(qy-ey)*2/3
			fmt.Fprintf(buf, "%s %s %s %s %s %s c\n",
				pdfNum(c1x), pdfNum(c1y), pdfNum(c2x), pdfNum(c2y), pdfNum(ex), pdfNum(ey))
			cx, cy = ex, ey
		case OpCube:
			x1, y1 := pt(sg.pts[0], sg.pts[1])
			x2, y2 := pt(sg.pts[2], sg.pts[3])
			ex, ey := pt(sg.pts[4], sg.pts[5])
			fmt.Fprintf(buf, "%s %s %s %s %s %s c\n",
				pdfNum(x1), pdfNum(y1), pdfNum(x2), pdfNum(y2), pdfNum(ex), pdfNum(ey))
			cx, cy = ex, ey
		case OpClose:
			buf.WriteString("h\n")
			cx, cy = sx, sy
		}
	}
}

// emitText shapes op.text and writes one BT…ET block with TJ kerning.
// Bold faces (weight ≥ 600) paint fill + thin stroke (rendering mode 2),
// the standard artificial-bold treatment over a regular embedded cut.
// Oblique faces (faux italic over upright bytes) set a skewed text matrix
// (x slants by ObliqueSkew per unit of height), the vector analogue of
// the raster shear — advances come from the un-sheared shaper on every
// backend, so vector glyphs sit exactly where pixels would.
func (s *pdfSerializer) emitText(buf *bytes.Buffer, out *pdfPage, op pdfOp, alpha float64) {
	font := s.doc.fontFor(op.face)
	glyphs := font.shape(op.face, op.text)
	if len(glyphs) == 0 {
		return
	}
	fi := fontIndex(s.doc, font)
	name, ok := out.fontObjs[fi]
	if !ok {
		name = fmt.Sprintf("F%d", fi+1)
		out.fontObjs[fi] = name
	}
	sizePt := op.face.sizePx * float64(op.textScale) * s.k
	x := s.X(float64(op.at.X)) + glyphs[0].xOffEm*op.face.sizePx*float64(op.textScale)*s.k
	y := s.Y(float64(op.at.Y))
	buf.WriteString("BT\n")
	fmt.Fprintf(buf, "/%s %s Tf\n", name, pdfNum(sizePt))
	if op.face.weight >= 600 {
		fmt.Fprintf(buf, "2 Tr %s w\n", pdfNum(0.03*sizePt))
		s.emitColorStroke(buf, op.col)
	}
	s.emitColor(buf, op.col)
	if op.face.oblique {
		fmt.Fprintf(buf, "1 0 %s 1 %s %s Tm\n", pdfNum(ObliqueSkew), pdfNum(x), pdfNum(y))
	} else {
		fmt.Fprintf(buf, "%s %s Td\n", pdfNum(x), pdfNum(y))
	}
	s.emitTJ(buf, font, glyphs)
	buf.WriteString("ET\n")
}

// emitTJ writes the positioned glyphs as TJ kerned runs, folding
// negligible adjustments into continuous hex strings.
func (s *pdfSerializer) emitTJ(buf *bytes.Buffer, font *pdfFont, glyphs []pdfShapedGlyph) {
	var chunk bytes.Buffer
	flush := func(kern float64, last bool) {
		if chunk.Len() > 0 {
			fmt.Fprintf(buf, "(<%s>) ", chunk.String())
			chunk.Reset()
		}
		if !last {
			fmt.Fprintf(buf, "%s ", pdfNum(kern))
		}
	}
	for i, g := range glyphs {
		fmt.Fprintf(&chunk, "%04X", g.cid)
		last := i == len(glyphs)-1
		var kern float64
		if !last {
			n := glyphs[i+1]
			kern = (font.widthEm(gidOf(font, g)) - g.xAdvEm - (n.xOffEm - g.xOffEm)) * 1000
		}
		if last || kern >= 1 || kern <= -1 {
			flush(kern, last)
		}
	}
	if chunk.Len() > 0 {
		fmt.Fprintf(buf, "(<%s>) ", chunk.String())
	}
	buf.WriteString("TJ\n")
}

// gidOf recovers the glyph ID behind a shaped glyph's CID.
func gidOf(font *pdfFont, g pdfShapedGlyph) uint32 {
	if int(g.cid) < len(font.order) {
		return font.order[g.cid]
	}
	return 0
}

// emitImage JPEG-encodes the image now (with a soft-mask stream when it
// carries alpha) and paints it into the flipped dst rect.
func (s *pdfSerializer) emitImage(buf *bytes.Buffer, out *pdfPage, op pdfOp) {
	var jpg bytes.Buffer
	if err := jpeg.Encode(&jpg, op.img, &jpeg.Options{Quality: 85}); err != nil {
		return
	}
	idx := len(out.images)
	out.images = append(out.images, jpg.Bytes())
	out.bounds = append(out.bounds, op.img.Bounds())
	var mask []byte
	if imageHasAlpha(op.img) {
		var m bytes.Buffer
		if err := jpeg.Encode(&m, alphaGray(op.img), &jpeg.Options{Quality: 85}); err == nil {
			mask = m.Bytes()
		}
	}
	out.masks = append(out.masks, mask)
	r := op.rect
	fmt.Fprintf(buf, "q %s 0 0 %s %s %s cm /Im%d Do Q\n",
		pdfNum(float64(r.Dx())*s.k), pdfNum(float64(r.Dy())*s.k),
		pdfNum(s.X(float64(r.Min.X))), pdfNum(s.Y(float64(r.Max.Y))), idx)
}

// fontIndex returns the document index of font.
func fontIndex(d *PDFDocument, font *pdfFont) int {
	for i, f := range d.fonts {
		if f == font {
			return i
		}
	}
	return -1
}

// imageHasAlpha reports whether any pixel is non-opaque.
func imageHasAlpha(img image.Image) bool {
	b := img.Bounds()
	// Sample sparsely: alpha is almost always uniform across icons.
	for y := b.Min.Y; y < b.Max.Y; y += 4 {
		for x := b.Min.X; x < b.Max.X; x += 4 {
			_, _, _, a := img.At(x, y).RGBA()
			if a != 0xffff {
				return true
			}
		}
	}
	return false
}

// alphaGray flattens an image's alpha channel into a gray image for the
// PDF soft mask.
func alphaGray(img image.Image) *image.Gray {
	b := img.Bounds()
	out := image.NewGray(image.Rect(0, 0, b.Dx(), b.Dy()))
	for y := 0; y < b.Dy(); y++ {
		for x := 0; x < b.Dx(); x++ {
			_, _, _, a := img.At(b.Min.X+x, b.Min.Y+y).RGBA()
			out.SetGray(x, y, color.Gray{Y: uint8(a >> 8)})
		}
	}
	return out
}
