package inputs

import (
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/theme"
)

// PaintedText reports the separator's embedded Text, when set, in the gap it
// breaks the line around. Satisfies [core.TextPainter].
func (s *Separator) PaintedText() []core.TextRun {
	b := s.Bounds()
	if !laidOut(b) || s.Text == "" {
		return nil
	}
	box := s.textRect().Intersect(b)
	if box.W <= 0 || box.H <= 0 {
		return nil
	}
	tk := theme.Active().Tokens
	col := s.TextColor.Or(separatorText(tk, s.Color.Or(separatorLine(tk))))
	return []core.TextRun{uiTextRun(s.Text, box, col, zeroFill)}
}

var _ core.TextPainter = (*Separator)(nil)
