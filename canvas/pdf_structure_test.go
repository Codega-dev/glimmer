package canvas

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"math"
	"slices"
	"strings"
	"testing"
	"unicode/utf16"
)

// testFile is an image that still holds its file.
type testFile struct {
	image.Image
	data []byte
}

func (f testFile) EncodedData() []byte { return f.data }

func jpegOf(t *testing.T, img image.Image) testFile {
	t.Helper()
	var b bytes.Buffer
	if err := jpeg.Encode(&b, img, nil); err != nil {
		t.Fatal(err)
	}
	return testFile{img, b.Bytes()}
}

func pngOf(t *testing.T, img image.Image) testFile {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return testFile{img, b.Bytes()}
}

// noisy is a w by h picture no codec makes small, half transparent on the
// left when clear is set.
func noisy(w, h int, clear bool) *image.NRGBA {
	im := image.NewNRGBA(image.Rect(0, 0, w, h))
	for i := range w * h {
		a := uint8(0xff)
		if clear && i%w < w/2 {
			a = 0x40
		}
		im.SetNRGBA(i%w, i/w, color.NRGBA{R: uint8(i * 37), G: uint8(i * i), B: uint8(i * 101), A: a})
	}
	return im
}

// drawStructureDoc draws a little of everything a document can hold.
func drawStructureDoc(t *testing.T) *PDFDocument {
	t.Helper()
	doc := NewPDFDocument(400, 300, 96)
	doc.SetInfo(PDFInfo{Title: "Prüfung (\\ und Ω)", Author: "A; B"})
	photo, shot := jpegOf(t, noisy(16, 12, false)), pngOf(t, noisy(16, 12, true))
	black := color.RGBA{A: 0xff}
	for i := range 3 {
		s := doc.AddPage()
		a := s
		s.FillRect(s.Bounds(), color.RGBA{R: 250, G: 251, B: 252, A: 255})
		y := 30
		for _, f := range []struct {
			fam    Family
			weight int
			italic bool
		}{{FamilySans, 400, false}, {FamilySans, 700, false}, {FamilySerif, 400, true}, {FamilyMono, 400, false}} {
			s.DrawText("Text – é \u2011 \u0394 1", s.NewFace(f.fam, 16, f.weight, f.italic), image.Pt(10, y), black)
			y += 24
		}
		s.DrawText("faint", s.NewFace(FamilySans, 12, 400, false), image.Pt(10, y), color.RGBA{A: 0x80})
		s.DrawImageRect(photo, image.Rect(200, 10, 260, 60))
		s.DrawImageRect(shot, image.Rect(200, 80, 260, 130))
		s.DrawImageRectTinted(noisy(8, 8, true), image.Rect(200, 140, 216, 156), color.RGBA{R: 9, G: 99, B: 199, A: 255})
		p := &Path{}
		p.MoveTo(10, 200)
		p.QuadTo(40, 150, 80, 200)
		p.Close()
		s.Stroke(p, 2, black)
		s.DrawSurfaceClipped(s.NewLayer(10, 10), image.Pt(0, 0), p)

		names := []string{"page one", "größe/Ω (2)", "three"}
		a.Dest(names[i], image.Pt(0, 20*i))
		a.LinkDest(image.Rect(10, 10, 60, 30), names[(i+1)%3])
		a.LinkURL(image.Rect(70, 10, 120, 30), "https://example.test/a b?q=ü(1)\x01")
		a.Bookmark(1, names[i], image.Pt(0, 0))
		a.Bookmark(2, "part\none", image.Pt(0, 50))
		a.Bookmark(3, "detail", image.Pt(0, 60))
		a.Bookmark(2, "part two", image.Pt(0, 70))
	}
	return doc
}

