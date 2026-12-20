package canvas

import (
	"bytes"
	"compress/zlib"
	"fmt"
	"image"
	"image/color"
	"io"
	"strings"
	"testing"
)

// TestPDFSurfaceRecordsOps draws one of everything and checks the document
// serializes each kind: rect fill, stroked path, text run, image blit.
func TestPDFSurfaceRecordsOps(t *testing.T) {
	doc := NewPDFDocument(200, 200, 96)
	s := doc.AddPage()
	s.FillRect(image.Rect(10, 10, 50, 50), color.RGBA{R: 0xff, A: 0xff})
	var p Path
	p.RoundedRect(image.Rect(60, 60, 120, 120), 8)
	s.Stroke(&p, 2, color.RGBA{A: 0xff})
	face := cpuFaceFor(FamilySans, 14, 400, false)
	s.DrawText("hi", face, image.Point{X: 10, Y: 100}, color.RGBA{A: 0xff})
	s.DrawImageRect(image.NewRGBA(image.Rect(0, 0, 8, 8)), image.Rect(0, 150, 8, 158))

	var buf bytes.Buffer
	if err := doc.Write(&buf); err != nil {
		t.Fatalf("Write: %v", err)
	}
	raw := inflatePDF(t, buf.Bytes())
	for _, want := range []string{"re f", "\nS\n", "TJ", "Do", "/Type0", "/ToUnicode", "FontFile2"} {
		if !strings.Contains(raw, want) {
			t.Errorf("document missing %q", want)
		}
	}
}

// inflatePDF returns raw with every Flate stream replaced by its text, the
// form the assertions below read.
func inflatePDF(t *testing.T, raw []byte) string {
	t.Helper()
	var out strings.Builder
	for {
		i := bytes.Index(raw, []byte("stream\n"))
		if i < 0 {
			out.Write(raw)
			return out.String()
		}
		i += len("stream\n")
		end := i + bytes.Index(raw[i:], []byte("\nendstream"))
		out.Write(raw[:i])
		body := raw[i:end]
		if r, err := zlib.NewReader(bytes.NewReader(body)); err == nil {
			if plain, err := io.ReadAll(r); err == nil {
				body = plain
			}
		}
		out.Write(body)
		out.WriteString("\nendstream")
		raw = raw[end+len("\nendstream"):]
	}
}

// extractPDFText is a minimal consumer-grade check: rebuild the ToUnicode
// map, then decode every TJ-shown hex run back to a string.
func extractPDFText(t *testing.T, raw []byte) string {
	t.Helper()
	s := inflatePDF(t, raw)
	// One ToUnicode table per font, in the order the fonts are named.
	var tables []map[string]rune
	for _, line := range strings.Split(s, "\n") {
		if strings.HasSuffix(line, "begincmap") {
			tables = append(tables, map[string]rune{})
		}
		var cid, u string
		if n, _ := fmt.Sscanf(strings.TrimSpace(line), "<%4s> <%4s>", &cid, &u); n == 2 && len(tables) > 0 {
			var r rune
			fmt.Sscanf(u, "%04X", &r)
			tables[len(tables)-1][cid] = r
		}
	}
	// Shown runs: hex groups inside TJ lines, in the font last selected.
	var out strings.Builder
	font := 0
	for _, line := range strings.Split(s, "\n") {
		if strings.HasSuffix(line, " Tf") {
			fmt.Sscanf(line, "/F%d", &font)
		}
		if !strings.HasSuffix(line, "TJ") || font < 1 || font > len(tables) {
			continue
		}
		for len(line) > 0 {
			i := strings.Index(line, "<")
			j := strings.Index(line, ">")
			if i < 0 || j < i {
				break
			}
			hex := line[i+1 : j]
			line = line[j+1:]
			for k := 0; k+4 <= len(hex); k += 4 {
				if r, ok := tables[font-1][hex[k:k+4]]; ok {
					out.WriteRune(r)
				}
			}
		}
	}
	return out.String()
}

