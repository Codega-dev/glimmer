package canvas

import (
	"bufio"
	"crypto/sha256"
	"fmt"
	"image"
	"io"
	"math"
	"sort"
	"strconv"
	"strings"
)

// This file assembles recorded PDFSurfaces into a finished document:
// compressed content streams (flipped into PDF user space), Type0/Identity-H
// fonts cut to the glyphs shown, with ToUnicode maps, shared image XObjects,
// ExtGState transparency, links, named places and the outline, and the
// cross-reference table.
//
// Recording is in device pixels, y-down; everything scales by k = 72/dpi
// and flips (y' = pageH − y) on the way out, so text baselines, rects,
// paths, and images land where the raster backends paint them.

// PDFDocument is a multi-sheet vector document. AddPage returns a fresh
// recording sheet; Write serializes every sheet plus shared fonts, images
// and transparency states.
//
// **invariant:** Write shapes every text run through the same go-text
// shaper the raster backends draw with, so vector glyphs sit exactly
// where pixels would.
// **invariant:** each font cut and each distinct image is written once,
// however many sheets use it.
type PDFDocument struct {
	pageWpx, pageHpx int
	dpi              int
	pages            []*PDFSurface
	done             []*pdfPage // finished sheets; nil while still recording
	faceKeys         map[*goTextFace]pdfFontKey
	fonts            []*pdfFont
	fontByCut        map[pdfCut]*pdfFont
	images           []*pdfImage
	imageByKey       map[[sha256.Size]byte]int
	tints            map[tintKey]*image.RGBA
	shared           map[*image.RGBA]int // tints' and emoji's images → index, -1 before the first is written
	dests            map[string]pdfPlace
	outline          []pdfBookmark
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
		fontByCut:  map[pdfCut]*pdfFont{},
		imageByKey: map[[sha256.Size]byte]int{},
		tints:      map[tintKey]*image.RGBA{},
		shared:     map[*image.RGBA]int{},
		dests:      map[string]pdfPlace{},
	}
}

// AddPage appends a fresh recording sheet and returns it.
func (d *PDFDocument) AddPage() *PDFSurface {
	ops := make([]pdfOp, 0)
	s := &PDFSurface{doc: d, w: d.pageWpx, h: d.pageHpx,
		clip: image.Rect(0, 0, d.pageWpx, d.pageHpx), ops: &ops, owned: true}
	d.pages = append(d.pages, s)
	d.done = append(d.done, nil)
	return s
}

// FinishPages serializes every sheet drawn so far and drops its recording, so
// a long document holds one sheet's draws and pictures at a time. Draws on a
// finished sheet are lost. Write finishes whatever is left.
func (d *PDFDocument) FinishPages() {
	k := pdfPtPerInch / float64(d.dpi)
	ser := &pdfSerializer{doc: d, k: k}
	for i, p := range d.pages {
		if d.done[i] == nil {
			d.done[i] = ser.serializePage(p, i)
			p.ops = &[]pdfOp{}
		}
	}
}

// registerFace binds a NewFace-built face to its bundled font key for the
// serializer. Faces the surface did not create resolve through
// customFontKey at write time.
func (d *PDFDocument) registerFace(f *goTextFace, key pdfFontKey) {
	if f != nil {
		d.faceKeys[f] = key
	}
}

// fontFor resolves a text face to its document font, creating it on first
// use.
func (d *PDFDocument) fontFor(face *goTextFace) *pdfFont {
	key, ok := d.faceKeys[face]
	if !ok {
		key = customFontKey(face)
		d.faceKeys[face] = key
	}
	cut := pdfCut{name: key.name, weight: face.weight, slant: face.slant}
	if f, ok := d.fontByCut[cut]; ok {
		return f
	}
	f := newPDFFont(cut, key.italic, face.src)
	d.fonts = append(d.fonts, f)
	d.fontByCut[cut] = f
	return f
}

