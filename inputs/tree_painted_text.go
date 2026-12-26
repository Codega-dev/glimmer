package inputs

import (
	"image"
	"image/color"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// PaintedText reports the text the Tree paints itself: one run per line
// of a header column title while the header shows, then one run per group (subheader) row
// heading in the viewport. Cells are Label children and report themselves;
// the timeline header, pagination and the drag preview are not reported.
// Satisfies [core.TextPainter].
func (tt *Tree) PaintedText() []core.TextRun {
	b := tt.Bounds()
	if !laidOut(b) {
		return nil
	}
	tok := theme.Active().Tokens
	st := tt.themedStyle()
	textCol := tok.OnSurface
	if st.TextColor != nil {
		textCol = *st.TextColor
	}
	var band color.RGBA
	if !tt.FlatHeader {
		band = opaqueOr(tok.SurfaceHigh)
	}
	_, lineH := subheaderTextBox(render.Rect{})
	var runs []core.TextRun
	if tt.headerVisible() {
		widths := tt.columnWidths()
		for i, c := range tt.columns {
			title := c.Title
			if c.HideTitle {
				title = ""
			}
			if tt.IsEditingColumn(i) {
				title = string(tt.editBuf)
			}
			if title == "" {
				continue
			}
			box, ok := tt.headerTitleBox(widths, i)
			if !ok {
				continue
			}
			if start, right := tt.headerTitleSpan(widths, i); right-start <= 0 {
				continue // Draw elides the title to nothing
			}
			lines := []string{title}
			if wrapped := tt.wrappedTitles().lines[i]; len(wrapped) > 1 && !tt.IsEditingColumn(i) {
				lines = wrapped
			}
			for k, ln := range lines {
				lineBox := box
				if len(lines) > 1 {
					lineBox.H = tt.headingLineH()
					lineBox.Y += (box.H-len(lines)*lineBox.H)/2 + k*lineBox.H
				}
				runs = append(runs, core.TextRun{
					Text:     ln,
					Box:      lineBox,
					NaturalW: measureSubheaderText(ln),
					NaturalH: lineH,
					Color:    textCol,
					Fill:     band,
				})
			}
		}
	}
	runs = append(runs, tt.subheaderRuns(textCol, band, lineH)...)
	return runs
}

// subheaderRuns reports each group (subheader) row heading in the body
// viewport, in the box Draw lays it out in, clipped to the body the rows paint
// into.
func (tt *Tree) subheaderRuns(textCol, band color.RGBA, lineH int) []core.TextRun {
	if len(tt.visible) == 0 {
		return nil
	}
	b := tt.Bounds()
	cb := tt.coreBounds()
	bodyTop := tt.bodyTop()
	body := render.Rect{X: cb.X, Y: cb.Y + tt.headerH() + tt.RowOffset}
	body.W = cb.W
	body.H = cb.Bottom() - tt.bottomChromeH() - body.Y
	body = body.Intersect(b)
	if body.W <= 0 || body.H <= 0 {
		return nil
	}
	first, last := tt.visibleRowRange(image.Rect(body.X, body.Y, body.Right(), body.Bottom()), bodyTop)
	var runs []core.TextRun
	for row := first; row < last && row < len(tt.visible); row++ {
		node := tt.visible[row]
		if node == nil || !node.IsSubheader || node.Label == "" || tt.isSkeletonRow(row) {
			continue
		}
		rowRect := render.Rect{X: b.X, Y: bodyTop + tt.rowYOf(row), W: b.W, H: tt.rowHOf(row)}
		box := tt.subheaderLabelBox(rowRect)
		if box.W <= 0 {
			continue
		}
		box = box.Intersect(body)
		if box.W <= 0 || box.H <= 0 {
			continue
		}
		runs = append(runs, core.TextRun{
			Text:     node.Label,
			Box:      box,
			NaturalW: measureSubheaderText(node.Label),
			NaturalH: lineH,
			Color:    textCol,
			Fill:     band,
		})
	}
	return runs
}

var _ core.TextPainter = (*Tree)(nil)
