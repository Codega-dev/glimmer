package canvas

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"hash/fnv"
	"math"
	"strings"
	"unicode/utf16"
)

// This file bridges go-text shaping to PDF text showing. Each cut of a
// typeface a document uses (file, weight, slant) becomes one Identity-H Type0
// font holding the glyphs it shows; a shaped glyph's index in that cut is its
// 2-byte CID, with advances from the same shaper the raster backends draw
// with — so vector text sits exactly where pixels would.
//
// Custom host faces (non-bundled bytes) embed under a stable content-hashed
// name. Faces the backend cannot read (non-go-text) never reach here —
// PDFSurface.DrawText skips them.

// pdfFontKey identifies one typeface file: a stable name plus whether it is
// an italic file.
type pdfFontKey struct {
	name   string
	italic bool
}

// bundledFontKey resolves a bundled family to its file's name.
func bundledFontKey(fam Family, italic bool) pdfFontKey {
	return pdfFontKey{name: strings.TrimSuffix(familyFile(fam, italic), "-Variable.ttf"), italic: italic}
}

// customFontKey names a face no surface registered: the fallback face by its
// own name, and a host-provided one by content hash, so the same bytes map to
// one font object on every page and every run.
func customFontKey(f *goTextFace) pdfFontKey {
	if f.src.name != "" {
		return pdfFontKey{name: f.src.name, italic: f.italic && !f.oblique}
	}
	sum := sha256.Sum256(f.src.raw)
	return pdfFontKey{name: fmt.Sprintf("Custom-%x", sum[:8]), italic: f.italic}
}

// pdfCut is one embedded font of a document: a typeface file at one weight
// and slant.
type pdfCut struct {
	name   string
	weight int
	slant  float32
}

// pdfGlyphUse is a glyph and the text it stands for. A font draws several
// characters with one glyph (a hyphen and a no-break hyphen, every character
// it lacks), and each needs its own CID for the text to copy and search as it
// was written.
type pdfGlyphUse struct {
	gid  uint32
	text string
}

// pdfFont is one cut's glyph table: glyph ids in first-use order (the index
// is the CID; CID 0 is .notdef), their advances, and the runes behind each for
// ToUnicode.
//
// **invariant:** a CID stands for one glyph and one text.
type pdfFont struct {
	cut      pdfCut
	italic   bool
	src      *gtSource
	cids     map[pdfGlyphUse]uint16
	order    []uint32
	widths   []int    // cid → advance, 1/1000 em
	unicodes [][]rune // cid → the runes it stands for
}

func newPDFFont(cut pdfCut, italic bool, src *gtSource) *pdfFont {
	f := &pdfFont{cut: cut, italic: italic, src: src, cids: map[pdfGlyphUse]uint16{}}
	f.intern(0, nil)
	return f
}

// intern returns the CID of gid standing for runes, adding it on first sight.
// A font that holds all a file can count answers .notdef.
func (f *pdfFont) intern(gid uint32, runes []rune) uint16 {
	use := pdfGlyphUse{gid: gid, text: string(runes)}
	if cid, ok := f.cids[use]; ok {
		return cid
	}
	if len(f.order) >= ttMaxGlyphs {
		return 0
	}
	cid := uint16(len(f.order))
	f.cids[use] = cid
	f.order = append(f.order, gid)
	f.widths = append(f.widths, int(math.Round(f.src.advanceEm(gid, f.cut.weight, f.cut.slant)*1000)))
	f.unicodes = append(f.unicodes, append([]rune(nil), runes...))
	return cid
}

// resourceName is the PostScript name of the embedded subset: the six-letter
// tag PDF asks of a subset, then the face and its weight.
func (f *pdfFont) resourceName() string {
	h := fnv.New32a()
	for _, g := range f.order {
		h.Write([]byte{byte(g >> 8), byte(g)})
	}
	tag, v := make([]byte, 6), h.Sum32()
	for i := range tag {
		tag[i] = 'A' + byte(v%26)
		v /= 26
	}
	return fmt.Sprintf("%s+%s-%d", tag, f.cut.name, f.cut.weight)
}

// pdfShapedGlyph is one glyph ready for TJ emission: its CID and its pen
// position in em from the start of the run.
type pdfShapedGlyph struct {
	cid uint16
	xEm float64
}

