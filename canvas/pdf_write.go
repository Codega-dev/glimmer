package canvas

import (
	"bytes"
	"fmt"
	"image"
	"io"
	"math"
	"sort"
)

// This file assembles recorded PDFSurfaces into a finished document:
// content streams (flipped into PDF user space), Type0/Identity-H fonts
// with ToUnicode maps and full-file embedding, JPEG image XObjects,
// ExtGState transparency, and the cross-reference table.
//
// Recording is in device pixels, y-down; everything scales by k = 72/dpi
// and flips (y' = pageH − y) on the way out, so text baselines, rects,
// paths, and images land where the raster backends paint them.

// PDFDocument is a multi-sheet vector document. AddPage returns a fresh
// recording sheet; Write serializes every sheet plus shared fonts and
// transparency states.
//
// **invariant:** Write shapes every text run through the same go-text
// shaper the raster backends draw with, so vector glyphs sit exactly
// where pixels would.
type PDFDocument struct {
	pageWpx, pageHpx int
	dpi              int
	pages            []*PDFSurface
	faceKeys         map[*goTextFace]pdfFontKey
	fonts            []*pdfFont
	fontByName       map[string]*pdfFont
	info             PDFInfo
}

// NewPDFDocument returns an empty vector document for pageWpx×pageHpx
// sheets authored at dpi (96 for print specs).
func NewPDFDocument(pageWpx, pageHpx, dpi int) *PDFDocument {
	if dpi <= 0 {
		dpi = 96
	}
	return &PDFDocument{
		pageWpx: pageWpx, pageHpx: pageHpx, dpi: dpi,
		faceKeys:   map[*goTextFace]pdfFontKey{},
		fontByName: map[string]*pdfFont{},
	}
}

// AddPage appends a fresh recording sheet and returns it.
func (d *PDFDocument) AddPage() *PDFSurface {
	ops := make([]pdfOp, 0)
	s := &PDFSurface{doc: d, w: d.pageWpx, h: d.pageHpx,
		clip: image.Rect(0, 0, d.pageWpx, d.pageHpx), ops: &ops, owned: true}
	d.pages = append(d.pages, s)
	return s
}

// registerFace binds a NewFace-built face to its bundled font key for the
// serializer. Faces the surface did not create resolve through
// customFontKey at write time.
func (d *PDFDocument) registerFace(f *goTextFace, key pdfFontKey) {
	if f == nil || len(key.ttf) == 0 {
		return
	}
	d.faceKeys[f] = key
}

// fontFor resolves a text face to its document font, creating it on first
// use. Metrics come from the face's own source.
func (d *PDFDocument) fontFor(face *goTextFace) *pdfFont {
	key, ok := d.faceKeys[face]
	if !ok || len(key.ttf) == 0 {
		key = customFontKey(face)
	}
	if f, ok := d.fontByName[key.name]; ok {
		return f
	}
	f := newPDFFont(key, face.src)
	d.fonts = append(d.fonts, f)
	d.fontByName[key.name] = f
	return f
}

// pdfPage holds a serialized sheet: its content stream plus the resource
// names it uses.
type pdfPage struct {
	content []byte
	// fontObjs maps document font index → local resource name (F1-based).
	fontObjs map[int]string
	images   [][]byte // JPEG bytes in op order
	masks    [][]byte // soft-mask JPEG bytes (nil per opaque image)
	bounds   []image.Rectangle
	alphas   []float64
}

const pdfPtPerInch = 72.0

