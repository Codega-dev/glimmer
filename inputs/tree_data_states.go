package inputs

import (
	"image"
	"image/color"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// maxDataSkeletonRows caps the placeholder rows a waiting Tree paints for
// the first answer: enough to read as rows, never the whole body.
const maxDataSkeletonRows = 5

// waitingSkeletonRows reports whether the Tree should paint skeleton rows
// for its first answer instead of rows: a source is bound, the root page
// has not answered yet, and no data has ever arrived. A reload keeps the
// held rows (see applyReload / reconcileReload), so it never qualifies.
func (tt *Tree) waitingSkeletonRows() bool {
	if tt.source == nil {
		return false
	}
	if st, _ := tt.fetch.Get(); st != data.StateWaiting {
		return false
	}
	kids, ok := tt.srcKids[""]
	return ok && len(kids.order) == 0 && !kids.exhausted
}

// skeletonBarColor is the tone and motion of the Skeleton widget applied
// to one bar: the OnSurface base pulsing with the Skeleton widget's
// 60-tick pulse. The Skeleton opacity band (0.24..0.36) is tuned for a
// small placeholder on a surface; a Tree waiting row fills a column, so
// the bar pulses at a stronger opacity that still reads as a
// placeholder against the body fill while the data-state check's
// contrast floor (3:1 against white) holds at every tick.
func skeletonBarColor(tok theme.Tokens, tick int) color.RGBA {
	phase := float64(tick%60) / 60.0
	t := phase * 2
	if t > 1 {
		t = 2 - t
	}
	_ = tok
	op := 0.55 + 0.10*t
	return render.WithOpacity(skeletonBase(tok), op)
}

// skeletonBarHeight is the bar height inside one waiting row: the row
// height minus the cell padding, so the bar fills most of the row and the
// waiting picture covers a substantial area of the body.
func (tt *Tree) skeletonBarHeight(rowH int) int {
	h := rowH - tt.cellPad()
	if h < 1 {
		h = 1
	}
	return h
}

// drawDataSkeletonRows fills the body viewport with up to
// maxDataSkeletonRows placeholder rows, one bar per visible column, in the
// Skeleton widget's tone and motion. The bars are clipped by the body clip
// the rows paint into; nothing else moves when the rows arrive.
func (tt *Tree) drawDataSkeletonRows(rowsTarget canvas.Surface, ds treeDrawState, bodyTop int) {
	body := tt.bodyViewport()
	if body.H <= 0 || body.W <= 0 {
		return
	}
	rowH := tt.textLineH() + tt.rowPadPx()
	if rowH < 1 {
		return
	}
	count := body.H / rowH
	if count > maxDataSkeletonRows {
		count = maxDataSkeletonRows
	}
	if count < 1 {
		count = 1
	}
	tok := ds.tok
	// The bar takes most of the row height (the text line plus the row's
	// padding on one side), so five bars cover a substantial area of the
	// body — the waiting picture must differ from empty by more than a
	// single bar. The Skeleton tone still marks them as placeholders.
	barH := rowH - tt.cellPad()
	if barH < 1 {
		barH = 1
	}
	barY := bodyTop + (rowH-barH)/2
	// The first column reserves the caret / selection lead a real row would
	// hold, so the bars land where the row's text would.
	lead := 0
	if !tt.SuppressHierarchy && !tt.SuppressCaret && tt.hasAnyVisibleCaret() {
		lead = tt.caretSlotW()
	}
	if tt.selectionSlot() {
		lead += tt.selCbW
		if lead == 0 {
			lead = tt.cellPad()
		}
	}
	pad := tt.cellPad()
	widths := ds.widths
	for row := 0; row < count; row++ {
		y := barY + row*rowH
		if y+barH > bodyTop+body.H {
			break
		}
		col := 0
		for col < len(widths) {
			x := ds.b.X + tt.columnLeftW(widths, col)
			w := widths[col]
			if col == 0 {
				x += lead
				w -= lead
			}
			w -= 2 * pad
			if w > 0 {
				// Keep the bar clearly shorter than the column it sits
				// in, so it reads as a placeholder, not a filled cell.
				// The cap is wide enough that five bars clear the
				// data-state check's substantial-area floor.
				if w > 200 {
					w = 200
				}
				rowsTarget.FillRect(image.Rect(x+pad, y, x+pad+w, y+barH),
					skeletonBarColor(tok, tt.dataTick+row+12))
			}
			col++
		}
	}
}

// failedPageOffsets returns, in order, the page offsets of kids that have
// failed and not yet been retried, keeping the loaded rows.
func (tt *Tree) failedPageOffsets(kids *windowedKids) []int {
	if kids == nil {
		return nil
	}
	offs := make([]int, 0, len(kids.failed))
	for off := range kids.failed {
		offs = append(offs, off)
	}
	for i := 1; i < len(offs); i++ {
		for j := i; j > 0 && offs[j] < offs[j-1]; j-- {
			offs[j], offs[j-1] = offs[j-1], offs[j]
		}
	}
	return offs
}

// dataErrorShown reports whether the failed-page row should be painted: a
// source is bound and the root page has failed (its error stands in place
// of the rows), or a later page of some level has failed (the row stands
// after the loaded rows of that level).
func (tt *Tree) dataErrorShown() bool {
	if tt.source == nil {
		return false
	}
	if st, _ := tt.fetch.Get(); st == data.StateFailed {
		return true
	}
	for _, kids := range tt.srcKids {
		if len(kids.failed) > 0 && len(kids.order) > 0 {
			return true
		}
	}
	return false
}

// dataErrorText is the line the failed-page row paints.
func (tt *Tree) dataErrorText() string {
	return "Could not load rows."
}

// dataErrorFor builds or refreshes the owned failed-page row's widgets:
// the message label and the "Try again" button. The button's tooltip
// carries the error's text on hover; the button calls RetryFailedPages.
func (tt *Tree) dataErrorFor() (*Label, *Button) {
	if tt.dataErrLabel == nil {
		tt.dataErrLabel = NewLabel(tt.ID()+"-data-error", tt.dataErrorText())
		tt.dataErrLabel.Typography = theme.UITextStyleBody
		tt.dataErrLabel.TextColor = theme.TokenColor(theme.ColorError)
		tt.dataErrLabel.SetParent(tt)
	}
	tt.dataErrLabel.SetText(tt.dataErrorText())
	if tt.dataErrBtn == nil {
		tt.dataErrBtn = NewButton(tt.ID()+"-data-retry", "Try again")
		tt.dataErrBtn.SetParent(tt)
		tt.dataErrBtn.SubscribeClicked(func() { tt.RetryFailedPages() })
	}
	if _, err := tt.fetch.Get(); err != nil {
		tt.dataErrBtn.SetTooltip(err.Error())
	} else {
		tt.dataErrBtn.SetTooltip("")
	}
	return tt.dataErrLabel, tt.dataErrBtn
}

// RetryFailedPages asks the source for every failed page again, clearing
// the failed marks so requestPage will fetch them. A root first-page
// failure retries the root page; a later page failure retries that page
// while keeping the rows already loaded.
func (tt *Tree) RetryFailedPages() {
	if tt.source == nil {
		return
	}
	// Collect first: requestPage may answer synchronously and refresh.
	type target struct {
		kids *windowedKids
		offs []int
	}
	var targets []target
	for _, kids := range tt.srcKids {
		if offs := tt.failedPageOffsets(kids); len(offs) > 0 {
			targets = append(targets, target{kids: kids, offs: offs})
		}
	}
	for _, tg := range targets {
		for _, off := range tg.offs {
			delete(tg.kids.failed, off)
		}
		for _, off := range tg.offs {
			tt.requestPage(tg.kids, off)
		}
	}
	tt.refresh()
	tt.Repaint()
}

// dataErrorRect places the failed-page row in the body viewport: one row
// high, spanning the body width. When the body already holds loaded rows
// the row stands after the last one; when nothing has loaded it stands at
// the top of the body.
func (tt *Tree) dataErrorRect() render.Rect {
	body := tt.bodyViewport()
	h := tt.textLineH() + tt.rowPadPx()
	if h < 1 {
		h = 1
	}
	y := body.Y
	if len(tt.visible) > 0 {
		y = body.Y + tt.rowYOf(len(tt.visible)-1) + tt.rowHOf(len(tt.visible)-1)
	}
	if y+h > body.Bottom() {
		y = body.Bottom() - h
		if y < body.Y {
			y = body.Y
		}
	}
	return render.Rect{X: body.X, Y: y, W: body.W, H: h}
}

// layoutDataError lays out the failed-page row's widgets in its rect.
func (tt *Tree) layoutDataError() {
	if !tt.dataErrorShown() {
		return
	}
	label, btn := tt.dataErrorFor()
	rect := tt.dataErrorRect()
	pad := tt.cellPad()
	labelW := label.Measure(render.Constraints{MaxW: rect.W - 2*pad}).W
	btnW := btn.Measure(render.Constraints{MaxW: rect.W - 2*pad}).W
	x := rect.X + pad
	label.Layout(render.Rect{X: x, Y: rect.Y, W: labelW, H: rect.H})
	btn.Layout(render.Rect{X: x + labelW + pad, Y: rect.Y, W: btnW, H: rect.H})
}

// drawDataError paints the failed-page row: the message and the "Try
// again" button, in the body viewport.
func (tt *Tree) drawDataError(rowsTarget canvas.Surface) {
	if !tt.dataErrorShown() {
		return
	}
	tt.layoutDataError()
	label, btn := tt.dataErrLabel, tt.dataErrBtn
	if label != nil {
		label.Draw(rowsTarget)
	}
	if btn != nil {
		btn.Draw(rowsTarget)
	}
}

// advanceDataTick advances the waiting shimmer while the first answer is
// still outstanding, so the bars pulse like Skeleton widgets.
func (tt *Tree) advanceDataTick() {
	if tt.waitingSkeletonRows() {
		tt.dataTick++
	}
}
