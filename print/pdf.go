package print

import (
	"bytes"
	"fmt"
	"image/jpeg"
	"io"
)

// pdfPointsPerInch is the PDF user-space unit: 72 points per inch.
const pdfPointsPerInch = 72

// WritePDF writes res as a raster PDF — one full-sheet JPEG per page — to
// w. Page dimensions come from spec at its DPI (spec pixels scaled by
// 72/DPI into points), so an A4 spec yields a true A4 document. Images are
// JPEG-encoded at quality 85: photographic content stays compact while
// text and rules remain legible; the file is larger than a future vector
// encoding but pixel-identical to the screen.
//
// The writer is stdlib-only (no PDF dependency, no cgo): catalog, page
// tree, per-page image XObjects (DCTDecode) and content streams, with a
// validated cross-reference table. It returns an error when res holds no
// pages, and when spec cannot describe a page: a non-positive PageW, PageH or
// DPI would scale every sheet to an infinite dimension.
func WritePDF(w io.Writer, res Rendered, spec PageSpec) error {
	if len(res.Images) == 0 {
		return fmt.Errorf("print.WritePDF: no pages to write")
	}
	if err := spec.checkPage("WritePDF"); err != nil {
		return err
	}
	pw := float64(spec.PageW) * pdfPointsPerInch / float64(spec.DPI)
	ph := float64(spec.PageH) * pdfPointsPerInch / float64(spec.DPI)

	// Object numbering: 1 = catalog, 2 = page tree, then per page
	// (page, image, content) triples.
	nPages := len(res.Images)
	nextID := 3
	pageIDs := make([]int, nPages)
	for i := range pageIDs {
		pageIDs[i] = nextID
		nextID += 3
	}

	// Document metadata takes the two ids after the pages, so a document
	// without it is numbered exactly as before.
	infoID, xmpID := 0, 0
	if !res.Info.IsZero() {
		infoID, xmpID = nextID, nextID+1
	}

	var buf bytes.Buffer
	fmt.Fprint(&buf, "%PDF-1.4\n")
	offsets := []int{0} // object 0 (free entry); offsets[1] = byte offset of obj 1
	writeObj := func(id int, body func()) {
		offsets = append(offsets, buf.Len())
		fmt.Fprintf(&buf, "%d 0 obj\n", id)
		body()
		fmt.Fprint(&buf, "endobj\n")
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
		fmt.Fprintf(&buf, "] /Count %d >>\n", nPages)
	})

	for i, img := range res.Images {
		var jpg bytes.Buffer
		if err := jpeg.Encode(&jpg, img, &jpeg.Options{Quality: 85}); err != nil {
			return fmt.Errorf("print.WritePDF: encode page %d: %w", i+1, err)
		}
		pageID, imgID, contentID := pageIDs[i], pageIDs[i]+1, pageIDs[i]+2
		name := fmt.Sprintf("Im%d", i)
		writeObj(pageID, func() {
			fmt.Fprintf(&buf, "<< /Type /Page /Parent 2 0 R /MediaBox [0 0 %s %s] /Resources << /XObject << /%s %d 0 R >> >> /Contents %d 0 R >>\n",
				num(pw), num(ph), name, imgID, contentID)
		})
		writeObj(imgID, func() {
			b := img.Bounds()
			fmt.Fprintf(&buf, "<< /Type /XObject /Subtype /Image /Width %d /Height %d /ColorSpace /DeviceRGB /BitsPerComponent 8 /Filter /DCTDecode /Length %d >>\nstream\n",
				b.Dx(), b.Dy(), jpg.Len())
			buf.Write(jpg.Bytes())
			fmt.Fprint(&buf, "\nendstream\n")
		})
		content := fmt.Sprintf("q %s 0 0 %s 0 0 cm /%s Do Q", num(pw), num(ph), name)
		writeObj(contentID, func() {
			fmt.Fprintf(&buf, "<< /Length %d >>\nstream\n%s\nendstream\n", len(content), content)
		})
	}

	if infoID != 0 {
		infoDict, xmpDict, xmp := res.Info.PDFInfoObjects()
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

// num formats a float for PDF output without exponent notation.
func num(f float64) string {
	return fmt.Sprintf("%.2f", f)
}
