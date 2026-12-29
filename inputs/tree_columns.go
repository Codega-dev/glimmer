package inputs

import (
	"slices"
	"strings"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// ColumnWidths returns the current resolved pixel width of every column, in
// column order — reflecting content fit and leftover distribution. A host
// host snapshots these to pin columns at their on-screen widths before a
// structural change (e.g. appending a column) so the existing columns don't
// visibly re-flow.
func (tt *Tree) ColumnWidths() []int {
	return tt.columnWidths()
}

// columnWidths resolves Columns into pixel widths fitting the current bounds,
// or the width Measure is answering for while measureW is set.
// The policy lives in resolveColumnWidths; this method's job is to turn the
// Tree's cells into the per-column numbers that resolver needs.
//
// While probeVBar is set, the width the columns resolve against is narrowed
// by the vertical gutter as if the vertical bar showed, without touching the
// cached showVBar flag: a pure probe for whether the vertical bar would
// show at that size. The probe result is not memoised, so it never becomes
// the width a later real resolution reuses.
//
// No column is special-cased. When nothing may grow the grid stops short of
// its right edge and the row fill / dividers span the gap on their own (see
// rowFillWidth), rather than inflating whichever column happens to be last.
//
// The result is memoised (see columnWidthsKey): the per-row helpers call this
// dozens of times a frame, and between column mutations nothing it reads
// moves. The returned slice is shared — read it, never write it.
func (tt *Tree) columnWidths() []int {
	if len(tt.columns) == 0 {
		return nil
	}
	// The trailing slot (the designer "+ Add column", the Always-mode trash)
	// comes out of the width before any column sees it, for the header and the
	// body alike: one set of widths draws both, so a column's header and body
	// edges agree and nothing in the last column is cropped by the slot.
	bw := tt.Bounds().W
	if tt.colWidthsKey.measureW > 0 {
		bw = tt.colWidthsKey.measureW
	}
	vGutter := tt.gutterW()
	if tt.probeVBar {
		vGutter = theme.Active().Tokens.ScrollbarGutter(tt.scrollBarW())
	}
	total := bw - vGutter - tt.trailingReserveW()
	key := columnWidthsKey{
		gen:      tt.colGen,
		total:    total,
		folded:   tt.foldActive(),
		reveal:   tt.ActionsReveal,
		pad:      tt.cellPad(),
		header:   tt.headerVisible(),
		menu:     tt.hasColumnMenu(),
		filter:   tt.ShowFilter,
		theme:    theme.Active(),
		ncols:    len(tt.columns),
		present:  true,
		measureW: tt.colWidthsKey.measureW,
		sorted:   -1,
	}
	if tt.WrapHeader && tt.SortDir != SortNone {
		key.sorted = tt.SortColumn
	}
	if key == tt.colWidthsKey && !tt.probeVBar {
		return tt.colWidths
	}
	specs := make([]columnSpec, len(tt.columns))
	for i, c := range tt.columns {
		specs[i] = columnSpec{
			sizing:  c.Sizing,
			width:   c.Width,
			flex:    c.Flex,
			min:     tt.effMinWidth(i),
			max:     c.MaxWidth,
			content: tt.columnNaturalWidth(i),
		}
		if w, folded := tt.foldedWidth(i); folded {
			specs[i] = columnSpec{sizing: ColumnFixed, width: w, min: w}
		}
	}
	if tt.probeVBar {
		// Probe only: do not memoise a width resolved with the vertical
		// gutter forced in.
		if tt.FitColumns != nil {
			return tt.fittedColumnWidths(specs, total)
		}
		return resolveColumnWidths(specs, total)
	}
	if tt.FitColumns != nil {
		tt.colWidths, tt.colWidthsKey = tt.fittedColumnWidths(specs, total), key
		return tt.colWidths
	}
	tt.colWidths, tt.colWidthsKey = resolveColumnWidths(specs, total), key
	return tt.colWidths
}

// fittedColumnWidths asks FitColumns, and holds its answer to the columns'
// least widths.
func (tt *Tree) fittedColumnWidths(specs []columnSpec, total int) []int {
	least, titles := make([]int, len(specs)), make([]int, len(specs))
	for i, s := range specs {
		least[i] = s.min
		titles[i] = max(s.min, tt.headerWidth(i, false))
	}
	widths := make([]int, len(specs))
	copy(widths, tt.FitColumns(total, slices.Clone(least), titles))
	for i := range widths {
		widths[i] = max(widths[i], least[i])
	}
	return widths
}

// columnWidthsKey is what a memoised columnWidths result was resolved
// against. gen (colGen) covers the column definitions, the per-column cell
// measurements and the active filters — every column mutation, metrics
// invalidation and filter change bumps it (staleColumnWidths); the rest are
// the cheap non-column inputs, read fresh on every call.
type columnWidthsKey struct {
	gen     uint64
	total   int
	folded  bool
	reveal  ActionsRevealMode
	pad     int
	header  bool
	menu    bool
	filter  bool
	theme   *theme.Theme
	ncols   int
	present bool
	// measureW is the width Measure is resolving row heights at (0 = the
	// bounds). It rides in the key so it lives beside the memo, and is copied
	// from the live key into each new one, so it never invalidates the memo.
	measureW int
	// sorted is the column a wrapped header keeps the caret's room for, or -1.
	sorted int
}

// staleColumnWidths invalidates the memoised columnWidths result. Called by
// every write to a column definition, every cell-metrics invalidation and
// every filter change.
func (tt *Tree) staleColumnWidths() { tt.colGen++ }

// columnContentMinWidth returns the intrinsic minimum width the column's
// cell WIDGET declares (its Hints.Min.W) — the floor below which the cell
// can't shrink without clipping. A checkbox / control cell reports its box
// size; a text cell reports ~0 and ellipsizes instead. Cells in a column
// share a type (same CellType), so their declared min is uniform — probing
// the first visible cell is O(1) and avoids a per-frame full-column scan.
func (tt *Tree) columnContentMinWidth(col int) int {
	if col < 0 || col >= len(tt.columns) {
		return 0
	}
	m := tt.metrics()
	if m.minW[col] < 0 {
		m.minW[col] = tt.measureColumnContentMinWidth(col)
	}
	return m.minW[col]
}

// measureColumnContentMinWidth is columnContentMinWidth's uncached probe.
func (tt *Tree) measureColumnContentMinWidth(col int) int {
	for i, node := range tt.visible {
		if tt.isSkeletonRow(i) {
			continue
		}
		cell := tt.cellFor(node, col)
		if cell == nil {
			continue
		}
		// Measure to populate the cell's Hints.Min (widgets floor it there).
		cell.Measure(render.Constraints{MaxW: 4096, MaxH: 4096})
		min := cell.Base().Hints.Min.W
		if col == 0 && min > 0 {
			// Layout starts a column-0 cell after the lead (handle gutter,
			// selection checkbox, caret, one indent step per level) and shrinks
			// the cell's rect by it. A floor that ignores the lead is a floor the
			// cell never actually gets: the control clips instead.
			min += tt.maxCol0Lead()
		}
		return min
	}
	return 0
}

// effMinWidth is column col's hard floor: the largest of its authored
// MinWidth, its cell widget's intrinsic min (plus cell padding), and the room
// its own header title needs. Keeps an interactive cell — a checkbox, chip, or
// button — from clipping when a narrow parent squeezes the grid: the widget
// owns its min, the column respects it. Cell TEXT reports ~0 here and stays
// free to ellipsize; the header title does not, because a column you can't
// identify is worse than one whose values are shortened.
func (tt *Tree) effMinWidth(col int) int {
	if w, folded := tt.foldedWidth(col); folded {
		return w
	}
	m := tt.columns[col].MinWidth
	if cm := tt.columnContentMinWidth(col); cm > 0 {
		if floor := cm + 2*tt.cellPad(); floor > m {
			m = floor
		}
	}
	if h := tt.headerMinWidth(col); h > m {
		m = h
	}
	return m
}

// headerMinWidth is the width column col needs for its header to read in
// full: the title text, the sort-caret slot (reserved always, or under
// WrapHeader, which changes the header's height anyway, once sorted by), the
// persistent affordance icons, and cell padding on both sides. Zero when no
// header is drawn (a List has no titles to protect).
//
// This is a FLOOR, not a preference — see effMinWidth. It reads the stored
// title rather than a rename-in-progress buffer so the column doesn't grow
// and shove its neighbours around on every keystroke.
func (tt *Tree) headerMinWidth(col int) int { return tt.headerWidth(col, tt.WrapHeader) }

// headerWidth is headerMinWidth for a title on one line, or for one that wraps
// at its spaces. Only under WrapHeader is it measured in the face the title is
// drawn in, and with the select-all box before it. Elsewhere the body face
// stays: it is narrower, so a long title can end in "…", but pages are laid out
// to the widths it gives.
func (tt *Tree) headerWidth(col int, wrap bool) int {
	if !tt.headerVisible() || col < 0 || col >= len(tt.columns) {
		return 0
	}
	// A hidden title counts no title text and no sort-caret slot: the
	// header paints neither, so an icon column can shrink to its icons.
	// Padding and the affordance reserve stay, as for any other column.
	titleW, caretW, lead := 0, 0, 0
	measure := render.MeasureUITextWidth
	if tt.WrapHeader {
		measure, lead = measureSubheaderText, tt.headerTitleStart(col, 0)-tt.cellPad()
	}
	if title := tt.columns[col].Title; !tt.columns[col].HideTitle {
		if wrap {
			for _, word := range strings.Fields(title) {
				titleW = max(titleW, measure(word))
			}
		} else {
			titleW = measure(title)
		}
		if !wrap || tt.sortedBy(col) {
			caretW = chevronIconSize()
		}
	}
	return titleW + caretW + lead + tt.headerAffordanceReserve(col) + 2*tt.cellPad()
}

// sortedBy reports whether the rows are in the order of column col, whose
// title then has the caret beside it.
func (tt *Tree) sortedBy(col int) bool { return col == tt.SortColumn && tt.SortDir != SortNone }

// headerWrapMemo keeps the header's lines for the column widths they were
// wrapped at.
type headerWrapMemo struct {
	key   columnWidthsKey
	lines [][]string
	most  int // the most lines a title has, at least 1
}

// wrappedTitles is every column title as lines that fit its column, one line
// each unless WrapHeader is set.
func (tt *Tree) wrappedTitles() headerWrapMemo {
	widths := tt.columnWidths()
	m := &tt.headerWrap
	if m.key == tt.colWidthsKey && len(m.lines) == len(tt.columns) {
		return *m
	}
	*m = headerWrapMemo{key: tt.colWidthsKey, lines: make([][]string, len(tt.columns)), most: 1}
	for i, c := range tt.columns {
		start, right := tt.headerTitleSpan(widths, i)
		m.lines[i] = []string{c.Title}
		room := right - start
		if tt.sortedBy(i) {
			room -= chevronIconSize()
		}
		if tt.WrapHeader && !c.HideTitle && room > 0 {
			m.lines[i], _ = render.WrapRunes([]rune(c.Title), room, measureSubheaderText, nil)
		}
		m.most = max(m.most, len(m.lines[i]))
	}
	return *m
}

// columnNaturalWidth returns the intrinsic width column col wants given its
// current content: enough for the header title plus its sort-caret slot, or
// for the widest visible cell, whichever is larger. Shared by Tree.Measure
// (which sums these for the natural size) and columnWidths (which feeds them
// to the resolver as each column's content basis) so the two can't drift.
func (tt *Tree) columnNaturalWidth(col int) int {
	if col < 0 || col >= len(tt.columns) {
		return 0
	}
	if w, folded := tt.foldedWidth(col); folded {
		return w
	}
	pad := tt.cellPad()
	// headerWidth owns the header side so the natural width can never come out
	// below the floor effMinWidth enforces from the same numbers. A title wraps
	// for want of room, so the width a column wants shows it on one line.
	n := tt.headerWidth(col, false)
	if cellMax := tt.columnCellWidth(col); cellMax+2*pad > n {
		n = cellMax + 2*pad
	}
	return n
}

// columnMetrics is the per-column cell measurement cache for one action-fold
// state: the widest measured cell (measureColumnCellWidth) and the probed
// cell's declared min width (columnContentMinWidth), each -1 until measured.
// Both are O(visible rows) or a widget Measure per column, and columnWidths
// asks for every column's values on every call — many calls a frame.
type columnMetrics struct {
	valid bool
	cellW []int
	minW  []int
}

// metrics returns the cache for the current fold state, reset to unmeasured
// when it was invalidated or the column count moved.
func (tt *Tree) metrics() *columnMetrics {
	idx := 0
	if tt.foldActive() {
		idx = 1
	}
	m := &tt.cellMetrics[idx]
	if !m.valid || len(m.cellW) != len(tt.columns) {
		n := len(tt.columns)
		m.cellW = slices.Grow(m.cellW[:0], n)[:n]
		m.minW = slices.Grow(m.minW[:0], n)[:n]
		for i := range n {
			m.cellW[i], m.minW[i] = -1, -1
		}
		m.valid = true
	}
	return m
}

// cellMetricsValid reports whether any fold state's cache holds measurements.
func (tt *Tree) cellMetricsValid() bool {
	return tt.cellMetrics[0].valid || tt.cellMetrics[1].valid
}

// columnCellWidth is the cached widest-cell measurement for column col.
// Measured on first use after a refresh; see columnMetrics.
func (tt *Tree) columnCellWidth(col int) int {
	if col < 0 || col >= len(tt.columns) {
		return 0
	}
	m := tt.metrics()
	if m.cellW[col] < 0 {
		m.cellW[col] = tt.measureColumnCellWidth(col)
	}
	return m.cellW[col]
}

// invalidateCellMetrics drops every measurement derived from cell content —
// the per-column content widths AND the row-height prefix sums — so the next
// layout re-measures both. Called wherever the visible row set, the columns,
// or the cached cells themselves change.
//
// The two must be dropped together: row heights are measured at the column
// widths content determines, so keeping one and discarding the other spaces
// rows at heights that no longer match what the cells will paint.
func (tt *Tree) invalidateCellMetrics() {
	tt.staleColumnWidths()
	tt.cellMetrics[0].valid = false
	tt.cellMetrics[1].valid = false
	// Dropping the recorded widths makes rowHeightsStale report true even when
	// the row COUNT is unchanged — the case a poll hits, where the same rows
	// come back carrying longer text.
	tt.rowYsWidths = nil
	// The heights were measured at widths that no longer hold, and the
	// per-column floors with them.
	tt.dropColumnFloors()
}

// CellsResized has the Tree measure its cells again before the next layout: a
// host calls it when a cell it built (CellFor) changes size by itself. Rows,
// cells and the cell cursor stay as they are.
func (tt *Tree) CellsResized() {
	tt.invalidateCellMetrics()
	tt.Repaint()
}

// bodyTop returns the absolute Y coordinate of the first row's top edge,
// accounting for header strip + RowOffset reservation + ScrollY.
// StickyHeader pins the header at Bounds().Y regardless of ScrollY; the
// row block still scrolls beneath it.
func (tt *Tree) bodyTop() int {
	return tt.headerTop() + tt.headerH() + tt.RowOffset - tt.ScrollY
}

// measureColumnCellWidth returns the widest measured cell width across
// every currently-visible row in column col, or 0 when the column has no
// rows. Cells are measured unconstrained on width (a large MaxW) — they
// report their natural size; clamping comes later when the parent gives an
// actual layout rect. Call through columnCellWidth, not directly: this walks
// every visible row.
//
// Column 0's per-row lead counts toward its content width: the cell begins
// after the handle gutter, selection checkbox, caret and nesting indent, so a
// content width measured from the cell alone leaves a nested row's cell short
// by its own indent.
//
// A row still loading is skipped: Draw paints a skeleton over it, never its
// cells, and an empty cell would count an empty Label's placeholder width.
func (tt *Tree) measureColumnCellWidth(col int) int {
	lead := 0
	if col == 0 {
		lead = tt.maxCol0Lead()
	}
	max := 0
	for i, node := range tt.visible {
		if tt.isSkeletonRow(i) {
			continue
		}
		if col == 0 && node.IsSubheader {
			// A subheader paints in the bold header face at rowX+cellPad
			// with no column-0 lead (see drawRowRange), so its width is
			// the painted text — not the regular-weight cell the column
			// would otherwise measure, which under-reports the bold face
			// and clips the heading. Content width, like the cell path:
			// the caller (columnNaturalWidth) adds 2*cellPad.
			if w := measureSubheaderText(node.Label); w > max {
				max = w
			}
			continue
		}
		cell := tt.cellFor(node, col)
		if cell == nil {
			continue
		}
		sz := cell.Measure(render.Constraints{MaxW: 4096, MaxH: 4096})
		if sz.W+lead > max {
			max = sz.W + lead
		}
	}
	return max
}

// dividerAt returns the column index whose right-edge divider sits
// within columnDividerHotZone of x, or -1 when no resizable divider is
// near. Only meaningful when the header strip is visible.
// updateResizeCursor flips the OS cursor to a horizontal-resize shape
// when pos sits over a resizable column-divider hot zone in the header
// strip, and back to default otherwise. Restricted to the header so a
// divider hit in the body (which acts as a regular row click) doesn't
// hint at a drag that won't fire. Skipped while a resize is already in
// progress — updateResize keeps the cursor pinned via ebiten's default
// drag behaviour, and re-setting it every move would race with that.
func (tt *Tree) updateResizeCursor(pos render.Point) {
	if tt.SuppressHeader || tt.resizingCol >= 0 {
		return
	}
	shape := core.CursorShapeDefault
	if pos.Y >= tt.Bounds().Y && pos.Y < tt.Bounds().Y+tt.headerH() {
		if c := tt.dividerAt(pos.X); c >= 0 && tt.columnResizable(c) {
			shape = core.CursorShapeEWResize
		}
	}
	core.SetCursorShape(shape)
}

func (tt *Tree) dividerAt(x int) int {
	widths := tt.columnWidths()
	for i, w := range widths {
		cx := tt.columnLeftW(widths, i) + w
		if i >= len(widths)-1 {
			break
		}
		if x >= cx-columnDividerHotZone && x <= cx+columnDividerHotZone {
			return i
		}
	}
	return -1
}

// columnResizable reports whether column c offers drag-to-resize: either
// the Tree-level ResizableColumns master switch or the column's own
// Resizable flag. Out of range reads false so divider hits never resize
// a column that isn't there.
func (tt *Tree) columnResizable(c int) bool {
	if c < 0 || c >= len(tt.columns) {
		return false
	}
	// A folded or floating action column has no width of its own to drag.
	if tt.ReadOnly || tt.cellFolded(c) || tt.actionColumnFloats(c) {
		return false
	}
	return tt.ResizableColumns || tt.columns[c].Resizable
}

// headerColAt returns the column index whose header cell contains x,
// or -1 when x is outside the columns. Used for sortable header clicks.
func (tt *Tree) headerColAt(x int) int {
	widths := tt.columnWidths()
	for i, w := range widths {
		cx := tt.columnLeftW(widths, i)
		if x >= cx && x < cx+w {
			return i
		}
	}
	return -1
}

// beginResize captures the starting state for a column-resize drag.
func (tt *Tree) beginResize(col, x int) {
	tt.resizingCol = col
	tt.resizeStartX = x
	widths := tt.columnWidths()
	if col < len(widths) {
		tt.resizeStartW = widths[col]
	}
}

// updateResize commits a resize delta to Columns[resizingCol], pinning the
// column to the dragged-to width. Honours the column's effective min —
// authored MinWidth or the cell widget's intrinsic min — falling back to a
// 32px floor when neither pins it.
//
// The drag switches the column to ColumnFixed: a user who drags a column to a
// width has overridden its policy, and leaving it Auto would let the next
// layout re-derive a width and snap back over them.
func (tt *Tree) updateResize(x int) {
	if tt.resizingCol < 0 || tt.resizingCol >= len(tt.columns) {
		return
	}
	delta := x - tt.resizeStartX
	w := tt.resizeStartW + delta
	mn := tt.effMinWidth(tt.resizingCol)
	if mn <= 0 {
		mn = 32
	}
	if w < mn {
		w = mn
	}
	if mx := tt.columns[tt.resizingCol].MaxWidth; mx > 0 && w > mx {
		w = mx
	}
	tt.columns[tt.resizingCol].Sizing = ColumnFixed
	tt.columns[tt.resizingCol].Width = w
	tt.staleColumnWidths()
	tt.Repaint()
}

// AutoFitColumn pins column col to exactly the width its widest visible cell
// needs (ColumnFixed at the measured content width). This is the
// double-click-the-divider gesture, and it is deliberately a one-shot command
// rather than a sizing mode: a live "always fit content" column re-measures as
// rows expand and collapse, so its width shifts under the user mid-scroll.
// ColumnContent is there for callers who do want that live behaviour.
func (tt *Tree) AutoFitColumn(col int) {
	if col < 0 || col >= len(tt.columns) {
		return
	}
	w := clampWidth(tt.columnNaturalWidth(col), tt.effMinWidth(col), tt.columns[col].MaxWidth)
	tt.columns[col].Sizing = ColumnFixed
	tt.columns[col].Width = w
	tt.staleColumnWidths()
	tt.designerColumnResizedPub.Publish(DesignerColumnResizedEvent{Col: col, Width: w})
	tt.Repaint()
}

// beginReorder records a pending column-reorder drag started by a press
// on column col's header. The drag only becomes active once the pointer
// travels past columnReorderThreshold (see updateReorder).
func (tt *Tree) beginReorder(col, x int) {
	tt.reorderCol = col
	tt.reorderActive = false
	tt.reorderStartX = x
	tt.reorderCurX = x
}

// updateReorder tracks the pointer during a reorder drag, promoting the
// pending drag to active once it crosses columnReorderThreshold. While
// active the cursor shows the move shape to signal the drag (ebiten has
// no dedicated grab/grabbing cursor — Move is the closest fit).
func (tt *Tree) updateReorder(x int) {
	tt.reorderCurX = x
	if !tt.reorderActive {
		d := x - tt.reorderStartX
		if d < 0 {
			d = -d
		}
		if d >= columnReorderThreshold {
			tt.reorderActive = true
		}
	}
	if tt.reorderActive {
		core.SetCursorShape(core.CursorShapeMove)
	}
	tt.RepaintSelf()
}

// endReorder finishes a reorder drag on mouse-up. A drag that never
// crossed the threshold is a plain header click and falls back to sort;
// an active drag moves the column and fires OnColumnsReordered.
func (tt *Tree) endReorder() {
	from, active, curX := tt.reorderCol, tt.reorderActive, tt.reorderCurX
	tt.reorderCol = -1
	tt.reorderActive = false
	if active {
		core.SetCursorShape(core.CursorShapeDefault)
	}
	if from < 0 || from >= len(tt.columns) {
		tt.RepaintSelf()
		return
	}
	if !active {
		if tt.ShowSort || tt.columns[from].Sortable {
			tt.toggleSort(from)
		}
		return
	}
	to := tt.reorderTargetCol(curX)
	if to != from {
		tt.moveColumn(from, to)
	}
	tt.RepaintSelf()
}

// reorderTargetCol maps a pointer X to the column index a reorder drag
// would drop onto, clamped to a valid column.
func (tt *Tree) reorderTargetCol(x int) int {
	if to := tt.headerColAt(x); to >= 0 {
		return to
	}
	if x < tt.Bounds().X {
		return 0
	}
	return len(tt.columns) - 1
}

// moveColumn moves the column at from to index to, carrying its
// TreeColumn and every row's matching cell data, and re-keying the sort
// column and active filters. No-op for an out-of-range or identical move.
func (tt *Tree) moveColumn(from, to int) {
	n := len(tt.columns)
	if from < 0 || from >= n || to < 0 || to >= n || from == to {
		return
	}
	// perm[newIndex] = oldIndex: the index list with `from` removed and
	// re-inserted at `to`.
	perm := make([]int, 0, n)
	for i := 0; i < n; i++ {
		if i != from {
			perm = append(perm, i)
		}
	}
	perm = append(perm[:to], append([]int{from}, perm[to:]...)...)

	newIndexOf := func(old int) int {
		for i, o := range perm {
			if o == old {
				return i
			}
		}
		return old
	}

	cols := make([]TreeColumn, n)
	for i, old := range perm {
		cols[i] = tt.columns[old]
	}
	tt.columns = cols
	tt.staleColumnWidths()
	if tt.root != nil {
		reorderNodeColumns(tt.root, perm)
	} else if tt.source != nil {
		// Source mode has no linked subtree to walk: permute every
		// materialised row in place (the move is display-order to
		// display-order, exactly like the static walk) and record the
		// composed total so freshly paged rows materialise already moved.
		total := composeColPerm(tt.colPerm, perm)
		for node := range tt.srcNodeKey {
			permuteNodeCells(node, perm)
			node.permApplied = total
		}
		tt.colPerm = total
	}
	if tt.SortColumn >= 0 {
		tt.SortColumn = newIndexOf(tt.SortColumn)
	}
	if len(tt.filters) > 0 {
		nf := make(map[int]ColumnFilter, len(tt.filters))
		for old, f := range tt.filters {
			nf[newIndexOf(old)] = f
		}
		tt.filters = nf
		tt.staleColumnWidths()
	}
	tt.hotHeaderCol = -1
	tt.invalidateCellCache()
	tt.refresh()
	tt.Layout(tt.Bounds())
}

// reorderNodeColumns permutes one node's per-column cell data — Label
// (column 0), Texts (columns > 0), and Cells — by perm
// (perm[newIndex] = oldIndex), then recurses into Children. A column-move
// reorders every row at every depth, so this walks the whole subtree.
func reorderNodeColumns(n *TreeNode, perm []int) {
	permuteNodeCells(n, perm)
	for _, ch := range n.Children {
		reorderNodeColumns(ch, perm)
	}
}

// permuteNodeCells applies one column permutation to a single node's own
// cell data, without touching its children. The source-mode column-move
// path uses this directly: sourced rows don't link Children, so the tree
// permutes every materialised node instead of walking one subtree.
func permuteNodeCells(n *TreeNode, perm []int) {
	cols := len(perm)
	oldText := func(j int) string {
		if j == 0 {
			return n.Label
		}
		if j >= 1 && j < len(n.Texts) {
			return n.Texts[j]
		}
		return ""
	}
	oldCell := func(j int) core.Widget {
		if j >= 0 && j < len(n.Cells) {
			return n.Cells[j]
		}
		return nil
	}
	texts := make([]string, cols)
	cells := make([]core.Widget, cols)
	hasCell := false
	for i, old := range perm {
		texts[i] = oldText(old)
		cells[i] = oldCell(old)
		if cells[i] != nil {
			hasCell = true
		}
	}
	// Column 0 reads from Label; Texts[0] is left empty per the TreeNode
	// convention.
	n.Label = texts[0]
	texts[0] = ""
	n.Texts = texts
	if hasCell {
		n.Cells = cells
	} else {
		n.Cells = nil
	}
}

// invertPerm returns the inverse of a column permutation: inv[old] = new,
// so permuting by inv undoes permuting by perm. Used to return a sourced
// row to record order before applying fresh data.
func invertPerm(perm []int) []int {
	inv := make([]int, len(perm))
	for newIdx, oldIdx := range perm {
		if oldIdx >= 0 && oldIdx < len(perm) {
			inv[oldIdx] = newIdx
		}
	}
	return inv
}

// composeColPerm folds a new column move over the existing total: the node
// data on screen is already in existing order, so display[new] =
// existing[move[new]].
func composeColPerm(existing, move []int) []int {
	if len(existing) == 0 {
		out := make([]int, len(move))
		copy(out, move)
		return out
	}
	out := make([]int, len(move))
	for newIdx, oldIdx := range move {
		if oldIdx >= 0 && oldIdx < len(existing) {
			out[newIdx] = existing[oldIdx]
		} else {
			out[newIdx] = oldIdx
		}
	}
	return out
}

// handleHeaderPress runs the header-strip hit-test for a press:
// column-divider drag, the "+ Add column" affordance, the filter
// and column-menu affordances, pending reorder, and sort clicks.
// It reports whether the press was consumed.
func (tt *Tree) handleHeaderPress(pos render.Point) bool {
	tt.syncAccess()
	if !(!tt.SuppressHeader && pos.Y >= tt.headerTop() && pos.Y < tt.headerTop()+tt.headerH()) {
		return false
	}
	if tt.ReadOnly {
		// A figure's header is a caption: nothing in it sorts, filters, resizes
		// or reorders, but a press on it is still not a press on a row.
		return true
	}
	if tt.accessRead() {
		// Read access keeps sort, filter and resize; menu, reorder and
		// add-column stay off. A press is still not a press on a row.
		if c := tt.dividerAt(pos.X); c >= 0 && tt.columnResizable(c) {
			tt.beginResize(c, pos.X)
			return true
		}
		if c := tt.headerColAt(pos.X); c >= 0 {
			if tt.columnFilterRect(c).ContainsPoint(pos) {
				tt.openFilterPopup(c)
				return true
			}
			if (tt.ShowSort || tt.columns[c].Sortable) && tt.sortHitRect(c).ContainsPoint(pos) {
				tt.toggleSort(c)
				return true
			}
		}
		return true
	}
	// Header strip hit-test: column-divider drag (Resizable),
	// "+ Add column" affordance, the funnel + "⋮" affordances, and a
	// header title click (sort) all run before row hit-tests.
	// The header's select-all Checkbox consumes presses in its own slot:
	// the box already toggled select-all / clear on the way down the
	// bubble, so the strip must not also start a sort, resize or reorder.
	if tt.headerSelectBoxShown() && tt.headerSelBox != nil && tt.headerSelBox.Bounds().ContainsPoint(pos) {
		return true
	}
	if tt.designerAddColumnPub.HasSubscribers() && tt.addColumnRect().ContainsPoint(pos) {
		tt.designerAddColumnPub.Publish(struct{}{})
		return true
	}
	if c := tt.dividerAt(pos.X); c >= 0 && tt.columnResizable(c) {
		tt.beginResize(c, pos.X)
		return true
	}
	if c := tt.headerColAt(pos.X); c >= 0 {
		if tt.columnFilterRect(c).ContainsPoint(pos) {
			tt.openFilterPopup(c)
			return true
		}
		if mr := tt.columnMenuRect(c); mr.ContainsPoint(pos) {
			tt.openColumnMenu(c, render.Point{X: mr.X, Y: tt.headerTop() + tt.headerH()})
			return true
		}
		if tt.ReorderableColumns && len(tt.columns) > 1 {
			// A header press begins a pending reorder; a release that
			// never crossed the drag threshold falls back to sort.
			tt.beginReorder(c, pos.X)
			return true
		}
		if (tt.ShowSort || tt.columns[c].Sortable) && tt.sortHitRect(c).ContainsPoint(pos) {
			tt.toggleSort(c)
			return true
		}
	}
	return false
}

// handleTreeContextMenu opens the column menu over the header and
// publishes the designer row menu over rows.
func (tt *Tree) handleTreeContextMenu(ev *core.MouseEvent) {
	// Header right-click → column menu, checked before the row-menu
	// path so a right-click on a column header doesn't fall through
	// to "delete row" semantics. The built-in column menu (sort /
	// align / cell-type / filter + ExtraColumnMenuItems) opens there.
	if !tt.SuppressHeader && ev.Pos.Y >= tt.headerTop() && ev.Pos.Y < tt.headerTop()+tt.headerH() {
		if c := tt.headerColAt(ev.Pos.X); c >= 0 {
			if tt.hasColumnMenu() {
				tt.openColumnMenu(c, ev.Pos)
				ev.Handled = true
				return
			}
		}
	}
	if !tt.designerRowMenuPub.HasSubscribers() {
		return
	}
	row, _ := tt.rowColAt(ev.Pos)
	if row < 0 || row >= len(tt.visible) {
		return
	}
	tt.designerRowMenuPub.Publish(DesignerRowMenuEvent{Index: row, Pos: ev.Pos})
	ev.Handled = true
}
