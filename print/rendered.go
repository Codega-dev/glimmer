package print

import (
	"image"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
)

// OverflowNote marks a block taller than the full content height. It was
// placed alone on its page — never clipped — so the caller can shrink,
// scale, split, or warn.
type OverflowNote struct {
	Page   int // 1-based page number holding the block
	ID     string
	Height int
}

// Rendered is the output of RenderPages: one page image per sheet plus
// any overflow notes. Images are PageW x PageH at the spec's DPI, ready
// to encode (png.Encode) or embed one-per-page into a PDF.
type Rendered struct {
	Images   []*image.RGBA
	Overflow []OverflowNote
	// Info is the metadata WritePDF records, copied from Options.Info.
	Info canvas.PDFInfo
}

// RenderPages runs the full print pipeline for root on spec in one call:
// ForPrint (a BuildPrint override wins), ApplyPrintVariants (registered
// Print variants), ExpandForPrint (scrolled content in full), Paginate
// over the top-level blocks, then per-page Layout + Draw to a page-sized
// CPU surface filled with the theme's SurfaceDim.
//
// The caller owns the theme — set it (usually themes.Light()) before
// calling. RenderPages reads the active theme but never changes it, and
// it never touches the screen tree beyond Measure/Layout/Draw, so it runs
// headless: no window, no GPU, no cgo. hint nil means DefaultHint.
// A nil root or degenerate spec yields no images.
//
// For headers and footers, use RenderDocument.
func RenderPages(root core.Widget, spec PageSpec, hint HintFunc) Rendered {
	return RenderDocument(root, spec, Options{Hint: hint})
}
