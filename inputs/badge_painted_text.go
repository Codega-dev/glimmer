package inputs

import (
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// PaintedText reports a Count badge's digits over its pill; a dot or icon
// badge, or one hidden at count zero, paints no text and reports nothing.
// Satisfies [core.TextPainter].
func (b *Badge) PaintedText() []core.TextRun {
	if !b.shouldDraw() || b.Bounds().IsEmpty() || b.Icon != "" || b.Variant == BadgeDot {
		return nil
	}
	text := b.countText()
	box := b.countPillRect().Intersect(b.Bounds())
	if box.W <= 0 || box.H <= 0 {
		return nil
	}
	return []core.TextRun{{
		Text:     text,
		Box:      box,
		NaturalW: render.MeasureUITextWidthSmall(text),
		NaturalH: render.UITextHeightSmall,
		Color:    b.effTextColor().Resolve(theme.Active().Tokens),
		Fill:     opaqueOr(b.resolveColor()),
	}}
}

var _ core.TextPainter = (*Badge)(nil)
