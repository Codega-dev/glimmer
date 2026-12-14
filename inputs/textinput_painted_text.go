package inputs

import (
	"image/color"
	"strings"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// PaintedText reports the text the field paints itself: the value when
// non-empty (a masked field reports the mask characters it paints, never the
// secret), else the placeholder while it shows; then the field label with its
// required mark, the helper or error text, and the character counter, each
// while it shows. A composer-owned field reports no value (its content widget
// paints and reports it). The value run's NaturalW is the whole value's
// single-line width: a value longer than its field is normal for an input,
// and the truncation rule is the checker's choice. Satisfies
// [core.TextPainter].
func (t *TextInput) PaintedText() []core.TextRun {
	b := t.Bounds()
	if !laidOut(b) {
		return nil
	}
	th := theme.Active()
	st := t.themedStyle()
	var fill color.RGBA
	if st.BackgroundColor != nil {
		fill = opaqueOr(*st.BackgroundColor)
	}
	toScreen := func(r render.Rect) (render.Rect, bool) {
		r = render.Rect{X: b.X + r.X, Y: b.Y + r.Y, W: r.W, H: r.H}.Intersect(b)
		return r, r.W > 0 && r.H > 0
	}
	var runs []core.TextRun

	if t.content == nil {
		text := t.displayText()
		col := th.Tokens.OnSurface
		if st.TextColor != nil {
			col = *st.TextColor
		}
		if !t.Enabled {
			col = render.WithOpacity(col, render.DisabledContentOpacity)
		}
		if t.text == "" {
			text = ""
			if !t.focused && t.placeholder != "" {
				text = t.placeholder
				col = th.Tokens.OnSurfaceVariant
				if !t.Enabled {
					col = render.WithOpacity(th.Tokens.OnSurface, render.DisabledContentOpacity)
				}
			}
		}
		if text != "" {
			if box, ok := toScreen(t.valueBox(st)); ok {
				runs = append(runs, uiTextRun(text, box, col, fill))
			}
		}
	}

	if lp, ok := t.labelPaint(st, th); ok && strings.TrimSpace(t.label) != "" {
		h, asc := render.RichTextMetrics(lp.attr)
		if box, ok := toScreen(render.Rect{X: lp.x, Y: lp.y - asc, W: b.W - lp.x, H: h}); ok {
			runs = append(runs, core.TextRun{
				Text:     lp.text,
				Box:      box,
				NaturalW: render.MeasureRichText(lp.text, lp.attr),
				NaturalH: h,
				Color:    lp.col,
			})
		}
	}

	if t.helperRow() > 0 {
		attr := fieldCaption()
		lineH, _ := fieldCaptionMetrics()
		if text, col := t.supportingPaint(th); text != "" {
			n := len(t.supportingLines(text, b.W))
			if n < 1 {
				n = 1
			}
			r := render.Rect{X: st.Padding.Left, Y: t.helperRowTop(st), W: b.W - st.Padding.Left, H: n * lineH}
			if box, ok := toScreen(r); ok {
				runs = append(runs, core.TextRun{
					Text:     text,
					Box:      box,
					NaturalW: render.MeasureRichText(text, attr),
					NaturalH: lineH,
					Color:    col,
				})
			}
		}
		if t.ShowCounter {
			counter := t.counterText()
			if box, ok := toScreen(t.counterRect(st)); ok {
				runs = append(runs, core.TextRun{
					Text:     counter,
					Box:      box,
					NaturalW: render.MeasureRichText(counter, attr),
					NaturalH: lineH,
					Color:    t.counterColor(th),
				})
			}
		}
	}
	return runs
}

var _ core.TextPainter = (*TextInput)(nil)
