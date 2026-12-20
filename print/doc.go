// Package print paginates a glimmer widget tree onto fixed-size pages for
// printing and PDF export.
//
// The pipeline mirrors the headless render path (Measure, Layout, Draw onto
// a canvas.Surface) with one extra stage: before drawing, the print engine
// flows the root's top-level children across pages of PageSpec.ContentH(),
// honouring each block's BreakHint. Every block is atomic unless its widget
// implements Splitter — a block taller than one page is asked to shrink
// (Fitter) or lands alone with Placed.Overflow set so the caller can shrink,
// scale, or warn.
//
// Print-specific presentation follows the variant convention, not a parallel
// widget set: a widget that wants a printer-friendly look registers a
// catalog.Variant named PrintVariantName ("Print"); ApplyPrintVariants walks
// the tree and applies it wherever present. A page that needs a different
// composition (not just a restyle) implements Builder.BuildPrint.
//
// **invariant:** Paginate only calls Measure on its inputs — never Layout,
// Draw, or any mutating method — so pagination has no visible side effects
// and can run repeatedly over the same tree.
// **invariant:** every Placed.Bounds lies within its page's content rect
// (except an Overflow block, whose height may exceed it); pages never
// silently clip — overflow is reported, not hidden.
// **invariant:** RenderPages expands every core.PrintExpander before
// paginating and restores it before returning — scrolled content always
// prints in full, and the screen tree is never left in print form.
package print