// pdfPage holds a serialized sheet: its compressed content stream plus the
// document resources it names and its links.
type pdfPage struct {
	content []byte
	// fontObjs maps document font index → resource name (F1-based).
	fontObjs  map[int]string
	imageObjs map[int]bool // document image indexes, named Im<index>
	alphas    []float64
	links     []pdfLink
}

const pdfPtPerInch = 72.0

// pdfFile writes numbered objects and remembers where each starts.
//
// **invariant:** err is the first write error; every later write is dropped.
type pdfFile struct {
	w       *bufio.Writer
	n       int
	offsets map[int]int
	err     error
}

func (f *pdfFile) print(format string, args ...any) {
	if f.err == nil {
		var n int
		n, f.err = fmt.Fprintf(f.w, format, args...)
		f.n += n
	}
}

// object writes one indirect object whose body ends in a newline.
func (f *pdfFile) object(id int, body string) {
	f.offsets[id] = f.n
	f.print("%d 0 obj\n%sendobj\n", id, body)
}

// stream writes one stream object; dict is its dictionary without /Length.
func (f *pdfFile) stream(id int, dict string, data []byte) {
	f.offsets[id] = f.n
	f.print("%d 0 obj\n<< %s /Length %d >>\nstream\n", id, dict, len(data))
	if f.err == nil {
		var n int
		n, f.err = f.w.Write(data)
		f.n += n
	}
	f.print("\nendstream\nendobj\n")
}

const flateFilter = "/Filter /FlateDecode"

