package inputs

import (
	"image"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// comboDropdown is ComboBox's dropdown body: the shared dropdownList
// (scrolling Tree list, scrollbar, row tooltips) plus an optional pinned
// footer action row below the scrolling viewport. It lives in combobox*.go so
// the shared dropdown_list.go — also owned by Menu — stays untouched.
//
// With no footer every method delegates to the dropdownList behavior exactly
// as before; footer geometry, hit testing and painting only apply once
// SetFooterAction has given the combo a label.
type comboDropdown struct {
	*dropdownList
	footer         *Tree
	footerActivate func()
	footerContent  core.Widget
}

// footerRowKey is the single row key of the pinned footer action list.
const footerRowKey = RowKey("footer-action")

var _ core.Scroller = (*comboDropdown)(nil)

func newComboDropdown(id string) *comboDropdown {
	d := &comboDropdown{dropdownList: newDropdownList(id)}
	// Rewire the wheel scroll owner to this wrapper so scrolling clamps
	// against the list viewport (body minus the pinned footer), not the
	// whole body as the base dropdownList assumes.
	d.list.OnWheel = func(ev *core.WheelEvent) {
		d.scrollBy(d.wheel.Take(-ev.DY * float64(d.rowHeight())))
		ev.Handled = true
	}
	return d
}

// setFooter shows, updates or removes the pinned footer action row below the
// scrolling list. An empty label removes it. The footer is a one-row flat List
// configured like the option list, so its label, state layers and theme
// tokens match a list row (the create-new row included) without a second paint
// path to drift.
func (d *comboDropdown) setFooter(label string) {
	if label == "" {
		if d.footer != nil {
			d.RemoveChild(d.footer)
			d.footer = nil
		}
		return
	}
	if d.footer == nil {
		ft := NewList(d.ID() + "_footer")
		ft.OverflowX = OverflowVisible // pinned to Visible: the dropdown owns sideways scrolling too
		ft.OverflowY = OverflowVisible // footer is a one-row list the dropdown positions; it does not scroll itself
		ft.MinimalChrome = true
		ft.flatSurface = true
		ft.CellTruncate = TruncateEllipsis
		ft.SetDense(true)
		ft.Selection = SelectionSingle
		ft.activateOnClick = true
		ft.SubscribeActivated(func(RowActivated) {
			if d.footerActivate != nil {
				d.footerActivate()
			}
		})
		d.AddChild(ft)
		d.footer = ft
	}
	ft := d.footer
	ft.RowPadV = d.list.RowPadV
	wasCursor := ft.firstSelected() >= 0
	ft.SetSource(&SliceSource[Row]{
		Items: []Row{{Key: footerRowKey, Label: label}},
		Key:   func(r Row) RowKey { return r.Key },
		Row:   func(r Row) Row { return r },
	})
	if wasCursor {
		ft.selectIndex(0)
	}
	d.RepaintSelf()
}

// setFooterContent mounts (or replaces, or removes) the pinned footer
// content widget above the footer action row. It is a plain child of the
// body, so the dispatcher's hit test routes clicks into it without
// closing the list.
func (d *comboDropdown) setFooterContent(w core.Widget) {
	if d.footerContent != nil {
		d.RemoveChild(d.footerContent)
		d.footerContent = nil
	}
	if w != nil {
		d.AddChild(w)
		d.footerContent = w
	}
	d.RepaintSelf()
}

// footerContentHeight is the pinned footer content's natural height plus the
// rows' inset around it and a 1px divider above, or 0 when none is set.
func (d *comboDropdown) footerContentHeight() int {
	if d.footerContent == nil {
		return 0
	}
	pad := d.list.cellPad()
	h := d.footerContent.Measure(render.Constraints{MaxW: max(d.Bounds().W-2*pad, 0), MaxH: 1 << 30}).H
	if h <= 0 {
		h = d.rowHeight()
	}
	return h + 2*pad + 1
}

// footerContentWidth is the paper width at which the pinned footer content
// shows whole inside the option rows' inset, or 0 when none is set.
func (d *comboDropdown) footerContentWidth() int {
	if d.footerContent == nil {
		return 0
	}
	return d.footerContent.Measure(render.Constraints{MaxW: 1 << 30, MaxH: 1 << 30}).W + 2*d.list.cellPad()
}

// footerHeight is the pinned footer's height including the 1px divider above
// it, or 0 when no footer action is set.
func (d *comboDropdown) footerHeight() int {
	if d.footer == nil {
		return 0
	}
	return d.rowHeight() + 1
}

// pinnedHeight is the total height of the pinned bands at the bottom: the
// footer content band (above) plus the footer action row (below).
func (d *comboDropdown) pinnedHeight() int {
	return d.footerContentHeight() + d.footerHeight()
}

// listViewportHeight is the height left for the scrolling option list once
// the pinned bands have their bands at the bottom.
func (d *comboDropdown) listViewportHeight() int {
	h := d.Bounds().H - d.pinnedHeight()
	if h < 0 {
		return 0
	}
	return h
}

// footerCursor reports whether the keyboard cursor sits on the pinned footer
// row.
func (d *comboDropdown) footerCursor() bool {
	return d.footer != nil && d.footer.firstSelected() == 0
}

// focusFooter moves the keyboard highlight from the option list to the pinned
// footer row.
func (d *comboDropdown) focusFooter() {
	if d.footer == nil {
		return
	}
	d.list.ClearSelection()
	if d.list.hot != nil {
		d.list.hot = nil
		d.list.RepaintSelf()
	}
	d.footer.selectIndex(0)
}

// clearFooterFocus drops the footer row's keyboard cursor highlight.
func (d *comboDropdown) clearFooterFocus() {
	if d.footer == nil {
		return
	}
	d.footer.ClearSelection()
	if d.footer.hot != nil {
		d.footer.hot = nil
		d.footer.RepaintSelf()
	}
}

// focusListRow moves the keyboard highlight to a visible option row, clearing
// any footer highlight.
func (d *comboDropdown) focusListRow(row int) {
	d.clearFooterFocus()
	d.list.selectIndex(row)
}

// SetRowHeight targets a single-line row height for both the option list and
// the pinned footer row.
func (d *comboDropdown) SetRowHeight(h int) {
	d.dropdownList.SetRowHeight(h)
	if d.footer != nil {
		d.footer.RowPadV = d.list.RowPadV
	}
}

// naturalWidth is the paper width at which every visible row — option rows
// and the pinned footer action — renders without clipping. The pinned footer
// content has its own (footerContentWidth).
func (d *comboDropdown) naturalWidth() int {
	w := d.dropdownList.naturalWidth()
	if d.footer != nil {
		if fw := 2*d.footer.cellPad() + d.footer.measureColumnCellWidth(0); fw > w {
			w = fw
		}
	}
	return w
}

// maxScroll is how far the option list can scroll before its last row reaches
// the bottom of the list viewport (above the pinned footer).
func (d *comboDropdown) maxScroll() int {
	over := d.contentHeight() - d.listViewportHeight()
	if over < 0 {
		return 0
	}
	return over
}

// scrollBy adjusts the scroll offset by dy pixels, clamped to [0, maxScroll].
func (d *comboDropdown) scrollBy(dy int) {
	maxS := d.maxScroll()
	ns := d.scrollY + dy
	if ns < 0 {
		ns = 0
	}
	if ns > maxS {
		ns = maxS
	}
	if ns != d.scrollY {
		d.scrollY = ns
		d.list.ScrollY = ns
		d.RepaintSelf()
	}
}

// ScrollBy implements core.Scroller.
func (d *comboDropdown) ScrollBy(dx, dy int) (restX, restY int) {
	if dx == 0 && dy == 0 {
		return 0, 0
	}
	before := d.scrollY
	d.scrollBy(dy)
	return dx, dy - (d.scrollY - before)
}

// CanScroll implements core.Scroller.
func (d *comboDropdown) CanScroll(_ render.Point, dx, dy int) bool {
	if dy == 0 {
		return false
	}
	return render.ClampInt(d.scrollY+dy, 0, d.maxScroll()) != d.scrollY
}

// scrollToRow nudges the scroll offset so the visible row at index row is fully
// in view within the list viewport above the pinned footer.
func (d *comboDropdown) scrollToRow(row int) {
	if row < 0 {
		return
	}
	top := d.list.rowYOf(row)
	bottom := d.list.rowYOf(row + 1)
	bodyH := d.listViewportHeight()
	switch {
	case top < d.scrollY:
		d.scrollY = top
	case bottom > d.scrollY+bodyH:
		d.scrollY = bottom - bodyH
	}
	if m := d.maxScroll(); d.scrollY > m {
		d.scrollY = m
	}
	if d.scrollY < 0 {
		d.scrollY = 0
	}
	d.list.ScrollY = d.scrollY
}

// Measure reports the natural body size: the scrolling list plus the pinned
// bands, if any.
func (d *comboDropdown) Measure(render.Constraints) render.Size {
	h := d.contentHeight()
	if d.footer != nil || d.footerContent != nil {
		h += d.pinnedHeight()
	}
	return render.Size{H: h}
}

// Layout positions the scrolling list over the body region above the footer
// and the footer in its pinned band at the bottom.
func (d *comboDropdown) Layout(r render.Rect) {
	d.SetBounds(r)
	if m := d.maxScroll(); d.scrollY > m {
		d.scrollY = m
	}
	d.list.ScrollY = d.scrollY
	listH := r.H - d.pinnedHeight()
	if listH < 0 {
		listH = 0
	}
	body := render.Rect{X: r.X, Y: r.Y, W: r.W, H: listH}
	if d.contentHeight() > body.H {
		body.W -= theme.Active().Tokens.ScrollbarGutter(dropdownScrollbarW())
	}
	d.list.Layout(body)
	y := r.Y + listH
	if d.footerContent != nil {
		pad, ch := d.list.cellPad(), d.footerContentHeight()-1
		d.footerContent.Layout(render.Rect{X: r.X + pad, Y: y + 1 + pad, W: max(r.W-2*pad, 0), H: ch - 2*pad})
		y += d.footerContentHeight()
	}
	if d.footer != nil {
		d.footer.Layout(render.Rect{X: r.X, Y: y + 1, W: r.W, H: d.rowHeight()})
	}
}

func (d *comboDropdown) Draw(s canvas.Surface) {
	b := d.Bounds()
	if b.W <= 0 || b.H <= 0 {
		return
	}
	if m := d.maxScroll(); d.scrollY > m {
		d.scrollY = m
	}
	d.list.ScrollY = d.scrollY
	listH := b.H - d.pinnedHeight()
	if listH < 0 {
		listH = 0
	}
	// Clip the List's rows to the scrolling body so scrolled-out rows can't
	// bleed past the paper or under the pinned bands.
	if listH > 0 {
		clip := image.Rect(b.X, b.Y, b.X+b.W, b.Y+listH)
		d.list.Draw(s.SubSurface(clip))
	}
	// Scrollbar, when the content overflows. Reconstruct the enclosing paper
	// (body ± paddingY) so the shared helper places the track over the list
	// viewport, not over the pinned bands.
	contentH := d.contentHeight()
	if contentH > listH {
		paper := render.Rect{X: b.X, Y: b.Y - DropdownPaperPadY(), W: b.W, H: b.H + 2*DropdownPaperPadY()}
		DrawDropdownScrollbar(s, paper, d.scrollY, contentH, listH)
	}
	tok := theme.Active().Tokens
	divider := func(divY int) {
		if tok.OutlineVariant.A > 0 {
			pad := d.list.cellPad()
			s.FillRect(image.Rect(b.X+pad, divY, b.X+b.W-pad, divY+1), tok.OutlineVariant)
		}
	}
	y := b.Y + listH
	if d.footerContent != nil {
		divider(y)
		d.footerContent.Draw(s)
		y += d.footerContentHeight()
	}
	if d.footer != nil {
		divider(y)
		d.footer.Draw(s)
	}
	if d.rowTooltips {
		d.drawHotRowTooltip(s)
	}
}
