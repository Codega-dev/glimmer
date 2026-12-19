package canvas

import (
	"bytes"
	"encoding/binary"
	"math"

	"github.com/go-text/typesetting/font"
	fot "github.com/go-text/typesetting/font/opentype"
)

// This file cuts the font a PDF embeds: a static TrueType file holding only
// the glyphs the document shows, each outline read from the variable source
// at the weight and slant the text was drawn with. A PDF reader applies no
// variation axes, so embedding the source itself would show every weight as
// its default cut; a cut per weight gives real bold and a file of a few
// kilobytes instead of the whole family.
//
// The outlines come from the same go-text face the raster backends fill, so a
// printed glyph and a painted one are the same shape.

// fontGID converts a recorded glyph id to the shaper's type.
func fontGID(gid uint32) font.GID { return font.GID(gid) }

// ttPoint is one point of a TrueType contour in font units.
type ttPoint struct {
	x, y int16
	on   bool
}

// ttGlyph is one glyph of a cut: its contours and horizontal advance.
type ttGlyph struct {
	contours [][]ttPoint
	advance  uint16
}

// ttBox is the box around every point of a font, in font units.
type ttBox struct{ x0, y0, x1, y1 int }

// cutFont builds the static TrueType file for gids, in order, and the box
// around its glyphs: the glyph at index i of the file is gids[i], so a content
// stream's CID is the file's glyph id.
//
// **Requires:** gids[0] is the .notdef glyph, as every TrueType file starts
// with it, and there are no more than ttMaxGlyphs.
func (s *gtSource) cutFont(gids []uint32, weight int, slant float32) ([]byte, ttBox) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.face.SetVariations(s.variations(weight, slant))
	glyphs := make([]ttGlyph, len(gids))
	for i, gid := range gids {
		adv := math.Round(float64(s.face.HorizontalAdvance(fontGID(gid))))
		g := ttGlyph{advance: uint16(max(0, min(math.MaxUint16, adv)))}
		if data, ok := s.face.GlyphData(fontGID(gid)).(font.GlyphOutline); ok {
			g.contours = ttContours(data.Segments)
		}
		glyphs[i] = g
	}
	return writeTrueType(glyphs, s)
}

// variations is the axis setting of one cut of the source, shared by shaping
// and cutting so both read the same instance.
func (s *gtSource) variations(weight int, slant float32) []font.Variation {
	vars := []font.Variation{{Tag: wghtTag, Value: float32(weight)}}
	if slant != 0 {
		vars = append(vars, font.Variation{Tag: slntTag, Value: slant})
	}
	return vars
}

// ttContours turns outline segments into TrueType contours. A cubic (a CFF
// source) becomes four quadratics, which stays within a font unit or two at
// text sizes.
func ttContours(segs []fot.Segment) [][]ttPoint {
	var out [][]ttPoint
	var cur []ttPoint
	var pen fot.SegmentPoint
	unit := func(v float32) int16 {
		return int16(max(math.MinInt16, min(math.MaxInt16, math.Round(float64(v)))))
	}
	pt := func(p fot.SegmentPoint, on bool) ttPoint { return ttPoint{x: unit(p.X), y: unit(p.Y), on: on} }
	closeContour := func() {
		// A contour closes by itself; the source repeats its first point.
		if n := len(cur); n > 1 && cur[n-1] == cur[0] {
			cur = cur[:n-1]
		}
		if len(cur) > 1 {
			out = append(out, cur)
		}
		cur = nil
	}
	for _, sg := range segs {
		switch sg.Op {
		case fot.SegmentOpMoveTo:
			closeContour()
			cur = append(cur, pt(sg.Args[0], true))
			pen = sg.Args[0]
		case fot.SegmentOpLineTo:
			cur = append(cur, pt(sg.Args[0], true))
			pen = sg.Args[0]
		case fot.SegmentOpQuadTo:
			cur = append(cur, pt(sg.Args[0], false), pt(sg.Args[1], true))
			pen = sg.Args[1]
		case fot.SegmentOpCubeTo:
			const steps = 4
			at := func(t float32) (p, d fot.SegmentPoint) {
				u := 1 - t
				a, b, c, e := pen, sg.Args[0], sg.Args[1], sg.Args[2]
				p.X = u*u*u*a.X + 3*u*u*t*b.X + 3*u*t*t*c.X + t*t*t*e.X
				p.Y = u*u*u*a.Y + 3*u*u*t*b.Y + 3*u*t*t*c.Y + t*t*t*e.Y
				d.X = 3*u*u*(b.X-a.X) + 6*u*t*(c.X-b.X) + 3*t*t*(e.X-c.X)
				d.Y = 3*u*u*(b.Y-a.Y) + 6*u*t*(c.Y-b.Y) + 3*t*t*(e.Y-c.Y)
				return p, d
			}
			from, df := at(0)
			for i := 1; i <= steps; i++ {
				to, dt := at(float32(i) / steps)
				const h = float32(1) / steps / 4
				ctrl := fot.SegmentPoint{X: (from.X+to.X)/2 + (df.X-dt.X)*h, Y: (from.Y+to.Y)/2 + (df.Y-dt.Y)*h}
				cur = append(cur, pt(ctrl, false), pt(to, true))
				from, df = to, dt
			}
			pen = sg.Args[2]
		}
	}
	closeContour()
	return out
}

