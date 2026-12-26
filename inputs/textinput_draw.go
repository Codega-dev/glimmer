package inputs

import (
	"fmt"
	"image"
	"image/color"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

func (t *TextInput) Draw(s canvas.Surface) {
	st := t.themedStyle()
	th := theme.Active()
	t.DrawCachedSelf(s, func(layer canvas.Surface) {
		t.drawChrome(layer, st, th)
		t.drawLabel(layer, st, th)
		t.drawBody(layer, st, th)
		t.drawHelperRow(layer, st, th)
	})
	for _, ch := range t.Children() {
		ch.Draw(s)
	}
	// Multiline textareas commonly expose a SE-corner resize handle (HTML
	// textarea default). Honor the BaseWidget Resizable flag the same way
	// Container / ScrollArea do.
	if t.Resizable {
		render.DrawRuntimeResizeHandle(s, t.Bounds(), th.Tokens.Outline)
	}
}

// drawChrome renders the variant-specific border / fill / underline. For
// Outlined the BorderColor + BorderWidth from the resolved style produce a
// full rectangular outline. Filled paints a SurfaceHighest fill
// with a bottom-only underline. Bare paints nothing at idle and a full rect
// border only when focused — for spreadsheet-style table cells where the
// surrounding grid already supplies the per-cell chrome.
func (t *TextInput) drawChrome(layer canvas.Surface, st *render.Style, th *theme.Theme) {
	vo := t.verticalOffset(st)
	fieldTop := t.labelRow() + vo
	body := render.Rect{X: 0, Y: fieldTop, W: t.Bounds().W, H: t.bodyBoxHeight(st)}
	// The widget decides which corners round; the theme decides how much.
	// SquareCorners is the widget electing sharp corners (radius 0).
	rad := theme.ShapeRadius(t.Shape(), body.W, body.H)
	if t.SquareCorners {
		rad = 0
	}
	switch t.variant {
	case theme.TextInputFilled:
		// Fill the body, no rect border. Underline drawn separately. The
		// fill rounds only its top two corners (the underline squares the
		// bottom edge), per Material 3's filled field.
		fillStyle := *st
		fillStyle.BorderWidth = 0 // suppress full-rect border for Filled
		fillStyle.BorderRadius = 0
		fillStyle.BorderRadiusTL, fillStyle.BorderRadiusTR = rad, rad
		fillStyle.BorderRadiusBL, fillStyle.BorderRadiusBR = 0, 0
		render.DrawBackgroundBorder(layer, &fillStyle, body)
		t.drawUnderline(layer, st, th, body)
	case theme.TextInputBare:
		// Excel-style: nothing at idle; a full rect border only when the
		// per-state style has BorderWidth>0 (we wire the focused/error
		// states to paint a 2px border, leaving Normal/Hover/Disabled
		// bare). Background fills if the style provides one.
		cp := *st
		cp.BorderRadius = rad
		cp.BorderRadiusTL, cp.BorderRadiusTR, cp.BorderRadiusBL, cp.BorderRadiusBR = 0, 0, 0, 0
		render.DrawBackgroundBorder(layer, &cp, body)
	default:
		// Outlined: full rectangular border, uniformly rounded.
		cp := *st
		cp.BorderRadius = rad
		cp.BorderRadiusTL, cp.BorderRadiusTR, cp.BorderRadiusBL, cp.BorderRadiusBR = 0, 0, 0, 0
		render.DrawBackgroundBorder(layer, &cp, body)
		if n, ok := t.Parent().(*NumberInput); ok && n.spinnerDividers() {
			// The Spinner step buttons abut this box: each box draws its own
			// border, so the shared edge paints twice. Clear the seam
			// column and repaint one border-width divider (the button's
			// border is drawn over it by the children pass, flush).
			layer.SubSurface(image.Rect(0, fieldTop, st.BorderWidth, fieldTop+body.H)).Clear()
			layer.FillRect(image.Rect(0, fieldTop, st.BorderWidth, fieldTop+body.H), *st.BorderColor)
			// The plus button's rounded right corner leaves the top row of
			// its box clear over the field's right border: the field paints
			// the right border column once, whole.
			layer.SubSurface(image.Rect(body.W-st.BorderWidth, fieldTop, body.W, fieldTop+body.H)).Clear()
			layer.FillRect(image.Rect(body.W-st.BorderWidth, fieldTop, body.W, fieldTop+body.H), *st.BorderColor)
		}
	}
}

// drawUnderline renders the bottom-only underline used by the Filled
// variant. Colour and thickness come from the resolved style's
// BorderColor / BorderWidth.
func (t *TextInput) drawUnderline(layer canvas.Surface, st *render.Style, th *theme.Theme, body render.Rect) {
	if st.BorderWidth <= 0 || st.BorderColor == nil {
		return
	}
	w := st.BorderWidth
	y := body.Y + body.H - w
	layer.FillRect(image.Rect(body.X, y, body.X+body.W, y+w), *st.BorderColor)
}

// drawLabel renders the optional MUI floating label. For both animated
// variants (Outlined, Filled) the label travels from an idle position
// (inside the field at text baseline) to a floated position (compact,
// at 75% scale) over MotionDurationShort frames.
//
// Outlined: floated label sits on the top border, punching a notch through it.
// Filled: floated label sits near the top of the fill; idle label is at text level inside the fill.
func (t *TextInput) drawLabel(layer canvas.Surface, st *render.Style, th *theme.Theme) {
	lp, ok := t.labelPaint(st, th)
	if !ok {
		return
	}
	labelText := t.label
	// Notch (Outlined): a gap cleared out of the border behind the compact
	// label, sized to the fully-floated label width + 2px halo. The layer is
	// the field's own cached layer, transparent outside the chrome, so
	// clearing lets the parent show through the gap — the body is transparent
	// too, and a painted patch would read as a box.
	if t.variant == theme.TextInputOutlined && lp.progress > 0.5 {
		floatLabelH, _ := fieldCaptionMetrics()
		vo := t.verticalOffset(st)
		labelW := render.MeasureRichText(lp.text, fieldCaption()) + 4
		notchY := t.labelRow() + vo - floatLabelH/2
		notchH := floatLabelH - 2
		if notchH < st.BorderWidth+2 {
			notchH = st.BorderWidth + 2
		}
		layer.SubSurface(image.Rect(lp.x-2, notchY, lp.x-2+labelW, notchY+notchH)).Clear()
	}
	// The label text paints in the state colour and, when required, the
	// trailing asterisk in the Error token (the disabled tone when disabled),
	// so the required mark stays red in every state.
	w := render.DrawRichStyledText(layer, labelText, lp.x, lp.y, lp.col, lp.attr)
	if !t.Required {
		return
	}
	starCol := th.Tokens.Error
	if !t.Enabled {
		starCol = lp.col
	}
	render.DrawRichStyledText(layer, " *", lp.x+w, lp.y, starCol, lp.attr)
}

// fieldLabelPaint is where and how the field label paints this frame: its
// text (with the required mark), baseline origin in layer-local coordinates,
// state colour, face, and float progress.
type fieldLabelPaint struct {
	text     string
	x, y     int
	col      color.RGBA
	attr     render.TextAttr
	progress float64
}

// restingLabelX is where the label starts at rest. It reads as the field's
// text there, so a start adornment pushes it along with the text; floated, it
// sits on the border or above the text, clear of the adornment.
func (t *TextInput) restingLabelX(st *render.Style) int {
	if t.StartAdornment == nil {
		return st.Padding.Left
	}
	left, _ := t.textContentBounds(st)
	return left
}

// labelPaint resolves the field label's paint for the current state: false
// when the field shows no label. Shared by drawLabel and PaintedText.
func (t *TextInput) labelPaint(st *render.Style, th *theme.Theme) (fieldLabelPaint, bool) {
	if !t.labelOnly() {
		return fieldLabelPaint{}, false
	}
	col := th.Tokens.OnSurfaceVariant
	switch {
	case !t.Enabled:
		col = render.WithOpacity(th.Tokens.OnSurface, render.DisabledContentOpacity)
	case t.hasError:
		col = th.Tokens.Error
	case t.ReadOnlyEffective():
		// Read-only keeps the resting label colour even when focused: the
		// ring (faint OutlineVariant, never Primary) carries the focus.
		col = th.Tokens.OnSurfaceVariant
	case t.focused:
		col = th.Tokens.Primary
	}
	label := t.label
	if t.Required {
		label += " *"
	}

	dur := th.Tokens.MotionDurationShort
	if dur <= 0 {
		dur = 6
	}
	progress := float64(t.floatTick) / float64(dur)
	if progress < 0 {
		progress = 0
	}
	if progress > 1 {
		progress = 1
	}

	// Metrics for the floated label: the Caption role's line height and ascent.
	floatLabelH, floatLabelBaseline := fieldCaptionMetrics()
	// The label's face at this point of the float: the resting (Body) role at
	// idle, the floated (Caption) role when fully floated, its FontSize
	// interpolated between the two in flight.
	attr := fieldLabelAttr(progress)
	// Vertical offset centers the chrome group when the widget is given more
	// height than its natural size (e.g. a taller sibling in a row layout).
	vo := t.verticalOffset(st)
	lp := fieldLabelPaint{text: label, col: col, attr: attr, progress: progress}

	switch t.variant {
	case theme.TextInputOutlined:
		// A labelled Small Outlined field cannot hold a notched label and a
		// value in its 24px box: the label is a fixed Caption row above the
		// box, drawn in the resting-label colour, never animated, and the
		// top border is drawn whole (progress 0, so no notch).
		if t.size == theme.TextInputSizeSmall {
			fixed := th.Tokens.OnSurfaceVariant
			if t.hasError {
				fixed = th.Tokens.Error
			}
			if !t.Enabled {
				fixed = render.WithOpacity(th.Tokens.OnSurface, render.DisabledContentOpacity)
			}
			lp.x, lp.y, lp.col, lp.attr, lp.progress = st.Padding.Left, vo+floatLabelBaseline, fixed, fieldCaption(), 0
			return lp, true
		}
		// Idle: inside the field at text baseline, full size.
		idleX := t.restingLabelX(st)
		idleY := t.labelRow() + vo + st.Padding.Top + render.UITextBaseline
		// Floated: centred on the top border line, compact size.
		floatX := st.Padding.Left
		floatY := t.labelRow() + vo - floatLabelH/2 + floatLabelBaseline
		lp.x = int(float64(idleX)*(1-progress) + float64(floatX)*progress)
		lp.y = int(float64(idleY)*(1-progress) + float64(floatY)*progress)

	case theme.TextInputFilled:
		// A labelled Small Filled field cannot hold the label inside its
		// 24px box: the label is a fixed Caption row above the box, drawn in
		// the resting-label colour, never animated.
		if t.size == theme.TextInputSizeSmall {
			fixed := th.Tokens.OnSurfaceVariant
			if t.hasError {
				fixed = th.Tokens.Error
			}
			if !t.Enabled {
				fixed = render.WithOpacity(th.Tokens.OnSurface, render.DisabledContentOpacity)
			}
			lp.x, lp.y, lp.col, lp.attr, lp.progress = st.Padding.Left, vo+floatLabelBaseline, fixed, fieldCaption(), 0
			return lp, true
		}
		// Idle: on the value-text baseline inside the fill (a cap below the
		// top padding when the label strip lives inside the fill).
		idleX := t.restingLabelX(st)
		idleY := vo + t.valuePadTop(st) + render.UITextBaseline
		// Floated: a few pixels from the top of the fill, compact size.
		floatX := st.Padding.Left
		floatY := vo + filledFloatLabelTop() + floatLabelBaseline
		lp.x = int(float64(idleX)*(1-progress) + float64(floatX)*progress)
		lp.y = int(float64(idleY)*(1-progress) + float64(floatY)*progress)

	default:
		// Bare (never has a label in practice):
		// Idle: inside the field body at text baseline.
		// Floated: in the labelRow above the underline, compact size.
		idleY := t.labelRow() + vo + st.Padding.Top + render.UITextBaseline
		floatY := t.labelRow() + vo - floatLabelH + floatLabelBaseline
		lp.y = int(float64(idleY)*(1-progress) + float64(floatY)*progress)
	}
	return lp, true
}

// drawBody renders the field's text content (multi-line aware), placeholder,
// caret, and selection. Adornments paint themselves via Children().
func (t *TextInput) drawBody(layer canvas.Surface, st *render.Style, th *theme.Theme) {
	onSurface := th.Tokens.OnSurface
	if st.TextColor != nil {
		onSurface = *st.TextColor
	}
	onSurfaceVariant := th.Tokens.OnSurfaceVariant

	textCol := onSurface
	if !t.Enabled {
		textCol = render.WithOpacity(onSurface, render.DisabledContentOpacity)
	}

	// Compute the inner text area, accounting for adornments. Text uses
	// st.Padding.Left when no adornment is present; with an adornment,
	// text starts just past the adornment's right edge (matching the
	// Layout positioning that uses equal margins for the adornment).
	vo := t.verticalOffset(st)
	fieldTop := t.labelRow() + vo
	// The value box (valueBox, shared with PaintedText): its X..Right is the
	// text content box [textX, textRight] — shared with the click hit-test
	// (textContentBounds) so alignment, caret, and selection geometry agree —
	// and its top sits vTextOffset below the field top, re-centring the text
	// run when the body box is taller than the field's natural height (a
	// stretched cell editor); zero otherwise.
	vb := t.valueBox(st)
	vTextOffset := vb.Y - fieldTop
	textX, textRight := vb.X, vb.Right()

	// Resting single-line fields ellipsize through the shared overflow seam:
	// text (or placeholder) wider than the content box draws with an ellipsis
	// and shows the whole string on hover. Focused editing draws the raw
	// string with today's caret geometry untouched — the seam only records
	// what was dropped so hover still names it.
	restFitted := ""
	if !t.Multiline {
		availW := textRight - textX
		switch {
		case t.overflowFull != "":
			// A composer's own content (chips) carries the value and
			// overflowFull only names it for hover. Something is hidden
			// exactly when that content plus the live text no longer fits:
			// the chips pushed the text box below the typed text's width.
			// Fitting the joined summary against the leftover would call
			// every chip strip "dropped" even when each chip shows.
			if availW < render.MeasureUITextWidth(t.displayText()) {
				t.overflow.noteDropped(t, t.overflowFull)
			} else {
				t.overflow.sync(t.overflowFull)
			}
		default:
			if availW < 0 {
				availW = 0
			}
			full := t.displayText()
			if full == "" && !t.focused && t.placeholder != "" {
				full = t.placeholder
			}
			restFitted = t.overflow.fitted(t, full, availW)
		}
	}

	// Composer-owned content paints the value area itself (drawn after the
	// chrome through Children): the frame paints no text, placeholder,
	// selection or caret.
	if t.content != nil {
		return
	}

	// Placeholder when empty + unfocused + Placeholder set.
	if t.text == "" && !t.focused && t.placeholder != "" {
		ph := t.placeholder
		if !t.Multiline && t.overflowFull == "" {
			ph = restFitted
		}
		phCol := onSurfaceVariant
		if !t.Enabled {
			phCol = render.WithOpacity(th.Tokens.OnSurface, render.DisabledContentOpacity)
		}
		render.DrawUIText(layer, ph,
			t.lineStartX(textX, textRight, ph), fieldTop+vTextOffset+t.valuePadTop(st)+render.UITextBaseline,
			phCol)
		return
	}

	// Render text (with password masking when Type=Password) as painted
	// rows: hard breaks always, soft wraps when multiline at a known width.
	rendered := t.displayText()
	totalRunes := len([]rune(rendered))
	lines := t.wrapLines(st, t.wrapContentWidth(st, t.Bounds().W))
	if !t.Multiline && len(lines) > 1 {
		lines = []textWrapLine{{text: rendered, start: 0}}
	}

	// Selection highlight: handle single-line and multi-line selections.
	if t.focused && t.hasSelection() {
		a, b := t.SelectionRange()
		t.drawSelection(layer, st, th, textX, textRight, fieldTop+vTextOffset, lines, totalRunes, a, b)
	}

	// Visible-line window: when MaxRows clips content, paint only the
	// rows in [scrollLine, scrollLine+MaxRows). Single-line and unbounded
	// multiline fields render every line.
	startLine, endLine := 0, len(lines)
	if t.Multiline && t.MaxRows > 0 {
		startLine = t.scrollLine
		endLine = startLine + t.MaxRows
		if endLine > len(lines) {
			endLine = len(lines)
		}
	}
	for i := startLine; i < endLine; i++ {
		y := fieldTop + vTextOffset + t.valuePadTop(st) + (i-startLine)*render.UITextHeight + render.UITextBaseline
		line := lines[i].text
		if !t.Multiline && !t.focused && t.overflowFull == "" {
			line = restFitted
		}
		render.DrawUIText(layer, line, t.lineStartX(textX, textRight, line), y, textCol)
	}

	// Caret — only painted when its row is in the visible window.
	// Typing-off and read-only inputs never paint a caret (a composer-owned
	// trigger is a click target, not an editing surface; a caret there reads
	// as "this is editable" and confuses the affordance).
	if t.focused && t.Enabled && !t.ReadOnlyEffective() && !t.typingOff && !t.hasSelection() && (t.caretBlink/40)%2 == 0 {
		caretLine := wrapLineOf(lines, totalRunes, t.caretPos)
		if caretLine >= startLine && caretLine < endLine && caretLine < len(lines) {
			caretCol := wrapCol(lines, caretLine, t.caretPos)
			caretX := t.lineStartX(textX, textRight, lines[caretLine].text) + wrapCaretX(lines[caretLine].text, caretCol)
			caretY := fieldTop + vTextOffset + t.valuePadTop(st) + (caretLine-startLine)*render.UITextHeight
			layer.FillRect(image.Rect(caretX, caretY, caretX+1, caretY+render.UITextHeight), onSurface)
		}
	}

	// Scrollbar — only when content overflows MaxRows.
	if t.Multiline && t.MaxRows > 0 && len(lines) > t.MaxRows {
		t.drawMultilineScrollbar(layer, st, th, fieldTop, len(lines))
	}
}

// drawMultilineScrollbar paints a thin track + thumb on the right edge of
// the field body when line count exceeds MaxRows. Sized to the visible
// fraction of total lines and positioned by scrollLine.
func (t *TextInput) drawMultilineScrollbar(layer canvas.Surface, st *render.Style, th *theme.Theme, fieldTop, totalLines int) {
	width := th.Tokens.Space(theme.ScrollbarUnits)
	bodyH := t.fieldHeight(st)
	_, textRight := t.textContentBounds(st)
	trackX := textRight + th.Tokens.Space(theme.GapUnitTight)
	trackTop := fieldTop + t.valuePadTop(st)
	trackH := bodyH - t.valuePadTop(st) - st.Padding.Bottom
	if trackH <= 0 {
		return
	}
	// Track.
	layer.FillRect(image.Rect(trackX, trackTop, trackX+width, trackTop+trackH), th.Tokens.Surface)
	// Thumb proportional to visible / total lines.
	thumbH := trackH * t.MaxRows / totalLines
	if thumbH < 16 {
		thumbH = 16
	}
	if thumbH > trackH {
		thumbH = trackH
	}
	maxScroll := totalLines - t.MaxRows
	thumbY := trackTop
	if maxScroll > 0 {
		thumbY += (trackH - thumbH) * t.scrollLine / maxScroll
	}
	_, thumbCol, _ := th.ScrollbarColors()
	render.DrawRoundedFilled(layer, render.Rect{X: trackX, Y: thumbY, W: width, H: thumbH}, theme.ScrollbarThumbRadius(width, thumbH), thumbCol)
}

// drawSelection paints selection highlight rectangles for [a, b) rune
// range, handling multi-line selections by emitting one rect per spanned
// painted row. Rows outside the scroll window are skipped, and row Y tracks
// the window — not the absolute row — so scrolled selections paint where
// the text paints.
func (t *TextInput) drawSelection(layer canvas.Surface, st *render.Style, th *theme.Theme, textX, textRight, fieldTop int, lines []textWrapLine, totalRunes, a, b int) {
	selCol := th.Editor.Selection
	if selCol.A == 0 {
		selCol = render.WithOpacity(th.Tokens.Primary, render.SelectionFallbackOpacity)
	}
	startLine, endLine := 0, len(lines)
	if t.Multiline && t.MaxRows > 0 {
		startLine = t.scrollLine
		endLine = startLine + t.MaxRows
		if endLine > len(lines) {
			endLine = len(lines)
		}
	}
	for i := startLine; i < endLine; i++ {
		rowEnd := totalRunes
		if i+1 < len(lines) {
			rowEnd = lines[i+1].start
		}
		if b <= lines[i].start || a >= rowEnd {
			continue
		}
		startCol := wrapCol(lines, i, max(a, lines[i].start))
		endCol := wrapCol(lines, i, min(b, rowEnd))
		lineX := t.lineStartX(textX, textRight, lines[i].text)
		x := lineX + wrapCaretX(lines[i].text, startCol)
		w := wrapCaretX(lines[i].text, endCol) - wrapCaretX(lines[i].text, startCol)
		if w <= 0 {
			continue
		}
		y := fieldTop + t.valuePadTop(st) + (i-startLine)*render.UITextHeight
		layer.FillRect(image.Rect(x, y, x+w, y+render.UITextHeight), selCol)
	}
}

// drawHelperRow paints the helper / error / counter row below the field.
func (t *TextInput) drawHelperRow(layer canvas.Surface, st *render.Style, th *theme.Theme) {
	if t.helperRow() == 0 {
		return
	}
	// Supporting text paints in the Caption role (Material 3's Body small) so it
	// recedes below the value rather than competing with the field content.
	attr := fieldCaption()
	lineH, ascent := fieldCaptionMetrics()
	y := t.helperRowTop(st) + ascent
	x := st.Padding.Left

	// Helper or error text on the left, wrapped to the field's width (the
	// helper row reserved a line for each). Disabled fields keep their
	// helper text, dimmed to the disabled-content opacity.
	text, col := t.supportingPaint(th)
	if text != "" {
		for i, ln := range t.supportingLines(text, t.Bounds().W) {
			render.DrawRichStyledText(layer, ln, x, y+i*lineH, col, attr)
		}
	}

	// Character counter on the right.
	if t.ShowCounter {
		counter := t.counterText()
		col := t.counterColor(th)
		render.DrawRichStyledText(layer, counter, t.counterRect(st).X, y, col, attr)
	}
}

// counterText is the character counter the helper row shows on the right.
func (t *TextInput) counterText() string {
	n := len([]rune(t.text))
	if t.MaxLength > 0 {
		return formatCounter(n, t.MaxLength)
	}
	return formatCounterUnbounded(n)
}

// displayText returns the text the widget should render. For Type=Password
// every glyph is replaced with a bullet so passwords don't render as
// plaintext on screen. The actual `Text` value is preserved for clipboard
// and OnChange listeners.
func (t *TextInput) displayText() string {
	if !t.Masked() {
		return t.text
	}
	runes := []rune(t.text)
	out := make([]rune, len(runes))
	for i := range out {
		if runes[i] == '\n' {
			out[i] = '\n'
		} else {
			out[i] = '•'
		}
	}
	return string(out)
}

// runeIndexToLineCol converts a rune index in s to (line, col) coordinates.
// Walks runes in order, incrementing line at every '\n' and col otherwise.
func runeIndexToLineCol(s string, idx int) (int, int) {
	if idx < 0 {
		idx = 0
	}
	line, col := 0, 0
	for i, r := range []rune(s) {
		if i == idx {
			return line, col
		}
		if r == '\n' {
			line++
			col = 0
		} else {
			col++
		}
	}
	return line, col
}
func formatCounter(n, max int) string {
	return fmt.Sprintf("%d/%d", n, max)
}
func formatCounterUnbounded(n int) string {
	return fmt.Sprintf("%d", n)
}

// valueBox is the layer-local box the value (or placeholder) paints in: the
// text content box [textX, textRight] across, the field's natural height down,
// re-centred in a taller body box. Shared by drawBody and PaintedText.
func (t *TextInput) valueBox(st *render.Style) render.Rect {
	fieldH := t.fieldHeight(st)
	top := t.labelRow() + t.verticalOffset(st) + (t.bodyBoxHeight(st)-fieldH)/2
	textX, textRight := t.textContentBounds(st)
	return render.Rect{X: textX, Y: top, W: textRight - textX, H: fieldH}
}

// helperRowTop is the layer-local top of the supporting-text row under the
// field. Shared by drawHelperRow and PaintedText.
func (t *TextInput) helperRowTop(st *render.Style) int {
	return t.labelRow() + t.verticalOffset(st) + t.fieldHeight(st)
}

// counterRect is the layer-local rect the character counter paints in,
// right-aligned at the padding edge of the helper row. Shared by
// drawHelperRow and PaintedText.
func (t *TextInput) counterRect(st *render.Style) render.Rect {
	lineH, _ := fieldCaptionMetrics()
	w := render.MeasureRichText(t.counterText(), fieldCaption())
	return render.Rect{X: t.Bounds().W - st.Padding.Right - w, Y: t.helperRowTop(st), W: w, H: lineH}
}

// supportingPaint is the helper-row text on the left — the error text while
// in error, else the helper text — and its colour. Disabled fields keep it,
// dimmed to the disabled-content opacity. Shared by drawHelperRow and
// PaintedText.
func (t *TextInput) supportingPaint(th *theme.Theme) (string, color.RGBA) {
	var text string
	col := th.Tokens.OnSurfaceVariant
	if t.hasError && t.errorText != "" {
		text, col = t.errorText, th.Tokens.Error
	} else if !t.hasError && t.helperText != "" {
		text, col = t.helperText, th.Tokens.OnSurfaceVariant
	}
	if !t.Enabled {
		col = render.WithOpacity(th.Tokens.OnSurface, render.DisabledContentOpacity)
	}
	return text, col
}

// counterColor is the character counter's colour: Error past MaxLength,
// dimmed when disabled.
func (t *TextInput) counterColor(th *theme.Theme) color.RGBA {
	col := th.Tokens.OnSurfaceVariant
	if t.MaxLength > 0 && len([]rune(t.text)) > t.MaxLength {
		col = th.Tokens.Error
	}
	if !t.Enabled {
		col = render.WithOpacity(th.Tokens.OnSurface, render.DisabledContentOpacity)
	}
	return col
}
