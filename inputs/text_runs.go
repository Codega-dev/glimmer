package inputs

import (
	"strconv"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// textRun is one run of a one-line text: its words and the role it paints in
// (TextPartBody or TextPartStrong in an event line).
type textRun struct {
	Text  string
	Style TextPartStyle
}

// textRunGapMult is the default gap between two runs, as a Space multiple.
const textRunGapMult = 1

// textRunLine lays its Label children out on one line: each run before the
// last at its natural width, the last in the remainder (ellipsized when
// short), all on the first run's baseline. It paints nothing itself. It is the
// one implementation under the Tree's text-parts cell and the Timeline's
// feed line. It never wraps.
//
// **invariant:** every child is a *Label.
// **invariant:** the minimum width is the first run's ellipsis width.
type textRunLine struct {
	*core.BaseWidget
	// gapBefore, when set, is the gap before child i (i > 0) in pixels;
	// otherwise Space(textRunGapMult).
	gapBefore func(i int) int
	// dropTrailing, when set, reports whether the last shown child (count
	// shown) must be hidden too (a separator never ends the line).
	dropTrailing func(shown int) bool
}

// newTextRunLine builds an empty line with the given id.
func newTextRunLine(id string) *textRunLine {
	l := &textRunLine{BaseWidget: core.NewBaseWidget(id)}
	l.SetSelf(l)
	return l
}

// styleRun gives lbl the look of a Strong or Body run: the Strong role for
// Strong, Inherit (Body) for the rest, in the text tone.
func styleRun(lbl *Label, style TextPartStyle) {
	switch style {
	case TextPartStrong:
		lbl.Typography = theme.UITextStyleStrong
	case TextPartCaption:
		lbl.Typography = theme.UITextStyleCaption
	default:
		lbl.Typography = theme.UITextStyleInherit
	}
}

// addRuns adds the line's Labels from runs (empty runs skipped), ids
// <id>-r<i>. The Labels ellipsize.
func (c *textRunLine) addRuns(runs []textRun) {
	for i, r := range runs {
		if r.Text == "" {
			continue
		}
		lbl := NewLabel(c.ID()+"-r"+itoa(i), r.Text)
		lbl.Truncate = TruncateEllipsis
		lbl.SetSelectable(false)
		styleRun(lbl, r.Style)
		c.AddChild(lbl)
	}
}

func itoa(i int) string { return strconv.Itoa(i) }

// gap is the space between child i-1 and child i.
func (c *textRunLine) gap(i int) int {
	if c.gapBefore != nil {
		return c.gapBefore(i)
	}
	return theme.Active().Tokens.Space(textRunGapMult)
}

// naturalSizes measures every child unconstrained: its one-line width and
// height.
func (c *textRunLine) naturalSizes() []render.Size {
	kids := c.Children()
	sizes := make([]render.Size, len(kids))
	for i, k := range kids {
		sizes[i] = k.Measure(render.Constraints{})
	}
	return sizes
}

// band places the children vertically on one shared baseline: offs[i] is
// child i's top below the band's top, h the band's height. With runs whose
// boxes nest (a Caption inside a Body line) h is the tallest run's height.
func (c *textRunLine) band(sizes []render.Size) (offs []int, h int) {
	kids := c.Children()
	offs = make([]int, len(kids))
	minTop, maxBottom := 0, 0
	for i, k := range kids {
		lbl, _ := k.(*Label)
		top := -labelInlineBaseline(lbl, sizes[i].H)
		offs[i] = top
		if i == 0 || top < minTop {
			minTop = top
		}
		if b := top + sizes[i].H; i == 0 || b > maxBottom {
			maxBottom = b
		}
	}
	for i := range offs {
		offs[i] -= minTop
	}
	return offs, maxBottom - minTop
}

// labelInlineBaseline is the y (below the label's top) at which a plain,
// icon-less, non-wrapping Label laid out h tall paints its baseline — the
// same arithmetic Label.Draw's inline path runs, so runs in different faces
// can be lined up on one baseline.
func labelInlineBaseline(l *Label, h int) int {
	if l == nil {
		return 0
	}
	st := l.themedStyle()
	contentH := l.inlineContentH()
	padT, padB := render.ShrinkPad(h, contentH, st.Padding.Top, st.Padding.Bottom)
	_, base := l.inlineTextMetrics()
	y := padT + base
	if inner := h - padT - padB; inner > contentH && contentH > 0 {
		y += (inner - contentH) / 2
	}
	return y
}

// Measure reports the runs' natural widths plus the gaps between them, by
// the band their shared baseline spans. The minimum width is the first run's
// ellipsis, so a squeezed column keeps a legible start instead of collapsing
// to nothing.
func (c *textRunLine) Measure(cons render.Constraints) render.Size {
	kids := c.Children()
	if len(kids) == 0 {
		return c.ClampToHints(render.Size{H: render.UITextHeight}, cons)
	}
	if first, ok := kids[0].(*Label); ok {
		c.Hints.Min.W = first.textWidth("…")
	}
	sizes := c.naturalSizes()
	w := 0
	for i, s := range sizes {
		if i > 0 {
			w += c.gap(i)
		}
		w += s.W
	}
	_, h := c.band(sizes)
	return c.ClampToHints(render.Size{W: w, H: h}, cons)
}

// Layout places the runs left to right on one baseline; see the type comment
// for the truncation rule.
func (c *textRunLine) Layout(r render.Rect) {
	c.SetBounds(r)
	kids := c.Children()
	if len(kids) == 0 {
		return
	}
	sizes := c.naturalSizes()
	offs, bandH := c.band(sizes)
	top := r.Y
	if bandH < r.H {
		top += (r.H - bandH) / 2
	}
	right := r.X + r.W
	x := r.X
	shown := len(kids)
	for i, k := range kids {
		if i > 0 {
			x += c.gap(i)
		}
		room := right - x
		if room <= 0 {
			shown = i
			break
		}
		w := sizes[i].W
		crossing := w > room
		if crossing || i == len(kids)-1 {
			w = room
		}
		y, h := top+offs[i], sizes[i].H
		if y+h > r.Y+r.H {
			y = r.Y + r.H - h
		}
		if y < r.Y {
			y = r.Y
			h = min(h, r.H)
		}
		k.Layout(render.Rect{X: x, Y: y, W: w, H: h})
		x += w
		if crossing {
			shown = i + 1
			break
		}
	}
	if shown > 0 && c.dropTrailing != nil && c.dropTrailing(shown) {
		shown--
	}
	for _, k := range kids[shown:] {
		k.Layout(render.Rect{X: right, Y: r.Y})
	}
}
