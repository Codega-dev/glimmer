package editors

import (
	"context"
	"unicode"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// prefixCompleter is an optional Flavor extension for flavors whose
// completion prefix is not an identifier. completionPrefix reports the prefix
// to replace on accept; ok=false means the caret is not somewhere this flavor
// completes, so the editor hides the popup rather than falling back to
// identifier completion.
type prefixCompleter interface {
	completionPrefix(root Node, pos Position) (string, bool)
}

// completionFinisher is an optional Flavor extension that runs right after a
// completion item's text is inserted, inside the same undo group, so a flavor
// can turn the completed literal into its final form as one undoable gesture.
type completionFinisher interface {
	finishCompletion(e *Editor)
}

// completionState tracks the live completion popup. Owned by Editor and
// reset every time the popup hides. Intentionally not a widget — the
// editor paints it inside its own Draw layer and routes keys to it
// directly, which keeps focus / dispatch behavior simple.
type completionState struct {
	Items     []CompletionItem
	Selected  int
	AnchorPos Position // doc position of the prefix start; resolved to pixels at paint time
	PrefixLen int      // rune count of the prefix to replace on accept
}

const (
	completionPopupMaxRows  = 10
	completionPopupMinWidth = 180
)

// completionPopupRowHeight is one row's height in the chrome face — the
// Body role's monospace line height under the active theme.
func completionPopupRowHeight() int {
	h, _ := chromeTextMetrics()
	return h
}

// completionPopupHorizPadding is the row text inset: one grid unit,
// resolved at use so SpacingBase changes follow.
func completionPopupHorizPadding() int {
	return theme.Active().Tokens.Space(1)
}

// hasCompletion reports whether the popup is currently showing.
func (e *Editor) hasCompletion() bool {
	return e.completion != nil && len(e.completion.Items) > 0
}

// showCompletions opens the popup with the given items and prefix
// length. anchorPos is the doc position the popup should anchor to
// (typically the start of the prefix); it's resolved to pixels at
// paint time so the layout cache is guaranteed fresh. No-op when
// items is empty.
func (e *Editor) showCompletions(items []CompletionItem, anchorPos Position, prefixLen int) {
	if len(items) == 0 {
		e.hideCompletion()
		return
	}
	e.completion = &completionState{
		Items:     items,
		Selected:  0,
		AnchorPos: anchorPos,
		PrefixLen: prefixLen,
	}
	e.Repaint()
}

// hideCompletion closes the popup if it's open.
func (e *Editor) hideCompletion() {
	if e.completion == nil {
		return
	}
	e.completion = nil
	e.Repaint()
}

// refreshCompletion runs the flavor's Completer at the current caret
// and shows / hides the popup accordingly. force=true triggers even
// when no prefix is typed (e.g. Ctrl+Space).
//
// Synchronous for v1.1: the offline GoFlavor completer takes ~1ms on
// small files, well below a render frame. An LSP-backed flavor would move
// the path to async via the validator-style worker pattern.
func (e *Editor) refreshCompletion(force bool) {
	// Access-only: SetEditable(false) previously did not block completion
	// refresh, so that behaviour is left untouched.
	if e.accessLocked() {
		e.hideCompletion()
		return
	}
	if e.Flavor == nil {
		e.hideCompletion()
		return
	}
	completer, ok := e.Flavor.(Completer)
	if !ok {
		e.hideCompletion()
		return
	}
	var prefix string
	if pc, ok := e.Flavor.(prefixCompleter); ok {
		var inPrefix bool
		prefix, inPrefix = pc.completionPrefix(e.Doc, e.Selection.Focus)
		if !inPrefix {
			e.hideCompletion()
			return
		}
	} else {
		prefix = e.completionPrefixAtCaret()
		if !force && len(prefix) < 2 && !e.completionDotTriggerAtCaret() {
			e.hideCompletion()
			return
		}
	}
	items := completer.Complete(context.Background(), e.Doc, e.Selection.Focus)
	if len(items) == 0 {
		e.hideCompletion()
		return
	}
	// If the only suggestion is identical to the typed prefix, accepting
	// it would be a no-op (delete + reinsert the same text). Hide the
	// popup so the user isn't faced with a control that "does nothing."
	if len(items) == 1 && items[0].Label == prefix {
		e.hideCompletion()
		return
	}
	// Anchor under the start of the prefix so the popup feels attached
	// to what the user is typing, not to the trailing caret. The pixel
	// position is resolved at paint time, when the layout cache is
	// guaranteed populated — pointForPosition right after a mutation
	// would see an invalidated cache and return the editor's top-left.
	caret := e.Selection.Focus
	prefixStart := Position{NodeID: caret.NodeID, Offset: caret.Offset - len([]rune(prefix))}
	e.showCompletions(items, prefixStart, len([]rune(prefix)))
}

// isIdentRune reports whether r continues an identifier (letters,
// digits, underscore). Shared by the completion prefix scan; the Go
// flavor's input handling carries its own copy alongside its
// bracket/quote logic.
func isIdentRune(r rune) bool {
	if r == 0 {
		return false
	}
	return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r)
}

