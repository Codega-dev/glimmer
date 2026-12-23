package print

import (
	"fmt"
	"slices"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// PageOf is the 1-based sheet a named place is on (see Anchored), or 0 for a
// name no block declares.
type PageOf func(name string) int

// Section is one run of sheets of a longer document with its own running
// header and footer: a cover, a contents list, the pages themselves. Each
// section starts a fresh sheet, and sheets are numbered through the document.
type Section struct {
	// Blocks are the section's blocks, in order.
	Blocks []core.Widget
	// Build, used instead of Blocks, makes blocks that show page numbers. It
	// runs once with a PageOf that answers 0, to learn how many sheets the
	// section takes, and again with the real one, so a page number must not
	// change a block's height.
	Build func(page PageOf) []core.Widget
	// Header and Footer draw on every sheet of the section, as in Options.
	Header, Footer Chrome
	// FullBleed drops the margins, for a cover that paints to the edge.
	FullBleed bool
}

// sectionPlan is a section laid out onto sheets.
type sectionPlan struct {
	spec             PageSpec
	headerH, footerH int
	pages            []Page
}

// RenderSections draws sections, in order, as one vector document. Blocks are
// paginated and drawn as RenderVectorDocument does, but taken as they are:
// they are made for paper already, so no Print variant or BuildPrint is
// applied. It finishes a sheet before it draws the next one, so memory follows
// the largest sheet's pictures, not the document's.
//
// The caller owns the theme, as with RenderDocument. Options.Header and
// Options.Footer are the chrome of a section that sets neither and is not
// FullBleed. A section without blocks takes no sheet.
//
// **Ensures:** sections is not changed.
// **On no sheets, or a header and footer that leave a section no room:** it
// returns an error. So does a spec that cannot describe a page — a
// non-positive PageW, PageH or DPI, which would scale the sheets to an
// infinite dimension.
func RenderSections(sections []Section, spec PageSpec, opts Options) (*canvas.PDFDocument, error) {
	if err := spec.checkPage("RenderSections"); err != nil {
		return nil, err
	}
	sections = slices.Clone(sections)
	hint := opts.Hint
	if hint == nil {
		hint = DefaultHint
	}
	plans := make([]sectionPlan, len(sections))
	lay := func(i int, page PageOf) error {
		s := sections[i]
		blocks := s.Blocks
		if s.Build != nil {
			blocks = s.Build(page)
		}
		p := sectionPlan{spec: spec}
		if s.FullBleed {
			p.spec.Margin = render.Box{}
		}
		p.headerH = chromeHeight(s.Header, p.spec.ContentW())
		p.footerH = chromeHeight(s.Footer, p.spec.ContentW())
		contentH := p.spec.ContentH() - p.headerH - p.footerH
		if len(blocks) > 0 && (contentH <= 0 || p.spec.ContentW() <= 0) {
			return fmt.Errorf("print.RenderSections: section %d has %d by %d pixels left for its blocks", i+1, p.spec.ContentW(), contentH)
		}
		p.pages = Paginate(blocks, hint, p.spec.ContentW(), contentH)
		plans[i] = p
		return nil
	}
	for i := range sections {
		if sections[i].Header == nil && sections[i].Footer == nil && !sections[i].FullBleed {
			sections[i].Header, sections[i].Footer = opts.Header, opts.Footer
		}
		if err := lay(i, func(string) int { return 0 }); err != nil {
			return nil, err
		}
	}
	where := placesOf(plans)
	for i := range sections {
		if sections[i].Build != nil {
			if err := lay(i, func(name string) int { return where[name] }); err != nil {
				return nil, err
			}
		}
	}
	total := 0
	for _, p := range plans {
		total += len(p.pages)
	}
	if total == 0 {
		return nil, fmt.Errorf("print.RenderSections: nothing to render")
	}

	doc := canvas.NewPDFDocument(spec.PageW, spec.PageH, spec.DPI)
	doc.SetInfo(opts.Info)
	bg := theme.Active().Tokens.SurfaceDim
	n := 0
	for i, p := range plans {
		chrome := &docPlan{header: sections[i].Header, footer: sections[i].Footer, headerH: p.headerH,
			footerH: p.footerH, contentH: p.spec.ContentH() - p.headerH - p.footerH}
		for _, pg := range p.pages {
			n++
			surf := doc.AddPage()
			surf.FillRect(surf.Bounds(), bg)
			LayoutPage(pg, p.spec.Margin.Left, p.spec.Margin.Top+p.headerH)
			DrawPage(surf, pg)
			drawChrome(surf, chrome, p.spec, PageContext{Page: n, Total: total, ContentW: p.spec.ContentW()})
			doc.FinishPages()
		}
	}
	return doc, nil
}

// placesOf maps every named place of the plans to its sheet number.
func placesOf(plans []sectionPlan) map[string]int {
	where := map[string]int{}
	n := 0
	for _, p := range plans {
		for _, pg := range p.pages {
			n++
			for _, it := range pg.Items {
				a, ok := it.Widget.(Anchored)
				if !ok {
					continue
				}
				for _, name := range a.PrintAnchors() {
					if _, taken := where[name]; !taken {
						where[name] = n
					}
				}
			}
		}
	}
	return where
}
