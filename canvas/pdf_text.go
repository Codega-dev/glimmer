package canvas

import (
	"fmt"
	"hash/fnv"
	"strings"
)

// This file bridges go-text shaping to PDF text showing. Each distinct
// typeface file used on a document becomes one Identity-H Type0 font with
// full-file embedding; every shaped glyph ID maps to a 2-byte CID, with
// advances from the same shaper the raster backends draw with — so vector
// text sits exactly where pixels would.
//
// Weights share the file (variable fonts): bold is a text-showing
// treatment (fill + thin stroke, rendering mode 2), not a second
// embedding. Custom host faces (non-bundled bytes) embed under a stable
// content-hashed name. Faces the backend cannot read (non-go-text)
// never reach here — PDFSurface.DrawText skips them.

// pdfFontKey identifies one embeddable typeface: a stable name plus the
// full file bytes (shared reference, never copied).
type pdfFontKey struct {
	name   string
	ttf    []byte
	italic bool
}

// bundledFontKey resolves a bundled family to its file bytes.
func bundledFontKey(fam Family, italic bool) pdfFontKey {
	file, ttf := BundledFont(fam, italic)
	return pdfFontKey{
		name:   strings.TrimSuffix(file, ".ttf"),
		ttf:    ttf,
		italic: italic,
	}
}

// customFontKey names a host-provided face by content hash, so the same
// bytes map to one font object on every page and every run.
func customFontKey(f *goTextFace) pdfFontKey {
	h := fnv.New32a()
	h.Write(f.src.raw)
	return pdfFontKey{
		name:   fmt.Sprintf("Custom-%08x", h.Sum32()),
		ttf:    f.src.raw,
		italic: f.italic,
	}
}

// pdfFont is one embedded typeface in a document: metrics in font units,
// glyph-to-CID assignment in first-use order, first-seen advances, and
// the rune clusters behind each glyph for ToUnicode.
type pdfFont struct {
	key      pdfFontKey
	upem     float64
	ascent   float64
	descent  float64
	cap      float64
	gid2cid  map[uint32]uint16
	order    []uint32
	widths   map[uint32]float64 // gid → em width, first seen
	unicodes map[uint32][]rune  // gid → cluster runes, first seen
}

func newPDFFont(key pdfFontKey, src *gtSource) *pdfFont {
	return &pdfFont{
		key:      key,
		upem:     src.upem,
		ascent:   src.ascentU,
		descent:  src.descentU,
		cap:      src.capU,
		gid2cid:  map[uint32]uint16{},
		widths:   map[uint32]float64{},
		unicodes: map[uint32][]rune{},
	}
}

// pdfShapedGlyph is one glyph ready for Tj emission: its CID, advance and
// render offset in em units, and source runes for ToUnicode.
type pdfShapedGlyph struct {
	cid    uint16
	xAdvEm float64
	xOffEm float64
	runes  []rune
}

// shape maps s through the face's shaper, interning every glyph ID. Widths
// and rune clusters are captured on first sight; later sightings reuse
// them, so one string shapes the same way wherever it appears.
func (f *pdfFont) shape(face *goTextFace, s string) []pdfShapedGlyph {
	if face.sizePx <= 0 {
		return nil
	}
	var out []pdfShapedGlyph
	for _, g := range face.shapePDF(s) {
		gid := g.gid
		if gid > 0xffff {
			gid = 0 // unrepresentable: fall back to .notdef
		}
		cid, ok := f.gid2cid[gid]
		if !ok {
			if len(f.order) >= 0xffff {
				cid = 0 // CID space exhausted (never in practice)
			} else {
				cid = uint16(len(f.order))
				f.order = append(f.order, gid)
			}
			f.gid2cid[gid] = cid
		}
		if _, ok := f.widths[gid]; !ok {
			f.widths[gid] = g.xAdv / face.sizePx
			f.unicodes[gid] = append([]rune(nil), g.runes...)
		}
		out = append(out, pdfShapedGlyph{
			cid:    cid,
			xAdvEm: g.xAdv / face.sizePx,
			xOffEm: g.xOff / face.sizePx,
			runes:  g.runes,
		})
	}
	return out
}

// widthEm reports gid's em advance (0 for unknown).
func (f *pdfFont) widthEm(gid uint32) float64 { return f.widths[gid] }
