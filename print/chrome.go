package print

import (
	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// PageContext describes the sheet a header or footer is built for.
type PageContext struct {
	// Page is the 1-based sheet number; Total the sheet count, known only
	// after pagination — hence the two-pass flow in RenderDocument.
	Page, Total int
	// ContentW is the printable width the chrome may use.
	ContentW int
}

// Chrome builds a header or footer widget for one sheet, typically
// embedding ctx.Page / ctx.Total ("Page 2 of 5"). Return nil for no
// chrome on that sheet. Chrome must be fixed-height: its height is
// measured once (with a placeholder context) and reserved from every
// sheet before pagination, so a height that varies per sheet would
// overlap content. Text width may vary freely — only height is pinned.
type Chrome func(ctx PageContext) core.Widget

// Options configures RenderDocument. The zero value prints bare content
// with DefaultHint, matching RenderPages.
type Options struct {
	// Hint resolves each block's BreakHint; nil means DefaultHint.
	Hint HintFunc
	// Header draws at the top of the content rect on every sheet.
	Header Chrome
	// Footer draws at the bottom of the content rect on every sheet.
	Footer Chrome
	// Info is the document metadata (title, author, subject, keywords) a PDF
	// writer records. The zero value writes none, leaving the file byte for
	// byte as before.
	Info canvas.PDFInfo
}

// RenderDocument runs the full print pipeline with per-sheet chrome:
// ForPrint, ApplyPrintVariants, ExpandForPrint, chrome measurement,
// pagination in the remaining space, then per-sheet Layout + Draw of
// content followed by the header and footer built with the real
// (Page, Total) context.
//
// Pass 1 measures chrome with a placeholder context ({1, 1}) and reserves
// its heights; pass 2 rebuilds it per sheet for true page numbers. When
// the reserved chrome would leave no content space, it is dropped and the
// document prints bare. RenderPages is RenderDocument with empty Options
// besides Hint. For selectable-text output see RenderVectorDocument.
func RenderDocument(root core.Widget, spec PageSpec, opts Options) Rendered {
	var out Rendered
	plan := planDocument(root, spec, opts)
	if plan == nil {
		return out
	}
	defer plan.restore()
	out.Info = opts.Info
	bg := theme.Active().Tokens.SurfaceDim
	for i, pg := range plan.pages {
		ctx := PageContext{Page: i + 1, Total: len(plan.pages), ContentW: spec.ContentW()}
		// Content flows below the header slot.
		LayoutPage(pg, spec.Margin.Left, spec.Margin.Top+plan.headerH)
		surf := canvas.NewCPUSurface(spec.PageW, spec.PageH)
		surf.FillRect(surf.Bounds(), bg)
		DrawPage(surf, pg)
		drawChrome(surf, plan, spec, ctx)
		out.Images = append(out.Images, surf.Image())
		collectOverflow(&out, pg, i+1)
	}
	return out
}

// docPlan is the shared pipeline prefix: tree selection, restyle,
// expansion, chrome measurement, and pagination. Drawing diverges per
// backend (raster CPU surfaces vs vector PDF sheets) but paginates once.
type docPlan struct {
	spec           PageSpec
	pages          []Page
	header, footer Chrome
	headerH        int
	footerH        int
	contentH       int
	restore        func()
}

// planDocument runs every stage through pagination. It returns nil for an
// empty input; otherwise the caller MUST invoke restore after drawing
// (expansion stays active through Layout and Draw so scrolled content
// paints unclipped).
func planDocument(root core.Widget, spec PageSpec, opts Options) *docPlan {
	if root == nil || spec.ContentW() <= 0 || spec.ContentH() <= 0 {
		return nil
	}
	hint := opts.Hint
	if hint == nil {
		hint = DefaultHint
	}
	root = ForPrint(root)
	ApplyPrintVariants(root)
	restore := ExpandForPrint(root)

	headerH := chromeHeight(opts.Header, spec.ContentW())
	footerH := chromeHeight(opts.Footer, spec.ContentW())
	contentH := spec.ContentH() - headerH - footerH
	header, footer := opts.Header, opts.Footer
	if contentH <= 0 {
		headerH, footerH, contentH = 0, 0, spec.ContentH()
		header, footer = nil, nil
	}
	pages := Paginate(BlocksOf(root), hint, spec.ContentW(), contentH)
	if len(pages) == 0 {
		restore()
		return nil
	}
	return &docPlan{spec: spec, pages: pages, header: header, footer: footer,
		headerH: headerH, footerH: footerH, contentH: contentH, restore: restore}
}

// drawChrome lays out and paints the plan's header and footer for one
// sheet onto any Surface (raster or vector — both position via Layout and
// paint via Draw).
func drawChrome(surf canvas.Surface, plan *docPlan, spec PageSpec, ctx PageContext) {
	if plan.header != nil {
		if w := plan.header(ctx); w != nil {
			w.Layout(render.Rect{X: spec.Margin.Left, Y: spec.Margin.Top, W: spec.ContentW(), H: plan.headerH})
			DrawPage(surf, Page{Items: []Placed{{Widget: w}}})
		}
	}
	if plan.footer != nil {
		if w := plan.footer(ctx); w != nil {
			w.Layout(render.Rect{X: spec.Margin.Left, Y: spec.Margin.Top + plan.headerH + plan.contentH, W: spec.ContentW(), H: plan.footerH})
			DrawPage(surf, Page{Items: []Placed{{Widget: w}}})
		}
	}
}

// collectOverflow records every overflowing block of one paginated sheet.
func collectOverflow(out *Rendered, pg Page, page int) {
	for _, it := range pg.Items {
		if it.Overflow {
			out.Overflow = append(out.Overflow, OverflowNote{
				Page:   page,
				ID:     it.Widget.ID(),
				Height: it.Bounds.H,
			})
		}
	}
}

// chromeHeight measures chrome's fixed height at content width with a
// placeholder context. Zero when chrome is nil or builds nothing.
func chromeHeight(ch Chrome, contentW int) int {
	if ch == nil {
		return 0
	}
	w := ch(PageContext{Page: 1, Total: 1, ContentW: contentW})
	if w == nil {
		return 0
	}
	return w.Measure(render.Constraints{MaxW: contentW}).H
}
