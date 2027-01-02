package slides

import (
	"cmp"
	"image/color"
	"math"

	"github.com/ricochet2200/glimmer/editors"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

// CanvasW and CanvasH are the size a slide is laid out at, in canvas units: a
// 16:9 slide of 960 × 540 points at 96 units to the inch.
const (
	CanvasW = 1280
	CanvasH = 720
)

// layoutUnits is how many layout pixels a canvas unit has. Text is laid out in
// whole pixels, so three to a unit keeps every line within a sixth of a unit of
// where it should be at any zoom.
const layoutUnits = 3

// pt is a point in canvas units.
const pt = 96.0 / 72

// What the theme does not set: how far text shrinks to fit, and in how many steps
// the size is looked for.
const (
	minFit   = 0.5
	fitSteps = 6
)

// Ground is what a slide is drawn on.
type Ground int

const (
	// GroundPaper draws slides in dark ink on white, also in a window with a dark
	// theme, whose accent, faces and icons they still take. It is the default,
	// because a deck is written for one ground: its author chose the pictures,
	// background colours and callouts to go with dark text, and has to see what an
	// audience in front of a projector, or a reader of the printed deck, will see.
	GroundPaper Ground = iota
	// GroundWindow draws slides in the window's own surface and ink, light or dark.
	// It is for decks that are only read in the application, and whose backgrounds
	// suit both.
	GroundWindow
)

// themedStyle is the theme's SlideStyles with its defaults filled in.
func themedStyle(th *theme.Theme) theme.SlideStyles {
	st := th.Slides
	st.TextSize = cmp.Or(st.TextSize, 16*pt)
	st.CalloutTextSize = cmp.Or(st.CalloutTextSize, 16)
	st.Padding = cmp.Or(st.Padding, 42)
	st.LeadGap = cmp.Or(st.LeadGap, 40)
	st.ColumnGap = cmp.Or(st.ColumnGap, 40)
	st.PictureMaxHeight = cmp.Or(st.PictureMaxHeight, 440)
	st.Radius = cmp.Or(st.Radius, 4)
	st.SpotlightOpacity = cmp.Or(st.SpotlightOpacity, 0.65)
	return st
}

// look is the theme a slide's text is laid out and drawn in, and the UI scale
// that gives it its size.
//
// **invariant:** scale makes editors.DocumentEm the look's em × layoutUnits, so
// layout is the same on every screen. style has no zero that means a default but
// in TextStyles and BlockSpacing.
type look struct {
	theme *theme.Theme
	scale float64
	style theme.SlideStyles
	quote editors.QuoteStyle
}

// with runs fn in the look.
func (l *look) with(fn func()) { theme.With(l.theme, l.scale, fn) }

// looks are the two a slide uses, made from one window theme.
type looks struct {
	from          *theme.Theme
	body, callout *look
}

// madeLooks holds the looks last made for each ground.
var madeLooks [GroundWindow + 1]looks

// looksFor returns the looks for the active theme on g.
func looksFor(g Ground) (body, callout *look) {
	g = max(GroundPaper, min(g, GroundWindow))
	made := &madeLooks[g]
	if from := theme.Active(); made.from != from {
		*made = looks{from: from, body: newLook(from, g, false), callout: newLook(from, g, true)}
	}
	return made.body, made.callout
}

// newLook builds the look of a slide's text or, for callout, that of its callouts.
func newLook(from *theme.Theme, g Ground, callout bool) *look {
	base := from.Tokens
	base.SpacingBase = int(math.Round(float64(base.SpacingBase) / render.UIScale()))
	build := themes.Paper
	if g == GroundWindow {
		build = themes.Build
		base.BaseFontSize = 16 // as Paper has it, so that both round alike
	}
	l := &look{style: themedStyle(from)}
	em := l.style.TextSize
	if callout {
		em = l.style.CalloutTextSize
	}
	// The em follows the scale and the size of the theme's body text; the scale
	// that gives the em asked for is read off once at scale 1.
	theme.With(from, 1, func() {
		l.theme = build(base)
		theme.With(l.theme, 1, func() { l.scale = em * layoutUnits / editors.DocumentEm() })
	})
	theme.With(l.theme, l.scale, func() {
		l.theme = build(base)
		l.theme.Icons = from.Icons
		natural := editors.NaturalLeading()
		l.setType(natural, callout)
		l.setSpace()
		tk := l.theme.Tokens
		l.quote = editors.QuoteStyle{
			Chrome:      quoteChrome{bar: tk.Primary, fill: render.WithOpacity(tk.Primary, quoteTint), round: units(l.style.Radius)},
			Align:       editors.AlignCenter,
			Italic:      true,
			LineSpacing: 1.65 / natural,
		}
	})
	return l
}

// units is v canvas units in layout pixels, at least one: a zero margin in a
// theme means its default.
func units(v float64) int { return max(1, int(math.Round(v*layoutUnits))) }

// setType sets the slide typography: sizes are ratios to the body's 16 points,
// line heights multiples of the size. The theme's own TextStyles come over it.
func (l *look) setType(natural float64, callout bool) {
	t := &l.theme.Tokens
	role := func(v theme.EditorTextStyleVariant, size float64, weight int, lead, before, after float64, ink color.RGBA) {
		ts, own := &t.EditorTextStyles[v], l.style.TextStyles[v]
		ts.Rem, ts.Weight = cmp.Or(own.Rem, size/16), cmp.Or(own.Weight, weight)
		ts.LineSpacing = cmp.Or(own.LineSpacing, lead/natural)
		ts.Family, ts.FontFamily, ts.Color = own.Family, own.FontFamily, cmp.Or(own.Color, ink)
		ts.SpaceBefore = units(cmp.Or(float64(own.SpaceBefore), before*pt))
		ts.SpaceAfter = units(cmp.Or(float64(own.SpaceAfter), after*pt))
	}
	ink, muted := t.OnSurface, t.OnSurfaceVariant
	role(theme.EditorTextStyleH1, 36, 700, 1.1, 0, 20, ink)
	role(theme.EditorTextStyleH2, 30, 600, 1.2, 20, 14, ink)
	role(theme.EditorTextStyleH3, 24, 600, 1.25, 18, 10, ink)
	role(theme.EditorTextStyleH4, 20, 500, 1.3, 14, 8, muted)
	role(theme.EditorTextStyleH5, 16, 600, 1.4, 14, 8, ink)
	role(theme.EditorTextStyleH6, 14, 600, 1.4, 14, 8, muted)
	if callout {
		role(theme.EditorTextStyleParagraph, 16, 400, 1.5, 0, 0, ink)
	} else {
		role(theme.EditorTextStyleParagraph, 16, 400, 1.4, 0, 10, ink)
	}
	code, own := &t.EditorTextStyles[theme.EditorTextStyleCode], l.style.TextStyles[theme.EditorTextStyleCode]
	code.Rem = cmp.Or(own.Rem, 12.0/16)
	code.Weight, code.Color = cmp.Or(own.Weight, code.Weight), cmp.Or(own.Color, code.Color)
	code.FontFamily = cmp.Or(own.FontFamily, code.FontFamily)
}

// setSpace sets the space around and inside blocks. The theme's own BlockSpacing
// comes over it.
func (l *look) setSpace() {
	// Below a picture is the paragraph's margin and the descent of the line the
	// picture stands on.
	const lineDescent = 7.3
	own := l.style.BlockSpacing
	or := func(own int, v float64) int { return units(cmp.Or(float64(own), v)) }
	l.theme.Editor.BlockSpacing = theme.EditorBlockSpacing{
		ParagraphMarginTop:    or(own.ParagraphMarginTop, 0),
		ParagraphMarginBottom: or(own.ParagraphMarginBottom, 10*pt),
		HeadingMarginTop:      or(own.HeadingMarginTop, 18*pt),
		HeadingMarginBottom:   or(own.HeadingMarginBottom, 10*pt),
		ListItemSpacing:       or(own.ListItemSpacing, 7),
		ListMarginTop:         or(own.ListMarginTop, 0),
		ListMarginBottom:      or(own.ListMarginBottom, 14),
		ListIndent:            or(own.ListIndent, 30),
		TableMarginTop:        or(own.TableMarginTop, 0),
		TableMarginBottom:     or(own.TableMarginBottom, 10.4),
		ImageMarginTop:        or(own.ImageMarginTop, 0),
		ImageMarginBottom:     or(own.ImageMarginBottom, 10*pt+lineDescent),
		CodeBlockMarginTop:    or(own.CodeBlockMarginTop, 0),
		CodeBlockMarginBottom: or(own.CodeBlockMarginBottom, 14),
		CodeBlockPadding:      or(own.CodeBlockPadding, 20),
		CodeBlockRadius:       or(own.CodeBlockRadius, 6),
	}
}