// TestPDFStructure reads a document back the way a strict reader does.
func TestPDFStructure(t *testing.T) {
	var buf, again bytes.Buffer
	doc := drawStructureDoc(t)
	if err := doc.Write(&buf); err != nil {
		t.Fatal(err)
	}
	if err := drawStructureDoc(t).Write(&again); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(buf.Bytes(), again.Bytes()) {
		t.Error("the same draws give different bytes")
	}
	again.Reset()
	if err := doc.Write(&again); err != nil || !bytes.Equal(buf.Bytes(), again.Bytes()) {
		t.Error("a second Write gives different bytes")
	}

	f := parsePDF(t, buf.Bytes())
	pages := f.pages()
	if len(pages) != 3 {
		t.Fatalf("pages = %d, want 3", len(pages))
	}
	fonts := map[pdfRef]*readFont{}
	for i, id := range pages {
		f.checkPage(i, id, fonts)
	}
	// The four faces, and the fallback's regular, bold and italic.
	f.checkFonts(fonts, 7)
	if images := f.checkImages(); images != 5 { // photo, screenshot and glyph; two masks
		t.Errorf("image objects = %d, want 5: one a picture and one a mask", images)
	}
	f.checkTargets(pages, 6)
	f.checkOutline(pages, 12)
	info := f.get(f.trailer["Info"]).dict()
	if got := pdfText(info["Title"]); got != "Prüfung (\\ und Ω)" {
		t.Errorf("title = %q", got)
	}
}

// readFont is a Type0 font and the CIDs the pages show with it.
type readFont struct {
	used map[int]bool
}

// checkPage walks a page's content: every resource it names is there, and
// the graphics state is put back.
func (f *readPDF) checkPage(i, id int, fonts map[pdfRef]*readFont) {
	page := f.get(pdfRef(id)).dict()
	res := page["Resources"].(pdfDict)
	named := func(kind string, name any) pdfRef {
		r, ok := res[pdfName(kind)].(pdfDict)[name.(pdfName)].(pdfRef)
		if !ok {
			f.t.Fatalf("sheet %d uses /%s, which its resources lack", i+1, name)
		}
		return r
	}
	depth := 0
	var font *readFont
	for _, op := range f.operations(f.data(f.get(page["Contents"]))) {
		switch op.name {
		case "q":
			depth++
		case "Q":
			depth--
		case "gs":
			named("ExtGState", op.args[0])
		case "Do":
			named("XObject", op.args[0])
		case "Tf":
			ref := named("Font", op.args[0])
			if fonts[ref] == nil {
				fonts[ref] = &readFont{used: map[int]bool{}}
			}
			font = fonts[ref]
		case "TJ":
			for _, el := range op.args[0].(pdfArray) {
				if s, ok := el.(pdfBytes); ok {
					for ; len(s) > 0; s = s[2:] {
						font.used[int(s[0])<<8|int(s[1])] = true
					}
				}
			}
		}
		if depth < 0 {
			f.t.Fatalf("sheet %d restores a state it did not save", i+1)
		}
	}
	if depth != 0 {
		f.t.Errorf("sheet %d leaves %d states open", i+1, depth)
	}
}

// checkFonts checks that each cut is embedded once and holds an outline, a
// width and a text for every glyph the pages show.
func (f *readPDF) checkFonts(fonts map[pdfRef]*readFont, want int) {
	t := f.t
	files, names := map[pdfRef]bool{}, map[pdfName]bool{}
	for ref, rf := range fonts {
		type0 := f.get(ref).dict()
		desc := f.get(type0["DescendantFonts"].(pdfArray)[0]).dict()
		fd := f.get(desc["FontDescriptor"]).dict()
		name := type0["BaseFont"].(pdfName)
		if desc["BaseFont"] != name || fd["FontName"] != name || len(name) < 8 || name[6] != '+' {
			t.Errorf("font names %v, %v, %v: want one, with a subset tag", name, desc["BaseFont"], fd["FontName"])
		}
		file := fd["FontFile2"].(pdfRef)
		if files[file] || names[name] {
			t.Errorf("font %s is embedded twice", name)
		}
		files[file], names[name] = true, true
		cut := readTrueType(t, f.data(f.get(file)))
		if got := f.get(file).dict()["Length1"]; got != float64(cut.size) {
			t.Errorf("%s: /Length1 %v, want %d", name, got, cut.size)
		}
		widths := desc["W"].(pdfArray)[1].(pdfArray)
		if len(widths) != len(cut.advance) {
			t.Errorf("%s: %d widths for %d glyphs", name, len(widths), len(cut.advance))
		}
		box := fd["FontBBox"].(pdfArray)
		if box[0].(float64) > 0 || box[2].(float64) <= box[0].(float64) || box[3].(float64) <= box[1].(float64) {
			t.Errorf("%s: bounding box %v", name, box)
		}
		uni := f.toUnicode(f.get(type0["ToUnicode"]))
		for cid := range rf.used {
			if cid >= len(cut.advance) {
				t.Errorf("%s: glyph %d is shown, the file has %d", name, cid, len(cut.advance))
				continue
			}
			text, mapped := uni[cid]
			if !mapped {
				t.Errorf("%s: glyph %d has no text", name, cid)
			}
			if !cut.inked[cid] && strings.TrimSpace(text) != "" {
				t.Errorf("%s: the glyph for %q is empty", name, text)
			}
			if w := widths[cid].(float64); math.Abs(w-cut.advance[cid]*1000/cut.upem) > 1 {
				t.Errorf("%s: %q is %v wide in the document and %v in the file", name, text, w, cut.advance[cid]*1000/cut.upem)
			}
		}
		for _, text := range []string{"é", "\u2011", "–"} {
			if !slices.Contains(valuesOf(uni), text) && len(rf.used) > 8 {
				t.Errorf("%s: no glyph stands for %q", name, text)
			}
		}
	}
	if len(fonts) != want {
		t.Errorf("fonts = %d, want %d", len(fonts), want)
	}
}

