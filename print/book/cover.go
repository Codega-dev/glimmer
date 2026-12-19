package book

import (
	"image"
	"strconv"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/print"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// Cover geometry in grid units, and its two horizontal lines as shares of the
// sheet: the title's foot and the facts' line.
const (
	coverBandMult  = 30
	coverInsetMult = 14
	coverLogoMult  = 10
	coverTitleFoot = 0.50
	coverFactsTop  = 0.84
)

// cover is the first sheet: a band of the theme's Primary down the left side,
// with a ladder of its lighter tones rising out of it, and beside it the logo,
// the title, the description and the facts.
//
// **invariant:** it is exactly one sheet.
type cover struct {
	*core.BaseWidget
	spec        print.PageSpec
	logo        *inputs.Image
	logoAspect  float64
	title, desc *inputs.Label
	facts       []*inputs.Label // label, value, label, value …
}

func newCover(b Book, spec print.PageSpec) *cover {
	c := &cover{BaseWidget: core.NewBaseWidget("book.cover"), spec: spec}
	if b.Logo != nil {
		sz := b.Logo.Bounds()
		c.logo = inputs.NewImage("book.logo", b.Logo)
		c.logoAspect = float64(sz.Dx()) / float64(max(1, sz.Dy()))
		c.AddChild(c.logo)
	}
	role := theme.UITextStyleDisplayMedium
	const longTitle = 48 // runes the larger role holds in about three lines
	if len([]rune(b.Title)) > longTitle {
		role = theme.UITextStyleDisplaySmall
	}
	c.title = text("book.cover.title", b.Title, role, theme.ColorOnSurface)
	c.desc = text("book.cover.description", b.Description, theme.UITextStyleSubtitle, theme.ColorOnSurfaceVariant)
	for _, l := range []*inputs.Label{c.title, c.desc} {
		l.Wrap = true
		c.AddChild(l)
	}
	for i, f := range b.Facts {
		id := "book.cover.fact." + strconv.Itoa(i)
		for _, l := range []*inputs.Label{
			text(id+".label", f.Label, theme.UITextStyleCaption, theme.ColorPrimary),
			text(id+".value", f.Value, theme.UITextStyleStrong, theme.ColorOnSurface),
		} {
			l.Wrap = true
			c.facts = append(c.facts, l)
			c.AddChild(l)
		}
	}
	return c
}

// Measure is the whole sheet.
func (c *cover) Measure(render.Constraints) render.Size {
	return render.Size{W: c.spec.PageW, H: c.spec.PageH}
}

// column is the left edge and the width of everything beside the band.
func (c *cover) column() (x, w int) {
	sp := theme.Active().Tokens.Space
	x = sp(coverBandMult) + sp(coverInsetMult)
	return x, c.spec.PageW - x - sp(coverInsetMult)
}

// Layout hangs the title above the middle of the sheet and the description
// below it, so a long title grows upwards.
func (c *cover) Layout(b render.Rect) {
	c.SetBounds(b)
	sp := theme.Active().Tokens.Space
	x, w := c.column()
	x += b.X
	if c.logo != nil {
		h := sp(coverLogoMult)
		c.logo.Layout(render.Rect{X: x, Y: b.Y + sp(coverInsetMult), W: min(w, int(float64(h)*c.logoAspect)), H: h})
	}
	foot := b.Y + int(float64(b.H)*coverTitleFoot)
	th := c.title.Measure(render.Constraints{MaxW: w}).H
	c.title.Layout(render.Rect{X: x, Y: foot - th, W: w, H: th})
	c.desc.Layout(render.Rect{X: x, Y: foot + sp(8), W: w, H: c.desc.Measure(render.Constraints{MaxW: w}).H})
	if n := len(c.facts) / 2; n > 0 {
		gap := sp(theme.GapUnitLoose)
		cw := (w - gap*(n-1)) / n
		top := b.Y + int(float64(b.H)*coverFactsTop) + sp(3)
		for i := range n {
			fx, y := x+i*(cw+gap), top
			for _, l := range c.facts[2*i : 2*i+2] {
				h := l.Measure(render.Constraints{MaxW: cw}).H
				l.Layout(render.Rect{X: fx, Y: y, W: cw, H: h})
				y += h + sp(1)
			}
		}
	}
}

// Draw paints the band, the rules and the texts.
func (c *cover) Draw(s canvas.Surface) {
	tk := theme.Active().Tokens
	b := c.Bounds()
	sp := tk.Space
	band := sp(coverBandMult)
	s.FillRect(image.Rect(b.X, b.Y, b.X+band, b.Bottom()), tk.Primary)
	// The ladder: five rungs of the band's width, each a lighter tone and a
	// step shorter than the one below it.
	const rungs = 5
	rung := band / rungs
	for i := range rungs {
		h := rung * (rungs - i) * 3
		x := b.X + i*rung
		tone := render.MixRGB(tk.Primary, tk.OnPrimary, 0.10+0.09*float64(i))
		s.FillRect(image.Rect(x, b.Bottom()-h, x+rung, b.Bottom()), tone)
	}
	x, w := c.column()
	x += b.X
	rule := b.Y + int(float64(b.H)*coverTitleFoot) + sp(4)
	s.FillRect(image.Rect(x, rule, x+sp(16), rule+sp(0.75)), tk.Primary)
	if len(c.facts) > 0 {
		y := b.Y + int(float64(b.H)*coverFactsTop)
		s.FillRect(image.Rect(x, y, x+w, y+lineW()), tk.OutlineVariant)
	}
	for _, ch := range c.Children() {
		ch.Draw(s)
	}
}