// What a TrueType file can count: glyphs in a font and points in a glyph.
const (
	ttMaxGlyphs = math.MaxUint16
	ttMaxPoints = math.MaxUint16
)

// Simple-glyph flag bits of the glyf table.
const (
	ttOnCurve = 1 << 0
	ttOverlap = 1 << 6 // variable sources draw overlapping contours
)

// writeTrueType assembles the tables a PDF's CIDFontType2 needs: glyf, head,
// hhea, hmtx, loca and maxp. A cmap would go unused, since a content stream
// names glyphs by id, and there are no hints to need the rest. A glyph with
// more points than the format can count is left empty.
func writeTrueType(glyphs []ttGlyph, s *gtSource) ([]byte, ttBox) {
	var glyf, loca, hmtx bytes.Buffer
	be := binary.BigEndian
	u16 := func(b *bytes.Buffer, v int) { _ = binary.Write(b, be, uint16(v)) }
	u32 := func(b *bytes.Buffer, v int) { _ = binary.Write(b, be, uint32(v)) }
	var fx0, fy0, fx1, fy1, maxPts, maxCont, maxAdv int
	u32(&loca, 0)
	for _, g := range glyphs {
		x0, y0, x1, y1, n := ttBounds(g.contours)
		if n > ttMaxPoints {
			x0, y0, x1, y1, n = 0, 0, 0, 0, 0
		}
		u16(&hmtx, int(g.advance))
		u16(&hmtx, x0)
		maxAdv = max(maxAdv, int(g.advance))
		if n > 0 {
			fx0, fy0, fx1, fy1 = min(fx0, x0), min(fy0, y0), max(fx1, x1), max(fy1, y1)
			maxPts, maxCont = max(maxPts, n), max(maxCont, len(g.contours))
			for _, v := range []int{len(g.contours), x0, y0, x1, y1} {
				u16(&glyf, v)
			}
			end := -1
			for _, c := range g.contours {
				end += len(c)
				u16(&glyf, end)
			}
			u16(&glyf, 0) // no instructions
			first := true
			for _, c := range g.contours {
				for _, p := range c {
					var f byte
					if p.on {
						f |= ttOnCurve
					}
					if first {
						f |= ttOverlap
						first = false
					}
					glyf.WriteByte(f)
				}
			}
			writeDeltas(&glyf, g.contours, func(p ttPoint) int { return int(p.x) })
			writeDeltas(&glyf, g.contours, func(p ttPoint) int { return int(p.y) })
			for glyf.Len()%4 != 0 {
				glyf.WriteByte(0)
			}
		}
		u32(&loca, glyf.Len())
	}

	var head, hhea, maxp bytes.Buffer
	u32(&head, 0x00010000) // version
	u32(&head, 0x00010000) // revision
	u32(&head, 0)          // checksum adjustment, patched below
	u32(&head, 0x5F0F3CF5) // magic
	u16(&head, 0x0003)     // baseline and left side bearing at zero
	u16(&head, int(s.upem))
	head.Write(make([]byte, 16)) // created, modified
	for _, v := range []int{fx0, fy0, fx1, fy1} {
		u16(&head, v)
	}
	for _, v := range []int{0, 6, 2, 1, 0} { // style, smallest ppem, direction, long loca, format
		u16(&head, v)
	}

	u32(&hhea, 0x00010000)
	for _, v := range []int{int(s.ascentU), -int(s.descentU), 0, maxAdv, 0, 0, fx1, 1, 0, 0, 0, 0, 0, 0, 0, len(glyphs)} {
		u16(&hhea, v)
	}

	u32(&maxp, 0x00010000)
	for _, v := range []int{len(glyphs), maxPts, maxCont, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0} {
		u16(&maxp, v)
	}

	return assembleSFNT([]sfntTable{
		{"glyf", glyf.Bytes()}, {"head", head.Bytes()}, {"hhea", hhea.Bytes()},
		{"hmtx", hmtx.Bytes()}, {"loca", loca.Bytes()}, {"maxp", maxp.Bytes()},
	}), ttBox{fx0, fy0, fx1, fy1}
}

