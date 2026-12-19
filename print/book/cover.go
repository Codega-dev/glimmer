package book

import (
	"image"
	"image/color"
	"strconv"
	"strings"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/print"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// Cover geometry in grid units.
const (
	coverInsetMult   = 16   // the margin on every side
	coverLogoHMult   = 12   // the tallest logo
	coverLogoWMult   = 60   // the widest logo
	coverPlateMult   = 3    // the plate around a logo that needs one
	coverHeadMult    = 12   // at least this from the logo to the title
	coverDescMult    = 5    // from the title to the description
	coverBlockMult   = 8    // between the description, the facts, the contents and the foot
	coverFactMult    = 1.25 // between two facts
	coverFootPadMult = 3    // from the foot's line to its text
)

// The title's top as a share of the sheet, when what is below leaves room, and
// the label column as a share of the width inside the margins.
const (
	coverTitleTop   = 0.23
	coverLabelShare = 0.25
)

// titleRoles are the sizes a title may take, largest first, and how many lines
// of each still look like a title.
var titleRoles = []struct {
	role  theme.UITextStyleVariant
	lines int
}{
	{theme.UITextStyleDisplayLarge, 3},
	{theme.UITextStyleDisplayMedium, 4},
	{theme.UITextStyleDisplaySmall, 1 << 30},
}

// cover is the first sheet: one ground to the edge, and on it, from the top,
// the logo or the name, the title and the description, and from the foot up,
// the legal text, the contents and the facts. Facts and contents share two
// columns, so everything stands on two lines down the sheet.
//
// **invariant:** it is exactly one sheet. What does not fit is drawn smaller
// as a whole, so nothing is cut off and nothing overlaps.
type cover struct {
	*core.BaseWidget
	spec        print.PageSpec
	in          inks
	sheet       color.RGBA // the plate's
	logo        *inputs.Image
	logoSize    render.Size
	plate       bool
	name        *inputs.Label
	title, desc *inputs.Label
	titleW      int // the width the title is set in
	facts       []coverFact
	contents    *inputs.Label // the contents' label; nil when they are elsewhere
	rows        []*contentsRow
	legal       []*inputs.Label // the lines at the left of the foot
	website     *inputs.Label

	plateRect render.Rect
	rules     []render.Rect
	shrink    float64 // 1, or the scale the whole cover is drawn at
}

type coverFact struct{ label, value *inputs.Label }

// newCover builds the cover, with the contents on it when rows is not empty.
func newCover(b Book, spec print.PageSpec, rows []*contentsRow) *cover {
	c := &cover{BaseWidget: core.NewBaseWidget("book.cover"), spec: spec, in: b.coverInks(),
		sheet: theme.Active().Tokens.SurfaceDim, rows: rows, shrink: 1}
	sp := theme.Active().Tokens.Space
	add := func(id, s string, role theme.UITextStyleVariant, col color.RGBA) *inputs.Label {
		if strings.TrimSpace(s) == "" {
			return nil
		}
		l := inked("book.cover."+id, s, role, col)
		l.Wrap = true
		c.AddChild(l)
		return l
	}
	if c.logo, c.logoSize = picture("book.cover.logo", b.Brand.Logo, sp(coverLogoWMult), sp(coverLogoHMult)); c.logo != nil {
		c.plate = needsPlate(b.Brand.Logo, c.in.ground, c.sheet)
		c.AddChild(c.logo)
	} else {
		c.name = add("name", b.Brand.Name, theme.UITextStyleTitle, c.in.ink)
	}
	c.title = add("title", b.Title, theme.UITextStyleDisplayLarge, c.in.ink)
	if c.desc = add("description", b.Description, theme.UITextStyleHeadline, c.in.quiet); c.desc != nil {
		c.desc.SetFontWeight(coverDescWeight)
	}
	for i, f := range b.Facts {
		id := "fact." + strconv.Itoa(i)
		fact := coverFact{add(id+".label", f.Label, theme.UITextStyleSubtitle, c.in.accent),
			add(id+".value", f.Value, theme.UITextStyleSubtitle, c.in.ink)}
		if fact.label != nil || fact.value != nil {
			c.facts = append(c.facts, fact)
		}
	}
	if len(rows) > 0 {
		c.contents = add("contents", b.Words.Contents, theme.UITextStyleSubtitle, c.in.accent)
		for _, r := range rows {
			r.onCover(c.in)
			c.AddChild(r)
		}
	}
	for i, s := range []string{b.legalLine(), b.Brand.Confidential} {
		if l := add("legal."+strconv.Itoa(i), s, theme.UITextStyleLabel, c.in.quiet); l != nil {
			c.legal = append(c.legal, l)
		}
	}
	c.website = add("website", b.Brand.Website, theme.UITextStyleLabel, c.in.ink)
	return c
}

// coverDescWeight is the regular weight: the description is text, at the size
// of a headline.
const coverDescWeight = 400

// holds reports whether the cover fits its sheet at full size.
func (c *cover) holds() bool {
	return c.place(render.Rect{W: c.spec.PageW, H: c.spec.PageH})
}

// Measure is the whole sheet.
func (c *cover) Measure(render.Constraints) render.Size {
	return render.Size{W: c.spec.PageW, H: c.spec.PageH}
}

// Layout places everything, on a larger sheet drawn smaller when the real one
// is too small for it.
func (c *cover) Layout(b render.Rect) {
	c.SetBounds(b)
	const step, least = 0.95, 0.05
	for c.shrink = 1; !c.place(c.canvas()) && c.shrink > least; {
		c.shrink *= step
	}
}

// canvas is the rectangle the parts are laid out in: the bounds, or the larger
// sheet that is drawn into them.
func (c *cover) canvas() render.Rect {
	b := c.Bounds()
	if c.shrink == 1 {
		return b
	}
	return render.Rect{W: int(float64(b.W) / c.shrink), H: int(float64(b.H) / c.shrink)}
}

// heightAt is l's height at width w, 0 for no label.
func heightAt(l *inputs.Label, w int) int {
	if l == nil {
		return 0
	}
	return l.Measure(render.Constraints{MaxW: w}).H
}

// put lays l out at x, y and returns its height.
func put(l *inputs.Label, x, y, w int) int {
	if l == nil {
		return 0
	}
	h := heightAt(l, w)
	l.Layout(render.Rect{X: x, Y: y, W: w, H: h})
	return h
}

// place lays the parts out in b and reports whether they fit.
func (c *cover) place(b render.Rect) bool {
	sp := theme.Active().Tokens.Space
	inset := sp(coverInsetMult)
	x, w := b.X+inset, max(1, b.W-2*inset)
	c.rules = c.rules[:0]

	// From the foot up.
	low := b.Bottom() - inset
	if h := c.footHeight(w); h > 0 {
		low -= h
		c.placeFoot(x, low, w)
		low -= sp(coverFootPadMult)
		c.rules = append(c.rules, render.Rect{X: x, Y: low, W: w, H: lineW()})
		low -= sp(coverBlockMult)
	}
	labelW := int(float64(w) * coverLabelShare)
	valueX, valueW := x+labelW, w-labelW
	labelW -= sp(theme.GapUnitLoose)
	if len(c.rows) > 0 {
		h := 0
		for _, r := range c.rows {
			h += r.Measure(render.Constraints{MaxW: valueW}).H
		}
		low -= max(h, heightAt(c.contents, labelW)+c.rows[0].pad())
		put(c.contents, x, low+c.rows[0].pad(), labelW)
		y := low
		for _, r := range c.rows {
			rh := r.Measure(render.Constraints{MaxW: valueW}).H
			r.Layout(render.Rect{X: valueX, Y: y, W: valueW, H: rh})
			y += rh
		}
		low -= sp(coverBlockMult)
	}
	if len(c.facts) > 0 {
		for i := len(c.facts) - 1; i >= 0; i-- {
			f := c.facts[i]
			low -= max(heightAt(f.label, labelW), heightAt(f.value, valueW))
			put(f.label, x, low, labelW)
			put(f.value, valueX, low, valueW)
			if i > 0 {
				low -= sp(coverFactMult)
			}
		}
		low -= sp(coverBlockMult)
	}

	// From the top down.
	y := b.Y + inset
	head := 0
	if c.logo != nil {
		pad := 0
		if c.plate {
			pad = sp(coverPlateMult)
		}
		c.plateRect = render.Rect{X: x, Y: y, W: c.logoSize.W + 2*pad, H: c.logoSize.H + 2*pad}
		c.logo.Layout(render.Rect{X: x + pad, Y: y + pad, W: c.logoSize.W, H: c.logoSize.H})
		head = c.plateRect.H
	} else if c.name != nil {
		head = put(c.name, x, y, w)
	}
	if head > 0 {
		y += head + sp(coverHeadMult)
	}
	c.sizeTitle(w)
	block := heightAt(c.title, c.titleW)
	descW := w * 4 / 5
	if c.desc != nil {
		if c.title != nil {
			block += sp(coverDescMult)
		}
		block += heightAt(c.desc, descW)
	}
	top := min(b.Y+int(float64(b.H)*coverTitleTop), low-block)
	fits := top >= y && b.W > 2*inset
	top = max(top, y)
	if c.title != nil {
		top += put(c.title, x, top, c.titleW) + sp(coverDescMult)
	}
	put(c.desc, x, top, descW)
	return fits
}

// footHeight is the height of the foot's text in w.
func (c *cover) footHeight(w int) int {
	_, legalW := c.footWidths(w)
	h := 0
	for _, l := range c.legal {
		h += heightAt(l, legalW)
	}
	siteW, _ := c.footWidths(w)
	return max(h, heightAt(c.website, siteW))
}

// footWidths shares w between the website, at the right, and the legal lines.
func (c *cover) footWidths(w int) (site, legal int) {
	if c.website == nil {
		return 0, w
	}
	site = min(w/2, c.website.Measure(render.Constraints{}).W)
	if len(c.legal) == 0 {
		return site, 0
	}
	return site, w - site - theme.Active().Tokens.Space(coverBlockMult)
}

func (c *cover) placeFoot(x, y, w int) {
	siteW, legalW := c.footWidths(w)
	siteX := x + w - siteW
	if len(c.legal) == 0 {
		siteX = x
	}
	put(c.website, siteX, y, siteW)
	for _, l := range c.legal {
		y += put(l, x, y, max(1, legalW))
	}
}

// sizeTitle gives the title the largest role that sets it in few lines and
// breaks no word, and the narrowest measure that keeps it in as many lines, so
// the last one is not a word on its own.
func (c *cover) sizeTitle(w int) {
	c.titleW = w
	if c.title == nil {
		return
	}
	word := inputs.NewLabel("book.cover.word", "")
	longest := 0
	for _, r := range titleRoles {
		c.title.Typography, word.Typography = r.role, r.role
		longest = 0
		for _, s := range strings.Fields(c.title.Text) {
			word.Text = s
			longest = max(longest, word.Measure(render.Constraints{}).W)
		}
		if longest <= w && heightAt(c.title, w) <= r.lines*heightAt(word, w) {
			break
		}
	}
	high := heightAt(c.title, w)
	for low := min(longest, w); low < c.titleW; {
		if mid := (low + c.titleW) / 2; heightAt(c.title, mid) > high {
			low = mid + 1
		} else {
			c.titleW = mid
		}
	}
}

// Draw paints the ground, the lines, the plate and the parts.
func (c *cover) Draw(s canvas.Surface) {
	b := c.Bounds()
	s.FillRect(rect(b), c.in.ground)
	if c.shrink == 1 {
		c.drawParts(s)
		return
	}
	v := c.canvas()
	layer := s.NewLayer(v.W, v.H)
	c.drawParts(layer)
	s.DrawSurfaceScaled(layer, rect(b))
}

func (c *cover) drawParts(s canvas.Surface) {
	for _, r := range c.rules {
		s.FillRect(rect(r), c.in.hair)
	}
	if c.plate {
		s.FillRect(rect(c.plateRect), c.sheet)
	}
	for _, ch := range c.Children() {
		ch.Draw(s)
	}
}

func rect(r render.Rect) image.Rectangle { return image.Rect(r.X, r.Y, r.Right(), r.Bottom()) }
