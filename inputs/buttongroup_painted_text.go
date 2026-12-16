package inputs

import (
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/theme"
)

// PaintedText reports the designer-mode add slot's "+" while the slot shows,
// over its SurfaceHigh fill; else nil. Member buttons report themselves.
// Satisfies [core.TextPainter].
func (bg *ButtonGroup) PaintedText() []core.TextRun {
	rect, _, _ := bg.addButtonGeom()
	if rect.IsEmpty() {
		return nil
	}
	box := rect.Intersect(bg.Bounds())
	if box.W <= 0 || box.H <= 0 {
		return nil
	}
	tok := theme.Active().Tokens
	return []core.TextRun{uiTextRun("+", box, tok.OnSurfaceVariant, opaqueOr(tok.SurfaceHigh))}
}

var _ core.TextPainter = (*ButtonGroup)(nil)
