package inputs

import (
	"strconv"
	"strings"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// ensureDraft (re)builds the pinned "+ new row" draft node and its editable
// TextInput cells when Insertable is set, rebuilding only when the column count
// changes. Cleared when Insertable is off. The draft's cells are real
// TextInputs (click-to-type, Enter commits) so input routes through the normal
// cell-widget path — no GridEdit cursor needed.
func (tt *Tree) ensureDraft() {
	if !tt.Insertable || len(tt.columns) == 0 {
		tt.draftNode = nil
		tt.staleChildOrder()
		return
	}
	if tt.draftNode != nil && len(tt.draftNode.Cells) == len(tt.columns) {
		return
	}
	n := &TreeNode{}
	cells := make([]core.Widget, len(tt.columns))
	last := len(tt.columns) - 1
	for col := range tt.columns {
		col := col // capture for the closures below
		ti := NewTextInput(tt.ID() + "-draft-" + strconv.Itoa(col))
		ti.SetVariant(theme.TextInputBare) // the grid is the chrome
		ti.SetParent(tt)
		// Placeholder = the column title so an empty draft cell reads as a
		// labeled input ("Name", "Email"), not a blank merged bar.
		ti.SetPlaceholder(tt.columns[col].Title)
		ti.SubscribeSubmitted(func() { tt.commitDraft() }) // Enter commits, any column
		// Commit on row-blur too: a draft cell losing focus arms a check that
		// fires next frame (checkDraftBlur), so tabbing between draft cells
		// doesn't commit mid-entry but clicking away does.
		ti.OnFocus = func(ev *core.FocusEvent) {
			ti.SetFocused(ev.Gained)
			tt.draftBlurPending = !ev.Gained
		}
		// Tab advances to the next draft cell (Shift+Tab to the previous); only
		// Tab on the last column commits. Intercept it before the global
		// focus-traversal so tabbing stays within the draft instead of blurring
		// out of it (which would commit a half-entered row).
		base := ti.OnKeyDown
		ti.OnKeyDown = func(ev *core.KeyEvent) {
			if ev.Key == core.KeyTab {
				tt.draftTab(col, last, ev.Modifiers&core.ModShift != 0)
				ev.Handled = true
				return
			}
			if base != nil {
				base(ev)
			}
		}
		cells[col] = ti
	}
	n.Cells = cells
	tt.draftNode = n
	tt.staleChildOrder()
}

// draftTab moves keyboard focus between draft cells on Tab / Shift+Tab. Forward
// Tab on the last column commits the draft and re-focuses the first cell for the
// next entry; Shift+Tab on the first column is a no-op (nowhere earlier to go).
// Enter commits from any column (see ensureDraft).
func (tt *Tree) draftTab(col, last int, shift bool) {
	switch {
	case shift:
		if col > 0 {
			tt.focusDraftCell(col - 1)
		}
	case col < last:
		tt.focusDraftCell(col + 1)
	default:
		tt.commitDraft()
		tt.focusDraftCell(0)
	}
}

// focusDraftCell moves keyboard focus to draft cell i via the dispatcher so the
// blur/focus callbacks fire (clearing draftBlurPending) and subsequent typing
// routes to the new cell.
func (tt *Tree) focusDraftCell(i int) {
	if tt.draftNode == nil || i < 0 || i >= len(tt.draftNode.Cells) {
		return
	}
	if ti, ok := tt.draftNode.Cells[i].(*TextInput); ok {
		dispatch.SetFocus(ti)
	}
}

// injectDraftRows pins any optimistic pending rows at the TOP of the visible
// list (below the header), with parallel srcVisMeta entries in source mode
// (non-skeleton, zero-depth rows the paging code skips). Top placement keeps
// them at a stable position even for a forward-streaming source whose end keeps
// moving. The editable draft row itself is NOT injected here — it renders as a
// sticky footer (see footerH / layoutDraftFooter / drawDraftFooter) so the
// "+ new row" affordance stays visible however far the body scrolls. Called at
// the end of both refresh paths.
func (tt *Tree) injectDraftRows() {
	tt.ensureDraft()
	if len(tt.pendingRows) == 0 {
		return
	}
	extra := append([]*TreeNode(nil), tt.pendingRows...)
	tt.visible = append(extra, tt.visible...)
	tt.staleChildOrder()
	if tt.source != nil {
		tt.srcVisMeta = append(make([]srcRowMeta, len(extra)), tt.srcVisMeta...)
	}
}

// footerH is the height reserved at the bottom of the tree for the sticky
// insert-draft row, or 0 when the tree isn't Insertable. The draft lives in
// this band — outside the scrolling body — so the "+ new row" affordance stays
// visible however far the rows scroll, mirroring StickyHeader at the top.
// The band is reserved only while a draft is open (see beginDraft). At rest an
// Insertable tree shows no bottom chrome: the "Add row" button in the top band
// is the single affordance, shared with the Designer.OnAdd path.
//
// This used to return 0 whenever Designer.OnAdd was set, because the footer's
// resting state hand-painted its own "+ Add row" label and the two would have
// collided. Suppressing one rather than unifying them is what made the host
// (which sets OnAdd) and the live app (which doesn't) render the affordance in
// different places.
func (tt *Tree) footerH() int {
	if tt.accessRead() || !tt.Insertable || len(tt.columns) == 0 || !tt.drafting {
		return 0
	}
	return tt.rowH()
}

// beginDraft opens the insert draft: reserves the footer band, positions its
// cells, and puts the caret in the first one. This is what the top band's "Add
// row" button calls on an Insertable tree.
func (tt *Tree) beginDraft() {
	if tt.accessRead() || !tt.Insertable || len(tt.columns) == 0 || !tt.canInsertHere() {
		return
	}
	tt.ensureDraft()
	tt.drafting = true
	// Lay out before focusing: focusDraftCell routes through the dispatcher,
	// which needs the cell to already have bounds.
	tt.Layout(tt.Bounds())
	tt.focusDraftCell(0)
	tt.refreshDraftPlaceholders()
	tt.Repaint()
}

// endDraft closes the band once focus has genuinely left the draft. Committing
// alone doesn't close it — Tab off the last column commits and re-focuses the
// first cell so a run of rows can be typed without reaching for the button.
func (tt *Tree) endDraft() {
	if !tt.drafting {
		return
	}
	tt.drafting = false
	tt.clearDraftErr()
	tt.Layout(tt.Bounds())
	tt.Repaint()
}

// clearDraftErr drops a refused draft check's column and message. A concurrent
// label message (pathological while a draft is open) keeps the box alive;
// otherwise the message box's gate closes with the draft error.
func (tt *Tree) clearDraftErr() {
	tt.draftErrCol, tt.draftErrMsg = -1, ""
	if _, text := tt.cellMessageTarget(); text == "" {
		tt.cellMsgLive = false
	}
}

// footerRect is the sticky band reserved at the bottom of the body for the
// insert draft, or the zero rect when the tree isn't Insertable.
func (tt *Tree) footerRect() render.Rect {
	fh := tt.footerH()
	if fh == 0 {
		return render.Rect{}
	}
	b := tt.Bounds()
	return render.Rect{X: b.X, Y: b.Bottom() - fh, W: b.W, H: fh}
}

// draftColumnRect returns the rect the draft cell at col occupies within the
// sticky footer band — column geometry from columnWidths (matching the body's
// columnRectInRow) at the footer's fixed Y.
func (tt *Tree) draftColumnRect(col int) render.Rect {
	fr := tt.footerRect()
	widths := tt.columnWidths()
	x := tt.Bounds().X
	for i := 0; i < col && i < len(widths); i++ {
		x += widths[i]
	}
	w := 0
	if col < len(widths) {
		w = widths[col]
	}
	return render.Rect{X: x, Y: fr.Y, W: w, H: fr.H}
}

// layoutDraftFooter positions the draft's editor cells in the sticky footer
// band, laid out exactly like an editable body cell via layoutCellEditor
// (see inputs/tree_cellbox.go): the draft's editor must look like a body
// editor.
func (tt *Tree) layoutDraftFooter() {
	if tt.footerH() == 0 || tt.draftNode == nil {
		return
	}
	for col := range tt.columns {
		cell := tt.cellFor(tt.draftNode, col)
		if cell == nil {
			continue
		}
		rect := tt.draftColumnRect(col)
		if ed, ok := cell.(cellInsetEditor); ok {
			tt.layoutCellEditor(cell, ed, rect)
			continue
		}
		if rect.W <= 0 {
			continue
		}
		cell.Layout(rect)
	}
}

// checkDraftBlur commits the draft when a cell lost focus and focus did not
// land on another draft cell. Run once per frame from Update so the focus
// change between cells has settled before the check.
func (tt *Tree) checkDraftBlur() {
	if !tt.draftBlurPending {
		return
	}
	if tt.anyDraftCellFocused() {
		tt.draftBlurPending = false
		return
	}
	tt.draftBlurPending = false
	tt.commitDraft()
	// Focus has left the draft for good, so the band closes with it — unless
	// a refused check kept the draft open, whose message still needs the band.
	if tt.draftErrMsg == "" {
		tt.endDraft()
	}
}

// anyDraftCellFocused reports whether any draft cell currently holds focus.
func (tt *Tree) anyDraftCellFocused() bool {
	if tt.draftNode == nil {
		return false
	}
	for _, w := range tt.draftNode.Cells {
		if ti, ok := w.(*TextInput); ok && ti.IsFocused() {
			return true
		}
	}
	return false
}

// commitDraft reads the draft's cell text and inserts a row through the active
// mutator. The new row lands as the last child of the selected row when the
// tree nests, else at the end of the root: a flat (hierarchy-suppressed) tree
// always adds at root level even with a selection, so nesting an invisible
// child under a caretless row is unrepresentable. The insert is optimistic:
// the entered values show as a pending row while an async (source) insert is
// in flight, and the draft resets for the next entry; a synchronous (static)
// insert needs no pending row. On success the Tree reloads (the real row
// replaces the pending one); on failure the pending row is dropped. No-op
// when the draft is empty or no mutator exists. Mutators that accept a
// parent get it (HierarchicalInserter); the rest keep the root-level path,
// so source-backed inserts behave exactly as before until a parent-field
// mapping exists for their schema.
func (tt *Tree) commitDraft() {
	if tt.accessRead() {
		return
	}
	if tt.draftNode == nil {
		return
	}
	// Each attempt starts clean: a refusal from an earlier attempt must not
	// outlive the values it refused (a cleared draft closes with no message).
	tt.clearDraftErr()
	cells := tt.draftValues()
	if emptyCells(cells) {
		return
	}
	m := tt.activeMutator()
	if m == nil {
		return
	}
	// A declared Editor checks the draft's text before anything inserts: a
	// refused cell keeps the draft open and shows the message under that
	// draft cell through the shared cellMessage, exactly like a refused
	// in-cell edit. Nothing inserts.
	for col := range tt.columns {
		if col < len(cells) {
			if ed := tt.columns[col].Editor; ed.Kind != EditNone {
				if msg, ok := ed.Check(cells[col]); !ok {
					tt.draftErrCol, tt.draftErrMsg = col, msg
					tt.cellMsgLive = true
					tt.Layout(tt.Bounds())
					tt.Repaint()
					return
				}
			}
		}
	}
	// The new row lands as the last child of the draft parent (selected
	// row on nesting trees, else the root) — see draftParent.
	parent := tt.draftParent()
	pending := &TreeNode{}
	for col, text := range cells {
		writeCellText(pending, col, text)
	}
	settled := false
	done := func(ok bool) {
		settled = true
		tt.removePending(pending)
		if ok {
			tt.Reload() // the real row pages in and replaces the pending one
		} else {
			tt.refresh() // drop the optimistic row (server rejected the insert)
		}
	}
	if im, ok := m.(HierarchicalInserter); ok {
		im.InsertChildRow(parent, cells, done)
	} else {
		m.InsertRow(cells, done)
	}
	tt.resetDraft()
	if !settled {
		// Async insert in flight — show the optimistic row until it resolves.
		tt.pendingRows = append(tt.pendingRows, pending)
	}
	tt.refresh()
}

// draftValues reads the current text of each draft cell, by column.
func (tt *Tree) draftValues() []string {
	if tt.draftNode == nil {
		return nil
	}
	out := make([]string, len(tt.draftNode.Cells))
	for col, w := range tt.draftNode.Cells {
		if ti, ok := w.(*TextInput); ok {
			out[col] = ti.Text()
		}
	}
	return out
}

// resetDraft clears every draft cell for the next entry.
func (tt *Tree) resetDraft() {
	if tt.draftNode == nil {
		return
	}
	for _, w := range tt.draftNode.Cells {
		if ti, ok := w.(*TextInput); ok {
			ti.SetText("")
		}
	}
}

// removePending drops n from the optimistic pending list.
func (tt *Tree) removePending(n *TreeNode) {
	for i, p := range tt.pendingRows {
		if p == n {
			tt.pendingRows = append(tt.pendingRows[:i], tt.pendingRows[i+1:]...)
			return
		}
	}
}

func emptyCells(cells []string) bool {
	for _, c := range cells {
		if strings.TrimSpace(c) != "" {
			return false
		}
	}
	return true
}