// completionPrefixAtCaret returns the identifier-prefix immediately
// preceding the caret on the current line, or "" when the caret is not
// at an identifier-tail position.
func (e *Editor) completionPrefixAtCaret() string {
	leaf := FindNode(e.Doc, e.Selection.Focus.NodeID)
	if leaf == nil {
		return ""
	}
	runes := []rune(leaf.Text())
	off := e.Selection.Focus.Offset
	if off > len(runes) {
		off = len(runes)
	}
	start := off
	for start > 0 && isIdentRune(runes[start-1]) {
		start--
	}
	return string(runes[start:off])
}

// completionDotTriggerAtCaret reports whether the caret immediately
// follows a `.` (member-access trigger). Lets `pkg.<cursor>` open the
// popup even though the typed prefix is empty.
func (e *Editor) completionDotTriggerAtCaret() bool {
	leaf := FindNode(e.Doc, e.Selection.Focus.NodeID)
	if leaf == nil {
		return false
	}
	runes := []rune(leaf.Text())
	off := e.Selection.Focus.Offset
	if off <= 0 || off > len(runes) {
		return false
	}
	return runes[off-1] == '.'
}

// handleCompletionKey processes navigation keys while the popup is
// open. Returns true when a key was consumed by the popup. Up / Down
// move selection, Enter / Tab accept, Esc dismisses, all others fall
// through to the editor's regular keymap.
func (e *Editor) handleCompletionKey(ev *core.KeyEvent) bool {
	if !e.hasCompletion() {
		// Ctrl+Space is the manual trigger — consumed even when the
		// popup isn't open.
		if ev.Key == core.KeySpace && ev.Modifiers == core.ModCtrl {
			e.refreshCompletion(true)
			return true
		}
		return false
	}
	switch ev.Key {
	case core.KeyArrowDown:
		e.completionMove(+1)
		return true
	case core.KeyArrowUp:
		e.completionMove(-1)
		return true
	case core.KeyEnter, core.KeyTab:
		e.completionAccept()
		return true
	case core.KeyEscape:
		e.hideCompletion()
		return true
	}
	return false
}

// completionMove cycles the selection by delta (positive = down). Wraps
// at both ends so Up at the top jumps to the last entry.
func (e *Editor) completionMove(delta int) {
	if !e.hasCompletion() {
		return
	}
	n := len(e.completion.Items)
	e.completion.Selected = ((e.completion.Selected+delta)%n + n) % n
	e.Repaint()
}

// completionAccept inserts the selected item's text and closes the
// popup. The user's currently-typed prefix is replaced (deleted then
// re-inserted as the full label).
func (e *Editor) completionAccept() {
	if !e.hasCompletion() {
		return
	}
	item := e.completion.Items[e.completion.Selected]
	insert := item.InsertText
	if insert == "" {
		insert = item.Label
	}
	caret := e.Selection.Focus
	e.beginUndoGroup()
	if e.completion.PrefixLen > 0 {
		startOff := caret.Offset - e.completion.PrefixLen
		if startOff < 0 {
			startOff = 0
		}
		e.DeleteRange(Range{
			Anchor: Position{NodeID: caret.NodeID, Offset: startOff},
			Focus:  caret,
		})
	}
	e.InsertText(e.Selection.Focus, insert)
	if fin, ok := e.Flavor.(completionFinisher); ok {
		fin.finishCompletion(e)
	}
	e.endUndoGroup()
	e.hideCompletion()
}

