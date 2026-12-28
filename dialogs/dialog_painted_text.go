package dialogs

import (
	"image/color"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// PaintedText reports the dialog title, when one shows, over the dialog's
// paper. Body content and actions are child widgets and report themselves.
// Satisfies [core.TextPainter].
func (d *Dialog) PaintedText() []core.TextRun {
	b := d.Bounds()
	// The title shows while the dialog is open (the overlay pass) or inline in
	// DesignMode (Draw).
	if d.Title == "" || b.W <= 0 || b.H <= 0 || (!d.open && !d.DesignMode) {
		return nil
	}
	box := d.titleRect().Intersect(b)
	if box.W <= 0 || box.H <= 0 {
		return nil
	}
	st := d.ResolveStyle(d.surfaceChrome())
	col := theme.Active().Tokens.OnSurface
	if st.TextColor != nil {
		col = *st.TextColor
	}
	var fill color.RGBA
	if st.BackgroundColor != nil && st.BackgroundColor.A == 0xff {
		fill = *st.BackgroundColor
	}
	attr := theme.UIText(theme.UITextStyleTitle)
	h, _ := theme.UITextMetrics(theme.UITextStyleTitle)
	naturalW := 0
	lines := d.titleLines(b.W)
	for _, line := range lines {
		naturalW = max(naturalW, render.MeasureRichText(line, attr))
	}
	return []core.TextRun{{
		Text:     d.Title,
		Box:      box,
		NaturalW: naturalW,
		NaturalH: h * len(lines),
		Color:    col,
		Fill:     fill,
	}}
}

var _ core.TextPainter = (*Dialog)(nil)
