package inputs

import (
	"fmt"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/overlay"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// NoticeAnchor selects the Toasts layout's screen position. Mirrors
// Snackbar's SnackbarAnchor (the six MUI anchorOrigin positions), redefined
// here rather than reused so NotificationList carries no dependency on the
// widget it is superseding.
type NoticeAnchor int

const (
	NoticeAnchorBottomCenter NoticeAnchor = iota // default
	NoticeAnchorBottomLeft
	NoticeAnchorBottomRight
	NoticeAnchorTopCenter
	NoticeAnchorTopLeft
	NoticeAnchorTopRight
)

var _ overlay.HitTestable = (*NotificationList)(nil)

// toastSlot is one held toast: the row it was built from, the Notice widget
// presenting it, how many frames it has been shown (paused while hovered), and
// the hover state itself. A slot is either shown (in toastState.active) or,
// when persistent and over MaxVisible, folded (in toastState.folded).
type toastSlot struct {
	row        Row
	widget     *Notice
	ticks      int
	hovered    bool
	persistent bool
	folded     bool
	wired      map[core.Widget]bool
}

// toastState is NotificationList's Toasts bookkeeping: whether the list has
// completed its first (non-toast-worthy) load, every bound/authored key seen
// (so such a row only arrives once), the explicit arrival marks Put/Set/Post
// set, every held toast newest-first (shown first, then folded), the shown and
// folded subsets, the current footer, whether the overlay is registered, and
// the wheel scroll offset of an overflowing toast column.
type toastState struct {
	mounted  bool
	seen     map[RowKey]bool
	arrivals map[RowKey]bool
	held     []*toastSlot // newest first; active followed by folded
	errToast *Notice      // the failed-first-answer error toast, while shown
	active   []*toastSlot // shown subset, newest first
	folded   []*toastSlot // persistent overflow subset, newest first
	footer   *toastFooter
	pushed   bool
	scrollY  int
	wheel    core.WheelSteps // the part of a pixel the wheel has asked for so far
	moveTop  bool
	// lastScreen is the last overlay surface bounds, used by HitTestOverlay
	// when the floating list has no laid-out root parent (standalone draws).
	lastScreen render.Rect
}

// toastMaxVisible resolves the concurrent-toast cap: the shared MaxVisible
// field when positive, else 3 — Stack's "0 = all" has no sane reading for
// concurrent toasts, so Toasts falls back to a sensible default instead of
// showing everything at once.
func (n *NotificationList) toastMaxVisible() int {
	if n.MaxVisible > 0 {
		return n.MaxVisible
	}
	return 3
}

// markToastArrival records that key must be treated as a fresh arrival on the
// next rebuild — even if the list has shown, folded, timed out or closed it
// before (Put/Set/Post's replace-by-key rule).
func (n *NotificationList) markToastArrival(key RowKey) {
	if n.toasts.arrivals == nil {
		n.toasts.arrivals = map[RowKey]bool{}
	}
	n.toasts.arrivals[key] = true
}

// rebuildToasts reconciles the Toasts presentation against the current
// three-part source. On first call it marks every present key seen without
// showing anything (the initial load never toasts). Afterwards:
//
//   - explicit Put/Set/Post arrivals and unseen bound/authored rows become new
//     toasts at the top, newest-first; rows new in one change keep the source's
//     order with the first row on top;
//   - existing held slots are updated in place (SetBody/SetTitle/SetSeverity)
//     without moving or restarting their timeout, and are dropped when their
//     row is gone;
//   - settleToastHeld then shows at most MaxVisible, folding older persistent
//     toasts and silently removing older timed ones.
func (n *NotificationList) rebuildToasts() {
	data.FetchAll[Row](n.concat, "", func(rows []Row, err error) {
		n.noteDataStateAnswer(err)
		if err != nil {
			n.syncToastsDataState()
			return
		}
		// A failed first answer is handled by syncToastsDataState above
		// the rows path: the error toast is the only thing Toasts shows
		// until a retry succeeds, and the rows (if any) stay held.
		n.syncToastsDataState()
		if n.toasts.seen == nil {
			n.toasts.seen = map[RowKey]bool{}
		}
		if !n.toasts.mounted {
			for _, row := range rows {
				n.toasts.seen[row.Key] = true
			}
			n.toasts.mounted = true
			n.toasts.arrivals = nil
			n.toasts.held = nil
			n.toasts.active = nil
			n.toasts.folded = nil
			n.toasts.footer = nil
			n.toasts.scrollY = 0
			n.toasts.moveTop = false
			n.syncToastPresentation()
			return
		}

		oldByKey := make(map[RowKey]*toastSlot, len(n.toasts.held))
		for _, slot := range n.toasts.held {
			oldByKey[slot.row.Key] = slot
		}
		rowByKey := make(map[RowKey]Row, len(rows))
		for _, row := range rows {
			rowByKey[row.Key] = row
		}

		var arrivalRows []Row
		arrivalKeys := make(map[RowKey]bool)
		for _, row := range rows {
			kind, _ := noticeRowOrigin(row)
			isArrival := false
			if kind == noticeKindPosted {
				if n.toasts.arrivals[row.Key] || (!n.toasts.seen[row.Key] && oldByKey[row.Key] == nil) {
					isArrival = true
				}
				n.toasts.seen[row.Key] = true
			} else if !n.toasts.seen[row.Key] {
				n.toasts.seen[row.Key] = true
				isArrival = true
			}
			if isArrival {
				arrivalRows = append(arrivalRows, row)
				arrivalKeys[row.Key] = true
			}
		}
		n.toasts.arrivals = nil

		newHeld := make([]*toastSlot, 0, len(arrivalRows)+len(n.toasts.held))
		for _, row := range arrivalRows {
			if kind, widget := noticeRowOrigin(row); kind == noticeKindAuthored && widget != nil {
				// Reuse the authored widget identity only when no other slot holds it.
				if old := oldByKey[row.Key]; old != nil && old.widget == widget {
					old.row = row
					old.persistent = n.noticeDataFromRow(row).Persistent
					old.ticks = 0
					old.hovered = false
					old.folded = false
					newHeld = append(newHeld, old)
					continue
				}
			}
			newHeld = append(newHeld, n.newToastSlot(row))
		}
		for _, slot := range n.toasts.held {
			if arrivalKeys[slot.row.Key] {
				continue
			}
			row, present := rowByKey[slot.row.Key]
			if !present {
				continue
			}
			n.updateToastSlot(slot, row)
			newHeld = append(newHeld, slot)
		}
		n.toasts.held = newHeld
		hadArrival := len(arrivalRows) > 0
		if hadArrival {
			n.toasts.scrollY = 0
			n.toasts.moveTop = true
		}
		n.settleToastHeld()
		n.syncToastPresentation()
		if hadArrival {
			n.Repaint()
		}
	})
}

// newToastSlot builds a fresh slot and Notice widget for row.
func (n *NotificationList) newToastSlot(row Row) *toastSlot {
	w, _ := n.noticeWidgetForRow(row).(*Notice)
	slot := &toastSlot{
		row:        row,
		widget:     w,
		persistent: n.noticeDataFromRow(row).Persistent,
	}
	n.attachToastHover(slot)
	return slot
}

// updateToastSlot refreshes an already-held slot in place from its current row
// (SetBody/SetTitle/SetSeverity), preserving its position, ticks and hover.
func (n *NotificationList) updateToastSlot(slot *toastSlot, row Row) {
	slot.row = row
	if kind, _ := noticeRowOrigin(row); kind == noticeKindAuthored {
		return
	}
	if slot.widget == nil {
		return
	}
	nd := n.noticeDataFromRow(row)
	slot.persistent = nd.Persistent
	slot.widget.SetTitle(nd.Title)
	slot.widget.SetBody(nd.Body)
	slot.widget.Icon = nd.Icon
	slot.widget.SetSeverity(nd.Severity)
	slot.widget.ActionLabel = nd.ActionLabel
	slot.widget.ActionURL = nd.ActionURL
	slot.widget.Meta = nd.Meta
	slot.widget.Unread = nd.Unread
	slot.widget.Dismissible = nd.Dismissible
	slot.widget.Repaint()
}

// settleToastHeld applies the MaxVisible/fold rule to the held list: at most
// MaxVisible are shown, older persistent toasts fold, and older timed toasts
// are removed silently (a posted one also leaves postedItems). Expanded shows
// every held toast and collapses by itself once the held toasts fit.
func (n *NotificationList) settleToastHeld() {
	max := n.toastMaxVisible()
	if n.Expanded && len(n.toasts.held) <= max {
		n.Expanded = false
	}
	shownCount := len(n.toasts.held)
	if !n.Expanded && shownCount > max {
		shownCount = max
	}
	if shownCount < 0 {
		shownCount = 0
	}
	if len(n.toasts.held) > shownCount {
		kept := make([]*toastSlot, 0, len(n.toasts.held))
		kept = append(kept, n.toasts.held[:shownCount]...)
		for _, slot := range n.toasts.held[shownCount:] {
			if slot.persistent {
				kept = append(kept, slot)
			} else {
				n.removePostedItemSilently(slot.row.Key)
			}
		}
		n.toasts.held = kept
	}
	for i, slot := range n.toasts.held {
		slot.folded = i >= shownCount
	}
	n.toasts.active = append([]*toastSlot(nil), n.toasts.held[:shownCount]...)
	n.toasts.folded = append([]*toastSlot(nil), n.toasts.held[shownCount:]...)
}

// removePostedItemSilently removes the posted item for key without publishing
// any signal or rebuilding: a toast timing out or being pushed out is not a
// dismissal.
func (n *NotificationList) removePostedItemSilently(key RowKey) {
	for i, p := range n.postedItems {
		if RowKey(p.key) == key {
			n.postedItems = append(n.postedItems[:i], n.postedItems[i+1:]...)
			return
		}
	}
}

// removeHeldToast drops a shown or folded toast of any origin by key.
func (n *NotificationList) removeHeldToast(key RowKey) bool {
	for i, slot := range n.toasts.held {
		if slot.row.Key != key {
			continue
		}
		n.toasts.held = append(n.toasts.held[:i], n.toasts.held[i+1:]...)
		if kind, _ := noticeRowOrigin(slot.row); kind == noticeKindPosted {
			n.removePostedItemSilently(key)
		}
		return true
	}
	return false
}

// syncToastPresentation rebuilds stackHost's children from the shown slots and
// the footer, and pushes/pops the overlay registration to match whether there
// is anything to show while Open. It never paints: DrawOverlay does that.
func (n *NotificationList) syncToastPresentation() {
	// Active toast widgets stay mounted when the presentation is rebuilt;
	// only the transient footer is discarded.
	n.clearStackHost(func(w core.Widget) bool {
		for _, slot := range n.toasts.active {
			if slot.widget != nil && w == core.Widget(slot.widget) {
				return true
			}
		}
		if n.toasts.errToast != nil && w == core.Widget(n.toasts.errToast) {
			return true
		}
		return false
	})
	for _, slot := range n.toasts.active {
		if slot.widget != nil {
			n.attachToastHover(slot)
			n.stackHost.AddChild(slot.widget)
		}
	}
	if n.toasts.errToast != nil {
		n.stackHost.AddChild(n.toasts.errToast)
	}
	n.toasts.footer = n.buildToastFooter()
	if n.toasts.footer != nil {
		n.stackHost.AddChild(n.toasts.footer)
	}
	n.applyGap()
	hasContent := len(n.toasts.active) > 0 || n.toasts.footer != nil || n.toasts.errToast != nil
	wantPushed := n.Open && hasContent
	if wantPushed && !n.toasts.pushed {
		overlay.PushOverlay(n)
		n.toasts.pushed = true
	} else if !wantPushed && n.toasts.pushed {
		overlay.PopOverlay(n)
		n.toasts.pushed = false
	}
	if n.toasts.moveTop && wantPushed && n.toasts.pushed {
		ws := overlay.Widgets()
		if len(ws) == 0 || ws[len(ws)-1] != core.Widget(n) {
			overlay.PopOverlay(n)
			overlay.PushOverlay(n)
		}
	}
	n.toasts.moveTop = false
	n.Repaint()
}

// closeAllToasts closes every held toast (shown and folded) through the same
// path as its own close button, so each publishes Dismissed and Closed and
// writes through for a bound row.
func (n *NotificationList) closeAllToasts() {
	rows := make([]Row, 0, len(n.toasts.held))
	for _, slot := range n.toasts.held {
		rows = append(rows, slot.row)
	}
	for _, row := range rows {
		n.closeNoticeRow(row)
	}
}

// toastShape picks the corner-radius family the footer shares with the toasts.
func (n *NotificationList) toastShape() render.ShapeRole {
	for _, slot := range n.toasts.held {
		if slot.widget != nil {
			return slot.widget.Shape()
		}
	}
	return render.ShapeInherit
}

// buildToastFooter builds the footer for the current fold state: "+N more"
// when N persistent toasts are folded, or the two Text buttons "Show less" and
// "Close all" while Expanded. Nil when neither applies.
func (n *NotificationList) buildToastFooter() *toastFooter {
	if n.Expanded {
		if len(n.toasts.held) == 0 {
			return nil
		}
		f := newToastFooter(n.ID()+".toast-footer", n.toastShape(), n)
		showLess := NewButton(f.ID()+".show-less", "Show less")
		showLess.SubscribeClicked(func() {
			n.Expanded = false
			n.settleToastHeld()
			n.syncToastPresentation()
			n.Repaint()
		})
		closeAll := NewButton(f.ID()+".close-all", "Close all")
		closeAll.SubscribeClicked(func() { n.closeAllToasts() })
		f.AddChild(showLess)
		f.AddChild(closeAll)
		return f
	}
	if len(n.toasts.folded) > 0 {
		f := newToastFooter(n.ID()+".toast-footer", n.toastShape(), n)
		more := NewButton(f.ID()+".more", fmt.Sprintf("+%d more", len(n.toasts.folded)))
		more.SubscribeClicked(func() {
			n.Expanded = true
			n.settleToastHeld()
			n.syncToastPresentation()
			n.Repaint()
		})
		f.AddChild(more)
		return f
	}
	return nil
}

// toastFooter is the Toasts layout's footer row: a Surface-filled bar as wide
// as the toast column, with the toasts' corner radius and level-3 shadow,
// holding Text buttons.
type toastFooter struct {
	*core.BaseWidget
	shape render.ShapeRole
	list  *NotificationList
}

func newToastFooter(id string, shape render.ShapeRole, list *NotificationList) *toastFooter {
	f := &toastFooter{BaseWidget: core.NewBaseWidget(id), shape: shape, list: list}
	f.SetSelf(f)
	return f
}

func (f *toastFooter) footerPadX() int {
	return theme.Active().Tokens.Space(theme.GapUnitDefault)
}

func (f *toastFooter) footerPadY() int {
	return theme.Active().Tokens.Space(theme.GapUnitTight)
}

func (f *toastFooter) footerGap() int {
	return theme.Active().Tokens.Space(theme.GapUnitDefault)
}

func (f *toastFooter) Measure(c render.Constraints) render.Size {
	tok := theme.Active().Tokens
	padX := tok.Space(theme.GapUnitDefault)
	padY := tok.Space(theme.GapUnitTight)
	gap := tok.Space(theme.GapUnitDefault)
	w, h := 0, 0
	for i, ch := range f.Children() {
		if ch == nil {
			continue
		}
		sz := ch.Measure(render.Constraints{})
		if i > 0 {
			w += gap
		}
		w += sz.W
		if sz.H > h {
			h = sz.H
		}
	}
	w += 2 * padX
	h += 2 * padY
	if c.MaxW > 0 && w > c.MaxW {
		w = c.MaxW
	}
	return render.Size{W: w, H: h}
}

func (f *toastFooter) Layout(r render.Rect) {
	f.SetBounds(r)
	padX := f.footerPadX()
	gap := f.footerGap()
	x := r.X + padX
	for i, ch := range f.Children() {
		if ch == nil {
			continue
		}
		if i > 0 {
			x += gap
		}
		sz := ch.Measure(render.Constraints{})
		ch.Layout(render.Rect{X: x, Y: r.Y + (r.H-sz.H)/2, W: sz.W, H: sz.H})
		x += sz.W
	}
}

func (f *toastFooter) Draw(s canvas.Surface) {
	b := f.Bounds()
	if b.W <= 0 || b.H <= 0 {
		return
	}
	radius := theme.ShapeRadius(f.shape, b.W, b.H)
	render.DrawElevationShadowRounded(s, b, radius, snackbarElevation)
	fill := theme.Active().Tokens.Surface
	f.DrawCachedSelf(s, func(layer canvas.Surface) {
		frame := &render.Style{BackgroundColor: &fill, BorderRadius: radius}
		render.DrawBackgroundBorder(layer, frame, render.Rect{X: 0, Y: 0, W: b.W, H: b.H})
	})
	for _, ch := range f.Children() {
		if ch != nil && ch.Base().IsVisible() {
			ch.Draw(s)
		}
	}
}

// toastGeometry is the laid-out geometry of the current toast column for one
// screen: the column width, the toast scrolling viewport, whether the toasts
// overflow it, the scrollable extent, and the footer rect.
type toastGeometry struct {
	columnW   int
	viewport  render.Rect
	footer    render.Rect
	contentH  int
	maxScroll int
	overflow  bool
}

// layoutToastGeometry measures and lays out the shown toasts and the footer at
// Anchor within screen, applying the scroll offset. Used by DrawOverlay,
// HitTestOverlay and wheel scrolling so input and paint share one geometry.
func (n *NotificationList) layoutToastGeometry(screen render.Rect) toastGeometry {
	var geo toastGeometry
	if len(n.toasts.active) == 0 && n.toasts.footer == nil && n.toasts.errToast == nil {
		return geo
	}
	tok := theme.Active().Tokens
	pad := tok.Space(theme.ScreenMarginUnits)
	maxW := tok.Space(140)
	if availW := screen.W - 2*pad; availW > 0 && availW < maxW {
		maxW = availW
	}
	if maxW < 0 {
		maxW = 0
	}

	colW := 0
	for _, slot := range n.toasts.active {
		if slot.widget == nil {
			continue
		}
		if sz := slot.widget.Measure(render.Constraints{}); sz.W > colW {
			colW = sz.W
		}
	}
	if n.toasts.errToast != nil {
		if sz := n.toasts.errToast.Measure(render.Constraints{}); sz.W > colW {
			colW = sz.W
		}
	}
	if n.toasts.footer != nil {
		if fw := n.toasts.footer.Measure(render.Constraints{}).W; fw > colW {
			colW = fw
		}
	}
	if colW > maxW {
		colW = maxW
	}
	if colW <= 0 || (len(n.toasts.active) == 0 && n.toasts.footer == nil && n.toasts.errToast == nil) {
		return geo
	}
	geo.columnW = colW

	gapMult := n.GapMult
	if gapMult <= 0 {
		gapMult = theme.GapUnitTight
	}
	gap := tok.Space(float64(gapMult))

	heights := make([]int, len(n.toasts.active))
	contentH := 0
	for i, slot := range n.toasts.active {
		if slot.widget == nil {
			continue
		}
		sz := slot.widget.Measure(render.Constraints{MaxW: colW})
		heights[i] = sz.H
		if i > 0 {
			contentH += gap
		}
		contentH += sz.H
	}
	errH := 0
	if n.toasts.errToast != nil {
		errH = n.toasts.errToast.Measure(render.Constraints{MaxW: colW}).H
		if contentH > 0 {
			contentH += gap
		}
		contentH += errH
	}
	geo.contentH = contentH

	footerH := 0
	if n.toasts.footer != nil {
		footerH = n.toasts.footer.Measure(render.Constraints{MaxW: colW}).H
	}
	availH := screen.H - 2*pad
	if availH < 0 {
		availH = 0
	}
	fullH := contentH
	if n.toasts.footer != nil {
		if len(n.toasts.active) > 0 {
			fullH += gap
		}
		fullH += footerH
	}
	geo.overflow = fullH > availH
	blockH := fullH
	if geo.overflow {
		blockH = availH
	}

	var viewH int
	if n.toasts.footer != nil {
		viewH = availH - footerH - gap
		if viewH < 0 {
			viewH = 0
		}
		if !geo.overflow {
			viewH = contentH
		}
	} else {
		viewH = availH
		if !geo.overflow {
			viewH = contentH
		}
	}

	bottom := n.Anchor == NoticeAnchorBottomCenter || n.Anchor == NoticeAnchorBottomLeft || n.Anchor == NoticeAnchorBottomRight
	var topY int
	if bottom {
		topY = screen.Y + screen.H - pad - blockH
	} else {
		topY = screen.Y + pad
	}
	var x int
	switch n.Anchor {
	case NoticeAnchorBottomLeft, NoticeAnchorTopLeft:
		x = screen.X + pad
	case NoticeAnchorBottomRight, NoticeAnchorTopRight:
		x = screen.X + screen.W - pad - colW
	default:
		x = screen.X + (screen.W-colW)/2
	}

	geo.maxScroll = contentH - viewH
	if geo.maxScroll < 0 {
		geo.maxScroll = 0
	}
	scroll := render.ClampInt(n.toasts.scrollY, 0, geo.maxScroll)
	geo.viewport = render.Rect{X: x, Y: topY, W: colW, H: viewH}
	// Keep the toast host's bounds in step with the anchored column: tests
	// and hosts read the host rect as the toast block's screen placement.
	n.stackHost.SetBounds(render.Rect{X: x, Y: topY, W: colW, H: blockH})

	y := topY - scroll
	for i, slot := range n.toasts.active {
		if slot.widget == nil {
			continue
		}
		h := heights[i]
		slot.widget.Layout(render.Rect{X: x, Y: y, W: colW, H: h})
		n.attachToastHover(slot)
		y += h + gap
	}
	if n.toasts.errToast != nil {
		n.toasts.errToast.Layout(render.Rect{X: x, Y: y, W: colW, H: errH})
	}
	if n.toasts.footer != nil {
		geo.footer = render.Rect{X: x, Y: topY + blockH - footerH, W: colW, H: footerH}
		n.toasts.footer.Layout(geo.footer)
	}
	return geo
}

// attachToastHover wires the slot's hover state into every widget in the
// toast subtree (once per widget), chaining any handler a child already has
// (Button's hover chrome). Hover events go to the deepest hit widget, so a
// hover over the body, a label or a button all pause the same toast.
func (n *NotificationList) attachToastHover(slot *toastSlot) {
	if slot.widget == nil {
		return
	}
	if slot.wired == nil {
		slot.wired = map[core.Widget]bool{}
	}
	var walk func(core.Widget)
	walk = func(w core.Widget) {
		if w == nil {
			return
		}
		if !slot.wired[w] {
			slot.wired[w] = true
			b := w.Base()
			prev := b.OnHover
			b.OnHover = func(ev *core.HoverEvent) {
				slot.hovered = ev.Entered
				if prev != nil {
					prev(ev)
				}
			}
		}
		for _, ch := range w.Children() {
			walk(ch)
		}
	}
	walk(slot.widget)
}

// toastScreenRect resolves the screen-space rect the overlay occupies: the
// topmost widget's bounds when the list sits in a laid-out window, else the
// last drawn overlay surface, else the list's own bounds.
func (n *NotificationList) toastScreenRect() render.Rect {
	top := core.Widget(n)
	for p := top.Parent(); p != nil; p = p.Parent() {
		top = p
	}
	if b := top.Bounds(); b.W > 0 && b.H > 0 {
		return b
	}
	if n.toasts.lastScreen.W > 0 && n.toasts.lastScreen.H > 0 {
		return n.toasts.lastScreen
	}
	return n.Bounds()
}

// scrollToasts applies a wheel event to the toast viewport when its content
// overflows the screen margins.
func (n *NotificationList) scrollToasts(ev *core.WheelEvent) {
	if ev == nil || ev.DY == 0 || !n.Open || len(n.toasts.active) == 0 {
		return
	}
	screen := n.toastScreenRect()
	geo := n.layoutToastGeometry(screen)
	if geo.maxScroll <= 0 {
		return
	}
	step := theme.Active().Tokens.Space(theme.ScrollStepUnits)
	next, used := n.toasts.wheel.Scroll(n.toasts.scrollY, geo.maxScroll, -ev.DY*float64(step))
	if used {
		n.toasts.scrollY = next
		n.Repaint()
		ev.Handled = true
	}
}

// updateToasts advances each timed shown slot's auto-hide countdown (paused
// while hovered; persistent slots never time out) and expires any that reach
// AutoHideDuration. Expiry is local only: it never writes to a bound source,
// publishes neither Dismissed nor Closed, and removes a posted item from
// postedItems.
func (n *NotificationList) updateToasts() {
	if !n.Open || n.AutoHideDuration <= 0 || len(n.toasts.held) == 0 {
		return
	}
	expired := false
	kept := make([]*toastSlot, 0, len(n.toasts.held))
	for _, slot := range n.toasts.held {
		if slot.persistent || slot.folded || slot.hovered {
			kept = append(kept, slot)
			continue
		}
		slot.ticks++
		if slot.ticks >= n.AutoHideDuration {
			expired = true
			n.removePostedItemSilently(slot.row.Key)
			continue
		}
		kept = append(kept, slot)
	}
	if !expired {
		return
	}
	n.toasts.held = kept
	n.settleToastHeld()
	n.syncToastPresentation()
}

// DrawOverlay paints the shown toasts at Anchor and the footer below them, in
// the overlay layer above the main widget tree — implements overlay.Overlay.
// When the column overflows the screen margins the toasts are clipped to their
// viewport and scroll by offset while the footer stays visible.
func (n *NotificationList) DrawOverlay(s canvas.Surface) {
	if !n.Open {
		return
	}
	if len(n.toasts.active) == 0 && n.toasts.footer == nil && n.toasts.errToast == nil {
		return
	}
	b := s.Bounds()
	screen := render.Rect{X: b.Min.X, Y: b.Min.Y, W: b.Dx(), H: b.Dy()}
	n.toasts.lastScreen = screen
	geo := n.layoutToastGeometry(screen)
	if geo.overflow {
		toasts := make([]core.Widget, 0, len(n.toasts.active))
		for _, slot := range n.toasts.active {
			if slot.widget != nil {
				toasts = append(toasts, slot.widget)
			}
		}
		if n.toasts.errToast != nil {
			toasts = append(toasts, n.toasts.errToast)
		}
		core.DrawChildrenClipped(s, geo.viewport, toasts)
	} else {
		for _, slot := range n.toasts.active {
			if slot.widget != nil && slot.widget.Base().IsVisible() {
				slot.widget.Draw(s)
			}
		}
		if n.toasts.errToast != nil {
			n.toasts.errToast.Draw(s)
		}
	}
	if n.toasts.footer != nil {
		n.toasts.footer.Draw(s)
	}
}

// HitTestOverlay implements overlay.HitTestable: the close button, action
// button, footer buttons and toast body take input through the real
// dispatcher, while the gaps between toasts, the space beside them and the
// area outside the scrolling viewport return nil so clicks fall through to the
// page.
func (n *NotificationList) HitTestOverlay(p render.ScreenPoint) core.Widget {
	if !n.Open || n.ListLayout != NotificationListLayoutToasts {
		return nil
	}
	if len(n.toasts.active) == 0 && n.toasts.footer == nil && n.toasts.errToast == nil {
		return nil
	}
	screen := n.toastScreenRect()
	geo := n.layoutToastGeometry(screen)
	pt := render.Point(p)
	if n.toasts.footer != nil && geo.footer.ContainsPoint(pt) {
		if hit := dispatch.HitTest(n.toasts.footer, pt); hit != nil {
			return hit
		}
	}
	if geo.overflow && !geo.viewport.ContainsPoint(pt) {
		return nil
	}
	for _, slot := range n.toasts.active {
		if slot.widget == nil {
			continue
		}
		if !slot.widget.Bounds().ContainsPoint(pt) {
			continue
		}
		if hit := dispatch.HitTest(slot.widget, pt); hit != nil {
			return hit
		}
	}
	if n.toasts.errToast != nil && n.toasts.errToast.Bounds().ContainsPoint(pt) {
		if hit := dispatch.HitTest(n.toasts.errToast, pt); hit != nil {
			return hit
		}
	}
	return nil
}
