package inputs

import (

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// PaintedText reports a plain tooltip's text while it shows, over its card
// fill. A tooltip is an overlay: its Box is in screen space inside the card
// DrawOverlay paints next to the anchor (placed without viewport clamping,
// which needs the surface size only the overlay pass knows), not inside the
// ToolTip's own Bounds. A Rich tooltip's card is a separate popup widget that
// reports its own text, so the ToolTip reports nothing for it. Satisfies
// [core.TextPainter].
func (t *ToolTip) PaintedText() []core.TextRun {
	if t.Variant == ToolTipRich || !t.visible || t.Text == "" {
		return nil
	}
	r, lines := t.layout(0, 0)
	if r.W <= 0 || r.H <= 0 || len(lines) == 0 {
		return nil
	}
	st := t.themedStyle()
	bg := theme.Active().Tokens.InverseSurface
	if st.BackgroundColor != nil {
		bg = *st.BackgroundColor
	}
	box := tooltipTextBox(r, st, lines).Intersect(r)
	if box.W <= 0 || box.H <= 0 {
		return nil
	}
	return []core.TextRun{{
		Text:     t.Text,
		Box:      box,
		NaturalW: render.MeasureUITextWidth(t.Text),
		NaturalH: render.UITextHeight,
		Color:    t.textColor(st),
		Fill:     opaqueOr(bg),
	}}
}

// PaintedText reports the rich card's subhead and supporting text while the
// card shows, over its fill, in the boxes Draw paints them in (placed by the
// last Draw). Satisfies [core.TextPainter].
func (p *richTooltipPopup) PaintedText() []core.TextRun {
	b := p.Bounds()
	if !laidOut(b) || p.tt == nil || !p.tt.visible {
		return nil
	}
	tok := theme.Active().Tokens
	st := render.StyleOrDefault(p.Style())
	fill := zeroFill
	if st.BackgroundColor != nil {
		fill = opaqueOr(*st.BackgroundColor)
	}
	subhead, body := p.textBoxes()
	var runs []core.TextRun
	if len(p.subheadLines) > 0 {
		if box := subhead.Intersect(b); box.W > 0 && box.H > 0 {
			text := p.tt.Subhead
			runs = append(runs, core.TextRun{
				Text:     text,
				Box:      box,
				NaturalW: render.MeasureUITextWidthBold(text),
				NaturalH: render.UITextHeight,
				Color:    tok.OnSurface,
				Fill:     fill,
			})
		}
	}
	if len(p.bodyLines) > 0 {
		if box := body.Intersect(b); box.W > 0 && box.H > 0 {
			runs = append(runs, uiTextRun(p.tt.Text, box, tok.OnSurfaceVariant, fill))
		}
	}
	return runs
}

var (
	_ core.TextPainter = (*ToolTip)(nil)
	_ core.TextPainter = (*richTooltipPopup)(nil)
)
