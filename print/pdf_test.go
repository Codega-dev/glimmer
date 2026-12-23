package print_test

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/print"
)

func solidPage(w, h int, col color.RGBA) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetRGBA(x, y, col)
		}
	}
	return img
}

func TestWritePDFEmpty(t *testing.T) {
	var buf bytes.Buffer
	if err := print.WritePDF(&buf, print.Rendered{}, print.A4()); err == nil {
		t.Error("empty Rendered must return an error, not an empty PDF")
	}
}

func TestWritePDFStructure(t *testing.T) {
	spec := print.A4()
	res := print.Rendered{Images: []*image.RGBA{
		solidPage(spec.PageW, spec.PageH, color.RGBA{R: 0xff, A: 0xff}),
		solidPage(spec.PageW, spec.PageH, color.RGBA{B: 0xff, A: 0xff}),
	}}
	var buf bytes.Buffer
	if err := print.WritePDF(&buf, res, spec); err != nil {
		t.Fatalf("WritePDF: %v", err)
	}
	raw := buf.String()
	if !strings.HasPrefix(raw, "%PDF-1.4") {
		t.Error("missing %PDF-1.4 header")
	}
	if n := strings.Count(raw, "/Type /Page "); n != 2 {
		t.Errorf("/Page objects = %d, want 2", n)
	}
	if !strings.Contains(raw, "/Count 2") {
		t.Error("page tree /Count 2 missing")
	}
	if n := strings.Count(raw, "/Subtype /Image"); n != 2 {
		t.Errorf("image XObjects = %d, want 2", n)
	}
	// A4 at 96dpi = 595.50 x 842.25pt.
	if !strings.Contains(raw, "/MediaBox [0 0 595.50 842.25]") {
		t.Error("A4 MediaBox wrong; want [0 0 595.50 842.25]")
	}
	if !strings.HasSuffix(strings.TrimSpace(raw), "%%EOF") {
		t.Error("missing EOF trailer")
	}
}

func TestWritePDFXrefValid(t *testing.T) {
	spec := print.Letter()
	res := print.Rendered{Images: []*image.RGBA{solidPage(spec.PageW, spec.PageH, color.RGBA{G: 0xff, A: 0xff})}}
	var buf bytes.Buffer
	if err := print.WritePDF(&buf, res, spec); err != nil {
		t.Fatalf("WritePDF: %v", err)
	}
	raw := buf.Bytes()
	// Every xref offset must point at its object's header.
	marker := []byte("xref\n0 ")
	at := bytes.Index(raw, marker)
	if at < 0 {
		t.Fatal("no xref table")
	}
	rest := string(raw[at+len(marker):])
	var count int
	if _, err := fmt.Sscanf(rest, "%d", &count); err != nil || count < 4 {
		t.Fatalf("unexpected xref subsection %q", rest[:min(16, len(rest))])
	}
	lines := strings.Split(rest, "\n")
	// lines[0] is the object count; lines[1] the free entry; objects follow.
	for i := 1; i <= 3; i++ { // catalog, pages, page (img+content follow the same rule)
		off := 0
		fmt.Sscanf(lines[1+i], "%d", &off)
		want := fmt.Sprintf("%d 0 obj", i)
		if off <= 0 || off >= len(raw) || !strings.HasPrefix(string(raw[off:]), want) {
			t.Errorf("xref entry %d (offset %d) does not point at %q", i, off, want)
		}
	}
}

func TestWritePDFImagesDecode(t *testing.T) {
	spec := print.A4()
	red := solidPage(spec.PageW, spec.PageH, color.RGBA{R: 0xff, A: 0xff})
	res := print.Rendered{Images: []*image.RGBA{red}}
	var buf bytes.Buffer
	if err := print.WritePDF(&buf, res, spec); err != nil {
		t.Fatalf("WritePDF: %v", err)
	}
	raw := buf.Bytes()
	// Extract the first DCT stream and decode it back.
	start := bytes.Index(raw, []byte("stream\n"))
	end := bytes.Index(raw, []byte("\nendstream"))
	if start < 0 || end < start {
		t.Fatal("no image stream found")
	}
	img, err := jpeg.Decode(bytes.NewReader(raw[start+len("stream\n") : end]))
	if err != nil {
		t.Fatalf("embedded JPEG does not decode: %v", err)
	}
	if img.Bounds().Dx() != spec.PageW || img.Bounds().Dy() != spec.PageH {
		t.Errorf("decoded JPEG = %v, want %dx%d", img.Bounds(), spec.PageW, spec.PageH)
	}
	r, _, _, _ := img.At(10, 10).RGBA()
	if r < 0x8000 {
		t.Errorf("decoded red page R = %x, want predominantly red (JPEG lossy, not lossless)", r)
	}
}