// TestPDFTextExtractable is the whole point of the vector backend:
// drawn text comes back out through ToUnicode.
func TestPDFTextExtractable(t *testing.T) {
	doc := NewPDFDocument(400, 200, 96)
	s := doc.AddPage()
	face := cpuFaceFor(FamilySans, 16, 400, false)
	s.DrawText("Hello PDF", face, image.Point{X: 20, Y: 60}, color.RGBA{A: 0xff})
	bold := cpuFaceFor(FamilySans, 16, 700, false)
	s.DrawText("Bold", bold, image.Point{X: 20, Y: 100}, color.RGBA{A: 0xff})

	var buf bytes.Buffer
	if err := doc.Write(&buf); err != nil {
		t.Fatalf("Write: %v", err)
	}
	if got := extractPDFText(t, buf.Bytes()); got != "Hello PDFBold" {
		t.Errorf("extracted %q, want %q", got, "Hello PDFBold")
	}
	raw := inflatePDF(t, buf.Bytes())
	// Each weight is its own cut, so bold is the typeface's bold and no
	// stroke fakes it.
	if n := strings.Count(raw, "/Subtype /Type0"); n != 2 {
		t.Errorf("Type0 fonts = %d, want 2 (one cut per weight)", n)
	}
	if strings.Contains(raw, " Tr") {
		t.Error("bold run sets a text rendering mode, want a real bold cut")
	}
	// A TJ array holds hex strings, never a literal string around one.
	if strings.Contains(raw, "(<") {
		t.Error("text is shown as literal strings, which no reader can decode")
	}
}

// TestPDFObliqueSkewedMatrix pins the vector analogue of the raster
// shear: an oblique face (faux italic over upright bytes) emits a skewed
// text matrix instead of a plain translate, while the text stays
// extractable and the upright control emits no skew.
func TestPDFObliqueSkewedMatrix(t *testing.T) {
	doc := NewPDFDocument(400, 200, 96)
	s := doc.AddPage()
	upright := cpuFaceFor(FamilySans, 16, 400, false)
	s.DrawText("plain", upright, image.Point{X: 20, Y: 60}, color.RGBA{A: 0xff})
	oblique := newGoTextFace(bundledSource(FamilySans, false), 16, 400, true)
	oblique.oblique = true
	s.DrawText("slanted", oblique, image.Point{X: 20, Y: 100}, color.RGBA{A: 0xff})

	var buf bytes.Buffer
	if err := doc.Write(&buf); err != nil {
		t.Fatalf("Write: %v", err)
	}
	raw := inflatePDF(t, buf.Bytes())
	if got := extractPDFText(t, buf.Bytes()); got != "plainslanted" {
		t.Errorf("extracted %q, want %q", got, "plainslanted")
	}
	// Skewed matrix for the oblique run: "1 0 <skew> 1 x y Tm".
	if !strings.Contains(raw, " Tm\n") {
		t.Error("oblique run missing skewed text matrix (Tm)")
	}
	if !strings.Contains(raw, pdfFine(ObliqueSkew)) {
		t.Errorf("skew factor %s missing from stream", pdfFine(ObliqueSkew))
	}
	// Exactly one Tm: the upright run still emits a plain Td.
	if n := strings.Count(raw, " Tm\n"); n != 1 {
		t.Errorf("Tm count = %d, want 1 (oblique run only)", n)
	}
}

// TestPDFAxisSlantNeedsNoMatrix pins the axis counterpart: a slanted
// (slnt-variation) face shapes slanted outlines in the shaper, so the
// emitter writes a plain Td like any other run — skew matrices are the
// shear-synthesis path only.
func TestPDFAxisSlantNeedsNoMatrix(t *testing.T) {
	doc := NewPDFDocument(400, 200, 96)
	s := doc.AddPage()
	slanted := newGoTextFace(bundledSource(FamilySans, false), 16, 400, true)
	slanted.slant = -10
	s.DrawText("slanted", slanted, image.Point{X: 20, Y: 100}, color.RGBA{A: 0xff})

	var buf bytes.Buffer
	if err := doc.Write(&buf); err != nil {
		t.Fatalf("Write: %v", err)
	}
	raw := inflatePDF(t, buf.Bytes())
	if got := extractPDFText(t, buf.Bytes()); got != "slanted" {
		t.Errorf("extracted %q, want %q", got, "slanted")
	}
	if strings.Contains(raw, " Tm\n") {
		t.Error("axis-slanted run emitted a skew matrix: slant lives in the shaped outlines, not the matrix")
	}
}

// TestPDFYFlip pins the coordinate conversion: a rect at y=10 on a
// 100px sheet lands at (100−10−h) in points.
func TestPDFYFlip(t *testing.T) {
	doc := NewPDFDocument(100, 100, 96) // k = 0.75
	s := doc.AddPage()
	s.FillRect(image.Rect(0, 10, 20, 30), color.RGBA{A: 0xff})
	var buf bytes.Buffer
	if err := doc.Write(&buf); err != nil {
		t.Fatalf("Write: %v", err)
	}
	// Rect y=10..30 (h=20) on a 100px sheet: the flipped top is
	// (100−30)×0.75 = 52.50pt, height 20×0.75 = 15pt.
	if !strings.Contains(inflatePDF(t, buf.Bytes()), "0 52.50 15 15 re f") {
		t.Errorf("flipped rect missing;\n%s", buf.String())
	}
}

