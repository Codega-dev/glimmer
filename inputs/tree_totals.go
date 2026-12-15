package inputs

import (
	"image"
	"image/color"
	"math"
	"strconv"
	"strings"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// Totals row — a band under the body whose cells reduce each column.
//
// With Tree.ShowTotals on and at least one TreeColumn.Aggregate set, the
// Tree reserves one row-tall band directly under the scrolling body, above
// the pagination band (which sits above the insert-draft band). Each
// aggregated column's cell shows its reduction; the first column without an
// Aggregate carries Tree.TotalsLabel.
//
// Which rows count: the top-level rows (the root's children, so a parent's
// children are never counted twice) that the table lists under its current
// rules. A row a filter drops, a context row ancestor-keeping lists only for
// a matching descendant, a row RowVisible hides, subheaders, separators,
// loading skeletons and the insert draft never count.
//
// Where the numbers come from — never a partial set:
//
//  1. A static Tree reduces the rows it lists.
//  2. A source-backed Tree whose source is an AggregatingSource that accepts
//     every aggregated column, while nothing filters in memory, asks the
//     source (delegated): the source reduces every row it serves under the
//     rules it accepted. Results are cached per request and asked again when
//     the delegated rules change or the source publishes a change.
//  3. Any other source-backed Tree loads its complete root level
//     (requestRemaining) and reduces once it holds every row; until then each
//     aggregated cell shows a placeholder, never a number.
//
// **invariant:** a totals value is reduced from, or delegated over, the
// complete listed set; a source-backed root level the Tree does not fully
// hold shows the placeholder.
// **invariant:** the totals cells are display-only: they are not in
// Children, so the dispatcher never routes to them, and AllChildren returns
// them.

// ColumnAggregate names the reduction a column's totals cell shows.
//
// Sum, Average, Min and Max read each counted row's CellRawValue, coerce it
// to a number the way sorting does (sortFloat: Go numbers and numeric
// strings) and skip values that are not numeric. Count counts the non-empty
// values. Average, Min and Max of no numeric values show empty.
type ColumnAggregate int

const (
	AggregateNone    ColumnAggregate = iota // no totals value (the zero value)
	AggregateSum                            // sum of the numeric values
	AggregateCount                          // number of non-empty values
	AggregateAverage                        // mean of the numeric values; empty when there are none
	AggregateMin                            // smallest numeric value; empty when there are none
	AggregateMax                            // largest numeric value; empty when there are none
)

// columnAggregateOptions lists ColumnAggregate for tooling (a property panel
// picker, the screenshot sweep), in declaration order.
var columnAggregateOptions = []catalog.FieldOption{
	{Value: AggregateNone, Label: "None"},
	{Value: AggregateSum, Label: "Sum"},
	{Value: AggregateCount, Label: "Count"},
	{Value: AggregateAverage, Label: "Average"},
	{Value: AggregateMin, Label: "Min"},
	{Value: AggregateMax, Label: "Max"},
}

// totalsSkeletonUnits is the placeholder bar's width, as a spacing multiple,
// that an aggregated cell shows while its value is not known yet.
const totalsSkeletonUnits = 12

// totalsState is the totals row's bookkeeping.
type totalsState struct {
	// In-memory reduction (static trees, and sources reduced over the
	// complete root level). memGen / memSig are the cell-order generation and
	// the aggregated-column signature memVals were reduced under; memOK is
	// false until the first reduction and after staleTotals. memReady
	// reports whether the rows were complete (false = placeholder).
	memVals  map[int]string
	memReady bool
	memOK    bool
	memGen   uint64
	memSig   string

	// rows / rowsComplete are the root level's listed rows, captured by the
	// source flatten (captureTotalsRows) while the totals reduce in memory;
	// rowsComplete is false while the Tree does not hold the whole level.
	rows         []*TreeNode
	rowsComplete bool

	// Delegated reduction (AggregatingSource). gen is bumped by every source
	// change so the next refresh asks again; reqKey identifies the last
	// request (rules, gen, aggregated columns) and drops stale answers;
	// srcVals / srcKnown hold the answers by column.
	gen      uint64
	reqKey   string
	srcVals  map[int]string
	srcKnown map[int]bool

	// cells holds one bold Label per aggregated column, label the caption in
	// the first non-aggregated column; tone is the text tone they were last
	// styled in (toneSet false before the first).
	cells   map[int]*Label
	label   *Label
	tone    color.RGBA
	toneSet bool
}

// totalsActive reports whether the totals band is shown: ShowTotals is on
// and some column aggregates.
func (tt *Tree) totalsActive() bool {
	if !tt.ShowTotals {
		return false
	}
	for _, c := range tt.columns {
		if c.Aggregate != AggregateNone {
			return true
		}
	}
	return false
}

// aggregatedCols lists the columns with an Aggregate, in column order.
func (tt *Tree) aggregatedCols() []int {
	var out []int
	for i, c := range tt.columns {
		if c.Aggregate != AggregateNone {
			out = append(out, i)
		}
	}
	return out
}

// aggregateSignature encodes the aggregated columns and their reductions,
// so a change of either invalidates the cached values.
func (tt *Tree) aggregateSignature() string {
	var b strings.Builder
	for i, c := range tt.columns {
		if c.Aggregate == AggregateNone {
			continue
		}
		b.WriteString(strconv.Itoa(i))
		b.WriteByte(':')
		b.WriteString(strconv.Itoa(int(c.Aggregate)))
		b.WriteByte(';')
	}
	return b.String()
}

// totalsH is the totals band's height: one single-line row while
// totalsActive, else 0.
func (tt *Tree) totalsH() int {
	if !tt.totalsActive() {
		return 0
	}
	return tt.rowH()
}

// totalsRect is the totals band: full width, directly under the body and
// above the pagination band (which sits above the insert-draft band), or
// the zero rect while the band is not shown.
func (tt *Tree) totalsRect() render.Rect {
	th := tt.totalsH()
	if th == 0 {
		return render.Rect{}
	}
	b := tt.Bounds()
	return render.Rect{X: b.X, Y: b.Bottom() - tt.footerH() - tt.paginationH() - th, W: b.W, H: th}
}

// totalsColumnRect is the rect column col occupies in the totals band: the
// body's column geometry (columnRectInRow — frozen columns and the
// horizontal scroll offset included) at the band's Y.
func (tt *Tree) totalsColumnRect(col int) render.Rect {
	band := tt.totalsRect()
	widths := tt.columnWidths()
	w := 0
	if col >= 0 && col < len(widths) {
		w = widths[col]
	}
	return render.Rect{X: tt.columnLeftW(widths, col), Y: band.Y, W: w, H: band.H}
}

// totalsLabelCol is the column the TotalsLabel caption sits in: the first
// column without an Aggregate that takes width, or -1 when TotalsLabel is
// empty or every column aggregates.
func (tt *Tree) totalsLabelCol() int {
	if tt.TotalsLabel == "" {
		return -1
	}
	for i, c := range tt.columns {
		if c.Aggregate == AggregateNone && !tt.actionColumnFloats(i) {
			return i
		}
	}
	return -1
}

// staleTotals drops the in-memory totals so the next layout reduces again.
// Called where a counted value can change without a reflatten (a cell edit
// committed in place, a source update).
func (tt *Tree) staleTotals() {
	tt.totals.memOK = false
}

// totalsRows returns the rows the totals reduce and whether they are the
// complete listed set. A static Tree lists every row it holds; a source-backed
// Tree's rows come from the root flatten (captureTotalsRows).
func (tt *Tree) totalsRows() ([]*TreeNode, bool) {
	if tt.source != nil {
		return tt.totals.rows, tt.totals.rowsComplete
	}
	if tt.root == nil {
		return nil, true
	}
	listed := make(map[*TreeNode]bool, len(tt.visible))
	for _, n := range tt.visible {
		listed[n] = true
	}
	var rows []*TreeNode
	for _, n := range tt.root.Children {
		if n == nil || !listed[n] || n.IsSubheader || n.IsSeparator {
			continue
		}
		// A context row lists only for a matching descendant.
		if tt.filterMatch != nil && !tt.filterMatch[n].self {
			continue
		}
		rows = append(rows, n)
	}
	return rows, true
}

// captureTotalsRows records the root level's listed rows for an in-memory
// reduction: listed is the level's slot order after the in-memory rules,
// before footer paging windows it. Nothing is kept while the Tree does not
// hold the whole level, so a reduction never sees a partial set.
func (tt *Tree) captureTotalsRows(kids *windowedKids, listed []int) {
	tt.totals.rows = tt.totals.rows[:0]
	tt.totals.rowsComplete = tt.levelComplete(kids)
	if !tt.totals.rowsComplete {
		return
	}
	for _, i := range listed {
		n, sentinel := tt.nodeFor(kids, i)
		if sentinel || n == nil || n.IsSubheader || n.IsSeparator || !tt.rowShown(n) {
			continue
		}
		tt.totals.rows = append(tt.totals.rows, n)
	}
}

// ensureTotals brings the in-memory totals up to date: it reduces again when
// the listed rows, the cells or the aggregated columns changed since the last
// reduction. Delegated totals arrive through the source's callbacks instead.
func (tt *Tree) ensureTotals() {
	if !tt.totalsActive() || tt.totalsDelegated() {
		return
	}
	sig := tt.aggregateSignature()
	if tt.totals.memOK && tt.totals.memGen == tt.cellOrderGen && tt.totals.memSig == sig {
		return
	}
	rows, complete := tt.totalsRows()
	tt.totals.memOK, tt.totals.memGen, tt.totals.memSig = true, tt.cellOrderGen, sig
	tt.totals.memReady = complete
	tt.totals.memVals = map[int]string{}
	if !complete {
		return
	}
	for _, col := range tt.aggregatedCols() {
		tt.totals.memVals[col] = tt.reduceColumn(rows, col, tt.columns[col].Aggregate)
	}
}

// requestTotals asks as for every aggregated column's value, once per
// (delegated rules, source change, aggregated columns): an unchanged request
// key keeps the cached answers, so a refresh never re-queries by itself. An
// answer to an older request is dropped; a failed one shows empty.
func (tt *Tree) requestTotals(as AggregatingSource) {
	key := tt.srcQuery.rulesKey + "\x00" + strconv.FormatUint(tt.totals.gen, 10) + "\x00" + tt.aggregateSignature()
	if key == tt.totals.reqKey {
		return
	}
	tt.totals.reqKey = key
	tt.totals.srcVals = map[int]string{}
	tt.totals.srcKnown = map[int]bool{}
	for _, col := range tt.aggregatedCols() {
		col, agg := col, tt.columns[col].Aggregate
		as.Aggregate(col, agg, func(v any, err error) {
			if tt.totals.reqKey != key {
				return
			}
			tt.totals.srcKnown[col] = true
			if err != nil {
				tt.totals.srcVals[col] = ""
			} else {
				tt.totals.srcVals[col] = tt.formatAggregate(col, agg, v)
			}
			tt.Repaint()
		})
	}
}

// totalsSourceChanged marks the totals stale after the source published a
// change: the in-memory values reduce again, and delegated values are asked
// for again — call it before applying the change, then requestTotalsAgain
// after, so a reload that refreshes synchronously asks only once.
func (tt *Tree) totalsSourceChanged() {
	tt.totals.gen++
	tt.staleTotals()
}

// requestTotalsAgain re-issues the delegated request after a source change
// (a no-op when the refresh the change caused already did, or when the
// totals are not delegated).
func (tt *Tree) requestTotalsAgain() {
	if !tt.totalsDelegated() {
		return
	}
	if as, ok := tt.source.(AggregatingSource); ok {
		tt.requestTotals(as)
	}
}

// resetTotalsSource forgets everything the totals learned from the previous
// source: a new source is asked afresh and its root captured anew.
func (tt *Tree) resetTotalsSource() {
	tt.totals.gen = 0
	tt.totals.reqKey = ""
	tt.totals.srcVals, tt.totals.srcKnown = nil, nil
	tt.totals.rows, tt.totals.rowsComplete = nil, false
	tt.staleTotals()
}

// syncTotalsMode refreshes a source-backed Tree whose totals were switched on
// (ShowTotals, or a column's Aggregate) since its last refresh, so the next
// frame decides delegation and starts loading the root rather than showing
// the placeholder forever. Called from Layout.
func (tt *Tree) syncTotalsMode() {
	if tt.source == nil || !tt.totalsActive() {
		return
	}
	if !tt.srcQuery.totalsDelegated && !tt.srcQuery.totalsLoad {
		tt.refresh()
	}
}

// totalsDelegated reports whether an AggregatingSource reduces the totals.
func (tt *Tree) totalsDelegated() bool {
	return tt.source != nil && tt.srcQuery.totalsDelegated
}

// totalValue returns the formatted totals value of col and whether it is
// known; an unknown value draws the placeholder.
func (tt *Tree) totalValue(col int) (string, bool) {
	if col < 0 || col >= len(tt.columns) || tt.columns[col].Aggregate == AggregateNone {
		return "", false
	}
	if tt.totalsDelegated() {
		return tt.totals.srcVals[col], tt.totals.srcKnown[col]
	}
	tt.ensureTotals()
	if !tt.totals.memReady {
		return "", false
	}
	return tt.totals.memVals[col], true
}

// reduceColumn reduces col over rows with agg and formats the result. Sum,
// Average, Min and Max skip values sortFloat does not read as numbers; Count
// counts the non-empty values.
func (tt *Tree) reduceColumn(rows []*TreeNode, col int, agg ColumnAggregate) string {
	if agg == AggregateCount {
		n := 0
		for _, r := range rows {
			if strings.TrimSpace(cellValueString(tt.CellRawValue(r, col))) != "" {
				n++
			}
		}
		return strconv.Itoa(n)
	}
	var sum, lo, hi float64
	n, dec := 0, 0
	for _, r := range rows {
		raw := tt.CellRawValue(r, col)
		f, ok := sortFloat(raw)
		if !ok || math.IsNaN(f) || math.IsInf(f, 0) {
			continue
		}
		if d := decimalPlaces(cellValueString(raw)); d > dec {
			dec = d
		}
		if n == 0 || f < lo {
			lo = f
		}
		if n == 0 || f > hi {
			hi = f
		}
		sum += f
		n++
	}
	var v float64
	switch agg {
	case AggregateSum:
		v = sum
	case AggregateAverage, AggregateMin, AggregateMax:
		if n == 0 {
			return ""
		}
		switch agg {
		case AggregateAverage:
			v = sum / float64(n)
			if dec < 2 && !roundsExactly(v, dec) {
				dec = 2
			}
		case AggregateMin:
			v = lo
		default:
			v = hi
		}
	default:
		return ""
	}
	return tt.formatColumnText(col, nil, strconv.FormatFloat(v, 'f', dec, 64))
}

// formatAggregate formats a value an AggregatingSource returned for col: a
// string as the source wrote it, a number as an integer when it is integral
// and in its shortest form otherwise; Count stays an integer, the rest then
// pass through the column's formatter. nil formats as empty.
func (tt *Tree) formatAggregate(col int, agg ColumnAggregate, v any) string {
	var text string
	switch t := v.(type) {
	case nil:
		return ""
	case string:
		text = t
	default:
		f, ok := sortFloat(v)
		if !ok {
			text = cellValueString(v)
			break
		}
		if f == math.Trunc(f) && math.Abs(f) < 1e15 {
			text = strconv.FormatInt(int64(f), 10)
		} else {
			text = strconv.FormatFloat(f, 'f', -1, 64)
		}
	}
	if agg == AggregateCount {
		return text
	}
	return tt.formatColumnText(col, nil, text)
}

// decimalPlaces counts the digits after the decimal point of a number's
// display text ("480.00" → 2, "8" → 0), ignoring an exponent.
func decimalPlaces(s string) int {
	s = strings.TrimSpace(s)
	if i := strings.IndexAny(s, "eE"); i >= 0 {
		s = s[:i]
	}
	i := strings.IndexByte(s, '.')
	if i < 0 {
		return 0
	}
	return len(s) - i - 1
}

// roundsExactly reports whether v shows without loss at dec decimal places.
func roundsExactly(v float64, dec int) bool {
	p := math.Pow(10, float64(dec))
	return math.Abs(math.Round(v*p)/p-v) < 1e-9*math.Max(1, math.Abs(v))
}

// totalCellFor returns col's totals Label, building it on first use: bold,
// in the Tree's text tone, ellipsizing. SetParent without AddChild, like
// the Tree's other chrome widgets: the Tree lays it out and draws it.
func (tt *Tree) totalCellFor(col int) *Label {
	if l, ok := tt.totals.cells[col]; ok {
		return l
	}
	if tt.totals.cells == nil {
		tt.totals.cells = map[int]*Label{}
	}
	l := tt.newTotalsLabel(tt.ID() + "-total-" + strconv.Itoa(col))
	tt.totals.cells[col] = l
	return l
}

// totalsLabelFor returns the TotalsLabel caption Label, building it on first
// use with the value cells' look.
func (tt *Tree) totalsLabelFor() *Label {
	if tt.totals.label == nil {
		tt.totals.label = tt.newTotalsLabel(tt.ID() + "-total-label")
	}
	return tt.totals.label
}

// newTotalsLabel builds one totals-row Label.
func (tt *Tree) newTotalsLabel(id string) *Label {
	l := NewLabel(id, "")
	l.Truncate = TruncateEllipsis
	l.Typography = theme.UITextStyleStrong
	tt.restoreTreeTone(l)
	l.SetParent(tt)
	return l
}

// totalsWidgets lists the totals-row Labels the Tree has built, for
// AllChildren.
func (tt *Tree) totalsWidgets() []core.Widget {
	var out []core.Widget
	for i := range tt.columns {
		if l, ok := tt.totals.cells[i]; ok {
			out = append(out, l)
		}
	}
	for i, l := range tt.totals.cells {
		if i >= len(tt.columns) {
			out = append(out, l)
		}
	}
	if tt.totals.label != nil {
		out = append(out, tt.totals.label)
	}
	return out
}

// syncTotalsTone re-applies the Tree's text tone to the totals Labels when it
// changed since they were styled (a theme switch).
func (tt *Tree) syncTotalsTone() {
	var tone color.RGBA
	if st := tt.themedStyle(); st != nil && st.TextColor != nil {
		tone = *st.TextColor
	}
	if tt.totals.toneSet && tt.totals.tone == tone {
		return
	}
	tt.totals.tone, tt.totals.toneSet = tone, true
	for _, w := range tt.totalsWidgets() {
		tt.restoreTreeTone(w.(*Label))
	}
}

// layoutTotals positions the totals band's Labels: each aggregated column's
// value, and the caption in totalsLabelCol, laid out exactly like a body cell
// of a top-level row — inside the cell padding, at its natural width clamped
// to the column, vertically centred and placed by the column's Align.
func (tt *Tree) layoutTotals() {
	if tt.totalsH() == 0 {
		return
	}
	tt.ensureTotals()
	tt.syncTotalsTone()
	for _, col := range tt.aggregatedCols() {
		lbl := tt.totalCellFor(col)
		if tt.actionColumnFloats(col) {
			lbl.Layout(render.Rect{})
			continue
		}
		text, _ := tt.totalValue(col)
		lbl.SetText(text)
		tt.layoutTotalsCell(lbl, col)
	}
	if col := tt.totalsLabelCol(); col >= 0 {
		lbl := tt.totalsLabelFor()
		lbl.SetText(tt.TotalsLabel)
		tt.layoutTotalsCell(lbl, col)
	}
}

// totalsCellInner is the padded content region of col's totals cell: the
// column rect, past column 0's lead for a top-level row, inset by cellPad.
func (tt *Tree) totalsCellInner(col int) render.Rect {
	rect := tt.totalsColumnRect(col)
	if col == 0 {
		lead := tt.col0LeadAt(0, tt.selectionSlot(), !tt.SuppressHierarchy && tt.hasAnyVisibleCaret())
		rect.X += lead
		rect.W -= lead
	}
	pad := tt.cellPad()
	return render.Rect{X: rect.X + pad, Y: rect.Y, W: rect.W - 2*pad, H: rect.H}
}

// layoutTotalsCell lays lbl out in col's totals cell (see layoutTotals).
func (tt *Tree) layoutTotalsCell(lbl *Label, col int) {
	inner := tt.totalsCellInner(col)
	if inner.W <= 0 || inner.H <= 0 {
		lbl.Layout(render.Rect{})
		return
	}
	natural := lbl.Measure(render.Constraints{MaxW: inner.W, MaxH: inner.H})
	h, y := inner.H, inner.Y
	if natural.H > 0 && natural.H < inner.H {
		h = natural.H
		y += (inner.H - natural.H) / 2
	}
	w := natural.W
	if w <= 0 || w > inner.W {
		w = inner.W
	}
	x := inner.X
	switch tt.columns[col].EffectiveAlign() {
	case ColumnAlignCenter:
		x += (inner.W - w) / 2
	case ColumnAlignRight:
		x += inner.W - w
	}
	lbl.Layout(render.Rect{X: x, Y: y, W: w, H: h})
}

// drawTotalsBand paints the totals band over the body's bottom edge: the
// SurfaceLow fill and the 1px OutlineVariant top rule the insert-draft band
// wears, the column dividers when the body shows them, then each aggregated
// column's value — or, while it is not known, a placeholder bar in the
// skeleton-row tone — and the caption. Drawn to the interior surface, not the
// body clip, so it stays pinned while the rows scroll. No-op while hidden.
func (tt *Tree) drawTotalsBand(target canvas.Surface) {
	band := tt.totalsRect()
	if band.W <= 0 || band.H <= 0 {
		return
	}
	// Values may have landed since the last Layout (a page, a delegated
	// answer): place the Labels against them before painting.
	tt.layoutTotals()
	tok := theme.Active().Tokens
	if tok.SurfaceLow.A > 0 {
		target.FillRect(image.Rect(band.X, band.Y, band.Right(), band.Bottom()), tok.SurfaceLow)
	}
	if tok.OutlineVariant.A > 0 {
		target.FillRect(image.Rect(band.X, band.Y, band.Right(), band.Y+1), tok.OutlineVariant)
	}
	widths := tt.columnWidths()
	if tt.ColumnDividers && tt.headerVisible() && tok.OutlineVariant.A > 0 && len(widths) > 1 {
		for i, w := range widths[:len(widths)-1] {
			if tt.columnCollapsed(i) {
				continue
			}
			x := tt.columnLeftW(widths, i) + w
			target.FillRect(image.Rect(x-1, band.Y+1, x, band.Bottom()), tok.OutlineVariant)
		}
	}
	for _, col := range tt.aggregatedCols() {
		if tt.actionColumnFloats(col) {
			continue
		}
		cellTarget, ok := tt.totalsCellTarget(target, widths, col)
		if !ok {
			continue
		}
		if _, known := tt.totalValue(col); known {
			tt.totalCellFor(col).Draw(cellTarget)
			continue
		}
		tt.drawTotalsPlaceholder(cellTarget, tok, col)
	}
	if col := tt.totalsLabelCol(); col >= 0 && tt.totals.label != nil {
		if cellTarget, ok := tt.totalsCellTarget(target, widths, col); ok {
			tt.totals.label.Draw(cellTarget)
		}
	}
}

// totalsCellTarget clips target to col's totals cell; a scrollable column
// also clips at the frozen block's right edge, as the body's cells do.
// ok=false means the cell is hidden (behind the frozen block, or no width).
func (tt *Tree) totalsCellTarget(target canvas.Surface, widths []int, col int) (canvas.Surface, bool) {
	cr := tt.totalsColumnRect(col)
	x0 := cr.X
	if col >= tt.frozenCount() {
		if edge := tt.frozenEdge(widths); x0 < edge {
			x0 = edge
		}
	}
	clip := image.Rect(x0, cr.Y, cr.Right(), cr.Bottom())
	if clip.Empty() {
		return target, false
	}
	return target.SubSurface(clip), true
}

// drawTotalsPlaceholder paints the not-yet-known value of col: a bar one text
// line tall and Space(totalsSkeletonUnits) wide (clamped to the cell), placed
// by the column's Align, in the tone of a loading row (skeletonRowFill).
func (tt *Tree) drawTotalsPlaceholder(target canvas.Surface, tok theme.Tokens, col int) {
	inner := tt.totalsCellInner(col)
	fill := skeletonRowFill(tok)
	if inner.W <= 0 || fill.A == 0 {
		return
	}
	w := tok.Space(totalsSkeletonUnits)
	if w > inner.W {
		w = inner.W
	}
	h := tt.textLineH()
	if h > inner.H {
		h = inner.H
	}
	x := inner.X
	switch tt.columns[col].EffectiveAlign() {
	case ColumnAlignCenter:
		x += (inner.W - w) / 2
	case ColumnAlignRight:
		x += inner.W - w
	}
	y := inner.Y + (inner.H-h)/2
	target.FillRect(image.Rect(x, y, x+w, y+h), fill)
}
