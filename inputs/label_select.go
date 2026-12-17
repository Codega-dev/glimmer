package inputs

import (
	"image"
	"image/color"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/clipboard"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// SetSelectable enables or disables read-only text selection on the label.
//
// When enabled:
//   - The label becomes Focusable so the dispatcher routes keyboard events here.
//   - Click-drag selects a rune range within the visible text.
//   - Ctrl+A selects all visible text; Ctrl+C copies the selection to the
//     OS clipboard.
//   - Focus loss clears the selection.
//
// When disabled, the selection is cleared and all selection handlers are
// removed. Focusable is cleared only if Editable is also false.
//
// Selectable and Editable are independent and may both be true. While
// IsEditing() is true, edit-mode handlers take precedence; selection
// resumes automatically when the edit commits or cancels.
//
// Selection works for the default UI face and for a text style variant (a
// uniform TextAttr) — the highlight and click mapping measure in whichever
// face the glyphs are drawn — and for a wrapping label, whose drag maps
// through the wrapped display lines so a multi-line message selects and copies
// as the runes under the highlight. Only the IconAbove (stacked nav-cell)
// layout is unsupported; SetSelectable is still safe to call there, clicks
// just have no effect.
func (l *Label) SetSelectable(b bool) {
	if b == l.Selectable {
		return
	}
	l.Selectable = b
	if b {
		l.Focusable = true
		// Don't clobber the edit handlers if an edit is in progress;
		// exitEdit will call wireSelectionHandlers when the edit ends.
		if !l.editing {
			l.wireSelectionHandlers()
		}
		l.syncLinkRuns()
		return
	}
	// Disabling selection: clear state and handlers.
	l.selAnchor = 0
	l.selHead = 0
	l.selDragging = false
	if !l.Editable {
		l.Focusable = false
	}
	// If currently editing, CancelEdit clears the edit handlers;
	// since Selectable is now false, exitEdit won't re-wire them.
	if l.editing {
		l.CancelEdit()
	} else {
		l.unwireSelectionHandlers()
	}
	l.syncLinkRuns()
	l.Repaint()
}

// selectableText is the string selection indices address: the full wrapped
// display text (breaks and all) for a wrapping label, else the single visible
// line the non-wrapping path paints. Both are what the user actually sees, so
// a copy never yields text that was never on screen.
func (l *Label) selectableText() string {
	if len(l.Runs) > 0 {
		return l.runsText()
	}
	if l.wrapActive() {
		return l.displayText()
	}
	vis, _ := l.textLayout()
	return vis
}

// SelectedText returns the currently selected substring, or "" when nothing
// is selected. The returned string is drawn from the visible (possibly
// truncated) text, matching what the user actually sees.
func (l *Label) SelectedText() string {
	a, b := l.selectionRange()
	if a == b {
		return ""
	}
	runes := []rune(l.selectableText())
	if b > len(runes) {
		b = len(runes)
	}
	if a >= b {
		return ""
	}
	return string(runes[a:b])
}

// ClearSelection collapses the selection to nothing and repaints.
func (l *Label) ClearSelection() {
	if l.selAnchor == l.selHead {
		return
	}
	l.selAnchor = 0
	l.selHead = 0
	l.Repaint()
}

// selectionRange returns the normalized [start, end) rune indices of the
// current selection. start == end when nothing is selected.
func (l *Label) selectionRange() (int, int) {
	a, b := l.selAnchor, l.selHead
	if a > b {
		a, b = b, a
	}
	return a, b
}

// caretFromAbsPoint converts an absolute screen point into a rune index in
// selectableText, routing a wrapping label through its display lines (there is
// no single text row to map X against) and everything else through
// caretFromAbsX. The wrapping branch divides Y by wrapLineHeight's spaced line
// height, so a click maps to the band the wrapped draw actually paints.
func (l *Label) caretFromAbsPoint(absX, absY int) int {
	if len(l.Runs) > 0 {
		return l.caretFromAbsPointRuns(absX, absY)
	}
	if !l.wrapActive() {
		return l.caretFromAbsX(absX)
	}
	st := l.themedStyle()
	_, measure, offsets := l.lineMetrics()
	lineH, _ := l.wrapLineHeight()
	if lineH <= 0 {
		return 0
	}
	innerW := l.wrapInnerW(st)
	lines, starts := l.wrapDisplayLines(innerW, measure, offsets)
	if len(lines) == 0 {
		return 0
	}
	i := (absY - l.Bounds().Y - st.Padding.Top) / lineH
	if i < 0 {
		i = 0
	}
	if i >= len(lines) {
		i = len(lines) - 1
	}
	relX := absX - l.Bounds().X - l.wrapLineX(lines[i], st, innerW, measure)
	if relX < 0 {
		relX = 0
	}
	if attr := l.effectiveAttr(); attr != nil {
		return starts[i] + render.RichTextColumnAt(lines[i], relX, render.EnsureAttrDefaults(*attr))
	}
	return starts[i] + render.UITextColumnAt(lines[i], relX)
}

// caretFromAbsX converts an absolute screen X into a rune index within the
// visible label text. Returns 0 when the label hasn't been laid out yet.
func (l *Label) caretFromAbsX(absX int) int {
	vis, localX := l.textLayout()
	relX := absX - l.Bounds().X - localX
	if relX < 0 {
		relX = 0
	}
	// Map the click in the same face the text is drawn in, so a click lands on
	// the glyph boundary the caret paints at (a text style variant's face has a
	// different advance than the default UI face).
	if attr := l.effectiveAttr(); attr != nil {
		return render.RichTextColumnAt(vis, relX, render.EnsureAttrDefaults(*attr))
	}
	return render.UITextColumnAt(vis, relX)
}

// selectionColor is the read-only selection fill: theme.Editor.Selection,
// falling back to a 30%-opacity tint of Primary — the same sources TextInput
// uses so labels and inputs highlight alike.
func selectionColor() color.RGBA {
	c := theme.Active().Editor.Selection
	if c.A == 0 {
		c = render.WithOpacity(theme.Active().Tokens.Primary, render.SelectionWeakOpacity)
	}
	return c
}

// drawWrapSelectionLine paints the part of selection [a, b) — rune offsets
// into the wrapped display text — that falls on one display line. x/lineTop
// are that line's layer-local origin, as drawWrapped computed them, so the
// highlight sits exactly under the glyphs. The single space consumed at a soft
// break belongs to no line and therefore isn't highlighted.
func (l *Label) drawWrapSelectionLine(layer canvas.Surface, ln string, start, x, lineTop, lineH int, measure func(string) int, a, b int) {
	runes := []rune(ln)
	lo, hi := max(a-start, 0), min(b-start, len(runes))
	if lo >= hi {
		return
	}
	x0 := x + measure(string(runes[:lo]))
	x1 := x + measure(string(runes[:hi]))
	if x1 <= x0 {
		return
	}
	layer.FillRect(image.Rect(x0, lineTop, x1, lineTop+lineH), selectionColor())
}

// drawSelectionHighlight paints the selection background rect for rune range
// [a, b) in layer-local coordinates. Called from Draw before the text is
// rendered so glyphs appear on top of the highlight.
//
// The highlight colour comes from theme.Editor.Selection, falling back to a
// 30%-opacity tint of Primary — the same sources TextInput uses so that
// labels and inputs look consistent when both are selectable.
//
// Vertical positioning mirrors the centering logic in Draw: when the widget
// has more vertical space than its content, the text row is centred, and the
// highlight rect follows.
func (l *Label) drawSelectionHighlight(layer canvas.Surface, st *render.Style, visText string, localX, a, b int) {
	// Rune-boundary offsets and row height in the same face the glyphs are
	// drawn: the variant's rich face for a text style variant, else the default
	// UI face — so the highlight rect lines up with the styled glyphs instead
	// of drifting (the variant face has a different advance and height).
	lineH, _, _ := l.lineMetrics()
	var offs []int
	if attr := l.effectiveAttr(); attr != nil {
		offs = render.RichTextCaretOffsets(visText, render.EnsureAttrDefaults(*attr))
	} else {
		offs = render.UITextCaretOffsets(visText)
	}
	// offs has len(runes)+1 elements; valid rune positions are [0, len(runes)].
	maxIdx := len(offs) - 1
	if a < 0 {
		a = 0
	}
	if b > maxIdx {
		b = maxIdx
	}
	if a >= b {
		return
	}
	x0 := localX + offs[a]
	x1 := localX + offs[b]
	if x1 <= x0 {
		return
	}

	// Vertical position: top of the text row, accounting for centering.
	// Mirrors the slack/2 centering in Draw without re-running ShrinkPad
	// (padding erosion is a draw concern; the centering offset is enough
	// to keep the highlight aligned to the text at normal sizes).
	iconH := 0
	if !l.IconAbove {
		_, iconH = l.resolveLeadingIconSize()
	}
	contentH := lineH
	if iconH > contentH {
		contentH = iconH
	}
	innerH := l.Bounds().H - st.Padding.Top - st.Padding.Bottom
	rowTopY := st.Padding.Top
	if innerH > contentH && contentH > 0 {
		rowTopY += (innerH - contentH) / 2
	}

	layer.FillRect(image.Rect(x0, rowTopY, x1, rowTopY+lineH), selectionColor())
}

// wireSelectionHandlers installs the mouse and key handlers that implement
// read-only selection. Called by SetSelectable(true) and by exitEdit when
// Selectable is still active.
//
// All four handler slots (OnMouseDown, OnMouseMove, OnMouseUp, OnKeyDown,
// OnFocus) are owned by this method while Selectable is true. BeginEdit
// overwrites OnKeyDown and OnFocus for the duration of the edit; exitEdit
// restores them via a second call to this method.
func (l *Label) wireSelectionHandlers() {
	// Selection handlers now own these slots; any earlier non-Selectable
	// link-only wrappers are superseded.
	l.linkHandlersOwned = false
	l.OnMouseDown = func(ev *core.MouseEvent) {
		l.syncLinkRuns()
		l.handleLinkMouseDown(ev)
		// Ignore right-click, middle-click, and clicks during edit mode.
		if ev.Button != core.MouseButtonLeft || l.editing {
			return
		}
		// Stacked-icon (IconAbove) labels don't support selection — their
		// non-uniform layout has no single text row to drag across. TextStyle
		// variants are fine: caretFromAbsX maps the click in the variant face.
		if l.IconAbove {
			return
		}
		pos := l.caretFromAbsPoint(ev.Pos.X, ev.Pos.Y)
		if ev.Modifiers.Has(core.ModShift) && l.selAnchor != l.selHead {
			// Shift-click extends the existing selection from its anchor.
			l.selHead = pos
		} else {
			l.selAnchor = pos
			l.selHead = pos
		}
		l.selDragging = true
		l.Repaint()
	}
	l.OnMouseMove = func(ev *core.MouseMoveEvent) {
		if !l.selDragging {
			return
		}
		if !ev.Buttons.IsPressed(core.MouseButtonLeft) {
			l.selDragging = false
			return
		}
		l.selHead = l.caretFromAbsPoint(ev.Pos.X, ev.Pos.Y)
		l.Repaint()
	}
	l.OnMouseUp = func(ev *core.MouseEvent) {
		l.syncLinkRuns()
		if ev.Button == core.MouseButtonLeft {
			l.selDragging = false
		}
		l.handleLinkMouseUp(ev)
	}
	l.OnKeyDown = func(ev *core.KeyEvent) {
		l.syncLinkRuns()
		if l.handleLinkKey(ev) {
			return
		}
		if !ev.Modifiers.Has(core.ModCtrl) {
			return
		}
		switch ev.Key {
		case core.KeyA:
			l.selAnchor = 0
			l.selHead = len([]rune(l.selectableText()))
			l.Repaint()
			ev.Handled = true
		case core.KeyC:
			if s := l.SelectedText(); s != "" {
				_ = clipboard.SetClipboard(s)
			}
			ev.Handled = true
		}
	}
	l.OnFocus = func(ev *core.FocusEvent) {
		l.syncLinkRuns()
		l.handleLinkFocus(ev)
		if !ev.Gained {
			// Clear selection on blur so stale highlights don't persist
			// when the user tabs away or clicks somewhere else.
			l.selAnchor = 0
			l.selHead = 0
			l.selDragging = false
			l.Repaint()
		}
	}
}

// unwireSelectionHandlers removes all handlers installed by
// wireSelectionHandlers. Called by SetSelectable(false). Does not touch
// OnDoubleClick (owned by SetEditable) or OnTextInput.
func (l *Label) unwireSelectionHandlers() {
	l.OnMouseDown = nil
	l.OnMouseMove = nil
	l.OnMouseUp = nil
	l.OnKeyDown = nil
	l.OnFocus = nil
}