// TestPDFClipAndAlpha covers the run grouping: a subview clip emits W n,
// a translucent fill emits an ExtGState reference.
func TestPDFClipAndAlpha(t *testing.T) {
	doc := NewPDFDocument(100, 100, 96)
	s := doc.AddPage()
	sub := s.SubSurface(image.Rect(0, 0, 50, 50))
	sub.FillRect(image.Rect(0, 0, 50, 50), color.RGBA{R: 0xff, A: 0xff})
	s.FillRect(image.Rect(60, 60, 90, 90), color.RGBA{B: 0xff, A: 0x80})
	var buf bytes.Buffer
	if err := doc.Write(&buf); err != nil {
		t.Fatalf("Write: %v", err)
	}
	raw := inflatePDF(t, buf.Bytes())
	if !strings.Contains(raw, "W n") {
		t.Error("subview clip (W n) missing")
	}
	// 0x80 alpha → 0.502 effective, named GS502, emitted as 0.50.
	if !strings.Contains(raw, "/GS502") || !strings.Contains(raw, "/ca 0.50") {
		t.Error("translucent fill missing ExtGState reference")
	}
	// The opaque run must NOT carry a graphics state.
	if strings.Contains(raw, "re f\nQ") && strings.Count(raw, " gs\n") != 1 {
		t.Errorf("want exactly 1 gs (translucent run only), got %d", strings.Count(raw, " gs\n"))
	}
}

// TestPDFDualFaceUnwraps proves surfaces-created faces and DualFace CPU
// halves both shape; a foreign face is skipped, not mangled.
func TestPDFDualFaceUnwraps(t *testing.T) {
	doc := NewPDFDocument(200, 100, 96)
	s := doc.AddPage()
	dual := &DualFace{CPU: cpuFaceFor(FamilyMono, 12, 400, false)}
	s.DrawText("mono", dual, image.Point{X: 5, Y: 20}, color.RGBA{A: 0xff})
	s.DrawText("nope", foreignFace{}, image.Point{X: 5, Y: 40}, color.RGBA{A: 0xff})
	var buf bytes.Buffer
	if err := doc.Write(&buf); err != nil {
		t.Fatalf("Write: %v", err)
	}
	if got := extractPDFText(t, buf.Bytes()); got != "mono" {
		t.Errorf("extracted %q, want %q (foreign face must not emit)", got, "mono")
	}
}

type foreignFace struct{}

func (foreignFace) Height() int               { return 10 }
func (foreignFace) Ascent() int               { return 8 }
func (foreignFace) Advance(string) int        { return 5 }
func (foreignFace) CapHeight() int            { return 7 }
func (foreignFace) CaretOffsets(string) []int { return []int{0} }

// TestPDFXrefValid mirrors the raster guarantee: every xref offset points
// at its object header.
func TestPDFXrefValid(t *testing.T) {
	doc := NewPDFDocument(100, 100, 96)
	s := doc.AddPage()
	s.FillRect(image.Rect(0, 0, 10, 10), color.RGBA{A: 0xff})
	var buf bytes.Buffer
	if err := doc.Write(&buf); err != nil {
		t.Fatalf("Write: %v", err)
	}
	raw := buf.Bytes()
	at := bytes.Index(raw, []byte("xref\n0 "))
	if at < 0 {
		t.Fatal("no xref table")
	}
	lines := strings.Split(string(raw[at+len("xref\n0 "):]), "\n")
	for i := 1; i <= 2; i++ { // catalog, page tree
		off := 0
		fmt.Sscanf(lines[1+i], "%d", &off)
		want := fmt.Sprintf("%d 0 obj", i)
		if off <= 0 || off >= len(raw) || !strings.HasPrefix(string(raw[off:]), want) {
			t.Errorf("xref entry %d (offset %d) does not point at %q", i, off, want)
		}
	}
}

// TestPDFEmptyErrors keeps the raster contract: no sheets, no document.
func TestPDFEmptyErrors(t *testing.T) {
	var buf bytes.Buffer
	if err := NewPDFDocument(100, 100, 96).Write(&buf); err == nil {
		t.Error("empty document must return an error")
	}
}