// Write serializes the document: one content stream per sheet, shared
// fonts, per-sheet images, and the xref table. Errors when the document
// holds no sheets.
func (d *PDFDocument) Write(w io.Writer) error {
	if len(d.pages) == 0 {
		return fmt.Errorf("canvas PDFDocument.Write: no pages")
	}
	k := pdfPtPerInch / float64(d.dpi)
	pw, ph := float64(d.pageWpx)*k, float64(d.pageHpx)*k

	// Phase 1: serialize every sheet (shapes all text, interning glyphs).
	ser := &pdfSerializer{doc: d, k: k, pw: pw, ph: ph}
	sheets := make([]*pdfPage, len(d.pages))
	for i, p := range d.pages {
		sheets[i] = ser.serializePage(p)
	}

	// Phase 2: assign object IDs — catalog, page tree, then per sheet
	// (sheet, content), per font (type0, cid, tounicode, descriptor),
	// per image, per alpha state.
	nextID := 3
	pageIDs := make([]int, len(sheets))
	for i := range pageIDs {
		pageIDs[i] = nextID
		nextID += 2
	}
	type fontIDs struct{ type0, cid, touni, desc, file int }
	fids := make([]fontIDs, len(d.fonts))
	for i := range fids {
		fids[i] = fontIDs{nextID, nextID + 1, nextID + 2, nextID + 3, nextID + 4}
		nextID += 5
	}
	imgIDs := make([][]imgRef, len(sheets))
	for i, sh := range sheets {
		for j := range sh.images {
			ref := imgRef{id: nextID}
			nextID++
			if sh.masks[j] != nil {
				ref.mask = nextID
				nextID++
			}
			imgIDs[i] = append(imgIDs[i], ref)
		}
	}
	// Alpha states are document-global (identical dicts dedupe by value).
	alphaVals := []float64{}
	alphaSeen := map[float64]bool{}
	for _, sh := range sheets {
		for _, a := range sh.alphas {
			if !alphaSeen[a] {
				alphaSeen[a] = true
				alphaVals = append(alphaVals, a)
			}
		}
	}
	sort.Float64s(alphaVals)
	alphaIDs := map[float64]int{}
	for _, a := range alphaVals {
		alphaIDs[a] = nextID
		nextID++
	}

	var buf bytes.Buffer
	fmt.Fprint(&buf, "%PDF-1.4\n")
	offsets := []int{0}
	writeObj := func(id int, body func()) {
		offsets = append(offsets, buf.Len())
		fmt.Fprintf(&buf, "%d 0 obj\n", id)
		body()
		fmt.Fprint(&buf, "endobj\n")
	}
	writeStream := func(id int, dict string, data []byte) {
		writeObj(id, func() {
			fmt.Fprintf(&buf, "<< /Length %d %s>>\nstream\n", len(data), dict)
			buf.Write(data)
			fmt.Fprint(&buf, "\nendstream\n")
		})
	}

	// Document metadata takes the two ids after everything else, so a
	// document without it is numbered exactly as before.
	infoID, xmpID := 0, 0
	if !d.info.IsZero() {
		infoID, xmpID = nextID, nextID+1
		nextID += 2
	}

	writeObj(1, func() {
		if xmpID != 0 {
			fmt.Fprintf(&buf, "<< /Type /Catalog /Pages 2 0 R /Metadata %d 0 R >>\n", xmpID)
			return
		}
		fmt.Fprint(&buf, "<< /Type /Catalog /Pages 2 0 R >>\n")
	})
	writeObj(2, func() {
		fmt.Fprint(&buf, "<< /Type /Pages /Kids [")
		for _, id := range pageIDs {
			fmt.Fprintf(&buf, "%d 0 R ", id)
		}
		fmt.Fprintf(&buf, "] /Count %d >>\n", len(sheets))
	})

	for i, sh := range sheets {
		pid := pageIDs[i]
		writeObj(pid, func() {
			fmt.Fprintf(&buf, "<< /Type /Page /Parent 2 0 R /MediaBox [0 0 %s %s] /Resources << /Font << ",
				pdfNum(pw), pdfNum(ph))
			for fi, name := range sh.fontObjs {
				fmt.Fprintf(&buf, "/%s %d 0 R ", name, fids[fi].type0)
			}
			fmt.Fprint(&buf, ">> /XObject << ")
			for j, ref := range imgIDs[i] {
				fmt.Fprintf(&buf, "/Im%d %d 0 R ", j, ref.id)
			}
			fmt.Fprint(&buf, ">> /ExtGState << ")
			for _, a := range sh.alphas {
				fmt.Fprintf(&buf, "/%s %d 0 R ", alphaName(a), alphaIDs[a])
			}
			fmt.Fprintf(&buf, ">> >> /Contents %d 0 R >>\n", pid+1)
		})
		writeStream(pid+1, "", sh.content)
	}

	for fi, f := range d.fonts {
		ids := fids[fi]
		resName := fmt.Sprintf("F%d", fi+1)
		_ = resName
		writeObj(ids.type0, func() {
			fmt.Fprintf(&buf, "<< /Type /Font /Subtype /Type0 /BaseFont /%s /Encoding /Identity-H /DescendantFonts [%d 0 R] /ToUnicode %d 0 R >>\n",
				f.key.name, ids.cid, ids.touni)
		})
		writeObj(ids.cid, func() {
			fmt.Fprintf(&buf, "<< /Type /Font /Subtype /CIDFontType2 /BaseFont /%s /CIDSystemInfo << /Registry (Adobe) /Ordering (Identity) /Supplement 0 >> /DW 1000 /W [0 [%s]] /FontDescriptor %d 0 R >>\n",
				f.key.name, pdfWidths(f), ids.desc)
		})
		writeStream(ids.touni, "", pdfToUnicode(f))
		writeObj(ids.desc, func() {
			fmt.Fprintf(&buf, "<< /Type /FontDescriptor /FontName /%s /Flags 32 /FontBBox [0 %s 1000 %s] /ItalicAngle %d /Ascent %s /Descent %s /CapHeight %s /StemV 80 /FontFile2 %d 0 R >>\n",
				f.key.name, pdfEm(f, -f.descent), pdfEm(f, f.ascent),
				italicAngle(f.key.italic), pdfEm(f, f.ascent), pdfEm(f, -f.descent), pdfEm(f, f.cap), ids.file)
		})
		// FontFile2 carries the full file; readers use its default instance.
		writeStream(ids.file, "", f.key.ttf)
	}
	for i, ids := range imgIDs {
		for j, ref := range ids {
			data := sheets[i].images[j]
			b := sheets[i].bounds[j]
			maskRef := ""
			if ref.mask != 0 {
				maskRef = fmt.Sprintf("/SMask %d 0 R ", ref.mask)
			}
			writeObj(ref.id, func() {
				fmt.Fprintf(&buf, "<< /Type /XObject /Subtype /Image /Width %d /Height %d /ColorSpace /DeviceRGB /BitsPerComponent 8 /Filter /DCTDecode %s/Length %d >>\nstream\n",
					b.Dx(), b.Dy(), maskRef, len(data))
				buf.Write(data)
				fmt.Fprint(&buf, "\nendstream\n")
			})
			if ref.mask != 0 {
				mdata := sheets[i].masks[j]
				writeObj(ref.mask, func() {
					fmt.Fprintf(&buf, "<< /Type /XObject /Subtype /Image /Width %d /Height %d /ColorSpace /DeviceGray /BitsPerComponent 8 /Filter /DCTDecode /Length %d >>\nstream\n",
						b.Dx(), b.Dy(), len(mdata))
					buf.Write(mdata)
					fmt.Fprint(&buf, "\nendstream\n")
				})
			}
		}
	}
	for _, a := range alphaVals {
		writeObj(alphaIDs[a], func() {
			fmt.Fprintf(&buf, "<< /CA %s /ca %s >>\n", pdfNum(a), pdfNum(a))
		})
	}

	if infoID != 0 {
		infoDict, xmpDict, xmp := d.info.PDFInfoObjects()
		writeObj(infoID, func() { fmt.Fprint(&buf, infoDict) })
		writeObj(xmpID, func() {
			fmt.Fprintf(&buf, "<< %s >>\nstream\n", xmpDict)
			buf.Write(xmp)
			fmt.Fprint(&buf, "\nendstream\n")
		})
	}

	xrefAt := buf.Len()
	fmt.Fprintf(&buf, "xref\n0 %d\n", len(offsets))
	fmt.Fprint(&buf, "0000000000 65535 f \n")
	for _, off := range offsets[1:] {
		fmt.Fprintf(&buf, "%010d 00000 n \n", off)
	}
	trailerInfo := ""
	if infoID != 0 {
		trailerInfo = fmt.Sprintf(" /Info %d 0 R", infoID)
	}
	fmt.Fprintf(&buf, "trailer\n<< /Size %d /Root 1 0 R%s >>\nstartxref\n%d\n%%%%EOF", len(offsets), trailerInfo, xrefAt)
	_, err := w.Write(buf.Bytes())
	return err
}