func TestWritePDFInfo(t *testing.T) {
	spec := print.Letter()
	page := solidPage(spec.PageW, spec.PageH, color.RGBA{B: 0xff, A: 0xff})
	plain := print.Rendered{Images: []*image.RGBA{page}}
	withInfo := plain
	withInfo.Info = canvas.PDFInfo{Title: "Résumé (v2)", Author: `Ana\Bo`, Subject: "S", Keywords: "k1, k2"}
	var a, b, c bytes.Buffer
	for _, x := range []struct {
		res print.Rendered
		buf *bytes.Buffer
	}{{plain, &a}, {print.Rendered{Images: plain.Images, Info: canvas.PDFInfo{}}, &b}, {withInfo, &c}} {
		if err := print.WritePDF(x.buf, x.res, spec); err != nil {
			t.Fatal(err)
		}
	}
	if !bytes.Equal(a.Bytes(), b.Bytes()) {
		t.Error("an empty Info changed the raster output")
	}
	if strings.Contains(a.String(), "/Info") || strings.Contains(a.String(), "/Metadata") {
		t.Error("raster output without Info mentions /Info or /Metadata")
	}
	s := c.String()
	for _, want := range []string{"/Info 6 0 R", "/Metadata 7 0 R", "/Title <FEFF0052", `/Author (Ana\\Bo)`, "<dc:title>", "<pdf:Keywords>k1, k2</pdf:Keywords>"} {
		if !strings.Contains(s, want) {
			t.Errorf("raster output lacks %q", want)
		}
	}
	// Every xref entry points at its object header.
	raw := c.Bytes()
	at := bytes.LastIndex(raw, []byte("xref\n0 "))
	lines := strings.Split(string(raw[at:]), "\n")
	var n int
	fmt.Sscanf(lines[1], "0 %d", &n)
	if n != 8 {
		t.Fatalf("object count = %d, want 8", n)
	}
	for i := 1; i < n; i++ {
		var off int
		fmt.Sscanf(lines[2+i], "%d", &off)
		if want := fmt.Sprintf("%d 0 obj", i); off <= 0 || !strings.HasPrefix(string(raw[off:]), want) {
			t.Errorf("xref entry %d does not point at %q", i, want)
		}
	}
}

// TestWritePDFRejectsZeroDPI pins the guard on the geometry every sheet is
// scaled by: a spec that cannot describe a page is an error naming the field,
// not a division by zero and a PDF with infinite dimensions.
func TestWritePDFRejectsZeroDPI(t *testing.T) {
	res := print.Rendered{Images: []*image.RGBA{solidPage(8, 8, color.RGBA{255, 255, 255, 255})}}
	for name, spec := range map[string]print.PageSpec{
		"zero DPI":     {PageW: 8, PageH: 8, DPI: 0},
		"negative DPI": {PageW: 8, PageH: 8, DPI: -1},
		"zero width":   {PageW: 0, PageH: 8, DPI: 96},
		"zero height":  {PageW: 8, PageH: 0, DPI: 96},
	} {
		var buf bytes.Buffer
		err := print.WritePDF(&buf, res, spec)
		if err == nil {
			t.Errorf("%s: WritePDF accepted %+v, want an error", name, spec)
			continue
		}
		field := "spec.DPI"
		if spec.PageW <= 0 {
			field = "spec.PageW"
		}
		if spec.PageH <= 0 {
			field = "spec.PageH"
		}
		if !strings.Contains(err.Error(), field) {
			t.Errorf("%s: error %q does not name %s", name, err, field)
		}
		if buf.Len() != 0 {
			t.Errorf("%s: %d bytes written before the error", name, buf.Len())
		}
	}
	// A usable spec still writes.
	var buf bytes.Buffer
	if err := print.WritePDF(&buf, res, print.A4()); err != nil {
		t.Errorf("A4 WritePDF: %v", err)
	}
}
