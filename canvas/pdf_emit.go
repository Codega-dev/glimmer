package canvas

import (
	"bytes"
	"compress/zlib"
	"fmt"
	"image/color"
	"io"
	"math"
	"sync"
)

// This file turns recorded pdfOps into PDF content streams: flipped,
// scaled coordinates, grouped clip/alpha runs, shaped text with TJ
// kerning, and references to the document's images.

// serializePage renders one sheet's ops into a pdfPage. Text runs shape
// through the document fonts (interning glyphs), images encode into the
// document's image list, and annotations are filed beside the content.
func (s *pdfSerializer) serializePage(p *PDFSurface, page int) *pdfPage {
	out := &pdfPage{fontObjs: map[int]string{}, imageObjs: map[int]bool{}}
	var buf bytes.Buffer
	buf.WriteString("1 J 1 j\n") // round caps/joins, like the raster strokes
	var ops []pdfOp
	for _, op := range *p.ops {
		if op.kind.annotates() {
			s.annotate(out, page, op)
			continue
		}
		ops = append(ops, op)
	}
	runStart := 0
	for i := 1; i <= len(ops); i++ {
		if i == len(ops) || !sameRun(ops[i-1], ops[i]) {
			s.emitRun(&buf, out, ops[runStart:i])
			runStart = i
		}
	}
	out.content = deflate(buf.Bytes())
	return out
}

// deflater is a reusable zlib writer: its tables are far larger than a page's
// content, and a document has a stream per page.
var deflater = sync.Pool{New: func() any { return zlib.NewWriter(io.Discard) }}

// deflate compresses a stream for /FlateDecode.
func deflate(data []byte) []byte {
	var b bytes.Buffer
	w := deflater.Get().(*zlib.Writer)
	defer deflater.Put(w)
	w.Reset(&b)
	_, _ = w.Write(data) // a bytes.Buffer never fails
	_ = w.Close()
	return b.Bytes()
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
		s.emitOp(buf, out, op)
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

func (s *pdfSerializer) emitOp(buf *bytes.Buffer, out *pdfPage, op pdfOp) {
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
		s.emitText(buf, out, op)
	case opImage:
		s.emitImage(buf, out, op)
	}
}

func (s *pdfSerializer) emitColor(buf *bytes.Buffer, c color.RGBA) {
	fmt.Fprintf(buf, "%s %s %s rg\n", pdfFine(float64(c.R)/255), pdfFine(float64(c.G)/255), pdfFine(float64(c.B)/255))
}

func (s *pdfSerializer) emitColorStroke(buf *bytes.Buffer, c color.RGBA) {
	fmt.Fprintf(buf, "%s %s %s RG\n", pdfFine(float64(c.R)/255), pdfFine(float64(c.G)/255), pdfFine(float64(c.B)/255))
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

// emitText shapes op.text and writes one BT…ET block. The font is the cut of
// the face's own weight, so bold is the typeface's bold. Oblique faces (faux
// italic over upright bytes) set a skewed text matrix (x slants by ObliqueSkew
// per unit of height), the vector analogue of the raster shear — advances come
// from the un-sheared shaper on every backend, so vector glyphs sit exactly
// where pixels would. A line the fallback font has a part in writes one block
// per font; a glyph narrowed to a cell sets the horizontal scale (Tz).
func (s *pdfSerializer) emitText(buf *bytes.Buffer, out *pdfPage, op pdfOp) {
	for i, show := range s.doc.shapeText(op.face, op.text) {
		if i == 0 {
			s.emitColor(buf, op.col)
		}
		s.emitShow(buf, out, op, show)
	}
}

// emitShow writes the BT…ET block of one show of op's line.
func (s *pdfSerializer) emitShow(buf *bytes.Buffer, out *pdfPage, op pdfOp, show pdfTextShow) {
	fi := fontIndex(s.doc, show.font)
	name, ok := out.fontObjs[fi]
	if !ok {
		name = fmt.Sprintf("F%d", fi+1)
		out.fontObjs[fi] = name
	}
	sizePt := op.face.sizePx * float64(op.textScale) * s.k
	x := s.X(op.atX) + show.glyphs[0].xEm*sizePt
	y := s.Y(op.atY)
	fmt.Fprintf(buf, "BT\n/%s %s Tf\n", name, pdfFine(sizePt))
	if show.squeeze != 1 {
		fmt.Fprintf(buf, "%s Tz\n", pdfFine(show.squeeze*100))
	}
	if show.face.oblique {
		fmt.Fprintf(buf, "1 0 %s 1 %s %s Tm\n", pdfFine(ObliqueSkew), pdfNum(x), pdfNum(y))
	} else {
		fmt.Fprintf(buf, "%s %s Td\n", pdfNum(x), pdfNum(y))
	}
	show.font.showText(buf, show.glyphs, show.squeeze)
	if show.squeeze != 1 {
		buf.WriteString("100 Tz\n")
	}
	buf.WriteString("ET\n")
}

// emitImage paints the op's image into the flipped dst rect.
func (s *pdfSerializer) emitImage(buf *bytes.Buffer, out *pdfPage, op pdfOp) {
	idx, ok := s.doc.imageIndex(op.img)
	if !ok {
		return
	}
	out.imageObjs[idx] = true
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
