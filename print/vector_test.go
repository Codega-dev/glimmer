package print_test

import (
	"bytes"
	"compress/zlib"
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/print"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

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

// vectorText extracts shown strings through the document's ToUnicode map.
func vectorText(t *testing.T, raw []byte) string {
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

func vectorReport() core.Widget {
	title := inputs.NewLabel("v-title", "Vector Report")
	title.Typography = theme.UITextStyleTitle
	body := inputs.NewLabel("v-body", "Selectable text lives here")
	body.Wrap = true
	root := inputs.NewContainer("v-root")
	root.SetLayout(layout.NewVerticalLayout(8))
	root.AddChild(title)
	root.AddChild(body)
	return root
}

func TestRenderVectorDocumentText(t *testing.T) {
	theme.SetTheme(themes.Light())
	doc, err := print.RenderVectorDocument(vectorReport(), print.A4(), print.Options{})
	if err != nil {
		t.Fatalf("RenderVectorDocument: %v", err)
	}
	var buf bytes.Buffer
	if err := print.WriteVectorPDF(&buf, doc); err != nil {
		t.Fatalf("WriteVectorPDF: %v", err)
	}
	raw := buf.String()
	if !strings.HasPrefix(raw, "%PDF-1.4") {
		t.Error("missing PDF header")
	}
	if got := vectorText(t, buf.Bytes()); !strings.Contains(got, "Vector Report") || !strings.Contains(got, "Selectable text lives here") {
		t.Errorf("extracted %q, want both report strings", got)
	}
	// A4 media box in points.
	if !strings.Contains(raw, "/MediaBox [0 0 595.50 842.25]") {
		t.Error("A4 vector MediaBox wrong")
	}
}

func TestRenderVectorParityWithRaster(t *testing.T) {
	theme.SetTheme(themes.Light())
	spec := print.PageSpec{PageW: 400, PageH: 300, DPI: 96}
	raster := print.RenderPages(vectorReport(), spec, nil)
	doc, err := print.RenderVectorDocument(vectorReport(), spec, print.Options{})
	if err != nil {
		t.Fatalf("RenderVectorDocument: %v", err)
	}
	var buf bytes.Buffer
	if err := print.WriteVectorPDF(&buf, doc); err != nil {
		t.Fatalf("WriteVectorPDF: %v", err)
	}
	// One vector sheet per raster sheet.
	if n := strings.Count(buf.String(), "/Type /Page "); n != len(raster.Images) {
		t.Errorf("vector sheets = %d, raster sheets = %d", n, len(raster.Images))
	}
}

func TestRenderVectorEmpty(t *testing.T) {
	if _, err := print.RenderVectorDocument(nil, print.A4(), print.Options{}); err == nil {
		t.Error("nil root must return an error")
	}
	if err := print.WriteVectorPDF(&bytes.Buffer{}, nil); err == nil {
		t.Error("nil document must return an error")
	}
}

func TestRenderVectorDocumentInfo(t *testing.T) {
	theme.SetTheme(themes.Light())
	write := func(opts print.Options) string {
		doc, err := print.RenderVectorDocument(vectorReport(), print.A4(), opts)
		if err != nil {
			t.Fatal(err)
		}
		var buf bytes.Buffer
		if err := print.WriteVectorPDF(&buf, doc); err != nil {
			t.Fatal(err)
		}
		return buf.String()
	}
	plain := write(print.Options{})
	if write(print.Options{Info: canvas.PDFInfo{}}) != plain {
		t.Error("an empty Info changed the vector output")
	}
	if strings.Contains(plain, "/Info") || strings.Contains(plain, "/Metadata") {
		t.Error("vector output without Info mentions /Info or /Metadata")
	}
	got := write(print.Options{Info: canvas.PDFInfo{Title: "Naïve (plan)", Author: "Ana", Subject: "S", Keywords: "k"}})
	for _, want := range []string{"/Title <FEFF004E", "/Author (Ana)", "/Metadata ", "<dc:creator>", "/Info "} {
		if !strings.Contains(got, want) {
			t.Errorf("vector output lacks %q", want)
		}
	}
}