// imgRef addresses one image XObject and its optional soft mask.
type imgRef struct {
	id   int
	mask int // 0 = opaque, no mask object
}

// pdfSerializer carries per-write state: scale and sheet size.
type pdfSerializer struct {
	doc *PDFDocument
	k   float64 // device px → points
	pw  float64
	ph  float64
}

func (s *pdfSerializer) X(x float64) float64 { return x * s.k }
func (s *pdfSerializer) Y(y float64) float64 { return (float64(s.doc.pageHpx) - y) * s.k }

func pdfNum(f float64) string {
	if f == math.Trunc(f) && math.Abs(f) < 1e9 {
		return fmt.Sprintf("%.0f", f)
	}
	return fmt.Sprintf("%.2f", f)
}

func pdfEm(f *pdfFont, v float64) string {
	return fmt.Sprintf("%.0f", v*1000/f.upem)
}

func italicAngle(italic bool) int {
	if italic {
		return -12
	}
	return 0
}

func alphaName(a float64) string { return fmt.Sprintf("GS%d", int(a*1000+0.5)) }

// pdfWidths renders the CID widths array for cids 0..n-1 in 1/1000 em.
func pdfWidths(f *pdfFont) string {
	var b bytes.Buffer
	for i, gid := range f.order {
		if i > 0 {
			b.WriteByte(' ')
		}
		fmt.Fprintf(&b, "%.0f", f.widths[gid]*1000)
	}
	return b.String()
}

