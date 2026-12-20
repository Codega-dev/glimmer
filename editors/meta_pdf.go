package editors

import (
	"strconv"
	"strings"

	"github.com/ricochet2200/glimmer/canvas"
)

// PDFInfoFor maps a document's metadata to the PDF /Info and XMP fields:
// title to Title, authors to Author (joined by "; "), description to Subject
// and tags to Keywords (joined by ", ").
//
// **Requires:** meta may be nil.
// **Ensures:** it follows MetaExport's PDF target, so a field flagged
// internal never appears and nothing beyond those four slots does; text
// values keep their source spelling (a title written 1.10 stays 1.10).
// **On nil or invalid meta:** it returns the zero PDFInfo, which writes
// nothing.
func PDFInfoFor(meta *Meta, schema MetaSchema) canvas.PDFInfo {
	exp := MetaExport(meta, schema, MetaExportPDF)
	text := func(slot MetaStandard, join string) string {
		v, ok := exp.Standard[slot]
		if !ok {
			return ""
		}
		return pdfSlotText(v, join)
	}
	return canvas.PDFInfo{
		Title:    text(MetaTitle, "; "),
		Author:   text(MetaAuthors, "; "),
		Subject:  text(MetaDescription, "\n"),
		Keywords: text(MetaTags, ", "),
	}
}

// pdfSlotText flattens a slot value to the text a PDF field holds. Maps
// have no text form and give "".
func pdfSlotText(v MetaValue, join string) string {
	switch v.Kind {
	case MetaString, MetaDate:
		return v.Str
	case MetaNumber:
		return strconv.FormatFloat(v.Num, 'f', -1, 64)
	case MetaBool:
		return strconv.FormatBool(v.Bool)
	case MetaList:
		var parts []string
		for _, it := range v.Items {
			if t := pdfSlotText(it, join); t != "" {
				parts = append(parts, t)
			}
		}
		return strings.Join(parts, join)
	}
	return ""
}
