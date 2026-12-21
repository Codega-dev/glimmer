package themes

import (
	"image/color"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// PrintDPI is the density a document is laid out at for paper, and PrintScale
// the UI scale that goes with it: three device pixels to a logical one, so
// text and lines land within a quarter point of where they should be.
const (
	PrintScale = 3
	PrintDPI   = 96 * PrintScale
)

// paperBase is the type base of a printed document: the document paragraph
// comes out just under 10 points.
const paperBase = 16

// paperLeading is the line spacing of printed paragraphs over the face's own
// line height: a sheet holds a longer column than a window, read closer.
const paperLeading = 1.15

// Paper builds the theme a document prints with from a screen theme's tokens.
// The sheet is white whatever the screen's ground is: ink on paper has no
// elevation to show, and a tinted ground would print as a gray page. Raised
// fills (a table's header, code) become light tints of Primary, so a page
// keeps the theme's hue. Ink, accents, faces and shape are the theme's own; a
// dark theme's grounds and ink are replaced by the light theme's. Every colour
// text is set in is darkened until it reads on the darkest of those tints.
//
// Headings step down faster than on screen, where a page shows few of them at
// once, and the first level takes Primary.
//
// It builds at the current render.UIScale, like every theme.
func Paper(t theme.Tokens) *theme.Theme {
	white := color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
	if IsDarkTokens(t) {
		light := LightTokens()
		t.OnSurface, t.OnSurfaceVariant = light.OnSurface, light.OnSurfaceVariant
		t.Outline, t.OutlineVariant = light.Outline, light.OutlineVariant
		t.OnPrimary, t.LinkText = color.RGBA{}, color.RGBA{}
	}
	// The darkest tint follows Primary and Primary has to read on it: each step
	// darkens both a little, and the first that changes nothing is the answer.
	for {
		t.SurfaceVariant = render.MixRGB(white, t.Primary, 0.10)
		darker := reads(t.Primary, t.SurfaceVariant)
		if darker == t.Primary {
			break
		}
		t.Primary = darker
	}
	if render.ContrastRatio(t.Primary, t.OnPrimary) < render.TextContrastMin {
		t.OnPrimary = color.RGBA{} // written for a lighter Primary; derived anew
	}
	t.OnSurface, t.OnSurfaceVariant = reads(t.OnSurface, t.SurfaceVariant), reads(t.OnSurfaceVariant, t.SurfaceVariant)
	if t.LinkText.A != 0 {
		t.LinkText = reads(t.LinkText, t.SurfaceVariant)
	}
	t.SurfaceDim, t.SurfaceLow, t.Surface = white, white, white
	t.SurfaceHigh = render.MixRGB(white, t.Primary, 0.07)
	t.SurfaceHighest = render.MixRGB(white, t.Primary, 0.04)
	t.BaseFontSize = paperBase
	t = normalizeTypeTokens(t)
	for v, rem := range map[theme.EditorTextStyleVariant]float64{
		theme.EditorTextStyleH1: 1.9, theme.EditorTextStyleH2: 1.5, theme.EditorTextStyleH3: 1.25,
		theme.EditorTextStyleH4: 1.1, theme.EditorTextStyleH5: 1.0, theme.EditorTextStyleH6: 1.0,
	} {
		ts := &t.EditorTextStyles[v]
		ts.Rem, ts.LineSpacing = rem, 1.1
	}
	t.EditorTextStyles[theme.EditorTextStyleParagraph].LineSpacing = paperLeading
	t.EditorTextStyles[theme.EditorTextStyleH1].Color = t.Primary
	th := buildTheme(t)
	ed := &th.Editor
	for _, c := range []*color.RGBA{&ed.Keyword, &ed.String, &ed.Number, &ed.Comment,
		&ed.TypeName, &ed.Function, &ed.Operator, &ed.Punctuation} {
		*c = reads(*c, t.SurfaceVariant)
	}
	sp := th.Tokens.Space
	th.Editor.BlockSpacing = theme.EditorBlockSpacing{
		ParagraphMarginBottom: sp(2.5),
		HeadingMarginTop:      sp(5),
		HeadingMarginBottom:   sp(2),
		ListItemSpacing:       sp(0.75),
		ListMarginTop:         sp(2),
		ListMarginBottom:      sp(2.5),
		ListIndent:            sp(5),
		TableMarginTop:        sp(3),
		TableMarginBottom:     sp(4),
		ImageMarginTop:        sp(3),
		ImageMarginBottom:     sp(3),
		CodeBlockMarginTop:    sp(2.5),
		CodeBlockMarginBottom: sp(3),
		CodeBlockPadding:      sp(2.5),
		CodeBlockRadius:       sp(1.5),
	}
	return th
}

// reads is ink, darkened until it holds the contrast text needs on ground.
func reads(ink, ground color.RGBA) color.RGBA {
	return render.EnsureContrast(ink, ground, render.TextContrastMin)
}