func valuesOf(m map[int]string) []string {
	var out []string
	for _, v := range m {
		out = append(out, v)
	}
	return out
}

// toUnicode reads a font's map from glyph to text.
func (f *readPDF) toUnicode(o readObject) map[int]string {
	out := map[int]string{}
	for _, line := range strings.Split(string(f.data(o)), "\n") {
		if !strings.HasPrefix(line, "<") || strings.HasSuffix(line, "<FFFF>") {
			continue
		}
		l := &pdfLexer{t: f.t, b: []byte(line)}
		cid, text := l.value().(pdfBytes), l.value().(pdfBytes)
		if _, twice := out[int(cid[0])<<8|int(cid[1])]; twice {
			f.t.Errorf("glyph %X is mapped twice", []byte(cid))
		}
		out[int(cid[0])<<8|int(cid[1])] = pdfText(append(pdfBytes{0xFE, 0xFF}, text...))
	}
	return out
}

// pdfText decodes a text string.
func pdfText(v any) string {
	b, _ := v.(pdfBytes)
	if !bytes.HasPrefix(b, []byte{0xFE, 0xFF}) {
		return string(b)
	}
	var units []uint16
	for b = b[2:]; len(b) > 1; b = b[2:] {
		units = append(units, binary.BigEndian.Uint16(b))
	}
	return string(utf16.Decode(units))
}

// ttFile is what the checks need of an embedded font file.
type ttFile struct {
	size    int
	upem    float64
	advance []float64
	inked   []bool
}

// readTrueType reads a font file through its table directory and checks the
// sums, as Windows does before it trusts one.
func readTrueType(t *testing.T, b []byte) ttFile {
	t.Helper()
	be := binary.BigEndian
	tables := map[string][]byte{}
	last := ""
	for i := range int(be.Uint16(b[4:])) {
		rec := b[12+16*i:]
		tag, at, n := string(rec[:4]), be.Uint32(rec[8:]), be.Uint32(rec[12:])
		if tag <= last || at%4 != 0 {
			t.Errorf("font table %s is out of order or not aligned", tag)
		}
		last = tag
		tables[tag] = b[at : at+n]
		data := tables[tag]
		if tag == "head" { // its own sum leaves out the file's
			data = slices.Clone(data)
			be.PutUint32(data[8:], 0)
		}
		if sfntChecksum(data) != be.Uint32(rec[4:]) {
			t.Errorf("font table %s has a wrong checksum", tag)
		}
	}
	if sfntChecksum(b) != 0xB1B0AFBA {
		t.Error("the font file's checksum is wrong")
	}
	n := int(be.Uint16(tables["maxp"][4:]))
	f := ttFile{size: len(b), upem: float64(be.Uint16(tables["head"][18:]))}
	if got := int(be.Uint16(tables["hhea"][34:])); got != n || len(tables["hmtx"]) != 4*n || len(tables["loca"]) != 4*(n+1) {
		t.Fatalf("%d glyphs, %d metrics, %d bytes of hmtx, %d of loca", n, got, len(tables["hmtx"]), len(tables["loca"]))
	}
	for i := range n {
		f.advance = append(f.advance, float64(be.Uint16(tables["hmtx"][4*i:])))
		from, to := be.Uint32(tables["loca"][4*i:]), be.Uint32(tables["loca"][4*i+4:])
		f.inked = append(f.inked, to > from)
		if to > from {
			g := tables["glyf"][from:to]
			contours := int(be.Uint16(g))
			points := int(be.Uint16(g[10+2*contours-2:])) + 1
			if need := 10 + 2*contours + 2 + 5*points; need > len(g) || len(g)-need > 3 {
				t.Errorf("glyph %d: %d bytes for %d points", i, len(g), points)
			}
		}
	}
	return f
}

