package inputs

import (
	"image/color"

	"github.com/ricochet2200/glimmer/core"
)

// PaintedText reports one run per menu title in the strip, over the bar's
// surface fill. Titles past the bar's right edge report nothing. Satisfies
// [core.TextPainter].
func (mb *MenuBar) PaintedText() []core.TextRun {
	b := mb.Bounds()
	if !laidOut(b) {
		return nil
	}
	st := mb.ResolveStyle(mb.surfaceChrome())
	col := mb.titleColor(st)
	var fill color.RGBA
	if st.BackgroundColor != nil {
		fill = opaqueOr(*st.BackgroundColor)
	}
	var runs []core.TextRun
	for i, e := range mb.entries {
		if e.title == "" {
			continue
		}
		box := mb.titleRect(i).Intersect(b)
		if box.W <= 0 || box.H <= 0 {
			continue
		}
		runs = append(runs, uiTextRun(e.title, box, col, fill))
	}
	return runs
}

var _ core.TextPainter = (*MenuBar)(nil)
