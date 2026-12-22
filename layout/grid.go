package layout

import (
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// GridLayout arranges widgets in a grid with one of two modes. In fixed mode
// (MinColumn == 0, NewGridLayout) the column count is Cols. In auto-fit mode
// (MinColumn > 0, NewAutoGridLayout) the column count follows the granted
// width and Cols is not read; see the auto-fit paragraph below. It owns its cells
// directly (rather than reading them from the container's children) so that
// AddAt can leave gaps. Cells are exposed back to the container via
// LayoutChildren so the dispatcher and renderer can find them.
//
// Column widths are computed ONCE across every row (max natural width in
// each column position) so column boundaries line up regardless of which
// row holds the widest cell — that is what makes the result read as a grid
// rather than as a stack of independent rows. Row heights similarly take
// the maximum natural height per row. Both axes then distribute leftover
// space and absorb overflow through the same slot helpers VerticalLayout and
// HorizontalLayout use: a column's StretchH/Min.W are the max across its
// cells and its Max.W the narrowest nonzero cell max, and a row's
// StretchV/Min.H/Max.H are aggregated the same way across its cells —
// stretch shares clamp to that max, shrink floors at that min, on both axes.
// As in VerticalLayout, only a stretch row or column gives up space when the
// area is short; one whose cells all have zero stretch on that axis keeps its
// natural size and the remainder overflows the area, so a single-column grid
// arranges exactly as a VerticalLayout of the same children does.
//
// Auto-fit mode: columns = max(1, (innerW + SpacingX) / (MinColumn + SpacingX))
// with innerW the width after padding; the tracks are equal and fill innerW
// exactly (leftover pixels go one each to the first tracks); trailing empty
// tracks of a short row stay empty. Measure reports the granted width when the
// constraint is bounded and the widest item when it is not, so the tracks it
// computed — and the height it summed — are the ones Arrange lays out at. Each
// item spans core.SizeHints.Span
// columns (0 is one, core.SpanFull the whole row, more than the column count
// clamps to it) and flows row-major; an item that does not fit the rest of the
// row starts the next. An item is measured at its spanned width, every item in
// a row is laid out at the row's tallest height and at its spanned width (the
// track, not the item's width hints, decides), and rows go through the same
// stretch-only slot helpers. An auto-fit grid wants a bounded width: unbounded
// it measures as one column. Only auto-fit mode reads Span.
//
// **invariant:** fixed mode: Cols >= 1; cells is row-major with nil entries for
// empty gaps. rows is rebuilt from cells lazily when dirty is true — Measure or
// Arrange must be called before reading row geometry.
//
// **invariant:** auto-fit mode: MinColumn > 0; Columns() equals the column
// count the last Measure or Arrange used; the tracks fill the inner width
// exactly; every item lies inside the area on the cross axis.
//
// **invariant (both modes):** Measure, MinSize and Arrange agree on one
// spacing rule — every column slot and every row slot keeps its gutter/gap
// (Cols-1 gutters, rows-1 row gaps) whether or not the cell at that position is
// populated — and one rule for hidden cells: SetVisible(false) contributes zero
// size to Measure and MinSize, but the column and row it occupied keep their
// slot, so the grid's reported width is the width Arrange can actually place
// every visible cell at.
type GridLayout struct {
	core.BaseLayout
	Cols int
	// MinColumn is the minimum column width in pixels (a tk.Space multiple).
	// Positive selects auto-fit mode; zero is the fixed-column grid.
	MinColumn int
	lastCols  int
	SpacingX  int
	SpacingY  int
	cells     []core.Widget // row-major; nil entries are gaps
	dirty     bool
	rows      [][]core.Widget
	container core.Widget
}

func NewGridLayout(cols, spacingX, spacingY int) *GridLayout {
	if cols < 1 {
		cols = 1
	}
	return &GridLayout{Cols: cols, SpacingX: spacingX, SpacingY: spacingY, dirty: true}
}

// NewAutoGridLayout returns an auto-fit grid whose column count follows the
// granted width: columns of at least minColumn pixels (pass tk.Space(n)).
func NewAutoGridLayout(minColumn, spacingX, spacingY int) *GridLayout {
	if minColumn < 1 {
		minColumn = 1
	}
	return &GridLayout{Cols: 1, MinColumn: minColumn, SpacingX: spacingX, SpacingY: spacingY, dirty: true}
}

// Columns reports the column count the most recent Measure or Arrange
// resolved: Cols in fixed mode, and in auto-fit mode the width-derived count
// (1 before the first pass).
func (g *GridLayout) Columns() int {
	if g.MinColumn <= 0 {
		return g.Cols
	}
	if g.lastCols < 1 {
		return 1
	}
	return g.lastCols
}

// BindContainer is called by core.BaseWidget.SetLayout (and re-invoked by
// SetSelf) so the grid can give cells the right parent for Repaint
// propagation. The parent passed in is the container's registered self when
// available, so a container that registers self after SetLayout still ends
// up parenting its cells to the outer widget. Cells added via Add/AddAt
// resolve the parent the same way at call time. The method is exported so
// the unexported containerBinder interface can be satisfied by this type
// across packages; it is not part of the public layout API.
func (g *GridLayout) BindContainer(c core.Widget) {
	g.container = c
	for _, cell := range g.cells {
		if cell != nil {
			cell.SetParent(c)
		}
	}
}

// Add appends w to the next free cell in row-major order.
func (g *GridLayout) Add(w core.Widget) {
	if w == nil {
		return
	}
	if g.container != nil {
		w.SetParent(g.container)
	}
	g.cells = append(g.cells, w)
	g.dirty = true
	g.repaint()
}

// AddAt places w at (row, col), padding earlier cells with nil placeholders if
// needed. Replaces any existing widget at that position. In auto-fit mode a
// fixed position has no meaning when the column count follows the width, so
// AddAt appends in flow order, like Add.
func (g *GridLayout) AddAt(row, col int, w core.Widget) {
	if g.MinColumn > 0 {
		g.Add(w)
		return
	}
	if row < 0 || col < 0 || col >= g.Cols {
		return
	}
	if w != nil && g.container != nil {
		w.SetParent(g.container)
	}
	idx := row*g.Cols + col
	for len(g.cells) <= idx {
		g.cells = append(g.cells, nil)
	}
	g.cells[idx] = w
	g.dirty = true
	g.repaint()
}

// LayoutChildren returns the non-nil cells the grid currently holds. Used by
// core.BaseWidget.Children to expose grid cells to the dispatcher and the default
// Draw walk.
func (g *GridLayout) LayoutChildren() []core.Widget {
	out := make([]core.Widget, 0, len(g.cells))
	for _, c := range g.cells {
		if c != nil {
			out = append(out, c)
		}
	}
	return out
}

func (g *GridLayout) repaint() {
	if g.container != nil {
		g.container.Repaint()
	}
}

// rowsOf packs cells into Cols-wide rows, row-major, with trailing nils on a
// short final row.
func (g *GridLayout) rowsOf(cells []core.Widget) [][]core.Widget {
	if g.Cols < 1 {
		g.Cols = 1
	}
	rowCount := (len(cells) + g.Cols - 1) / g.Cols
	rows := make([][]core.Widget, rowCount)
	for r := 0; r < rowCount; r++ {
		row := make([]core.Widget, g.Cols)
		for c := 0; c < g.Cols; c++ {
			if idx := r*g.Cols + c; idx < len(cells) {
				row[c] = cells[idx]
			}
		}
		rows[r] = row
	}
	return rows
}

// activeRows returns the rows to lay out, over both the grid's own Add/AddAt
// cells (the gap-aware API) and the container's children (the host /
// AddChild path). Cells come first so AddAt's positions — and its gaps — survive;
// children fill the slots after the last cell.
//
// Both halves have to be laid out because core.BaseWidget hands a layout only
// b.children, while Children() reports b.children PLUS LayoutChildren(). A grid
// that honoured one half left the other measured as nothing yet still drawn and
// hit-tested, at zero bounds — which is what a bound container got on a grid
// holding any cell of its own, since Container.SetSource stamps its rows in
// through AddChild.
func (g *GridLayout) activeRows(children []core.Widget) [][]core.Widget {
	if len(g.cells) == 0 {
		return g.rowsOf(children)
	}
	if len(children) == 0 {
		g.rebuildIfNeeded()
		return g.rows
	}
	return g.rowsOf(append(append([]core.Widget{}, g.cells...), children...))
}

func (g *GridLayout) rebuildIfNeeded() {
	if !g.dirty {
		return
	}
	g.dirty = false
	g.rows = g.rowsOf(g.cells)
}

// Measure reports the grid's natural size in fixed mode: the column widths are
// the per-column maxima of the cells' measured widths and the row heights the
// per-row maxima of their measured heights, and spacing is added for EVERY slot
// — Cols-1 gutters and rows-1 row gaps — exactly as Arrange reserves them.
//
// **invariant:** a cell that is not laid out (a nil gap in the row-major cells
// list) contributes zero size, but the column and row it occupied keep their
// slot, so its gutter and gap stay in the total: Measure never reports less
// width or height than Arrange needs to place the populated cells.
func (g *GridLayout) Measure(children []core.Widget, c render.Constraints) render.Size {
	if g.MinColumn > 0 {
		return g.autoMeasure(children, c)
	}
	rows := g.activeRows(children)
	if len(rows) == 0 {
		return render.Size{}
	}

	pad := g.Padding()
	inner := core.DeductPadding(c, pad)

	colWidths := make([]int, g.Cols)
	totalH := 0
	for _, row := range rows {
		var rowH int
		for c, child := range row {
			if child == nil {
				continue
			}
			sz := child.Measure(inner)
			if sz.W > colWidths[c] {
				colWidths[c] = sz.W
			}
			if sz.H > rowH {
				rowH = sz.H
			}
		}
		totalH += rowH
	}
	totalH += g.SpacingY * (len(rows) - 1)
	totalW := g.SpacingX * (g.Cols - 1)
	for _, w := range colWidths {
		totalW += w
	}
	return render.Size{W: totalW + pad.Left + pad.Right, H: totalH + pad.Top + pad.Bottom}
}

// MinSize aggregates cell minimums the same way Measure aggregates natural
// sizes and Arrange reserves slots: a column's floor is the widest Min.W among
// its cells, a row's floor is the tallest Min.H among its, and both spacing
// totals count every slot (Cols-1 gutters, rows-1 gaps) whether or not the cell
// at that position is populated — so MinSize never exceeds Measure.
func (g *GridLayout) MinSize(children []core.Widget) render.Size {
	if g.MinColumn > 0 {
		return g.autoMinSize(children)
	}
	rows := g.activeRows(children)
	if len(rows) == 0 {
		return render.Size{}
	}
	pad := g.Padding()
	colMins := make([]int, g.Cols)
	totalH := 0
	for _, row := range rows {
		var rowMin int
		for c, child := range row {
			if child == nil {
				continue
			}
			mn := child.Base().Hints.Min
			if mn.W > colMins[c] {
				colMins[c] = mn.W
			}
			if mn.H > rowMin {
				rowMin = mn.H
			}
		}
		totalH += rowMin
	}
	totalH += g.SpacingY * (len(rows) - 1)
	totalW := g.SpacingX * (g.Cols - 1)
	for _, w := range colMins {
		totalW += w
	}
	return render.Size{W: totalW + pad.Left + pad.Right, H: totalH + pad.Top + pad.Bottom}
}

// Arrange lays out a fixed-mode grid: it reserves a gutter for every column
// slot and a gap for every row (colSpacingTotal / rowSpacingTotal), so a
// sparse row whose missing cell sits between populated columns still leaves
// that gutter and keeps the remaining cells aligned to the same x positions as
// the other rows — the rule Measure and MinSize follow.
func (g *GridLayout) Arrange(children []core.Widget, area render.Rect) {
	if g.MinColumn > 0 {
		g.autoArrange(children, area)
		return
	}
	rows := g.activeRows(children)
	if len(rows) == 0 {
		return
	}

	pad := g.Padding()
	innerX := area.X + pad.Left
	innerY := area.Y + pad.Top
	innerW := max(0, area.W-pad.Left-pad.Right)
	innerH := max(0, area.H-pad.Top-pad.Bottom)

	rowCount := len(rows)
	rowHeights := make([]int, rowCount)
	rowStretch := make([]int, rowCount)
	rowMins := make([]int, rowCount)
	rowMaxes := make([]int, rowCount)
	colWidths := make([]int, g.Cols)
	colStretch := make([]int, g.Cols)
	colMins := make([]int, g.Cols)
	colMaxes := make([]int, g.Cols)
	naturalHSum := 0
	stretchVSum := 0
	for r, row := range rows {
		var maxH, maxStretchV, rowMin, rowMax int
		for c, child := range row {
			if child == nil {
				continue
			}
			sz := child.Measure(render.Constraints{MaxW: innerW, MaxH: innerH})
			if sz.H > maxH {
				maxH = sz.H
			}
			if sz.W > colWidths[c] {
				colWidths[c] = sz.W
			}
			hints := child.Base().Hints
			if hints.StretchV > maxStretchV {
				maxStretchV = hints.StretchV
			}
			if hints.StretchH > colStretch[c] {
				colStretch[c] = hints.StretchH
			}
			if hints.Min.W > colMins[c] {
				colMins[c] = hints.Min.W
			}
			if hints.Min.H > rowMin {
				rowMin = hints.Min.H
			}
			// A column's/row's max is the narrowest/shortest nonzero cell
			// max among its cells (0 == unbounded) — every cell sharing
			// that column or row must still fit within its own ceiling.
			if hints.Max.W > 0 && (colMaxes[c] == 0 || hints.Max.W < colMaxes[c]) {
				colMaxes[c] = hints.Max.W
			}
			if hints.Max.H > 0 && (rowMax == 0 || hints.Max.H < rowMax) {
				rowMax = hints.Max.H
			}
		}
		rowHeights[r] = maxH
		rowStretch[r] = maxStretchV
		rowMins[r] = rowMin
		rowMaxes[r] = rowMax
		naturalHSum += maxH
		stretchVSum += maxStretchV
	}

	// Row-axis (vertical) distribution, through the same slot helpers
	// VerticalLayout uses: stretch shares clamp to each row's max, shrink
	// takes only from stretch rows and floors at each row's min.
	rowSpacingTotal := g.SpacingY * (rowCount - 1)
	leftoverV := innerH - naturalHSum - rowSpacingTotal
	rowSlots := make([]slot, rowCount)
	for r := range rows {
		rowSlots[r] = slot{natural: rowHeights[r], min: rowMins[r], max: rowMaxes[r], stretch: rowStretch[r]}
	}
	switch {
	case leftoverV > 0 && stretchVSum > 0:
		distributeStretch(rowHeights, rowSlots, leftoverV, stretchVSum)
	case leftoverV < 0:
		shrinkProportional(rowHeights, rowSlots, -leftoverV)
	}

	// Column-axis (horizontal) distribution — the spacing total above already
	// counts every column slot; see the doc comment.
	colSpacingTotal := g.SpacingX * (g.Cols - 1)
	naturalWSum := 0
	stretchHSum := 0
	for c, w := range colWidths {
		naturalWSum += w
		stretchHSum += colStretch[c]
	}
	leftoverH := innerW - naturalWSum - colSpacingTotal
	colSlots := make([]slot, g.Cols)
	for c := 0; c < g.Cols; c++ {
		colSlots[c] = slot{natural: colWidths[c], min: colMins[c], max: colMaxes[c], stretch: colStretch[c]}
	}
	switch {
	case leftoverH > 0 && stretchHSum > 0:
		distributeStretch(colWidths, colSlots, leftoverH, stretchHSum)
	case leftoverH < 0:
		shrinkProportional(colWidths, colSlots, -leftoverH)
	}

	// Place each cell at its column's x and row's y — populated cells in
	// the same column share one x, so the grid actually reads as a grid.
	colX := make([]int, g.Cols)
	x := innerX
	for c, w := range colWidths {
		colX[c] = x
		x += w + g.SpacingX
	}
	y := innerY
	for r, row := range rows {
		for c, child := range row {
			if child == nil {
				continue
			}
			child.Layout(render.Rect{X: colX[c], Y: y, W: colWidths[c], H: rowHeights[r]})
		}
		y += rowHeights[r] + g.SpacingY
	}
}

// gridItem is one placed item of the auto-fit flow: the widget, its start
// track and its effective span.
type gridItem struct {
	w     core.Widget
	start int
	span  int
}

// autoItems returns the visible cells then the visible children, the flow
// order: a hidden cell (SetVisible(false)) contributes no size and takes no
// track, exactly as in fixed mode.
func (g *GridLayout) autoItems(children []core.Widget) []core.Widget {
	out := make([]core.Widget, 0, len(g.cells)+len(children))
	for _, c := range g.cells {
		if c != nil && c.Base().IsVisible() {
			out = append(out, c)
		}
	}
	for _, c := range children {
		if c != nil && c.Base().IsVisible() {
			out = append(out, c)
		}
	}
	return out
}

// autoCols resolves the column count for an inner width.
func (g *GridLayout) autoCols(innerW int) int {
	if innerW <= 0 {
		return 1
	}
	return max(1, (innerW+g.SpacingX)/(g.MinColumn+g.SpacingX))
}

// autoFlow packs items row-major into rows of cols tracks. Every pass shares
// it so Measure, MinSize and Arrange cannot drift.
func autoFlow(items []core.Widget, cols int) [][]gridItem {
	var rows [][]gridItem
	var cur []gridItem
	pos := 0
	for _, it := range items {
		span := it.Base().Hints.Span
		switch {
		case span == 0:
			span = 1
		case span == core.SpanFull || span > cols:
			span = cols
		case span < 0:
			span = 1
		}
		if pos+span > cols && pos > 0 {
			rows = append(rows, cur)
			cur, pos = nil, 0
		}
		cur = append(cur, gridItem{w: it, start: pos, span: span})
		pos += span
		if pos >= cols {
			rows = append(rows, cur)
			cur, pos = nil, 0
		}
	}
	if len(cur) > 0 {
		rows = append(rows, cur)
	}
	return rows
}

// autoTracks returns the track widths and x offsets (relative to the inner
// left edge); the widths fill innerW exactly.
func (g *GridLayout) autoTracks(cols, innerW int) (w, x []int) {
	avail := max(0, innerW-(cols-1)*g.SpacingX)
	base, rem := avail/cols, avail%cols
	w = make([]int, cols)
	x = make([]int, cols)
	px := 0
	for i := range w {
		w[i] = base
		if i < rem {
			w[i]++
		}
		x[i] = px
		px += w[i] + g.SpacingX
	}
	return w, x
}

func (g *GridLayout) spanWidth(tw []int, it gridItem) int {
	s := (it.span - 1) * g.SpacingX
	for i := it.start; i < it.start+it.span; i++ {
		s += tw[i]
	}
	return s
}

func (g *GridLayout) autoMeasure(children []core.Widget, c render.Constraints) render.Size {
	items := g.autoItems(children)
	if len(items) == 0 {
		return render.Size{}
	}
	pad := g.Padding()
	padW, padH := pad.Left+pad.Right, pad.Top+pad.Bottom
	maxH := 0
	if c.MaxH > 0 {
		maxH = max(1, c.MaxH-padH)
	}
	var cols, innerW int
	outW := c.MaxW
	if c.MaxW > 0 {
		innerW = max(0, c.MaxW-padW)
		cols = g.autoCols(innerW)
	} else {
		cols = 1
		innerW = g.MinColumn
		for _, it := range items {
			if w := it.Measure(render.Constraints{MaxH: maxH}).W; w > innerW {
				innerW = w
			}
		}
		outW = innerW + padW
	}
	g.lastCols = cols
	tw, _ := g.autoTracks(cols, innerW)
	rows := autoFlow(items, cols)
	total := g.SpacingY * (len(rows) - 1)
	for _, row := range rows {
		rh := 0
		for _, it := range row {
			sz := it.w.Measure(render.Constraints{MaxW: g.spanWidth(tw, it), MaxH: maxH})
			rh = max(rh, sz.H)
		}
		total += rh
	}
	return render.Size{W: outW, H: total + padH}
}

func (g *GridLayout) autoMinSize(children []core.Widget) render.Size {
	items := g.autoItems(children)
	if len(items) == 0 {
		return render.Size{}
	}
	pad := g.Padding()
	w := g.MinColumn
	for _, it := range items {
		w = max(w, it.Base().Hints.Min.W)
	}
	rows := autoFlow(items, g.Columns())
	h := g.SpacingY * (len(rows) - 1)
	for _, row := range rows {
		rm := 0
		for _, it := range row {
			rm = max(rm, it.w.Base().Hints.Min.H)
		}
		h += rm
	}
	return render.Size{W: w + pad.Left + pad.Right, H: h + pad.Top + pad.Bottom}
}

func (g *GridLayout) autoArrange(children []core.Widget, area render.Rect) {
	items := g.autoItems(children)
	if len(items) == 0 {
		return
	}
	pad := g.Padding()
	innerX := area.X + pad.Left
	innerY := area.Y + pad.Top
	innerW := max(0, area.W-pad.Left-pad.Right)
	innerH := max(0, area.H-pad.Top-pad.Bottom)

	cols := g.autoCols(innerW)
	g.lastCols = cols
	tw, tx := g.autoTracks(cols, innerW)
	rows := autoFlow(items, cols)

	heights := make([]int, len(rows))
	slots := make([]slot, len(rows))
	natural, stretchSum := 0, 0
	for r, row := range rows {
		var sl slot
		for _, it := range row {
			sz := it.w.Measure(render.Constraints{MaxW: g.spanWidth(tw, it), MaxH: innerH})
			sl.natural = max(sl.natural, sz.H)
			h := it.w.Base().Hints
			sl.stretch = max(sl.stretch, h.StretchV)
			sl.min = max(sl.min, h.Min.H)
			if h.Max.H > 0 && (sl.max == 0 || h.Max.H < sl.max) {
				sl.max = h.Max.H
			}
		}
		slots[r] = sl
		heights[r] = sl.natural
		natural += sl.natural
		stretchSum += sl.stretch
	}
	leftover := innerH - natural - g.SpacingY*(len(rows)-1)
	switch {
	case leftover > 0 && stretchSum > 0:
		distributeStretch(heights, slots, leftover, stretchSum)
	case leftover < 0:
		shrinkProportional(heights, slots, -leftover)
	}

	y := innerY
	for r, row := range rows {
		for _, it := range row {
			it.w.Layout(render.Rect{X: innerX + tx[it.start], Y: y, W: g.spanWidth(tw, it), H: heights[r]})
		}
		y += heights[r] + g.SpacingY
	}
}