// checkImages decodes every picture and returns how many there are.
func (f *readPDF) checkImages() int {
	n := 0
	for id, o := range f.objects {
		d := o.dict()
		if d["Subtype"] != pdfName("Image") {
			continue
		}
		n++
		w, h := int(d["Width"].(float64)), int(d["Height"].(float64))
		if mask, ok := d["SMask"]; ok && f.get(mask).dict()["ColorSpace"] != pdfName("DeviceGray") {
			f.t.Errorf("picture %d's mask is not gray", id)
		}
		if d["Filter"] == pdfName("DCTDecode") {
			img, err := jpeg.Decode(bytes.NewReader(o.stream))
			if err != nil || img.Bounds().Dx() != w || img.Bounds().Dy() != h {
				f.t.Errorf("picture %d: %v, want %d by %d", id, err, w, h)
			}
			continue
		}
		channels := map[pdfName]int{"DeviceRGB": 3, "DeviceGray": 1}[d["ColorSpace"].(pdfName)]
		parms := d["DecodeParms"].(pdfDict)
		if parms["Predictor"] != 15.0 || parms["Colors"] != float64(channels) || parms["Columns"] != float64(w) {
			f.t.Errorf("picture %d: %v for %d channels of %d", id, parms, channels, w)
		}
		if got := len(f.data(o)); got != h*(1+w*channels) {
			f.t.Errorf("picture %d holds %d bytes, want %d rows of %d", id, got, h, 1+w*channels)
		}
	}
	return n
}

// checkPlace fails unless v is an explicit destination on one of pages.
func (f *readPDF) checkPlace(v any, pages []int) {
	a, _ := v.(pdfArray)
	if len(a) != 5 || a[1] != pdfName("XYZ") {
		f.t.Fatalf("a place is %v", v)
	}
	if ref, _ := a[0].(pdfRef); !slices.Contains(pages, int(ref)) {
		f.t.Errorf("a place is on object %v, which is no page", a[0])
	}
}

// checkTargets follows every link.
func (f *readPDF) checkTargets(pages []int, want int) {
	places := map[string]any{}
	names := f.get(f.get(f.trailer["Root"]).dict()["Names"]).dict()["Dests"].(pdfDict)["Names"].(pdfArray)
	last := ""
	for ; len(names) > 0; names = names[2:] {
		name := string(names[0].(pdfBytes))
		if name <= last {
			f.t.Errorf("place %q is out of order in the name tree", name)
		}
		last = name
		places[name] = names[1]
		f.checkPlace(names[1], pages)
	}
	n := 0
	for _, id := range pages {
		for _, ref := range f.get(pdfRef(id)).dict()["Annots"].(pdfArray) {
			n++
			link := f.get(ref.(pdfRef)).dict()
			r := link["Rect"].(pdfArray)
			if r[0].(float64) >= r[2].(float64) || r[1].(float64) >= r[3].(float64) {
				f.t.Errorf("a link's box is %v", r)
			}
			if act, ok := link["A"].(pdfDict); ok {
				if got := string(act["URI"].(pdfBytes)); got != "https://example.test/a%20b?q=%C3%BC(1)%01" {
					f.t.Errorf("a web address is %q, want it in plain ASCII", got)
				}
				continue
			}
			if name := string(link["Dest"].(pdfBytes)); places[name] == nil {
				f.t.Errorf("a link goes to %q, which is no place", name)
			}
		}
	}
	if n != want {
		f.t.Errorf("links = %d, want %d", n, want)
	}
}

