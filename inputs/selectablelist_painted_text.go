package inputs

import (
	"image/color"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// PaintedText reports one run per option label the list paints (the live edit
// buffer for the option being edited in place); Card tiles add their
// description and trailing text. Option widgets (Card children) report
// themselves. Checkbox and RadioButton inherit it. Satisfies [core.TextPainter].
func (s *SelectableList) PaintedText() []core.TextRun {
	b := s.Bounds()
	if !laidOut(b) {
		return nil
	}
	if s.Indicator == SelectableIndicatorCard {
		return s.cardPaintedText()
	}
	tok := theme.Active().Tokens
	st := s.themedStyle()
	textCol := tok.OnSurface
	if st.TextColor != nil {
		textCol = *st.TextColor
	}
	if !s.Enabled {
		textCol = render.WithOpacity(textCol, render.DisabledContentOpacity)
	}
	var fill color.RGBA
	if st.BackgroundColor != nil {
		fill = opaqueOr(*st.BackgroundColor)
	}
	var runs []core.TextRun
	for i, option := range s.Options {
		col := textCol
		text := option
		switch {
		case s.editing && i == s.editIndex:
			text = string(s.editBuf)
		case s.optionStruck(i):
			col = render.WithOpacity(textCol, render.DisabledContentOpacity)
		}
		if text == "" {
			continue
		}
		box, ok := s.screenBox(s.indicatorTextBox(st, i))
		if !ok {
			continue
		}
		runs = append(runs, uiTextRun(text, box, col, fill))
	}
	return runs
}

// cardPaintedText is PaintedText for the Card variant: each tile's title,
// description and trailing text, over the tile's fill.
func (s *SelectableList) cardPaintedText() []core.TextRun {
	tok := theme.Active().Tokens
	_, fillCol := tokenPair(s.Color)
	titleCol, descCol := tok.OnSurface, tok.OnSurfaceVariant
	if !s.Enabled {
		titleCol = render.WithOpacity(titleCol, render.DisabledContentOpacity)
		descCol = render.WithOpacity(descCol, render.DisabledContentOpacity)
	}
	var runs []core.TextRun
	for i, title := range s.Options {
		fill := tok.SurfaceLow
		if s.Selected[i] || s.SelectedIndex == i {
			fill = render.ApplyStateLayer(tok.SurfaceLow, fillCol, render.StateFocusOpacity)
		} else if i == s.hot && s.Enabled {
			fill = render.HoverColor(tok.SurfaceLow)
		}
		fill = opaqueOr(fill)
		if s.editing && i == s.editIndex {
			title = string(s.editBuf)
		}
		box, ok := s.screenBox(s.cardTextBox(i))
		if ok && title != "" {
			runs = append(runs, uiTextRun(title, box, titleCol, fill))
		}
		if i < len(s.Descriptions) && s.Descriptions[i] != "" && ok {
			d := s.Descriptions[i]
			runs = append(runs, core.TextRun{
				Text: d, Box: box,
				NaturalW: render.MeasureUITextWidthSmall(d), NaturalH: render.UITextHeightSmall,
				Color: descCol, Fill: fill,
			})
		}
		if i < len(s.Trailing) && s.Trailing[i] != "" {
			if tb, ok := s.screenBox(s.cardTrailingBox(i)); ok {
				runs = append(runs, uiTextRun(s.Trailing[i], tb, titleCol, fill))
			}
		}
	}
	return runs
}

// screenBox moves a layer-local box to screen space and clips it to the
// list's bounds; false when nothing of it remains.
func (s *SelectableList) screenBox(local render.Rect) (render.Rect, bool) {
	b := s.Bounds()
	r := render.Rect{X: b.X + local.X, Y: b.Y + local.Y, W: local.W, H: local.H}.Intersect(b)
	return r, r.W > 0 && r.H > 0
}

// uiTextRun is a run painted in the default UI text role.
func uiTextRun(text string, box render.Rect, col, fill color.RGBA) core.TextRun {
	return core.TextRun{
		Text:     text,
		Box:      box,
		NaturalW: render.MeasureUITextWidth(text),
		NaturalH: render.UITextHeight,
		Color:    col,
		Fill:     fill,
	}
}

var _ core.TextPainter = (*SelectableList)(nil)