// Write serializes the document: one content stream per sheet, shared
// fonts and images, links and outline, and the xref table. The same draws give
// the same bytes. Errors when the document holds no sheets or they have no
// area, and when w does.
func (d *PDFDocument) Write(w io.Writer) error {
	if len(d.pages) == 0 {
		return fmt.Errorf("canvas PDFDocument.Write: no pages")
	}
	if d.pageWpx <= 0 || d.pageHpx <= 0 {
		return fmt.Errorf("canvas PDFDocument.Write: a sheet of %d by %d pixels has no area", d.pageWpx, d.pageHpx)
	}
	d.FinishPages()
	k := pdfPtPerInch / float64(d.dpi)
	pw, ph := float64(d.pageWpx)*k, float64(d.pageHpx)*k
	sheets := d.done

	// Object ids: catalog, page tree, then two per sheet, one per link, five
	// per font, one or two per image, one per alpha state, then names, outline
	// and metadata when the document has them.
	nextID := 3
	take := func(n int) int { id := nextID; nextID += n; return id }
	pageIDs := make([]int, len(sheets))
	for i := range pageIDs {
		pageIDs[i] = take(2)
	}
	links := make([][]string, len(sheets))
	linkIDs := make([]int, len(sheets)) // the first of each sheet's
	for i, sh := range sheets {
		links[i] = d.linkObjects(sh)
		linkIDs[i] = take(len(links[i]))
	}
	fontIDs := make([]int, len(d.fonts))
	for i := range fontIDs {
		fontIDs[i] = take(5)
	}
	imageIDs := make([]int, len(d.images))
	maskIDs := make([]int, len(d.images))
	for i, im := range d.images {
		imageIDs[i] = take(1)
		if im.mask != nil {
			maskIDs[i] = take(1)
		}
	}
	// Alpha states are document-global (identical dicts dedupe by value).
	alphaIDs := map[float64]int{}
	var alphaVals []float64
	for _, sh := range sheets {
		for _, a := range sh.alphas {
			if _, ok := alphaIDs[a]; !ok {
				alphaIDs[a] = 0
				alphaVals = append(alphaVals, a)
			}
		}
	}
	sort.Float64s(alphaVals)
	for _, a := range alphaVals {
		alphaIDs[a] = take(1)
	}
	catalog := ""
	namesID, outlineID, infoID, xmpID := 0, 0, 0, 0
	if len(d.dests) > 0 {
		namesID = take(1)
		catalog += fmt.Sprintf(" /Names %d 0 R", namesID)
	}
	var marks []outlineNode
	if len(d.outline) > 0 {
		marks = d.outlineTree()
		outlineID = take(len(marks))
		catalog += fmt.Sprintf(" /Outlines %d 0 R /PageMode /UseOutlines", outlineID)
	}
	if !d.info.IsZero() {
		infoID, xmpID = take(1), take(1)
		catalog += fmt.Sprintf(" /Metadata %d 0 R", xmpID)
	}

	f := &pdfFile{w: bufio.NewWriter(w), offsets: make(map[int]int, nextID)}
	// The comment's bytes above 127 tell a transfer program the file is binary.
	f.print("%%PDF-1.4\n%%%s\n", []byte{0xE2, 0xE3, 0xCF, 0xD3})
	f.object(1, "<< /Type /Catalog /Pages 2 0 R"+catalog+" >>\n")
	var kids strings.Builder
	for _, id := range pageIDs {
		fmt.Fprintf(&kids, "%d 0 R ", id)
	}
	f.object(2, fmt.Sprintf("<< /Type /Pages /Kids [%s] /Count %d >>\n", kids.String(), len(sheets)))

	for i, sh := range sheets {
		var res strings.Builder
		res.WriteString("/Font << ")
		for _, fi := range sortedKeys(sh.fontObjs) {
			fmt.Fprintf(&res, "/%s %d 0 R ", sh.fontObjs[fi], fontIDs[fi])
		}
		res.WriteString(">> /XObject << ")
		for _, im := range sortedKeys(sh.imageObjs) {
			fmt.Fprintf(&res, "/Im%d %d 0 R ", im, imageIDs[im])
		}
		res.WriteString(">> /ExtGState << ")
		for _, a := range sh.alphas {
			fmt.Fprintf(&res, "/%s %d 0 R ", alphaName(a), alphaIDs[a])
		}
		res.WriteString(">>")
		annots := ""
		if len(links[i]) > 0 {
			var refs strings.Builder
			for j := range links[i] {
				fmt.Fprintf(&refs, "%d 0 R ", linkIDs[i]+j)
			}
			annots = "/Annots [" + refs.String() + "] "
		}
		f.object(pageIDs[i], fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 %s %s] /Resources << %s >> %s/Contents %d 0 R >>\n",
			pdfNum(pw), pdfNum(ph), res.String(), annots, pageIDs[i]+1))
		f.stream(pageIDs[i]+1, flateFilter, sh.content)
		for j, l := range links[i] {
			f.object(linkIDs[i]+j, l)
		}
	}
	for i, font := range d.fonts {
		f.font(font, fontIDs[i])
	}
	for i, im := range d.images {
		f.stream(imageIDs[i], im.dict(maskIDs[i]), im.data)
		if im.mask != nil {
			f.stream(maskIDs[i], im.mask.dict(0), im.mask.data)
		}
	}
	for _, a := range alphaVals {
		f.object(alphaIDs[a], fmt.Sprintf("<< /CA %s /ca %s >>\n", pdfNum(a), pdfNum(a)))
	}
	if namesID != 0 {
		f.object(namesID, d.namesObject(pageIDs))
	}
	if outlineID != 0 {
		d.writeOutline(marks, outlineID, pageIDs, f.object)
	}
	trailerInfo := ""
	if infoID != 0 {
		infoDict, _, xmp := d.info.PDFInfoObjects()
		f.object(infoID, infoDict)
		f.stream(xmpID, "/Type /Metadata /Subtype /XML", xmp)
		trailerInfo = fmt.Sprintf(" /Info %d 0 R", infoID)
	}

	xrefAt := f.n
	f.print("xref\n0 %d\n0000000000 65535 f \n", nextID)
	for id := 1; id < nextID; id++ {
		f.print("%010d 00000 n \n", f.offsets[id])
	}
	f.print("trailer\n<< /Size %d /Root 1 0 R%s >>\nstartxref\n%d\n%%%%EOF\n", nextID, trailerInfo, xrefAt)
	if f.err != nil {
		return f.err
	}
	return f.w.Flush()
}

