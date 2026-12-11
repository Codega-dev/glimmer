package inputs

import (
	"image"
	"image/color"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/render"
)

// In-place option-label editing. A design surface (the host canvas) marks
// the list Inert so a click selects the node, then calls BeginEditOption to
// edit one option's text in place — mirroring Label's inline editor.

// IsEditing reports whether an option label is currently being edited in place.
func (s *SelectableList) IsEditing() bool { return s.editing }

// EditingIndex returns the option index being edited, or -1 when not editing.
func (s *SelectableList) EditingIndex() int {
	if !s.editing {
		return -1
	}
	return s.editIndex
}

// OptionAtPoint returns the option index under p (screen coords), or -1.
// Exposed so a design surface can map a click to the option to edit.
func (s *SelectableList) OptionAtPoint(p render.Point) int {
	return s.optionAt(p.X, p.Y)
}

// SubscribeOptionsEdited registers fn to fire after an option label is
// committed (Enter / focus loss). The host reads Options to persist. Returns
// an unsubscribe handle.
func (s *SelectableList) SubscribeOptionsEdited(fn func()) func() {
	return s.optionEdited.Subscribe(func(struct{}) { fn() })
}

// BeginEditOption enters in-place edit mode for option i: seeds the buffer
// from Options[i], selects all (type-to-replace), focuses the list so keys
// route here, and wires the per-edit handlers. No-op for an out-of-range
// index or while already editing.
func (s *SelectableList) BeginEditOption(i int) {
	if s.editing {
		return
	}
	if i < 0 || i >= len(s.Options) {
		return
	}
	s.editing = true
	s.editIndex = i
	s.editBuf = []rune(s.Options[i])
	s.editCursor = len(s.editBuf)
	s.selectAll = true
	s.Focusable = true
	dispatch.SetFocus(s)

	s.OnTextInput = func(r rune) {
		// Drop control runes the dispatcher might forward; a label is single-line.
		if r < 0x20 {
			return
		}
		// Select-all (set on begin): the first printable key replaces the buffer.
		if s.selectAll {
			s.editBuf = s.editBuf[:0]
			s.editCursor = 0
			s.selectAll = false
		}
		left := append([]rune{}, s.editBuf[:s.editCursor]...)
		right := append([]rune{}, s.editBuf[s.editCursor:]...)
		s.editBuf = append(append(left, r), right...)
		s.editCursor++
		s.RepaintSelf()
	}
	s.OnKeyDown = func(ev *core.KeyEvent) {
		if !s.editing {
			return
		}
		switch ev.Key {
		case core.KeyEnter, core.KeyKPEnter:
			s.CommitEdit()
			ev.Handled = true
		case core.KeyEscape:
			s.CancelEdit()
			ev.Handled = true
		case core.KeyBackspace:
			if s.selectAll {
				s.clearBuf()
			} else if s.editCursor > 0 {
				s.editBuf = append(s.editBuf[:s.editCursor-1], s.editBuf[s.editCursor:]...)
				s.editCursor--
				s.RepaintSelf()
			}
			ev.Handled = true
		case core.KeyDelete:
			if s.selectAll {
				s.clearBuf()
			} else if s.editCursor < len(s.editBuf) {
				s.editBuf = append(s.editBuf[:s.editCursor], s.editBuf[s.editCursor+1:]...)
				s.RepaintSelf()
			}
			ev.Handled = true
		case core.KeyArrowLeft:
			if s.selectAll {
				s.selectAll = false
				s.editCursor = 0
			} else if s.editCursor > 0 {
				s.editCursor--
			}
			s.RepaintSelf()
			ev.Handled = true
		case core.KeyArrowRight:
			if s.selectAll {
				s.selectAll = false
				s.editCursor = len(s.editBuf)
			} else if s.editCursor < len(s.editBuf) {
				s.editCursor++
			}
			s.RepaintSelf()
			ev.Handled = true
		case core.KeyHome:
			s.selectAll = false
			s.editCursor = 0
			s.RepaintSelf()
			ev.Handled = true
		case core.KeyEnd:
			s.selectAll = false
			s.editCursor = len(s.editBuf)
			s.RepaintSelf()
			ev.Handled = true
		}
	}
	s.OnFocus = func(ev *core.FocusEvent) {
		// Click-away commits, matching inline-rename affordances elsewhere.
		if !ev.Gained && s.editing {
			s.CommitEdit()
		}
	}
	s.RepaintSelf()
}

// clearBuf empties the edit buffer (the select-all Backspace / Delete path).
func (s *SelectableList) clearBuf() {
	s.editBuf = s.editBuf[:0]
	s.editCursor = 0
	s.selectAll = false
	s.RepaintSelf()
}

// CommitEdit writes the buffer into Options[editIndex], exits edit mode, and
// fires the OptionsEdited publisher. No-op when not editing.
func (s *SelectableList) CommitEdit() {
	if !s.editing {
		return
	}
	if s.editIndex >= 0 && s.editIndex < len(s.Options) {
		s.Options[s.editIndex] = string(s.editBuf)
	}
	s.exitEdit()
	s.optionEdited.Publish(struct{}{})
}

// CancelEdit exits edit mode without writing Options or firing the publisher.
func (s *SelectableList) CancelEdit() {
	if !s.editing {
		return
	}
	s.exitEdit()
}

// exitEdit clears edit state and unwires the per-edit handlers so the list
// returns to its normal behaviour. Called by CommitEdit / CancelEdit.
func (s *SelectableList) exitEdit() {
	s.editing = false
	s.editBuf = nil
	s.editCursor = 0
	s.editIndex = -1
	s.selectAll = false
	s.OnTextInput = nil
	s.OnKeyDown = nil
	s.OnFocus = nil
	s.RepaintSelf()
}

// drawOptionEditor paints the edit buffer + caret in place of the static
// option label, at the same textX / baselineY the label would use. Coordinates
// are layer-local (DrawCachedSelf space). Mirrors Label.drawCaret.
func (s *SelectableList) drawOptionEditor(layer canvas.Surface, textX, baselineY int, col color.RGBA) {
	render.DrawUIText(layer, string(s.editBuf), textX, baselineY, col)
	h := render.UITextHeight
	y := baselineY - render.UITextBaseline
	if s.selectAll && len(s.editBuf) > 0 {
		w := render.MeasureUITextWidth(string(s.editBuf))
		tint := col
		tint = render.WithOpacity(tint, render.SelectionWashOpacity)
		layer.FillRect(image.Rect(textX, y, textX+w, y+h), tint)
		return
	}
	px := textX + render.MeasureUITextWidth(string(s.editBuf[:s.editCursor]))
	layer.FillRect(image.Rect(px, y, px+1, y+h), col)
}