// pdfToUnicode builds the ToUnicode CMap mapping each used CID to its
// rune cluster (array form for multi-rune clusters).
func pdfToUnicode(f *pdfFont) []byte {
	var b bytes.Buffer
	b.WriteString("/CIDInit /ProcSet findresource begin\n12 dict begin\nbegincmap\n/CIDSystemInfo << /Registry (Adobe) /Ordering (UCS) /Supplement 0 >> def\n/CMapName /Adobe-Identity-UCS def\n/CMapType 2 def\n1 begincodespacerange\n<0000> <FFFF>\nendcodespacerange\n")
	type entry struct {
		cid   uint16
		runes []rune
	}
	var entries []entry
	for i, gid := range f.order {
		rs := f.unicodes[gid]
		if len(rs) == 0 {
			continue
		}
		entries = append(entries, entry{cid: uint16(i), runes: rs})
	}
	fmt.Fprintf(&b, "%d beginbfchar\n", len(entries))
	for _, e := range entries {
		fmt.Fprintf(&b, "<%04X> ", e.cid)
		if len(e.runes) == 1 {
			fmt.Fprintf(&b, "<%04X>\n", e.runes[0])
		} else {
			b.WriteString("[")
			for _, r := range e.runes {
				fmt.Fprintf(&b, "<%04X> ", r)
			}
			b.WriteString("]\n")
		}
	}
	b.WriteString("endbfchar\nendcmap\nCMapName currentdict /CMap defineresource pop\nend\nend\n")
	return b.Bytes()
}