// checkOutline walks the outline tree by its sibling links.
func (f *readPDF) checkOutline(pages []int, want int) {
	n := 0
	var walk func(ref pdfRef) int
	walk = func(ref pdfRef) int {
		d := f.get(ref).dict()
		kids := 0
		var prev any
		for k := d["First"]; k != nil; k = f.get(k).dict()["Next"] {
			e := f.get(k).dict()
			if e["Parent"] != ref || e["Prev"] != prev {
				f.t.Errorf("outline entry %v: parent %v, previous %v; want %v, %v", k, e["Parent"], e["Prev"], ref, prev)
			}
			if title := pdfText(e["Title"]); title == "" || strings.Contains(title, "\n") {
				f.t.Errorf("outline title %q", title)
			}
			f.checkPlace(e["Dest"], pages)
			prev = k
			kids++
			n++
			if grand := walk(k.(pdfRef)); grand > 0 && e["Count"] != float64(-grand) {
				f.t.Errorf("a closed entry with %d children has count %v", grand, e["Count"])
			}
		}
		if d["Last"] != prev {
			f.t.Errorf("an entry's last child is %v, want %v", d["Last"], prev)
		}
		return kids
	}
	root := f.get(f.trailer["Root"]).dict()["Outlines"].(pdfRef)
	if top := walk(root); f.get(root).dict()["Count"] != float64(top) {
		f.t.Errorf("the outline's count is %v, want %d", f.get(root).dict()["Count"], top)
	}
	if n != want {
		f.t.Errorf("outline entries = %d, want %d", n, want)
	}
}

// TestPDFOddInputGivesASafeFile draws what no widget should: the file must
// still be one a strict reader takes, with the odd draw left out.
func TestPDFOddInputGivesASafeFile(t *testing.T) {
	nan, inf := float32(math.NaN()), float32(math.Inf(1))
	good := jpegOf(t, noisy(16, 12, false))
	huge := pngOf(t, image.NewGray(image.Rect(0, 0, 1, 1)))
	huge.data = bytes.Clone(huge.data)
	binary.BigEndian.PutUint32(huge.data[16:], 1<<30) // the width its header claims
	black := color.RGBA{A: 0xff}
	for name, draw := range map[string]func(*PDFSurface){
		"no pixels":       func(s *PDFSurface) { s.DrawImageRect(image.NewRGBA(image.Rectangle{}), s.Bounds()) },
		"endless picture": func(s *PDFSurface) { s.DrawImageRect(image.NewUniform(black), s.Bounds()) },
		"cut-off JPEG":    func(s *PDFSurface) { s.DrawImageRect(testFile{good.Image, good.data[:len(good.data)/2]}, s.Bounds()) },
		"not a picture":   func(s *PDFSurface) { s.DrawImageRect(testFile{good.Image, []byte("no")}, s.Bounds()) },
		"a huge header":   func(s *PDFSurface) { s.DrawImageRect(testFile{good.Image, huge.data}, s.Bounds()) },
		"endless path":    func(s *PDFSurface) { p := &Path{}; p.MoveTo(nan, 1); p.LineTo(inf, -inf); s.Fill(p, black) },
		"empty path":      func(s *PDFSurface) { s.Fill(&Path{}, black); s.Stroke(&Path{}, 1, black) },
		"control letters": func(s *PDFSurface) {
			s.DrawText("a\x00\x01\xff\U0010FFFF", s.NewFace(FamilySans, 9, 400, false), image.Pt(5, 50), black)
		},
		"control in names": func(s *PDFSurface) {
			s.Dest("\x00)>", image.Pt(1, 1))
			s.LinkDest(s.Bounds(), "\x00)>")
			s.Bookmark(-4, "\x01)\\", image.Pt(1, 1))
		},
		"clipped away": func(s *PDFSurface) { s.SubSurface(image.Rect(900, 900, 901, 901)).FillRect(s.Bounds(), black) },
	} {
		t.Run(name, func(t *testing.T) {
			doc := NewPDFDocument(100, 100, 96)
			draw(doc.AddPage())
			var buf bytes.Buffer
			if err := doc.Write(&buf); err != nil {
				t.Fatal(err)
			}
			f := parsePDF(t, buf.Bytes())
			for i, id := range f.pages() {
				f.checkPage(i, id, map[pdfRef]*readFont{})
			}
			f.checkImages()
		})
	}
	if err := func() error { d := NewPDFDocument(0, 100, 96); d.AddPage(); return d.Write(&bytes.Buffer{}) }(); err == nil {
		t.Error("a sheet with no area is written without an error")
	}
}

// TestPDFTextCopiesAsItWasWritten shows characters that share a glyph, and
// ones drawn with several.
func TestPDFTextCopiesAsItWasWritten(t *testing.T) {
	for _, want := range []string{"a-b\u2011c\u00adz", "x\u00a0y z", "e\u0301e\u00e9", "\u0394\ufffe\u0395", "office ﬁ"} {
		doc := NewPDFDocument(400, 100, 96)
		s := doc.AddPage()
		s.DrawText(want, s.NewFace(FamilySans, 16, 400, false), image.Pt(10, 50), color.RGBA{A: 0xff})
		var buf bytes.Buffer
		if err := doc.Write(&buf); err != nil {
			t.Fatal(err)
		}
		f := parsePDF(t, buf.Bytes())
		if got := f.pageText(0); got != want {
			t.Errorf("copied %q, want %q", got, want)
		}
	}
}

