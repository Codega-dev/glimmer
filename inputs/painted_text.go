package inputs

import (
	"image/color"
	"strings"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// naturalConstraints is the unbounded box a run's natural single-line size is
// measured in — the same numbers a page check's truncation rule computes.
var naturalConstraints = render.Constraints{MaxW: 1 << 20, MaxH: 1 << 20}

// opaqueOr returns c when it is fully opaque, else zero: a run's Fill names
// only an opaque fill the widget paints under its text.
func opaqueOr(c color.RGBA) color.RGBA {
	if c.A == 0xff {
		return c
	}
	return color.RGBA{}
}

// laidOut reports whether r is a non-empty laid-out box.
func laidOut(r render.Rect) bool { return r.W > 0 && r.H > 0 }

// PaintedText reports the label's text as one run. Satisfies [core.TextPainter].
func (l *Label) PaintedText() []core.TextRun {
	if len(l.Runs) > 0 {
		if !laidOut(l.Bounds()) {
			return nil
		}
		st := l.themedStyle()
		var fill color.RGBA
		if st != nil && st.BackgroundColor != nil && !l.IconAbove {
			fill = opaqueOr(*st.BackgroundColor)
		}
		var out []core.TextRun
		for i, r := range l.Runs {
			if strings.TrimSpace(r.Text) == "" {
				continue
			}
			attr := l.runAttr(i)
			ea := render.EnsureAttrDefaults(attr)
			h, _ := render.RichTextMetrics(ea)
			out = append(out, core.TextRun{
				Text:     r.Text,
				Box:      l.Bounds(),
				NaturalW: render.MeasureRichText(r.Text, ea),
				NaturalH: h,
				Color:    l.runColor(i),
				Fill:     fill,
			})
		}
		if len(out) == 0 {
			return nil
		}
		return out
	}
	if strings.TrimSpace(l.Text) == "" || !laidOut(l.Bounds()) {
		return nil
	}
	nat := l.Measure(naturalConstraints)
	var fill color.RGBA
	if st := l.themedStyle(); st != nil && st.BackgroundColor != nil && !l.IconAbove {
		fill = opaqueOr(*st.BackgroundColor)
	}
	return []core.TextRun{{
		Text:     l.Text,
		Box:      l.Bounds(),
		NaturalW: nat.W,
		NaturalH: nat.H,
		Color:    l.ResolvedTextColor(),
		Fill:     fill,
	}}
}

// PaintedText reports the button's label as one run; a Loading or blank
// button paints a spinner or nothing and reports nothing. Chip and
// RecordButton inherit it. Satisfies [core.TextPainter].
func (b *Button) PaintedText() []core.TextRun {
	if b.Loading || strings.TrimSpace(b.Label.Text) == "" || !laidOut(b.Bounds()) {
		return nil
	}
	tk := theme.Active().Tokens
	nat := b.Label.Measure(render.Constraints{})
	return []core.TextRun{{
		Text:     b.Label.Text,
		Box:      b.Bounds(),
		NaturalW: nat.W,
		NaturalH: nat.H,
		Color:    b.effText().Resolve(tk),
		Fill:     opaqueOr(b.effFill().Resolve(tk)),
	}}
}

var (
	_ core.TextPainter = (*Label)(nil)
	_ core.TextPainter = (*Button)(nil)
)

// zeroFill is the Fill of a run whose text sits on its parent's background.
var zeroFill color.RGBA
