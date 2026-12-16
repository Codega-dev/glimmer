package inputs

import (
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// PaintedText reports the avatar's initials over its frame fill while it paints
// them (a resolving Icon wins over the Label and reports nothing). Box is the
// inner frame the initials centre in. Satisfies [core.TextPainter].
func (a *Avatar) PaintedText() []core.TextRun {
	b := a.Bounds()
	if !laidOut(b) || a.Label == "" {
		return nil
	}
	if a.Icon != "" && theme.Active().KnownIcon(a.Icon) {
		return nil
	}
	tok := theme.Active().Tokens
	ox, oy, sz, ring := a.frameGeom(tok)
	inner := sz - 2*ring
	if inner <= 0 {
		return nil
	}
	box := render.Rect{X: b.X + ox + ring, Y: b.Y + oy + ring, W: inner, H: inner}.Intersect(b)
	if box.W <= 0 || box.H <= 0 {
		return nil
	}
	fill, fg := a.resolvedColors(tok)
	natW, natH := render.MeasureUITextWidthBold(a.Label), render.UITextHeight
	if ring > 0 && inner < 2*render.UITextHeight {
		// The Caption-role initials of a small ringed avatar (drawCaptionInitials).
		attr := theme.UIText(theme.UITextStyleCaption)
		attr.Bold, attr.Weight = true, render.WeightBold
		natW = render.MeasureRichText(a.Label, attr)
		natH, _ = render.RichTextMetrics(attr)
	}
	return []core.TextRun{{
		Text:     a.Label,
		Box:      box,
		NaturalW: natW,
		NaturalH: natH,
		Color:    fg,
		Fill:     opaqueOr(fill),
	}}
}

var _ core.TextPainter = (*Avatar)(nil)
