package inputs

import (
	"image"
	"image/color"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/theme"
)

// PaintedText reports an extended FAB's label over its container fill; a
// circular FAB paints only its icon and reports nothing. It overrides the
// report FAB would otherwise inherit from its embedded Button, whose Label
// FAB does not paint. Satisfies [core.TextPainter].
func (f *FAB) PaintedText() []core.TextRun {
	b := f.Bounds()
	if !laidOut(b) || f.extended == "" {
		return nil
	}
	var icon image.Image
	if f.IconName != "" {
		icon = theme.Active().ResolveIcon(f.IconName, f.resolvedIconSize())
	}
	box := f.extendedTextBox(icon).Intersect(b)
	if box.W <= 0 || box.H <= 0 {
		return nil
	}
	st := f.EffectiveStyle()
	col := f.variantIconColor()
	if st != nil && st.TextColor != nil {
		col = *st.TextColor
	}
	var fill color.RGBA
	if st != nil && st.BackgroundColor != nil {
		fill = opaqueOr(*st.BackgroundColor)
	}
	return []core.TextRun{uiTextRun(f.extended, box, col, fill)}
}

var _ core.TextPainter = (*FAB)(nil)
