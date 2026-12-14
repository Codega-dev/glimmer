package inputs

import (
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// PaintedText reports a horizontal slider's mark labels and, only while it
// shows, the value label in its bubble (one per handle). A vertical slider
// paints no text. Satisfies [core.TextPainter].
func (s *Slider) PaintedText() []core.TextRun {
	b := s.Bounds()
	denom := s.Max - s.Min
	if !laidOut(b) || denom == 0 || s.Orientation == SliderVertical {
		return nil
	}
	trackX, trackY, trackW := s.horizontalTrack()
	if trackW <= 0 {
		return nil
	}
	tok := theme.Active().Tokens
	var runs []core.TextRun
	toScreen := func(r render.Rect) (render.Rect, bool) {
		r = render.Rect{X: b.X + r.X, Y: b.Y + r.Y, W: r.W, H: r.H}.Intersect(b)
		return r, r.W > 0 && r.H > 0
	}
	for _, m := range s.effectiveMarks() {
		if m.Label == "" || m.Value < s.Min || m.Value > s.Max {
			continue
		}
		if box, ok := toScreen(s.markLabelRect(m, trackX, trackY, trackW, denom)); ok {
			runs = append(runs, uiTextRun(m.Label, box, tok.OnSurfaceVariant, zeroFill))
		}
	}
	if s.shouldShowValueLabel() {
		values := []float64{s.clampedValue()}
		if s.Range {
			values = append(values, s.clampedValue2())
		}
		for _, v := range values {
			text := s.formatValue(v)
			if box, ok := toScreen(s.valueBubbleRect(text, v, trackX, trackW, denom)); ok {
				runs = append(runs, uiTextRun(text, box, tok.OnPrimary, opaqueOr(tok.Primary)))
			}
		}
	}
	return runs
}

var _ core.TextPainter = (*Slider)(nil)
