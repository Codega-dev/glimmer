package editors

import (
	"image"
	"image/color"
	"strconv"
	"strings"
	"unicode"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// findState backs the in-editor find/replace bar (Ctrl+F). Owned by Editor;
// nil when the bar is closed. Matches are recomputed from scratch on every
// query edit — fine for find-in-page on a single document.
//
// The query and replace fields are real inputs.TextInput widgets rather
// than hand-rolled boxes — so the bar inherits TextInput's double-click
// word-select, click-to-position caret, drag-select, Ctrl+A / Ctrl+C /
// Ctrl+V, word-jump caret motion, and undo for free. The Editor mounts
// them via Children() at the bounds findBarLayout reports, so the
// dispatcher routes mouse and key events directly into the widgets.
type findState struct {
	Query        string      // mirror of queryInput.Text() (kept so tests can read it without poking the widget)
	Replace      string      // mirror of replaceInput.Text()
	Matches      []findMatch // every occurrence, in document order
	Current      int         // index into Matches of the highlighted match, or -1
	queryInput   *inputs.TextInput
	replaceInput *inputs.TextInput
}

// findMatch is one occurrence of the query: from Start in the run NodeID to
// End in the run EndID, another run where the text is divided (see
// joinedRuns). Start and End are rune offsets, like Position.Offset.
type findMatch struct {
	NodeID string
	Start  int
	EndID  string
	End    int
}

func (m findMatch) span() Range {
	return Range{
		Anchor: Position{NodeID: m.NodeID, Offset: m.Start},
		Focus:  Position{NodeID: m.EndID, Offset: m.End},
	}
}

const (
	findBarWidth     = 360
	findBarRowHeight = 22
	findBarIconBtn   = 22 // square icon buttons in row 1
	findMatchMaxScan = 100000
)

// findActive reports whether the find bar is currently open.
func (e *Editor) findActive() bool { return e.find != nil }

// findFieldFocused reports whether keyboard focus currently sits in one
// of the bar's TextInput fields (vs. having been handed back to the
// document by a click in the editor body). Replaces the old findFocus*
// constants — the dispatcher's focus pointer is the single source of
// truth now.
func (e *Editor) findFieldFocused() bool {
	if e.find == nil {
		return false
	}
	f := dispatch.Focused()
	return f != nil && (f == e.find.queryInput || f == e.find.replaceInput)
}

// OpenFind opens the find bar with focus on the query field. If the editor
// has a non-empty selection, its text seeds the query up to the first '\n' —
// the query field is single-line, and a seeded query that carried a break or
// a block boundary could never match anything. Re-opening an already-open bar
// just re-focuses the query (so a second Ctrl+F after the user clicked back
// into the editor restores focus).
func (e *Editor) OpenFind() {
	if e.find != nil {
		dispatch.SetFocus(e.find.queryInput)
		e.Repaint()
		return
	}
	seed := e.selectedText()
	// A selection spanning a hard break or a block boundary carries '\n' in
	// selectedText; the query field is single-line, so seed only up to the
	// first newline. A seed that starts with '\n' leaves the query empty, so
	// nothing is matched — the same as a collapsed selection.
	if i := strings.IndexByte(seed, '\n'); i >= 0 {
		seed = seed[:i]
	}
	st := &findState{Query: seed, Current: -1}
	st.queryInput = inputs.NewTextInput(e.ID() + ".find-query")
	st.queryInput.SetPlaceholder("Find")
	st.queryInput.SetText(seed)
	st.queryInput.SelectAll()
	// Query edits feed back into the matches list. Sync the mirror string
	// so tests and downstream code that read findState.Query keep working.
	st.queryInput.SubscribeChanged(func(s string) {
		e.findUpdateQuery(s)
	})
	// Enter in the query field jumps to next match (Shift+Enter → prev,
	// TextInput's Submitted callback doesn't carry modifier state, so we
	// read e.heldMods — the editor's cached modifier snapshot, kept
	// current by the bubbled KeyShift down/up events (a bare Shift press
	// isn't consumed by the focused TextInput, so it reaches the editor).
	st.queryInput.SubscribeSubmitted(func() {
		if e.heldMods.Has(core.ModShift) {
			e.findPrev()
		} else {
			e.findNext()
		}
	})
	st.replaceInput = inputs.NewTextInput(e.ID() + ".find-replace")
	st.replaceInput.SetPlaceholder("Replace")
	// Under AccessRead the find bar's query stays usable but the replace
	// input is locked; refreshAccess unlocks it when write returns.
	// SetEditable(false) does not lock it here — that behaviour is
	// unchanged from before access gating.
	st.replaceInput.SetReadOnly(e.accessLocked())
	st.replaceInput.SubscribeChanged(func(s string) {
		if e.find != nil {
			e.find.Replace = s
		}
	})
	st.replaceInput.SubscribeSubmitted(func() { e.replaceCurrent() })

	// The dispatcher takes focus from a widget outside the tree.
	st.queryInput.SetParent(e)
	st.replaceInput.SetParent(e)

	e.find = st
	e.findRecompute()
	e.findResetCurrentFromCaret()
	e.findSelectCurrent()
	dispatch.SetFocus(st.queryInput)
	e.Repaint()
}

// closeFind hides the bar and clears its focus. The editor's selection is
// left on the last matched range.
func (e *Editor) closeFind() {
	if e.find == nil {
		return
	}
	// Hand focus back to the editor so subsequent typing lands in the
	// document, not nowhere.
	if e.findFieldFocused() {
		dispatch.SetFocus(e)
	}
	e.find = nil
	e.blinkCounter = 0
	e.caretVisible = true
	e.Repaint()
}

// findUpdateQuery replaces the query, re-runs the search, and moves the
// highlight to the first match at or after the caret (wrapping if needed).
func (e *Editor) findUpdateQuery(q string) {
	if e.find == nil {
		return
	}
	e.find.Query = q
	e.findRecompute()
	e.findResetCurrentFromCaret()
	e.findSelectCurrent()
	e.Repaint()
}

// findRecompute rebuilds find.Matches by scanning every leaf for the query.
// Case-insensitive via rune-wise lowering, which keeps a 1:1 rune mapping
// (good enough for find-in-page; the rare runes whose lowercase expands to
// multiple runes are not handled specially).
func (e *Editor) findRecompute() {
	if e.find == nil {
		return
	}
	e.find.Matches = nil
	q := e.find.Query
	if q == "" {
		e.find.Current = -1
		return
	}
	needle := lowerRunes(q)
	for _, t := range joinedTexts(e.Doc) {
		// A hard break's text is '\n'; skipping it keeps the query from ever
		// matching a line break.
		if _, ok := t.runs[0].(*HardBreakNode); ok {
			continue
		}
		hay := lowerRunes(string(t.text))
		from := 0
		for {
			i := indexRunes(hay, needle, from)
			if i < 0 {
				break
			}
			at := t.span(i, i+len(needle))
			e.find.Matches = append(e.find.Matches, findMatch{
				NodeID: at.Anchor.NodeID,
				Start:  at.Anchor.Offset,
				EndID:  at.Focus.NodeID,
				End:    at.Focus.Offset,
			})
			if len(e.find.Matches) >= findMatchMaxScan {
				return
			}
			from = i + len(needle)
		}
	}
}

// findResetCurrentFromCaret picks the match index nearest to (at or after)
// the editor's caret, wrapping to the first match when the caret sits past
// the last one. Leaves Current = -1 when there are no matches.
func (e *Editor) findResetCurrentFromCaret() {
	if e.find == nil {
		return
	}
	if len(e.find.Matches) == 0 {
		e.find.Current = -1
		return
	}
	order := e.leafOrder()
	caretLeafIdx, ok := order[e.Selection.Focus.NodeID]
	caretOff := e.Selection.Focus.Offset
	if !ok {
		e.find.Current = 0
		return
	}
	for i, m := range e.find.Matches {
		mi, ok := order[m.NodeID]
		if !ok {
			continue
		}
		if mi > caretLeafIdx || (mi == caretLeafIdx && m.Start >= caretOff) {
			e.find.Current = i
			return
		}
	}
	e.find.Current = 0
}

func (e *Editor) findNext() { e.findStep(+1) }
func (e *Editor) findPrev() { e.findStep(-1) }

func (e *Editor) findStep(delta int) {
	if e.find == nil || len(e.find.Matches) == 0 {
		return
	}
	n := len(e.find.Matches)
	switch {
	case e.find.Current < 0 && delta > 0:
		e.find.Current = 0
	case e.find.Current < 0:
		e.find.Current = n - 1
	default:
		e.find.Current = ((e.find.Current+delta)%n + n) % n
	}
	e.findSelectCurrent()
	e.Repaint()
}

// findSelectCurrent moves the editor's selection onto the current match and
// scrolls it into view. No-op when there is no current match. Offsets are
// clamped defensively in case the document changed under an open bar.
func (e *Editor) findSelectCurrent() {
	if e.find == nil || e.find.Current < 0 || e.find.Current >= len(e.find.Matches) {
		return
	}
	m := e.find.Matches[e.find.Current]
	start, end := FindNode(e.Doc, m.NodeID), FindNode(e.Doc, m.EndID)
	if start == nil || end == nil {
		return
	}
	e.Selection = m.span()
	e.Selection.Anchor.Offset = min(m.Start, start.RuneCount())
	e.Selection.Focus.Offset = min(m.End, end.RuneCount())
	e.blinkCounter = 0
	e.broadcastAwareness()
	e.revealCaret()
}

// replaceCurrent replaces the currently-highlighted match with find.Replace
// (which may be empty — deletion is a valid "replace"). Recomputes matches
// and advances to the next one. No-op when there's no current match.
func (e *Editor) replaceCurrent() {
	if e.find == nil || e.find.Current < 0 || e.find.Current >= len(e.find.Matches) {
		return
	}
	if !e.effectiveEditable() {
		return
	}
	m := e.find.Matches[e.find.Current]
	e.DeleteRange(m.span())
	if e.find.Replace != "" {
		e.InsertText(Position{NodeID: m.NodeID, Offset: m.Start}, e.find.Replace)
	}
	e.findRecompute()
	e.findResetCurrentFromCaret()
	e.findSelectCurrent()
	e.Repaint()
}

// replaceAll replaces every match with find.Replace, iterating in reverse
// document order so the offsets of earlier matches stay valid as later
// matches are mutated. Each replacement is its own op so undo unwinds the
// batch one match at a time.
func (e *Editor) replaceAll() {
	if e.find == nil || len(e.find.Matches) == 0 {
		return
	}
	if !e.effectiveEditable() {
		return
	}
	matches := append([]findMatch(nil), e.find.Matches...)
	for i := len(matches) - 1; i >= 0; i-- {
		m := matches[i]
		e.DeleteRange(m.span())
		if e.find.Replace != "" {
			e.InsertText(Position{NodeID: m.NodeID, Offset: m.Start}, e.find.Replace)
		}
	}
	e.findRecompute()
	e.find.Current = -1
	e.Repaint()
}

// leafOrder maps each leaf NodeID to its index in document order.
func (e *Editor) leafOrder() map[string]int {
	out := map[string]int{}
	for i, l := range LeavesInOrder(e.Doc) {
		out[l.NodeID()] = i
	}
	return out
}

// handleFindKey routes key events for the find bar. With real TextInputs
// owning the fields, character input / Backspace / caret motion / clipboard
// shortcuts all go directly to the focused TextInput via the dispatcher.
// This handler only owns the bar-level gestures that can't sit on a single
// field: Ctrl+F to open, Esc to close, Tab to switch fields, Up/Down to
// step matches (TextInput ignores Up/Down on single-line). Enter is wired
// via SubscribeSubmitted on each TextInput.
func (e *Editor) handleFindKey(ev *core.KeyEvent) bool {
	if e.find == nil {
		if ev.Key == core.KeyF && ev.Modifiers.Matches(core.ModPrimary) {
			e.OpenFind()
			return true
		}
		return false
	}
	if ev.Key == core.KeyEscape {
		e.closeFind()
		return true
	}
	if ev.Key == core.KeyF && ev.Modifiers == core.ModCtrl {
		dispatch.SetFocus(e.find.queryInput)
		e.Repaint()
		return true
	}
	if !e.findFieldFocused() {
		return false
	}
	switch ev.Key {
	case core.KeyArrowDown:
		e.findNext()
		return true
	case core.KeyArrowUp:
		e.findPrev()
		return true
	case core.KeyTab:
		if dispatch.Focused() == e.find.queryInput {
			dispatch.SetFocus(e.find.replaceInput)
		} else {
			dispatch.SetFocus(e.find.queryInput)
		}
		e.Repaint()
		return true
	}
	return false
}

// findBarChildren returns the bar's TextInput widgets placed at their
// current bar-layout bounds (in editor-absolute coords, since Children()
// hands the dispatcher widgets it'll hit-test against absolute mouse
// positions). Returns nil when the bar is closed, so it costs nothing
// to call from every Children() branch unconditionally.
func (e *Editor) findBarChildren() []core.Widget {
	if e.find == nil {
		return nil
	}
	r := e.findBarLayout()
	q := e.find.queryInput
	rep := e.find.replaceInput
	if q == nil || rep == nil {
		return nil
	}
	q.SetBounds(render.Rect{
		X: e.Bounds().X + r.Query.X,
		Y: e.Bounds().Y + r.Query.Y,
		W: r.Query.W,
		H: r.Query.H,
	})
	rep.SetBounds(render.Rect{
		X: e.Bounds().X + r.Replace.X,
		Y: e.Bounds().Y + r.Replace.Y,
		W: r.Replace.W,
		H: r.Replace.H,
	})
	return []core.Widget{q, rep}
}

// findBarRects holds the bounds-local rects for every hit-testable region
// of the find bar. Shared by paintFindBar and handleFindMouseDown so
// drawing and hit-testing can never disagree.
type findBarRects struct {
	Bar           render.Rect
	Query         render.Rect // query input field (text + caret area)
	Replace       render.Rect // replace input field
	Count         render.Rect // "n/m" label
	Prev          render.Rect // ▲ icon button
	Next          render.Rect // ▼ icon button
	Close         render.Rect // ✕ icon button
	ReplaceBtn    render.Rect // "Replace" text button (zero rect when hidden)
	ReplaceAllBtn render.Rect // "Replace All" text button (zero rect when hidden)
}

func (e *Editor) findBarLayout() findBarRects {
	st := e.themedStyle()
	// findBarPad is the bar's internal rhythm — edge insets and row gaps —
	// in grid units (dense control-bar spacing).
	findBarPad := theme.Active().Tokens.Space(theme.GapUnitTight)
	rightInset := st.Padding.Right + findBarPad
	if e.scrollbarVisible() {
		rightInset += theme.Active().Tokens.ScrollbarGutter(scrollbarW())
	}
	w := findBarWidth
	x := e.Bounds().W - rightInset - w
	if x < st.Padding.Left {
		x = st.Padding.Left
		w = e.Bounds().W - st.Padding.Left - rightInset
	}
	if w < 200 {
		w = 200
	}
	y := st.Padding.Top + findBarPad
	rowH := findBarRowHeight
	barH := findBarPad*3 + rowH*2

	bar := render.Rect{X: x, Y: y, W: w, H: barH}

	row1Y := y + findBarPad
	row2Y := row1Y + rowH + findBarPad

	// Row 1 — right-anchored: close, next, prev.
	closeR := render.Rect{X: x + w - findBarPad - findBarIconBtn, Y: row1Y, W: findBarIconBtn, H: rowH}
	nextR := render.Rect{X: closeR.X - findBarIconBtn, Y: row1Y, W: findBarIconBtn, H: rowH}
	prevR := render.Rect{X: nextR.X - findBarIconBtn, Y: row1Y, W: findBarIconBtn, H: rowH}
	// Count sits left of the buttons.
	countW := 48
	countR := render.Rect{X: prevR.X - findBarPad - countW, Y: row1Y, W: countW, H: rowH}
	// Query field fills the remaining row 1 space.
	qx := x + findBarPad
	queryR := render.Rect{X: qx, Y: row1Y, W: countR.X - qx - findBarPad, H: rowH}
	if queryR.W < 20 {
		queryR.W = 20
	}

	// Row 2 — right-anchored: Replace All, then Replace. Hidden (zero rect)
	// when there are no matches, per the "no dead controls" rule.
	var replaceBtnR, replaceAllBtnR render.Rect
	rightX := x + w - findBarPad
	if e.find != nil && len(e.find.Matches) > 0 {
		const replaceAllW = 86
		const replaceW = 64
		replaceAllBtnR = render.Rect{X: rightX - replaceAllW, Y: row2Y, W: replaceAllW, H: rowH}
		replaceBtnR = render.Rect{X: replaceAllBtnR.X - findBarPad - replaceW, Y: row2Y, W: replaceW, H: rowH}
		rightX = replaceBtnR.X - findBarPad
	}
	// Replace field uses whatever's left in row 2.
	replaceR := render.Rect{X: qx, Y: row2Y, W: rightX - qx, H: rowH}
	if replaceR.W < 20 {
		replaceR.W = 20
	}

	return findBarRects{
		Bar: bar, Query: queryR, Replace: replaceR, Count: countR,
		Prev: prevR, Next: nextR, Close: closeR,
		ReplaceBtn: replaceBtnR, ReplaceAllBtn: replaceAllBtnR,
	}
}

// handleFindMouseDown processes a click on the find bar. local is in
// editor bounds-local coords. Returns true when the click landed on the
// bar's button strip (the editor's caret-move path is preempted). Clicks
// on the query / replace fields fall through to the dispatcher, which
// routes them into the TextInput children mounted via Children() — those
// then own caret positioning, double-click word selection, drag-select,
// and so on.
func (e *Editor) handleFindMouseDown(local render.Point) bool {
	if e.find == nil {
		return false
	}
	r := e.findBarLayout()
	if !rectContains(r.Bar, local) {
		return false
	}
	// Field clicks belong to the TextInput children; let them through.
	if rectContains(r.Query, local) || rectContains(r.Replace, local) {
		return false
	}
	switch {
	case rectContains(r.Close, local):
		e.closeFind()
	case rectContains(r.Next, local):
		e.findNext()
	case rectContains(r.Prev, local):
		e.findPrev()
	case r.ReplaceBtn.W > 0 && rectContains(r.ReplaceBtn, local):
		e.replaceCurrent()
	case r.ReplaceAllBtn.W > 0 && rectContains(r.ReplaceAllBtn, local):
		e.replaceAll()
	}
	return true
}

func rectContains(r render.Rect, p render.Point) bool {
	return p.X >= r.X && p.X < r.X+r.W && p.Y >= r.Y && p.Y < r.Y+r.H
}

// paintFindMatches highlights every match's background. Called before
// paintSelection so the current match (which is also the editor selection)
// gets the selection colour layered on top. Off-screen leaves are skipped.
// Each match paints one band per visual line it covers, using the block's
// RuneOffsets and line pitches so the tint follows wraps, hard breaks, and
// proportional glyph positions.
func (e *Editor) paintFindMatches(layer canvas.Surface) {
	if e.find == nil || len(e.find.Matches) == 0 {
		return
	}
	col := theme.Active().Editor.FindMatch
	if col.A == 0 {
		col = render.WithOpacity(theme.Active().Tokens.Warning, render.FindMatchOpacity)
	}
	for _, match := range e.find.Matches {
		if match.NodeID == match.EndID {
			e.paintRunBand(layer, match.NodeID, match.Start, match.End, col)
			continue
		}
		for _, sp := range leavesInRange(e.Doc, match.span()) {
			e.paintRunBand(layer, sp.leaf.NodeID(), sp.a, sp.b, col)
		}
	}
}

// paintRunBand tints the runes [a,b) of one run, on every visual line they
// cover. A run that is gone or has no layout paints nothing.
func (e *Editor) paintRunBand(layer canvas.Surface, id string, a, b int, col color.RGBA) {
	leaf := FindNode(e.Doc, id)
	block := BlockOf(e.Doc, id)
	if leaf == nil || block == nil {
		return
	}
	if _, ok := e.layoutCache[id]; !ok {
		return
	}
	blo, ok := e.layoutCache[block.NodeID()]
	if !ok {
		return
	}
	b = min(b, leaf.RuneCount())
	a = min(max(a, 0), b)
	startIdx, endIdx := blockRuneIndex(block, id, a), blockRuneIndex(block, id, b)
	if startIdx < 0 || endIdx < startIdx {
		return
	}
	m := metricsFor(e.Flavor)
	scale := e.blockRenderScale(block)
	bulletW := e.blockBulletPrefixWidth(block, scale)
	lineH := m.lineHeight(scale)
	rc := blockRuneCount(block)
	wraps := blo.Wraps
	if len(wraps) == 0 {
		wraps = []render.WrapLine{{RuneStart: 0, RuneEnd: rc}}
	}
	heights := make([]int, len(wraps))
	for i := range heights {
		heights[i] = lineH
	}
	if para, ok := block.(*ParagraphNode); ok {
		heights = paragraphLineHeights(wraps, para.paragraphSpans(), scale, m, para.lineSpacingFactor())
	}
	lineTop := blo.Origin.Y
	for i, line := range wraps {
		la := startIdx
		if la < line.RuneStart {
			la = line.RuneStart
		}
		lb := endIdx
		if lb > line.RuneEnd {
			lb = line.RuneEnd
		}
		if lb <= la {
			lineTop += heights[i]
			continue
		}
		x0 := runeXOnLine(blo, bulletW, i, line, la)
		x1 := runeXOnLine(blo, bulletW, i, line, lb)
		if x1-x0 < 2 {
			x1 = x0 + 2
		}
		y := lineTop - e.offsetY
		fillRect(layer, float64(x0), float64(y), float64(x1-x0), float64(heights[i]), col)
		lineTop += heights[i]
	}
}

// paintFindBar draws the bar overlay. Called last in Draw so it sits above
// text, popups, and the scrollbar.
func (e *Editor) paintFindBar(layer canvas.Surface) {
	if e.find == nil {
		return
	}
	tk := theme.Active().Tokens
	r := e.findBarLayout()

	// Bar surface + border.
	fillRect(layer, float64(r.Bar.X), float64(r.Bar.Y), float64(r.Bar.W), float64(r.Bar.H), tk.SurfaceHighest)
	border := tk.OutlineVariant
	fillRect(layer, float64(r.Bar.X), float64(r.Bar.Y), float64(r.Bar.W), 1, border)
	fillRect(layer, float64(r.Bar.X), float64(r.Bar.Y+r.Bar.H-1), float64(r.Bar.W), 1, border)
	fillRect(layer, float64(r.Bar.X), float64(r.Bar.Y), 1, float64(r.Bar.H), border)
	fillRect(layer, float64(r.Bar.X+r.Bar.W-1), float64(r.Bar.Y), 1, float64(r.Bar.H), border)

	// Field backgrounds — the TextInput children draw their own outline
	// and text on top of this surface via Children()/Draw, so the bar
	// only needs a flat fill behind them for visual cohesion.
	fieldBg := tk.SurfaceLow
	fillRect(layer, float64(r.Query.X-2), float64(r.Query.Y+2), float64(r.Query.W+4), float64(r.Query.H-4), fieldBg)
	fillRect(layer, float64(r.Replace.X-2), float64(r.Replace.Y+2), float64(r.Replace.W+4), float64(r.Replace.H-4), fieldBg)

	// Match counter.
	countTxt := "0/0"
	ctCol := tk.OnSurfaceVariant
	if e.find.Query != "" {
		cur := 0
		if e.find.Current >= 0 {
			cur = e.find.Current + 1
		}
		countTxt = strconv.Itoa(cur) + "/" + strconv.Itoa(len(e.find.Matches))
		if len(e.find.Matches) == 0 {
			ctCol = tk.Error
		}
	}
	attr := chromeTextAttr()
	lineH, ascent := chromeTextMetrics()
	ctw := render.MeasureRichText(countTxt, attr)
	render.DrawRichStyledText(layer, countTxt,
		r.Count.X+(r.Count.W-ctw)/2,
		r.Count.Y+(r.Count.H-lineH)/2+ascent, ctCol, attr)

	// Icon buttons.
	e.drawFindIconButton(layer, r.Prev, theme.IconArrowUp)
	e.drawFindIconButton(layer, r.Next, theme.IconArrowDown)
	e.drawFindIconButton(layer, r.Close, theme.IconClose)

	// Replace buttons (hidden when there's nothing to replace).
	if r.ReplaceBtn.W > 0 {
		e.drawFindTextButton(layer, r.ReplaceBtn, "Replace")
	}
	if r.ReplaceAllBtn.W > 0 {
		e.drawFindTextButton(layer, r.ReplaceAllBtn, "Replace All")
	}
}

// drawFindIconButton fills the button cell and centers a tinted icon glyph
// inside it. An empty name paints no glyph (just the surface); an unknown
// name draws the missing-icon glyph through the theme seam.
func (e *Editor) drawFindIconButton(layer canvas.Surface, btn render.Rect, iconName string) {
	tk := theme.Active().Tokens
	fillRect(layer, float64(btn.X), float64(btn.Y), float64(btn.W), float64(btn.H), tk.SurfaceHigh)
	sz := btn.W - 6
	if sz < 12 {
		sz = 12
	}
	icon := theme.Active().ResolveIcon(iconName, sz)
	if icon == nil {
		return
	}
	iw, ih := icon.Bounds().Dx(), icon.Bounds().Dy()
	tx := btn.X + (btn.W-iw)/2
	ty := btn.Y + (btn.H-ih)/2
	layer.DrawImageRectTinted(icon, image.Rect(tx, ty, tx+iw, ty+ih), tk.OnSurface)
}

// drawFindTextButton paints a small filled button with a centred text label.
func (e *Editor) drawFindTextButton(layer canvas.Surface, btn render.Rect, label string) {
	tk := theme.Active().Tokens
	fillRect(layer, float64(btn.X), float64(btn.Y), float64(btn.W), float64(btn.H), tk.SurfaceHigh)
	attr := chromeTextAttr()
	lineH, ascent := chromeTextMetrics()
	tw := render.MeasureRichText(label, attr)
	render.DrawRichStyledText(layer, label,
		btn.X+(btn.W-tw)/2,
		btn.Y+(btn.H-lineH)/2+ascent,
		tk.OnSurface, attr)
}

// lowerRunes returns s lowercased rune-by-rune, preserving the rune count
// so positions translate 1:1.
func lowerRunes(s string) []rune {
	rs := []rune(s)
	for i, r := range rs {
		rs[i] = unicode.ToLower(r)
	}
	return rs
}

// indexRunes returns the index of the first occurrence of needle in
// hay[from:], or -1. Naive O(n*m); fine for find-in-page.
func indexRunes(hay, needle []rune, from int) int {
	if len(needle) == 0 || from < 0 {
		return -1
	}
	for i := from; i+len(needle) <= len(hay); i++ {
		ok := true
		for j := range needle {
			if hay[i+j] != needle[j] {
				ok = false
				break
			}
		}
		if ok {
			return i
		}
	}
	return -1
}
