package inputs

import (
	"image"
	"strconv"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// PaginationMode selects the Tree's footer paging chrome.
//
// PaginationOff (the default) keeps the current behaviour: Source-mode
// windows fetch on scroll with no page chrome. PaginationFooter reserves
// a sticky band with Previous / Next and a "Showing X–Y of N" label over
// the root window — the queue pattern (JSM queues, ticket lists). The
// page size is the existing pageLim() (PageLimit or defaultPageLimit);
// there is no separate page-size knob.
//
// **invariant:** the footer band is reserved only while paginating() —
// PaginationFooter with a non-nil Source. Static trees never show page
// chrome (there is no total to page over); mode is ignored there.
// **invariant:** pageOffset is always a multiple of pageLim() and is
// reset by SetSource and root reloads, so a new dataset always opens on
// page 1. A change of PageLimit is reconciled on the next Update, which
// returns to page 1 because the old page boundaries no longer exist.
type PaginationMode int

const (
	PaginationOff PaginationMode = iota
	PaginationFooter
)

// paginating reports whether the footer page band is live.
func (tt *Tree) paginating() bool {
	return tt.Pagination == PaginationFooter && tt.source != nil
}

// paginationH is the sticky band height reserved above the insert-draft
// footer, or 0 when not paginating. One row tall, like the draft band.
func (tt *Tree) paginationH() int {
	if !tt.paginating() {
		return 0
	}
	return tt.rowH()
}

// bottomChromeH is the total sticky reserve at the bottom of the tree:
// the insert-draft band, the pagination band above it and the totals band
// above that (directly under the body). Every geometry path that consulted
// footerH() alone reads this instead, so rows stop above every band and no
// band bleeds under another.
func (tt *Tree) bottomChromeH() int {
	return tt.footerH() + tt.paginationH() + tt.totalsH() + tt.axisFooterH()
}

// paginationRect is the sticky page band: full width, directly above the
// insert-draft footer (which keeps the very bottom) and below the totals
// band, or the zero rect when not paginating.
func (tt *Tree) paginationRect() render.Rect {
	ph := tt.paginationH()
	if ph == 0 {
		return render.Rect{}
	}
	b := tt.Bounds()
	return render.Rect{X: b.X, Y: b.Bottom() - tt.footerH() - ph, W: b.W, H: ph}
}

// SetPagination switches the footer paging chrome, clamping the page
// offset into the new mode. Turning the footer on opens page 1.
func (tt *Tree) SetPagination(m PaginationMode) {
	tt.Pagination = m
	tt.pageOffset = 0
	tt.Layout(tt.Bounds())
	tt.Refresh()
	tt.Repaint()
}

// rootTotal returns the root window's total, or -1 for cursor sources
// (or when the first page hasn't arrived yet). While a rule filters the
// root in memory it is the match count once the root is complete, and -1
// while its remaining pages load.
func (tt *Tree) rootTotal() int {
	if tt.source == nil {
		return -1
	}
	// Rules filtering the complete root in memory: page the matches.
	if tt.srcQuery.memFilter && tt.srcRootFiltered >= 0 {
		return tt.srcRootFiltered
	}
	if tt.srcQuery.memFilter {
		return -1 // still loading the root: the match count is not known yet
	}
	if k, ok := tt.srcKids[""]; ok && k != nil {
		return k.total
	}
	return -1
}

// PageCount returns the page total, or -1 when the source is a cursor
// stream with no known size.
func (tt *Tree) PageCount() int {
	if !tt.paginating() {
		return 0
	}
	if total := tt.rootTotal(); total >= 0 {
		lim := tt.pageLim()
		return (total + lim - 1) / lim
	}
	return -1
}

// Page returns the 1-based current page, or 0 when not paginating.
func (tt *Tree) Page() int {
	if !tt.paginating() {
		return 0
	}
	return tt.pageOffset/tt.pageLim() + 1
}

// canPrevPage reports whether Previous is live: any page past the first.
func (tt *Tree) canPrevPage() bool {
	return tt.paginating() && tt.pageOffset > 0
}

// canNextPage reports whether Next is live: a further full or partial
// window exists (sized), or the cursor stream hasn't exhausted (cursor).
func (tt *Tree) canNextPage() bool {
	if !tt.paginating() {
		return false
	}
	kids, ok := tt.srcKids[""]
	if !ok || kids == nil {
		return false
	}
	lim := tt.pageLim()
	if kids.total >= 0 {
		return tt.pageOffset+lim < kids.total
	}
	return !kids.exhausted
}

// clampPageOffset folds an offset into [0, last-page-start], multiples of
// pageLim(). Unknown totals clamp only the floor; cursor streams never
// expose pages past the loaded window plus one fetch.
func (tt *Tree) clampPageOffset(offset int) int {
	lim := tt.pageLim()
	if offset < 0 {
		offset = 0
	}
	offset = (offset / lim) * lim
	if total := tt.rootTotal(); total >= 0 && lim > 0 {
		last := ((total - 1) / lim) * lim
		if last < 0 {
			last = 0
		}
		if offset > last {
			offset = last
		}
	}
	return offset
}

// SetPage jumps to 1-based page p (clamped), scrolls to the top, and
// requests the window when sparse — Draw's sentinel fetch covers the
// rest. No-op when not paginating.
func (tt *Tree) SetPage(p int) {
	if !tt.paginating() {
		return
	}
	lim := tt.pageLim()
	tt.pageOffset = tt.clampPageOffset((p - 1) * lim)
	tt.ScrollY = 0
	if kids, ok := tt.srcKids[""]; ok && kids != nil {
		tt.requestPage(kids, tt.pageOffset)
	}
	tt.Refresh()
	tt.Repaint()
}

// NextPage advances one page when Next is live, reporting whether it moved.
func (tt *Tree) NextPage() bool {
	if !tt.canNextPage() {
		return false
	}
	tt.SetPage(tt.Page() + 1)
	return true
}

// PrevPage retreats one page when Previous is live, reporting whether it moved.
func (tt *Tree) PrevPage() bool {
	if !tt.canPrevPage() {
		return false
	}
	tt.SetPage(tt.Page() - 1)
	return true
}

// PageLabel renders the band's centre text: "1–10 of 150" sized,
// "1–10" for cursor streams, "No rows" when empty.
func (tt *Tree) PageLabel() string {
	if !tt.paginating() {
		return ""
	}
	lim := tt.pageLim()
	kids, ok := tt.srcKids[""]
	loaded := 0
	if ok && kids != nil {
		loaded = len(kids.order)
	}
	total := tt.rootTotal()
	start := tt.pageOffset
	if total == 0 || (total < 0 && loaded == 0) {
		return "No rows"
	}
	end := start + lim
	if total >= 0 && end > total {
		end = total
	}
	if total < 0 {
		// Cursor streams overstate the window (limit covers unarrived
		// rows): clamp the end to what actually flattened, sentinel
		// placeholders included.
		if vis := start + len(tt.visible); vis < end {
			end = vis
		}
	}
	if total >= 0 {
		return groupDigits(strconv.Itoa(start+1)) + "–" + groupDigits(strconv.Itoa(end)) + " of " + groupDigits(strconv.Itoa(total))
	}
	return groupDigits(strconv.Itoa(start+1)) + "–" + groupDigits(strconv.Itoa(end))
}

// paginationLayout resolves the band's three hit zones — Previous, the
// (non-interactive) centre label, Next — from one text measurement, so
// paint and hit-test always agree. Empty rects mean the affordance is
// absent (band too narrow); a zone with canPrev/canNext false still
// returns its rect so the disabled state paints in place.
func (tt *Tree) paginationLayout() (prev, next render.Rect) {
	fr := tt.paginationRect()
	if fr.W <= 0 || fr.H <= 0 {
		return render.Rect{}, render.Rect{}
	}
	pad := tt.cellPad()
	prevW := render.MeasureUITextWidth("‹ Prev") + 2*pad
	nextW := render.MeasureUITextWidth("Next ›") + 2*pad
	if prevW+nextW+pad >= fr.W {
		return render.Rect{}, render.Rect{}
	}
	prev = render.Rect{X: fr.X + pad, Y: fr.Y, W: prevW, H: fr.H}
	next = render.Rect{X: fr.X + fr.W - pad - nextW, Y: fr.Y, W: nextW, H: fr.H}
	return prev, next
}

// paginationPress handles a press inside the page band, advancing or
// retreating when the zone is live. Reports whether it consumed the press
// (including disabled-zone presses, which deliberately swallow the click
// so a dead button doesn't select the row above the band). A press on the
// display-only totals band above it is swallowed the same way, so it never
// selects the row scrolled beneath the band.
func (tt *Tree) paginationPress(pos render.Point) bool {
	if tb := tt.totalsRect(); tb.W > 0 && tb.ContainsPoint(pos) {
		return true
	}
	fr := tt.paginationRect()
	if fr.W <= 0 || !fr.ContainsPoint(pos) {
		return false
	}
	prev, next := tt.paginationLayout()
	if !prev.IsEmpty() && prev.ContainsPoint(pos) {
		tt.PrevPage()
		return true
	}
	if !next.IsEmpty() && next.ContainsPoint(pos) {
		tt.NextPage()
		return true
	}
	return true
}

// drawPaginationFooter paints the sticky page band: surface fill plus a
// top divider (mirroring drawDraftFooter), the centre count label, and
// Previous / Next affordances dimmed when dead. No-op when not paginating.
func (tt *Tree) drawPaginationFooter(screen canvas.Surface) {
	fr := tt.paginationRect()
	if fr.W <= 0 || fr.H <= 0 {
		return
	}
	tok := theme.Active().Tokens
	if tok.SurfaceLow.A > 0 {
		screen.FillRect(image.Rect(fr.X, fr.Y, fr.X+fr.W, fr.Y+fr.H), tok.SurfaceLow)
	}
	if tok.OutlineVariant.A > 0 {
		screen.FillRect(image.Rect(fr.X, fr.Y, fr.X+fr.W, fr.Y+1), tok.OutlineVariant)
	}
	prev, next := tt.paginationLayout()
	fg := tok.OnSurface
	dim := render.WithOpacity(tok.OnSurface, render.DisabledContentOpacity)
	midY := fr.Y + fr.H/2 + tok.Space(1)
	if !prev.IsEmpty() {
		c := fg
		if !tt.canPrevPage() {
			c = dim
		}
		render.DrawUIText(screen, "‹ Prev", prev.X+tt.cellPad(), midY, c)
	}
	if !next.IsEmpty() {
		c := fg
		if !tt.canNextPage() {
			c = dim
		}
		label := "Next ›"
		render.DrawUIText(screen, label, next.X+tt.cellPad(), midY, c)
	}
	label := tt.PageLabel()
	if label != "" {
		w := render.MeasureUITextWidth(label)
		render.DrawUIText(screen, label, fr.X+(fr.W-w)/2, midY, fg)
	}
}

// resetPageOffset drops the root window back to page 1. Called by
// SetSource and root reloads — a new dataset always opens at the top.
func (tt *Tree) resetPageOffset() {
	tt.pageOffset = 0
	tt.ScrollY = 0
}

// reconcilePageLimit applies a direct PageLimit write on the next Update.
// PageLimit stays a plain field (designed files and wires assign it), so
// the rows are only re-windowed here: when paginating with rows already
// flattened under a different page size, drop back to page 1 (keeping the
// multiple-of-pageLim() invariant — the old page boundaries no longer
// exist), refresh, and fetch the new first page when the source has not
// served its rows yet.
func (tt *Tree) reconcilePageLimit() {
	if !tt.paginating() {
		return
	}
	kids, ok := tt.srcKids[""]
	if !ok || kids == nil {
		return
	}
	lim := tt.pageLim()
	if kids.flatLim == 0 || kids.flatLim == lim {
		return
	}
	tt.pageOffset = 0
	tt.refresh()
	tt.Repaint()
	if !windowLoaded(kids, tt.pageOffset, lim) {
		tt.requestPage(kids, tt.pageOffset)
	}
}
