package print

import (
	"fmt"
	"io"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/theme"
)

// RenderVectorDocument runs the full print pipeline — ForPrint,
// ApplyPrintVariants, ExpandForPrint, chrome measurement, pagination —
// but records vector ops onto PDF sheets instead of rasterising: text
// stays selectable, shapes stay sharp at any zoom, and files stay small.
//
// The caller owns the theme, as with RenderDocument. It returns an error for
// empty input, and for a spec that cannot describe a page — a non-positive
// PageW, PageH or DPI, which would scale the sheets to an infinite dimension.
func RenderVectorDocument(root core.Widget, spec PageSpec, opts Options) (*canvas.PDFDocument, error) {
	if err := spec.checkPage("RenderVectorDocument"); err != nil {
		return nil, err
	}
	plan := planDocument(root, spec, opts)
	if plan == nil {
		return nil, fmt.Errorf("print.RenderVectorDocument: nothing to render")
	}
	defer plan.restore()
	doc := canvas.NewPDFDocument(spec.PageW, spec.PageH, spec.DPI)
	doc.SetInfo(opts.Info)
	bg := theme.Active().Tokens.SurfaceDim
	// Paint the sheet background explicitly: raster pages fill
	// SurfaceDim, and vector sheets must match.
	for i, pg := range plan.pages {
		ctx := PageContext{Page: i + 1, Total: len(plan.pages), ContentW: spec.ContentW()}
		surf := doc.AddPage()
		surf.FillRect(surf.Bounds(), bg)
		LayoutPage(pg, spec.Margin.Left, spec.Margin.Top+plan.headerH)
		DrawPage(surf, pg)
		drawChrome(surf, plan, spec, ctx)
		doc.FinishPages()
	}
	return doc, nil
}

// WriteVectorPDF serializes a vector document to w.
func WriteVectorPDF(w io.Writer, doc *canvas.PDFDocument) error {
	if doc == nil {
		return fmt.Errorf("print.WriteVectorPDF: nil document")
	}
	return doc.Write(w)
}