// font writes the five objects of one embedded cut, the Type0 font at id.
func (f *pdfFile) font(font *pdfFont, id int) {
	name := font.resourceName()
	file, box := font.src.cutFont(font.order, font.cut.weight, font.cut.slant)
	em := func(v float64) int { return int(math.Round(v * 1000 / font.src.upem)) }
	widths := make([]string, len(font.widths))
	for i, w := range font.widths {
		widths[i] = fmt.Sprint(w)
	}
	angle := 0
	flags := 4 // symbolic: the glyphs are addressed by id, not by a standard encoding
	if font.italic || font.cut.slant != 0 {
		angle, flags = -12, flags|1<<6
	}
	f.object(id, fmt.Sprintf("<< /Type /Font /Subtype /Type0 /BaseFont /%s /Encoding /Identity-H /DescendantFonts [%d 0 R] /ToUnicode %d 0 R >>\n", name, id+1, id+2))
	f.object(id+1, fmt.Sprintf("<< /Type /Font /Subtype /CIDFontType2 /BaseFont /%s /CIDSystemInfo << /Registry (Adobe) /Ordering (Identity) /Supplement 0 >> /DW 1000 /W [0 [%s]] /CIDToGIDMap /Identity /FontDescriptor %d 0 R >>\n",
		name, strings.Join(widths, " "), id+3))
	f.stream(id+2, flateFilter, deflate(font.toUnicode()))
	f.object(id+3, fmt.Sprintf("<< /Type /FontDescriptor /FontName /%s /Flags %d /FontBBox [%d %d %d %d] /ItalicAngle %d /Ascent %d /Descent %d /CapHeight %d /StemV %d /FontFile2 %d 0 R >>\n",
		name, flags, em(float64(box.x0)), em(float64(box.y0)), em(float64(box.x1)), em(float64(box.y1)), angle, em(font.src.ascentU), em(-font.src.descentU), em(font.src.capU), font.cut.weight/5, id+4))
	f.stream(id+4, fmt.Sprintf("%s /Length1 %d", flateFilter, len(file)), deflate(file))
}

// sortedKeys returns a resource map's keys in order, so a document's bytes
// do not depend on map order.
func sortedKeys[V any](m map[int]V) []int {
	out := make([]int, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Ints(out)
	return out
}

// pdfSerializer carries per-write state: the document and its scale.
type pdfSerializer struct {
	doc *PDFDocument
	k   float64 // device px → points
}

func (s *pdfSerializer) X(x float64) float64 { return x * s.k }
func (s *pdfSerializer) Y(y float64) float64 { return (float64(s.doc.pageHpx) - y) * s.k }

// pdfCoordMax bounds a written number, in points: far off any sheet, and inside
// what every reader can hold.
const pdfCoordMax = 1e6

// pdfFinite makes f a number the format can express: it has no infinity and no
// not-a-number, and a drawing computed from odd data can hold either.
func pdfFinite(f float64) float64 {
	if math.IsNaN(f) {
		return 0
	}
	return max(-pdfCoordMax, min(pdfCoordMax, f))
}

// pdfNum writes a coordinate in points: a hundredth is finer than any printer.
func pdfNum(f float64) string {
	f = pdfFinite(f)
	if f == math.Trunc(f) {
		return fmt.Sprintf("%.0f", f)
	}
	return fmt.Sprintf("%.2f", f)
}

// pdfFine writes a number that multiplies others, so a hundredth would show: a
// font size scales a whole line, and a colour step is 1/255.
func pdfFine(f float64) string {
	return strconv.FormatFloat(math.Round(pdfFinite(f)*1e4)/1e4, 'f', -1, 64)
}

func alphaName(a float64) string { return fmt.Sprintf("GS%d", int(a*1000+0.5)) }