// pdfTextShow is a stretch of a line that one font shows at one width. face is
// the face it was shaped with and squeeze the factor its glyphs are narrowed by.
// An emoji is a show of its own: its picture, and one glyph that stands for its
// characters and is not seen, so that they copy and search with the line.
type pdfTextShow struct {
	font    *pdfFont
	face    *goTextFace
	squeeze float64
	glyphs  []pdfShapedGlyph
	emoji   string
}

// shapeText maps s through the face's shaper, interning every glyph in the font
// of the face that draws it. A line the face covers is one show.
func (d *PDFDocument) shapeText(face *goTextFace, s string) []pdfTextShow {
	if face.sizePx <= 0 {
		return nil
	}
	glyphs := face.shapePDF(s)
	var out []pdfTextShow
	pen := 0.0
	for _, g := range glyphs {
		if g.emoji != "" {
			font := d.fontFor(face)
			out = append(out, pdfTextShow{font: font, face: face, squeeze: 1, emoji: g.emoji,
				glyphs: []pdfShapedGlyph{{cid: font.intern(face.src.spaceGlyph(), g.runes), xEm: pen / face.sizePx}}})
			pen += g.xAdv
			continue
		}
		if n := len(out); n == 0 || out[n-1].emoji != "" || out[n-1].face != g.face || out[n-1].squeeze != g.squeeze {
			out = append(out, pdfTextShow{font: d.fontFor(g.face), face: g.face, squeeze: g.squeeze})
		}
		show := &out[len(out)-1]
		show.glyphs = append(show.glyphs, pdfShapedGlyph{cid: show.font.intern(g.gid, g.runes), xEm: (pen + g.xOff) / face.sizePx})
		pen += g.xAdv
	}
	return out
}

// showText is the TJ array for glyphs: hex CID strings, with an adjustment
// wherever the pen a reader would reach from the (rounded) widths is off the
// shaped position by a thousandth of an em or more. The error never adds up,
// because each adjustment is measured from where the reader really is. squeeze
// is the horizontal scale in force, which narrows adjustments too.
func (f *pdfFont) showText(buf *bytes.Buffer, glyphs []pdfShapedGlyph, squeeze float64) {
	buf.WriteString("[<")
	at := int(math.Round(glyphs[0].xEm * 1000 / squeeze))
	for _, g := range glyphs {
		want := int(math.Round(g.xEm * 1000 / squeeze))
		if want != at {
			fmt.Fprintf(buf, "> %d <", at-want)
			at = want
		}
		fmt.Fprintf(buf, "%04X", g.cid)
		at += f.widths[g.cid]
	}
	buf.WriteString(">] TJ\n")
}

// toUnicode builds the CMap mapping each CID to its rune cluster, so a
// reader can select, copy and search the text. A cluster is cut at the longest
// text an entry may hold.
func (f *pdfFont) toUnicode() []byte {
	var b bytes.Buffer
	b.WriteString("/CIDInit /ProcSet findresource begin\n12 dict begin\nbegincmap\n/CIDSystemInfo << /Registry (Adobe) /Ordering (UCS) /Supplement 0 >> def\n/CMapName /Adobe-Identity-UCS def\n/CMapType 2 def\n1 begincodespacerange\n<0000> <FFFF>\nendcodespacerange\n")
	var lines []string
	for cid, rs := range f.unicodes {
		if len(rs) == 0 {
			continue
		}
		var u strings.Builder
		const textMax = 256 // UTF-16 units, 512 bytes
		units := utf16.Encode(rs)
		for _, c := range units[:min(len(units), textMax)] {
			fmt.Fprintf(&u, "%04X", c)
		}
		lines = append(lines, fmt.Sprintf("<%04X> <%s>\n", cid, u.String()))
	}
	const blockMax = 100 // entries one bfchar block may hold
	for len(lines) > 0 {
		n := min(len(lines), blockMax)
		fmt.Fprintf(&b, "%d beginbfchar\n%sendbfchar\n", n, strings.Join(lines[:n], ""))
		lines = lines[n:]
	}
	b.WriteString("endcmap\nCMapName currentdict /CMap defineresource pop\nend\nend\n")
	return b.Bytes()
}

// spaceGlyph is the font's space, or its missing glyph when it has none.
func (s *gtSource) spaceGlyph() uint32 {
	gid, _ := s.face.Font.NominalGlyph(' ')
	return uint32(gid)
}

// advanceEm is gid's horizontal advance in em at one cut, without kerning.
func (s *gtSource) advanceEm(gid uint32, weight int, slant float32) float64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.face.SetVariations(s.variations(weight, slant))
	return float64(s.face.HorizontalAdvance(fontGID(gid))) / s.upem
}