// pageText is the text of every glyph sheet i shows, in the order of its
// content, read through each font's ToUnicode map.
func (f *readPDF) pageText(i int) string {
	page := f.get(pdfRef(f.pages()[i])).dict()
	fonts := page["Resources"].(pdfDict)["Font"].(pdfDict)
	got := ""
	var uni map[int]string
	for _, op := range f.operations(f.data(f.get(page["Contents"]))) {
		switch op.name {
		case "Tf":
			uni = f.toUnicode(f.get(f.get(fonts[op.args[0].(pdfName)]).dict()["ToUnicode"]))
		case "TJ":
			for _, el := range op.args[0].(pdfArray) {
				if b, ok := el.(pdfBytes); ok {
					for ; len(b) > 0; b = b[2:] {
						got += uni[int(b[0])<<8|int(b[1])]
					}
				}
			}
		}
	}
	return got
}

// TestPDFStraightColour draws a translucent colour given in another type.
func TestPDFStraightColour(t *testing.T) {
	if got := straightRGBA(color.NRGBA{R: 200, A: 0x80}); got != (color.RGBA{R: 200, A: 0x80}) {
		t.Errorf("straight colour = %v", got)
	}
}

// TestPDFLinksFollowTheContent records links, a place and an outline on a
// layer that is moved and scaled onto the sheet: each must land where the
// content landed, and a link to a place nobody declares makes none.
func TestPDFLinksFollowTheContent(t *testing.T) {
	doc := NewPDFDocument(200, 200, 72) // one point a pixel
	s := doc.AddPage()
	layer := s.NewLayer(50, 50)
	a := layer.(Annotator)
	a.LinkURL(image.Rect(0, 0, 10, 10), "https://example.test/(a)")
	a.LinkDest(image.Rect(10, 10, 20, 20), "there")
	a.LinkDest(image.Rect(20, 20, 30, 30), "nowhere")
	a.Dest("there", image.Pt(5, 5))
	a.Bookmark(1, "Top", image.Pt(0, 0))
	a.Bookmark(3, "Child", image.Pt(0, 10))
	a.Bookmark(1, "Next", image.Pt(0, 20))
	s.DrawSurfaceScaled(layer, image.Rect(100, 100, 200, 200))

	var buf bytes.Buffer
	if err := doc.Write(&buf); err != nil {
		t.Fatal(err)
	}
	raw := buf.String()
	for _, want := range []string{
		`/Rect [100 80 120 100] /A << /S /URI /URI (https://example.test/\(a\)) >>`,
		"/Rect [120 60 140 80] /Dest <7468657265>",
		"<7468657265> [3 0 R /XYZ 110 90 null]",
		"/Title (Top)", "/Title (Child)", "/PageMode /UseOutlines",
	} {
		if !strings.Contains(raw, want) {
			t.Errorf("document lacks %q", want)
		}
	}
	if n := strings.Count(raw, "/Subtype /Link"); n != 2 {
		t.Errorf("links = %d, want 2 (a place nobody declares makes no link)", n)
	}
	if !strings.Contains(raw, "/Type /Outlines /Count 2") {
		t.Error("the outline's top level is not its two level-1 entries")
	}
}

// TestPDFSharedImageIsStoredOnce draws one picture on two sheets.
func TestPDFSharedImageIsStoredOnce(t *testing.T) {
	doc := NewPDFDocument(100, 100, 96)
	img := image.NewRGBA(image.Rect(0, 0, 9, 9))
	img.SetRGBA(3, 3, color.RGBA{R: 200, A: 200})
	for range 2 {
		doc.AddPage().DrawImageRect(img, image.Rect(0, 0, 40, 40))
		doc.FinishPages()
	}
	var buf bytes.Buffer
	if err := doc.Write(&buf); err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(buf.String(), "/Subtype /Image"); n != 2 { // the picture and its mask
		t.Errorf("image objects = %d, want 2", n)
	}
	if strings.Contains(inflatePDF(t, buf.Bytes()), " gs\n") {
		t.Error("an opaque draw of a picture sets a transparency state")
	}
}