// writeDeltas writes one axis of a glyph's points as full 16-bit deltas: the
// document stream is compressed, so the short forms would save little.
func writeDeltas(b *bytes.Buffer, contours [][]ttPoint, axis func(ttPoint) int) {
	prev := 0
	for _, c := range contours {
		for _, p := range c {
			_ = binary.Write(b, binary.BigEndian, int16(axis(p)-prev))
			prev = axis(p)
		}
	}
}

// ttBounds is the box around every point of a glyph and the point count.
func ttBounds(contours [][]ttPoint) (x0, y0, x1, y1, n int) {
	for _, c := range contours {
		for _, p := range c {
			x, y := int(p.x), int(p.y)
			if n == 0 {
				x0, y0, x1, y1 = x, y, x, y
			}
			x0, y0, x1, y1 = min(x0, x), min(y0, y), max(x1, x), max(y1, y)
			n++
		}
	}
	return x0, y0, x1, y1, n
}

// sfntTable is one named table of a font file.
type sfntTable struct {
	tag  string
	data []byte
}

// assembleSFNT writes the table directory and the tables, four-byte aligned,
// and patches the file checksum into head.
//
// **Requires:** tables are sorted by tag.
func assembleSFNT(tables []sfntTable) []byte {
	be := binary.BigEndian
	n := len(tables)
	entry := int(math.Floor(math.Log2(float64(n))))
	span := 16 << entry
	out := make([]byte, 12+16*n)
	be.PutUint32(out[0:], 0x00010000)
	be.PutUint16(out[4:], uint16(n))
	be.PutUint16(out[6:], uint16(span))
	be.PutUint16(out[8:], uint16(entry))
	be.PutUint16(out[10:], uint16(16*n-span))
	headAt := 0
	for i, t := range tables {
		rec := out[12+16*i:]
		copy(rec, t.tag)
		be.PutUint32(rec[4:], sfntChecksum(t.data))
		be.PutUint32(rec[8:], uint32(len(out)))
		be.PutUint32(rec[12:], uint32(len(t.data)))
		if t.tag == "head" {
			headAt = len(out)
		}
		out = append(out, t.data...)
		for len(out)%4 != 0 {
			out = append(out, 0)
		}
	}
	be.PutUint32(out[headAt+8:], 0xB1B0AFBA-sfntChecksum(out))
	return out
}

func sfntChecksum(b []byte) uint32 {
	var sum uint32
	for i := 0; i < len(b); i += 4 {
		var w [4]byte
		copy(w[:], b[i:])
		sum += binary.BigEndian.Uint32(w[:])
	}
	return sum
}
