package inputs

import (
	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// pick makes tile's swatch the picked one and publishes it.
func (s *SwatchPicker) pick(tile *swatchTile) {
	s.selectedRef = tile.ref
	s.changed.Publish(tile.col)
	s.refChanged.Publish(tile.ref)
	s.restyle()
	s.Repaint()
}

// wireKeys makes the picker a tab stop and gives it its keys.
func (s *SwatchPicker) wireKeys() {
	s.Focusable = true
	s.OnFocus = func(ev *core.FocusEvent) {
		s.focused = ev.Gained
		s.Repaint()
	}
	s.OnKeyDown = func(ev *core.KeyEvent) {
		if len(s.tiles) == 0 {
			return
		}
		at := s.keyTile()
		to := at
		switch ev.Key {
		case core.KeyArrowLeft:
			to = max(at-1, 0)
		case core.KeyArrowRight:
			to = min(at+1, len(s.tiles)-1)
		case core.KeyArrowUp:
			to = s.tileInRow(at, -1)
		case core.KeyArrowDown:
			to = s.tileInRow(at, 1)
		case core.KeyHome:
			to = 0
		case core.KeyEnd:
			to = len(s.tiles) - 1
		case core.KeyEnter, core.KeySpace:
			if s.tiles[at].ref == s.selectedRef {
				return // picked already: Enter is the dialog's
			}
		default:
			return
		}
		ev.Handled = true
		if t := s.tiles[to]; t.ref != s.selectedRef {
			s.pick(t)
		}
	}
}

// keyTile is the index of the swatch the keys act on: the picked one, or the
// first while none is.
func (s *SwatchPicker) keyTile() int {
	for i, t := range s.tiles {
		if t.ref != "" && t.ref == s.selectedRef {
			return i
		}
	}
	return 0
}

// tileInRow is the swatch nearest to swatch at in the next row (step 1) or the
// one before (step -1), or at itself where there is no such row.
func (s *SwatchPicker) tileInRow(at, step int) int {
	from, best := s.tiles[at].Bounds(), at
	off := func(i int) int { d := s.tiles[i].Bounds().X - from.X; return max(d, -d) }
	for i := at + step; i >= 0 && i < len(s.tiles); i += step {
		switch y := s.tiles[i].Bounds().Y; {
		case y == from.Y:
		case best == at || y == s.tiles[best].Bounds().Y && off(i) < off(best):
			best = i
		}
	}
	return best
}

// Draw paints the swatches and, while the picker has a focus that is shown, the
// ring around the one the keys act on.
func (s *SwatchPicker) Draw(surf canvas.Surface) {
	s.BaseWidget.Draw(surf)
	if !s.focused || !dispatch.FocusVisible() || len(s.tiles) == 0 {
		return
	}
	tok := theme.Active().Tokens
	gap, stroke := tok.Space(0.5), tok.Space(0.5)
	b := s.tiles[s.keyTile()].Bounds()
	ring := render.Rect{X: b.X - gap, Y: b.Y - gap, W: b.W + 2*gap, H: b.H + 2*gap}
	render.DrawRoundedOutline(surf, ring, theme.ShapeRadius(s.Shape(), ring.W, ring.H), stroke, tok.Primary)
}