// completionRect returns the popup's bounds-local rect (x/y/w/h) and
// the visible row count. Returns ok=false when the popup isn't open.
// Shared by paintCompletion and the click-routing path.
func (e *Editor) completionRect() (x, y, w, h, rows int, ok bool) {
	if !e.hasCompletion() {
		return 0, 0, 0, 0, 0, false
	}
	st := e.themedStyle()
	rows = len(e.completion.Items)
	if rows > completionPopupMaxRows {
		rows = completionPopupMaxRows
	}
	attr := chromeTextAttr()
	w = completionPopupMinWidth
	for _, c := range e.completion.Items {
		lw := render.MeasureRichText(c.Label, attr) + render.MeasureRichText(c.Detail, attr) + 4*completionPopupHorizPadding()
		if lw > w {
			w = lw
		}
	}
	h = rows * completionPopupRowHeight()

	anchor := e.pointForPosition(e.completion.AnchorPos)
	x = anchor.X
	y = anchor.Y + completionPopupRowHeight() + 1
	// Clamp to the text's right edge — contentWidth carries the scrollbar
	// gutter while the bar shows, so the popup never sits over the scrollbar.
	textRight := st.Padding.Left + e.gutterWidth() + e.contentWidth()
	if x+w > textRight {
		x = textRight - w
	}
	if x < st.Padding.Left {
		x = st.Padding.Left
	}
	if y+h > e.Bounds().H-st.Padding.Bottom {
		altY := anchor.Y - h - 1
		if altY >= st.Padding.Top {
			y = altY
		}
	}
	return x, y, w, h, rows, true
}

// handleCompletionMouseDown accepts a click on the popup. local is the
// click point in editor bounds-local coords. Returns true when the click
// landed on the popup and was consumed.
func (e *Editor) handleCompletionMouseDown(local render.Point) bool {
	x, y, w, h, rows, ok := e.completionRect()
	if !ok {
		return false
	}
	if local.X < x || local.X >= x+w || local.Y < y || local.Y >= y+h {
		return false
	}
	row := (local.Y - y) / completionPopupRowHeight()
	if row < 0 || row >= rows {
		return true
	}
	e.completion.Selected = row
	e.completionAccept()
	return true
}

// paintCompletion draws the popup. Painted last in Draw so it overlays
// caret + diagnostics.
func (e *Editor) paintCompletion(layer canvas.Surface) {
	if e.accessLocked() {
		return
	}
	x, y, w, h, rows, ok := e.completionRect()
	if !ok {
		return
	}

	// All colours pulled from EditorStyles (themes/build.go provides
	// defaults from Material 3 surface tokens).
	es := theme.Active().Editor
	bg := es.CompletionSurface
	border := es.CompletionBorder
	hl := es.CompletionHighlight
	labelCol := es.CompletionLabel
	detailCol := es.CompletionDetail

	fillRect(layer, float64(x), float64(y), float64(w), float64(h), bg)
	fillRect(layer, float64(x), float64(y), float64(w), 1, border)
	fillRect(layer, float64(x), float64(y+h-1), float64(w), 1, border)
	fillRect(layer, float64(x), float64(y), 1, float64(h), border)
	fillRect(layer, float64(x+w-1), float64(y), 1, float64(h), border)

	attr := chromeTextAttr()
	rowH, ascent := chromeTextMetrics()

	// Selection background.
	selY := y + e.completion.Selected*rowH
	if e.completion.Selected < rows {
		fillRect(layer, float64(x+1), float64(selY),
			float64(w-2), float64(rowH), hl)
	}
	for i := 0; i < rows; i++ {
		item := e.completion.Items[i]
		rowY := y + i*rowH
		baseY := rowY + ascent
		render.DrawRichStyledText(layer, item.Label, x+completionPopupHorizPadding(), baseY, labelCol, attr)
		if item.Detail != "" {
			detailW := render.MeasureRichText(item.Detail, attr)
			render.DrawRichStyledText(layer, item.Detail,
				x+w-completionPopupHorizPadding()-detailW, baseY, detailCol, attr)
		}
	}
}
